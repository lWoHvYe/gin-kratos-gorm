package aftersales

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

func disputeOrder() *pb.Order {
	return &pb.Order{
		OrderNo: "ORD-AC58", UserId: 7, Status: "COMPLETED", PayCent: 1000, PaidCent: 1000,
		FulfillmentGroups: []*pb.OrderFulfillmentGroup{
			{GroupNo: "G1", Status: "RECEIVED"}, {GroupNo: "G2", Status: "RECEIVED"},
		},
		Items: []*pb.OrderItem{
			{LineNo: 1, SkuId: 11, Quantity: 1, WarehouseId: 1, GroupNo: "G1", LinePaidCent: 500, UnitPaidCent: 500},
			{LineNo: 2, SkuId: 12, Quantity: 1, WarehouseId: 1, GroupNo: "G2", LinePaidCent: 500, UnitPaidCent: 500},
		},
	}
}

// AC-58: each disputed group creates its own pending refund-only after-sale;
// the amount is the group's line money (INV-47/AC-64), so groups never consume
// each other's quota.
func TestAC58MultiGroupCreatesPerGroupAfterSale(t *testing.T) {
	db := afterSaleTestDB(t)
	svc := New(db, nil, nil, nil, &fakeOrderService{order: disputeOrder()}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx := context.Background()

	for _, event := range []disputeResolvedEvent{
		{ShipmentNo: "SHIP-G1", OrderNo: "ORD-AC58", Status: "RESOLVED_UPHELD", DisputeID: 501, GroupNo: "G1"},
		{ShipmentNo: "SHIP-G2", OrderNo: "ORD-AC58", Status: "RESOLVED_UPHELD", DisputeID: 502, GroupNo: "G2"},
	} {
		if err := HandleDisputeResolved(ctx, svc, event); err != nil {
			t.Fatalf("handle %s: %v", event.GroupNo, err)
		}
	}
	rows, err := db.Query(`SELECT amount_cent, status, COALESCE(client_request_id,'') FROM after_sales WHERE order_no = 'ORD-AC58' ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var amounts []int64
	var keys []string
	for rows.Next() {
		var amount int64
		var status, key string
		if err := rows.Scan(&amount, &status, &key); err != nil {
			t.Fatal(err)
		}
		if status != statusRequested {
			t.Fatalf("status = %q, want REQUESTED", status)
		}
		amounts = append(amounts, amount)
		keys = append(keys, key)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(amounts) != 2 || amounts[0] != 500 || amounts[1] != 500 {
		t.Fatalf("amounts = %v, want [500 500] (one per group line)", amounts)
	}
	if keys[0] != "DISPUTE:501" || keys[1] != "DISPUTE:502" {
		t.Fatalf("keys = %v", keys)
	}
}

// AC-58: a multi-group order without a group in the event is ambiguous and must
// fail closed instead of guessing.
func TestAC58MissingGroupFailsClosed(t *testing.T) {
	db := afterSaleTestDB(t)
	svc := New(db, nil, nil, nil, &fakeOrderService{order: disputeOrder()}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	err := HandleDisputeResolved(context.Background(), svc, disputeResolvedEvent{
		ShipmentNo: "SHIP-X", OrderNo: "ORD-AC58", Status: "RESOLVED_UPHELD", DisputeID: 503,
	})
	if err == nil || !strings.Contains(err.Error(), "fulfillment_group_no") {
		t.Fatalf("missing group error = %v, want a fail-closed error", err)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM after_sales WHERE order_no = 'ORD-AC58'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("ambiguous event created %d after-sale(s)", count)
	}
}

// AC-58/INV-47: a reopened dispute on the same group has no remaining quantity,
// so it creates no second after-sale (no double refund).
func TestAC58ReopenUsesRemaining(t *testing.T) {
	db := afterSaleTestDB(t)
	order := &pb.Order{
		OrderNo: "ORD-AC58R", UserId: 7, Status: "COMPLETED", PayCent: 500, PaidCent: 500,
		FulfillmentGroups: []*pb.OrderFulfillmentGroup{{GroupNo: "G1", Status: "RECEIVED"}},
		Items: []*pb.OrderItem{
			{LineNo: 1, SkuId: 11, Quantity: 1, WarehouseId: 1, GroupNo: "G1", LinePaidCent: 500, UnitPaidCent: 500},
		},
	}
	svc := New(db, nil, nil, nil, &fakeOrderService{order: order}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx := context.Background()
	first := disputeResolvedEvent{ShipmentNo: "SHIP-R", OrderNo: "ORD-AC58R", Status: "RESOLVED_UPHELD", DisputeID: 601, GroupNo: "G1"}
	if err := HandleDisputeResolved(ctx, svc, first); err != nil {
		t.Fatal(err)
	}
	reopen := disputeResolvedEvent{ShipmentNo: "SHIP-R", OrderNo: "ORD-AC58R", Status: "RESOLVED_UPHELD", DisputeID: 602, GroupNo: "G1"}
	if err := HandleDisputeResolved(ctx, svc, reopen); err != nil {
		t.Fatalf("reopen with no remaining quantity must not fail the consumer: %v", err)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM after_sales WHERE order_no = 'ORD-AC58R'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("after-sales = %d, want 1 (reopen has no remaining quantity)", count)
	}
}

// AC-58/B1: keys stay within VARCHAR(64) and never collide across shipments.
func TestAC58DisputeKeyIsBoundedAndUnique(t *testing.T) {
	longOrder := "ORD1795963000000000000abcdef0123456789ab"
	longShipA := "SHP1795963000000000000abcdef0123456789ab"
	longShipB := "SHP1795963000000000000abcdef0123456789ac"
	ka := disputeAfterSaleKey(disputeResolvedEvent{OrderNo: longOrder, ShipmentNo: longShipA})
	kb := disputeAfterSaleKey(disputeResolvedEvent{OrderNo: longOrder, ShipmentNo: longShipB})
	if len(ka) > 64 || len(kb) > 64 || ka == kb {
		t.Fatalf("keys must fit 64 and differ: %q / %q", ka, kb)
	}
	if disputeAfterSaleKey(disputeResolvedEvent{OrderNo: longOrder, ShipmentNo: longShipA, DisputeID: 777}) ==
		disputeAfterSaleKey(disputeResolvedEvent{OrderNo: longOrder, ShipmentNo: longShipA, DisputeID: 778}) {
		t.Fatal("reopened disputes must not share a key")
	}
}

// AC-58: zero-amount settlements do not enter the dispute after-sale flow.
func TestAC58ZeroOrderDisputeSkipped(t *testing.T) {
	db := afterSaleTestDB(t)
	order := &pb.Order{OrderNo: "ORD-AC58Z", UserId: 8, Status: "COMPLETED", PayCent: 0, PaidCent: 0}
	svc := New(db, nil, nil, nil, &fakeOrderService{order: order}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err := HandleDisputeResolved(context.Background(), svc, disputeResolvedEvent{
		ShipmentNo: "SHIP-Z", OrderNo: "ORD-AC58Z", Status: "RESOLVED_UPHELD", DisputeID: 1, GroupNo: "G1",
	}); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM after_sales WHERE order_no = 'ORD-AC58Z'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("zero order created %d after-sale(s)", count)
	}
}

// AC-58/ADR-0014: a group that is not part of the order is untrusted; it must
// fail closed instead of silently creating nothing.
func TestAC58UnknownGroupFailsClosed(t *testing.T) {
	db := afterSaleTestDB(t)
	svc := New(db, nil, nil, nil, &fakeOrderService{order: disputeOrder()}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	err := HandleDisputeResolved(context.Background(), svc, disputeResolvedEvent{
		ShipmentNo: "SHIP-X", OrderNo: "ORD-AC58", Status: "RESOLVED_UPHELD", DisputeID: 504, GroupNo: "G9",
	})
	if err == nil || !strings.Contains(err.Error(), "not part of the order") {
		t.Fatalf("unknown group error = %v, want fail-closed", err)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM after_sales WHERE order_no = 'ORD-AC58'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("unknown group created %d after-sale(s)", count)
	}
}
