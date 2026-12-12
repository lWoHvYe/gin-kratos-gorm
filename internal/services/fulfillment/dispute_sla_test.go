package fulfillment

import (
	"context"
	"testing"
	"time"
)

func TestReceiptDisputeOverdueGauge(t *testing.T) {
	db := fulfillmentTestDB(t)
	for _, no := range []string{"SHP-SLA-OLD", "SHP-SLA-FUTURE", "SHP-SLA-RESOLVED"} {
		seedDeliveryShipment(t, db, no, "ORD-"+no, statusShipped, trackDelivered)
	}
	now := time.Now()
	insert := func(shipmentNo, status string, deadline time.Time) {
		t.Helper()
		if _, err := db.Exec(`INSERT INTO delivery_disputes
			(shipment_no, order_no, user_id, status, reason, deadline_at)
			VALUES (?, ?, 9, ?, 'not received', ?)`, shipmentNo, "ORD-"+shipmentNo, status, deadline); err != nil {
			t.Fatal(err)
		}
	}
	insert("SHP-SLA-OLD", disputeOpen, now.Add(-time.Hour))
	insert("SHP-SLA-FUTURE", disputeOpen, now.Add(time.Hour))
	insert("SHP-SLA-RESOLVED", disputeUpheld, now.Add(-time.Hour))
	overdue, err := refreshReceiptDisputeOverdue(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	if overdue != 1 {
		t.Fatalf("overdue = %d, want 1", overdue)
	}
}
