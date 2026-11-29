package order

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"

	pb "gin-kratos-gorm/api/gen/mall/v1"
)

// AC-52: a shortage refund is settled from the permit/shipment facts.
//  1. not yet shipped (permit consumed, shipment still CREATED) -> CancelIfCreated
//     cancels it and the refund is admitted PRE (nothing was shipped);
//  2. already shipped -> CancelIfCreated reports ALREADY_SHIPPED, no cancel is
//     performed and the refund is admitted POST (refund-only);
//  3. the freight part may not exceed the group's own freight_share.
func TestAC52ShortageRefundShipmentFacts(t *testing.T) {
	ctx := context.Background()

	t.Run("not shipped cancels the created shipment and admits PRE", func(t *testing.T) {
		db := orderTestDB(t)
		fake := &fakeFulfillmentPort{status: "CANCELLED"}
		svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
		svc.EnableSettlementClients(&fakePaymentPort{captured: 10000}, fake)
		seedReleaseOrder(t, db, "ORD-AC52-U", 10000, 10000, "PAY-AC52-U", []releaseTestItem{
			{lineNo: 1, skuID: 1, quantity: 1, warehouseID: 1, paidCent: 10000, groupNo: "G1"},
		}, permitConsumed)
		seedReleaseGroup(t, db, "ORD-AC52-U", "G1", 1, "PENDING", refundStateNone)
		reply, err := svc.AdmitRefund(ctx, &pb.AdmitRefundRequest{
			RefundId: "R-AC52-U", OrderNo: "ORD-AC52-U", GroupNo: "G1", AmountCent: 10000, Source: "system_shortage",
		})
		if err != nil {
			t.Fatal(err)
		}
		if reply.GetResult() != refundResultPre {
			t.Fatalf("result = %q, want PRE", reply.GetResult())
		}
		if got := fake.cancelCalls.Load(); got != 1 {
			t.Fatalf("CancelIfCreated calls = %d, want 1", got)
		}
	})

	t.Run("already shipped is refund-only and admits POST", func(t *testing.T) {
		db := orderTestDB(t)
		fake := &fakeFulfillmentPort{status: "ALREADY_SHIPPED"}
		svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
		svc.EnableSettlementClients(&fakePaymentPort{captured: 10000}, fake)
		seedReleaseOrder(t, db, "ORD-AC52-S", 10000, 10000, "PAY-AC52-S", []releaseTestItem{
			{lineNo: 1, skuID: 1, quantity: 1, warehouseID: 1, paidCent: 10000, groupNo: "G1"},
		}, permitConsumed)
		seedReleaseGroup(t, db, "ORD-AC52-S", "G1", 1, "SHIPPED", refundStateNone)
		reply, err := svc.AdmitRefund(ctx, &pb.AdmitRefundRequest{
			RefundId: "R-AC52-S", OrderNo: "ORD-AC52-S", GroupNo: "G1", AmountCent: 10000, Source: "system_shortage",
		})
		if err != nil {
			t.Fatal(err)
		}
		if reply.GetResult() != refundResultPost {
			t.Fatalf("result = %q, want POST_SHIP_ALLOWED", reply.GetResult())
		}
		if got := fake.cancelCalls.Load(); got != 0 {
			t.Fatalf("CancelIfCreated calls = %d, want 0 for an already-shipped group", got)
		}
		var permit string
		if err := db.QueryRow(`SELECT state FROM order_shipping_permits WHERE order_no = 'ORD-AC52-S'`).Scan(&permit); err != nil {
			t.Fatal(err)
		}
		if permit != permitConsumed {
			t.Fatalf("shipped permit = %q, want CONSUMED", permit)
		}
	})

	t.Run("freight refund is capped by the group freight_share", func(t *testing.T) {
		db := orderTestDB(t)
		fake := &fakeFulfillmentPort{status: "ALREADY_SHIPPED"}
		svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
		svc.EnableSettlementClients(&fakePaymentPort{captured: 10000}, fake)
		seedReleaseOrder(t, db, "ORD-AC52-F", 5000, 5000, "PAY-AC52-F", []releaseTestItem{
			{lineNo: 1, skuID: 1, quantity: 1, warehouseID: 1, paidCent: 5000, groupNo: "G1"},
		}, permitConsumed)
		seedReleaseGroup(t, db, "ORD-AC52-F", "G1", 1, "SHIPPED", refundStateNone)
		if _, err := db.Exec(`UPDATE order_fulfillment_groups SET freight_cent = 400, freight_share_cent = 400
			WHERE order_no = 'ORD-AC52-F' AND group_no = 'G1'`); err != nil {
			t.Fatal(err)
		}
		// One cent over the group share must be rejected before any write.
		if _, err := svc.AdmitRefund(ctx, &pb.AdmitRefundRequest{
			RefundId: "R-AC52-F-OVER", OrderNo: "ORD-AC52-F", GroupNo: "G1", AmountCent: 3401, Source: "system_shortage",
			FreightRefundableCent: 401,
			Lines:                 []*pb.RefundLine{{LineNo: 1, Quantity: 1, GoodsCent: 3000}},
		}); err == nil || !strings.Contains(err.Error(), "freight refund exceeds") {
			t.Fatalf("over-share freight = %v, want cap rejection", err)
		}
		if n := countRows(t, db, `SELECT COUNT(*) FROM order_refund_admissions WHERE order_no = 'ORD-AC52-F'`); n != 0 {
			t.Fatalf("rejected freight wrote %d admissions", n)
		}
		// Exactly the share is accepted and committed as the freight part.
		if _, err := svc.AdmitRefund(ctx, &pb.AdmitRefundRequest{
			RefundId: "R-AC52-F-OK", OrderNo: "ORD-AC52-F", GroupNo: "G1", AmountCent: 3400, Source: "system_shortage",
			FreightRefundableCent: 400,
			Lines:                 []*pb.RefundLine{{LineNo: 1, Quantity: 1, GoodsCent: 3000}},
		}); err != nil {
			t.Fatal(err)
		}
		var freight int64
		if err := db.QueryRow(`SELECT freight_cent FROM order_refund_commitments WHERE refund_id = 'R-AC52-F-OK'`).
			Scan(&freight); err != nil {
			t.Fatal(err)
		}
		if freight != 400 {
			t.Fatalf("committed freight = %d, want 400", freight)
		}
	})
}
