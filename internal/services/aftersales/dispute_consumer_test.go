package aftersales

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"

	pb "gin-kratos-gorm/api/gen/mall/v1"
)

// AC-58: an upheld post-receipt dispute creates one pending refund-only
// after-sale (idempotent per dispute); a rejected resolution is a no-op.
func TestAC58DisputeUpheldCreatesPendingAfterSale(t *testing.T) {
	db := afterSaleTestDB(t)
	order := &pb.Order{
		OrderNo: "ORD-AC58", UserId: 7, Status: "COMPLETED", PayCent: 1000, PaidCent: 1000,
		FulfillmentGroups: []*pb.OrderFulfillmentGroup{{GroupNo: "G1", Status: "RECEIVED"}},
	}
	svc := New(db, nil, nil, nil, &fakeOrderService{order: order}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx := context.Background()

	rejected := disputeResolvedEvent{ShipmentNo: "SHIP-AC58", OrderNo: "ORD-AC58", Status: "RESOLVED_REJECTED", DisputeID: 500}
	if err := HandleDisputeResolved(ctx, svc, rejected); err != nil {
		t.Fatalf("rejected resolution must be a no-op: %v", err)
	}
	upheld := disputeResolvedEvent{ShipmentNo: "SHIP-AC58", OrderNo: "ORD-AC58", Status: "RESOLVED_UPHELD", DisputeID: 501}
	for i := 0; i < 2; i++ {
		if err := HandleDisputeResolved(ctx, svc, upheld); err != nil {
			t.Fatalf("upheld resolution #%d: %v", i+1, err)
		}
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM after_sales WHERE order_no = 'ORD-AC58'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("after-sales rows = %d, want 1 (idempotent per dispute)", count)
	}
	var typ, status, reason, requestID string
	var userID, amount int64
	if err := db.QueryRow(`SELECT `+"`type`"+`, status, reason, user_id, amount_cent, COALESCE(client_request_id,'')
		FROM after_sales WHERE order_no = 'ORD-AC58'`).
		Scan(&typ, &status, &reason, &userID, &amount, &requestID); err != nil {
		t.Fatal(err)
	}
	if typ != typeRefundOnly || status != statusRequested || userID != 7 || amount != 1000 {
		t.Fatalf("after-sale = type %q / status %q / user %d / amount %d, want REFUND_ONLY/REQUESTED/7/1000", typ, status, userID, amount)
	}
	if !strings.Contains(reason, "SHIP-AC58") {
		t.Fatalf("reason = %q, want shipment reference", reason)
	}
	if requestID != "DISPUTE:501" || len(requestID) > 64 {
		t.Fatalf("client_request_id = %q (len %d), want DISPUTE:501", requestID, len(requestID))
	}
}

// AC-58/B1: the idempotency key must never be truncated into another shipment's
// key; production ids are long (ORD/SHP + 19 digits + 16 hex), and the column
// is VARCHAR(64). A reopened dispute (new dispute_id) is a new after-sale.
func TestAC58DisputeKeyIsBoundedAndUnique(t *testing.T) {
	longOrder := "ORD1795963000000000000abcdef0123456789ab"
	longShipA := "SHP1795963000000000000abcdef0123456789ab"
	longShipB := "SHP1795963000000000000abcdef0123456789ac"
	a := disputeResolvedEvent{OrderNo: longOrder, ShipmentNo: longShipA}
	b := disputeResolvedEvent{OrderNo: longOrder, ShipmentNo: longShipB}
	ka, kb := disputeAfterSaleKey(a), disputeAfterSaleKey(b)
	if len(ka) > 64 || len(kb) > 64 {
		t.Fatalf("keys must fit VARCHAR(64): %d / %d", len(ka), len(kb))
	}
	if ka == kb {
		t.Fatalf("distinct shipments collided on key %q", ka)
	}
	reopened := disputeResolvedEvent{OrderNo: longOrder, ShipmentNo: longShipA, DisputeID: 777}
	if disputeAfterSaleKey(reopened) == disputeAfterSaleKey(disputeResolvedEvent{OrderNo: longOrder, ShipmentNo: longShipA, DisputeID: 778}) {
		t.Fatal("reopened disputes (distinct dispute_id) must not share a key")
	}
}

// AC-58: zero-amount settlements do not enter the dispute after-sale flow.
func TestAC58ZeroOrderDisputeSkipped(t *testing.T) {
	db := afterSaleTestDB(t)
	order := &pb.Order{OrderNo: "ORD-AC58Z", UserId: 8, Status: "COMPLETED", PayCent: 0, PaidCent: 0}
	svc := New(db, nil, nil, nil, &fakeOrderService{order: order}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err := HandleDisputeResolved(context.Background(), svc, disputeResolvedEvent{
		ShipmentNo: "SHIP-Z", OrderNo: "ORD-AC58Z", Status: "RESOLVED_UPHELD", DisputeID: 1,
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
