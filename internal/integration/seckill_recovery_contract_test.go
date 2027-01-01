package integration

import (
	"context"
	"fmt"
	"testing"
	"time"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SPEC-0033 T020 / AC-02 contract pin: the Worker's only FAILED path relies on
// the real Order contract returning gRPC InvalidArgument before any Inventory
// reservation or Order write. A valid request through the real Inventory
// boundary must create one Order/reservation and never return InvalidArgument.
func TestSeckillRecoveryRealOrderInvalidArgumentContract(t *testing.T) {
	h := newRecHarness(t)
	activityID, skuID, priceCent := h.createActiveActivity(t, 5)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	userID := int64(11)
	tokenHash := recHashToken(fmt.Sprintf("contract-%d", activityID))
	invalid := &pb.CreateSeckillOrderRequest{
		ActivityId: activityID, UserId: userID, SkuId: skuID, PriceCent: 0,
		Quantity: 1, TokenHash: tokenHash, AddressId: 1,
		ReceiverName: "Rec", ReceiverPhone: "1", ReceiverAddress: "R",
		ExpireAtUnix: time.Now().Add(30 * time.Minute).Unix(),
	}
	for attempt := 0; attempt < 2; attempt++ {
		if _, err := h.orderClient.CreateSeckillOrder(ctx, invalid); status.Code(err) != codes.InvalidArgument {
			t.Fatalf("invalid CreateSeckillOrder attempt %d error = %v, want gRPC InvalidArgument", attempt, err)
		}
	}
	if got := h.orderRowsForToken(t, tokenHash); got != 0 {
		t.Fatalf("Order rows after invalid requests = %d, want 0", got)
	}
	if got := recCount(t, h.inventoryDB, `SELECT COUNT(*) FROM stock_reservations WHERE order_no IN
		(SELECT order_no FROM seckill_order_stock WHERE activity_id=? AND ref_no=?)`, activityID, tokenHash); got != 0 {
		t.Fatalf("Inventory reservations after invalid requests = %d, want 0", got)
	}
	if got := h.mappingStatusesByRef(t, activityID, tokenHash); len(got) != 0 {
		t.Fatalf("Inventory mappings after invalid requests = %v, want none", got)
	}
	if hold, release := h.holdLedgerRows(t, activityID, tokenHash); hold != 0 || release != 0 {
		t.Fatalf("Inventory hold ledger after invalid requests = hold:%d release:%d, want 0/0", hold, release)
	}

	// Now provide the real qualification hold and drive the valid Order path
	// through the real Inventory service.
	h.holdQualification(t, activityID, tokenHash)
	order := h.createSeckillOrder(t, activityID, userID, skuID, priceCent, tokenHash)
	again := h.createSeckillOrder(t, activityID, userID, skuID, priceCent, tokenHash)
	if again.GetOrderNo() != order.GetOrderNo() {
		t.Fatalf("idempotent valid CreateSeckillOrder returned %q then %q", order.GetOrderNo(), again.GetOrderNo())
	}
	if got := h.orderRowsForToken(t, tokenHash); got != 1 {
		t.Fatalf("Order rows after valid request = %d, want 1", got)
	}
	if got := h.reservationStatus(t, order.GetOrderNo(), skuID); got != "HELD" {
		t.Fatalf("valid Order reservation status = %q, want HELD", got)
	}
	if got := h.mappingStatus(t, order.GetOrderNo(), skuID); got != "HELD" {
		t.Fatalf("valid Order seckill mapping status = %q, want HELD", got)
	}
}
