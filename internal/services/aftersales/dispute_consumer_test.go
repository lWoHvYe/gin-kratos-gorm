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
// after-sale (idempotent per shipment); a rejected resolution is a no-op.
func TestAC58DisputeUpheldCreatesPendingAfterSale(t *testing.T) {
	db := afterSaleTestDB(t)
	order := &pb.Order{
		OrderNo: "ORD-AC58", UserId: 7, Status: "COMPLETED", PayCent: 1000, PaidCent: 1000,
		FulfillmentGroups: []*pb.OrderFulfillmentGroup{{GroupNo: "G1", Status: "RECEIVED"}},
	}
	svc := New(db, nil, nil, nil, &fakeOrderService{order: order}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx := context.Background()

	rejected := disputeResolvedEvent{ShipmentNo: "SHIP-AC58", OrderNo: "ORD-AC58", Source: "RESOLVED_REJECTED"}
	if err := HandleDisputeResolved(ctx, svc, rejected); err != nil {
		t.Fatalf("rejected resolution must be a no-op: %v", err)
	}
	upheld := disputeResolvedEvent{ShipmentNo: "SHIP-AC58", OrderNo: "ORD-AC58", Source: "RESOLVED_UPHELD"}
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
		t.Fatalf("after-sales rows = %d, want 1 (idempotent per shipment)", count)
	}
	var typ, status, reason string
	var userID int64
	if err := db.QueryRow(`SELECT `+"`type`"+`, status, reason, user_id FROM after_sales WHERE order_no = 'ORD-AC58'`).
		Scan(&typ, &status, &reason, &userID); err != nil {
		t.Fatal(err)
	}
	if typ != typeRefundOnly || !strings.Contains(reason, "SHIP-AC58") || userID != 7 {
		t.Fatalf("after-sale = type %q / reason %q / user %d", typ, reason, userID)
	}
	if status == statusRefunded {
		t.Fatalf("dispute after-sale must wait for review, status = %q", status)
	}
}
