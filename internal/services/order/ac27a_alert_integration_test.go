package order

import (
	"context"
	"io"
	"log/slog"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// AC-27A IF through the production read path: GetOrder -> replyFor ->
// loadFulfillmentGroups -> observer. The group has a CONSUMED permit but no
// valid PRE admission, so the counter must increment once. Skips without
// TEST_MYSQL_DSN, like the other order settlement integration tests.
func TestAC27AAlertFromGetOrder(t *testing.T) {
	db := orderTestDB(t)
	const orderNo = "ORD-AC27A-ALERT"
	seedAC27ATwoGroupOrder(t, db, orderNo)
	if _, err := db.Exec(`INSERT INTO order_shipping_permits
		(order_no, fulfillment_group_no, state, shipment_no) VALUES (?,?,?,?)`,
		orderNo, "G2", permitConsumed, "SHIP-AC27A-ALERT"); err != nil {
		t.Fatal(err)
	}

	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	before := ac27aAlertCounterValue(t)
	if _, err := svc.GetOrder(context.Background(), &pb.GetOrderRequest{
		OrderNo: orderNo, Admin: true,
	}); err != nil {
		t.Fatalf("GetOrder: %v", err)
	}
	after := ac27aAlertCounterValue(t)
	if got, want := after-before, 1.0; got != want {
		t.Fatalf("alert counter delta = %v, want %v", got, want)
	}
}
