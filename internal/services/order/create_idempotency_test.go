package order

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	mysqldriver "github.com/go-sql-driver/mysql"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

func seedOrderWithClientRequest(t *testing.T, db *sql.DB, orderNo, clientRequestID string) {
	t.Helper()
	seedSettlementOrder(t, db, orderNo, statusPendingPayment, 0, 0, refundStateNone)
	if _, err := db.Exec(`UPDATE orders SET client_request_id = ? WHERE order_no = ?`, clientRequestID, orderNo); err != nil {
		t.Fatal(err)
	}
}

func TestCreateOrderReturnsExistingByClientRequest(t *testing.T) {
	db := orderTestDB(t)
	seedOrderWithClientRequest(t, db, "ORD-IDEM-1", "idem-1")
	// pricing is nil: a non-idempotent path would fail before returning an order.
	svc := settlementService(db)
	got, err := svc.CreateOrder(context.Background(), &pb.CreateOrderRequest{
		UserId: 1, QuoteId: "Q", ClientRequestId: "idem-1",
		ReceiverName: "R", ReceiverPhone: "13800000000", ReceiverAddress: "Shanghai",
	})
	if err != nil {
		t.Fatalf("idempotent CreateOrder: %v", err)
	}
	if got.GetOrderNo() != "ORD-IDEM-1" {
		t.Fatalf("order_no = %q, want the existing ORD-IDEM-1", got.GetOrderNo())
	}
}

func TestClientRequestIdIsUniqueAtRepo(t *testing.T) {
	db := orderTestDB(t)
	// orderTestDB's minimal fixture omits the production idempotency key (its
	// seeds use duplicate empty keys); add it for this test only.
	if _, err := db.Exec(`ALTER TABLE orders ADD UNIQUE KEY uk_orders_user_client_request (user_id, client_request_id)`); err != nil {
		t.Fatal(err)
	}
	seedOrderWithClientRequest(t, db, "ORD-IDEM-2", "idem-2")
	seedSettlementOrder(t, db, "ORD-IDEM-3", statusPendingPayment, 0, 0, refundStateNone)
	_, err := db.Exec(`UPDATE orders SET client_request_id = 'idem-2' WHERE order_no = 'ORD-IDEM-3'`)
	if err == nil {
		t.Fatal("duplicate (user_id, client_request_id) must be rejected")
	}
	var me *mysqldriver.MySQLError
	if !errors.As(err, &me) || me.Number != 1062 {
		t.Fatalf("duplicate error = %v, want MySQL 1062", err)
	}
}
