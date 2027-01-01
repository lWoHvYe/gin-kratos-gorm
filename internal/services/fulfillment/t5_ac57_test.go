package fulfillment

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// AC-57 receipt gates. The AC also names business error codes
// (SHIPMENT_NOT_SHIPPED / RECEIPT_DISPUTE_OPEN) that do not exist in the
// codebase yet; these tests assert the behavioural contract and the current
// generic messages. The code taxonomy is a pending PO ruling (PAY-T5-01 plan
// §已知限制), so this file must not be read as "AC-57 code clauses verified".
func TestAC57ReceiptGates(t *testing.T) {
	db := fulfillmentTestDB(t)
	ctx := context.Background()
	order := &fakePermitOrder{order: &pb.Order{OrderNo: "ORD-AC57", UserId: 9}}
	svc := deliveryService(db, order, Options{})

	seedDeliveryShipment(t, db, "SHIP-57-CREATED", "ORD-AC57-CREATED", statusCreated, "")
	if _, err := svc.ConfirmReceipt(ctx, &pb.ConfirmReceiptRequest{ShipmentNo: "SHIP-57-CREATED", UserId: 9}); err == nil {
		t.Fatal("receipt before shipment must be rejected")
	}
	if receiptCount(t, db, "SHIP-57-CREATED") != 0 {
		t.Fatal("rejected receipt wrote a receipt fact")
	}
	if got := shipmentStatus(t, db, "SHIP-57-CREATED"); got != statusCreated {
		t.Fatalf("shipment status = %q, want CREATED", got)
	}

	seedDeliveryShipment(t, db, "SHIP-57-CANCELLED", "ORD-AC57-CANCELLED", statusCancelled, "")
	if _, err := svc.ConfirmReceipt(ctx, &pb.ConfirmReceiptRequest{ShipmentNo: "SHIP-57-CANCELLED", UserId: 9}); err == nil {
		t.Fatal("receipt on a cancelled shipment must be rejected")
	}
	if receiptCount(t, db, "SHIP-57-CANCELLED") != 0 {
		t.Fatal("cancelled receipt wrote a receipt fact")
	}

	seedDeliveryShipment(t, db, "SHIP-57-SHIPPED", "ORD-AC57-SHIPPED", statusShipped, trackShipped)
	if _, err := svc.ConfirmReceipt(ctx, &pb.ConfirmReceiptRequest{ShipmentNo: "SHIP-57-SHIPPED", UserId: 9}); err != nil {
		t.Fatalf("confirmed receipt must succeed: %v", err)
	}
	if got := shipmentStatus(t, db, "SHIP-57-SHIPPED"); got != statusReceived {
		t.Fatalf("shipment status = %q, want RECEIVED", got)
	}
	// The receipt fact is single even when the user retries.
	if _, err := svc.ConfirmReceipt(ctx, &pb.ConfirmReceiptRequest{ShipmentNo: "SHIP-57-SHIPPED", UserId: 9}); err != nil {
		t.Fatalf("duplicate receipt must be idempotent: %v", err)
	}
	if n := receiptCount(t, db, "SHIP-57-SHIPPED"); n != 1 {
		t.Fatalf("receipt rows = %d, want 1", n)
	}

	seedDeliveryShipment(t, db, "SHIP-57-DISPUTE", "ORD-AC57-DISPUTE", statusShipped, trackShipped)
	if _, err := db.Exec(`UPDATE shipments SET delivered_at = NOW(3) WHERE shipment_no = 'SHIP-57-DISPUTE'`); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.OpenReceiptDispute(ctx, &pb.OpenReceiptDisputeRequest{
		ShipmentNo: "SHIP-57-DISPUTE", UserId: 9, Reason: "not received",
	}); err != nil {
		t.Fatalf("open dispute: %v", err)
	}
	_, err := svc.ConfirmReceipt(ctx, &pb.ConfirmReceiptRequest{ShipmentNo: "SHIP-57-DISPUTE", UserId: 9})
	if err == nil || !strings.Contains(err.Error(), "open receipt dispute") {
		t.Fatalf("receipt with an open dispute error = %v", err)
	}
	if receiptCount(t, db, "SHIP-57-DISPUTE") != 0 {
		t.Fatal("receipt with an open dispute wrote a receipt fact")
	}
}

func receiptCount(t *testing.T, db *sql.DB, shipmentNo string) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM shipment_receipts WHERE shipment_no = ?`, shipmentNo).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func shipmentStatus(t *testing.T, db *sql.DB, shipmentNo string) string {
	t.Helper()
	var s string
	if err := db.QueryRow(`SELECT status FROM shipments WHERE shipment_no = ?`, shipmentNo).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}
