package order

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

// AC-27A: a late S3-confirmed SHIPPED/RECEIVED event for a closed group is a
// reopen, not a normal projection; already-departed groups and open groups do
// not alert, and non-departure events never trigger this path.
func TestAC27ALateShipmentAlertPredicate(t *testing.T) {
	cases := []struct {
		name   string
		group  *fulfillmentGroup
		target string
		want   bool
	}{
		{name: "nil", group: nil, target: statusShipped, want: false},
		{
			name: "closed pre-ship admission reopens",
			group: &fulfillmentGroup{
				Status: statusAllocated, PermitState: permitConsumed, PreShipAdmission: true,
			},
			target: statusShipped, want: true,
		},
		{
			name: "revoked permit reopens",
			group: &fulfillmentGroup{
				Status: statusAllocated, PermitState: permitRevoked,
			},
			target: statusShipped, want: true,
		},
		{
			name: "cancelled group alerts but stays cancelled",
			group: &fulfillmentGroup{
				Status: statusCancelled, PermitState: permitConsumed, PreShipAdmission: true,
			},
			target: statusShipped, want: true,
		},
		{
			name: "received event also reopens",
			group: &fulfillmentGroup{
				Status: statusAllocated, PermitState: permitConsumed, PreShipAdmission: true,
			},
			target: statusCompleted, want: true,
		},
		{
			name: "already shipped does not repeat",
			group: &fulfillmentGroup{
				Status: statusShipped, PermitState: permitConsumed, PreShipAdmission: true,
			},
			target: statusShipped, want: false,
		},
		{
			name: "already received does not repeat",
			group: &fulfillmentGroup{
				Status: "RECEIVED", PermitState: permitConsumed, PreShipAdmission: true,
			},
			target: statusCompleted, want: false,
		},
		{
			name: "open group does not alert",
			group: &fulfillmentGroup{
				Status: statusAllocated, PermitState: permitNone,
			},
			target: statusShipped, want: false,
		},
		{
			name: "non-departure target does not alert",
			group: &fulfillmentGroup{
				Status: statusPaid, PermitState: permitConsumed, PreShipAdmission: true,
			},
			target: statusAllocated, want: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := lateShipmentReopensClosedGroup(tc.group, tc.target); got != tc.want {
				t.Fatalf("lateShipmentReopensClosedGroup(%+v, %s) = %v, want %v", tc.group, tc.target, got, tc.want)
			}
		})
	}
}

// AC-27A: a closed group receives a late SHIPPED event through the production
// projection path; the read model reopens (status SHIPPED), the PRE admission
// row is not rewritten, and the late-shipment counter increments once.
func TestAC27ALateShipmentReopensClosedGroup(t *testing.T) {
	db := orderTestDB(t)
	const orderNo = "ORD-AC27A-LATE"
	seedAC27ATwoGroupOrder(t, db, orderNo)
	if _, err := db.Exec(`INSERT INTO order_shipping_permits
		(order_no, fulfillment_group_no, state, shipment_no) VALUES (?, 'G2', ?, ?)`,
		orderNo, permitConsumed, "SHIP-LATE"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO order_refund_admissions
		(refund_id, order_no, group_no, result, state, amount_cent)
		VALUES ('R-LATE', ?, 'G2', ?, ?, 500)`,
		orderNo, refundResultPre, refundResultPre); err != nil {
		t.Fatal(err)
	}

	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	before := lateShipmentCounterValue(t)
	if err := svc.applyShipmentStatusGroup(context.Background(), orderNo, "G2", statusShipped, statusAllocated); err != nil {
		t.Fatalf("applyShipmentStatusGroup: %v", err)
	}
	after := lateShipmentCounterValue(t)
	if got, want := after-before, 1.0; got != want {
		t.Fatalf("late-shipment counter delta = %v, want %v", got, want)
	}

	groups, err := loadFulfillmentGroups(context.Background(), db, orderNo)
	if err != nil {
		t.Fatal(err)
	}
	g2 := groupedByNo(t, groups, "G2")
	if g2.Status != statusShipped {
		t.Fatalf("G2 status = %s, want SHIPPED (reopened by S3 event)", g2.Status)
	}
	if !g2.PreShipAdmission {
		t.Fatal("G2 PRE admission should remain as audit fact")
	}
	var result, state string
	if err := db.QueryRow(`SELECT result, state FROM order_refund_admissions
		WHERE order_no = ? AND group_no = 'G2' AND refund_id = 'R-LATE'`, orderNo).Scan(&result, &state); err != nil {
		t.Fatal(err)
	}
	if result != refundResultPre || state != refundResultPre {
		t.Fatalf("PRE row changed: %s/%s", result, state)
	}

	// AC-27A duplicate/replayed event is idempotent: the group is already
	// RECEIVED and S1 is intentionally ALLOCATED, so the second call must return
	// nil without another counter increment or a transition error.
	if err := svc.applyShipmentStatusGroup(context.Background(), orderNo, "G1", statusCompleted, statusShipped); err != nil {
		t.Fatalf("duplicate received event: %v", err)
	}
	if dup := lateShipmentCounterValue(t); dup != after {
		t.Fatalf("duplicate received counter = %v, want %v", dup, after)
	}
}

func lateShipmentCounterValue(t *testing.T) float64 {
	t.Helper()
	families, err := prometheus.DefaultGatherer.Gather()
	if err != nil {
		t.Fatal(err)
	}
	for _, family := range families {
		if family.GetName() != "mall_order_ac27a_late_shipment_reopened_total" {
			continue
		}
		rows := family.GetMetric()
		if len(rows) == 0 {
			return 0
		}
		return rows[0].GetCounter().GetValue()
	}
	t.Fatal("late-shipment counter is not registered")
	return 0
}

// AC-27A late RECEIVED in the default single-group form: a closed group is
// persisted RECEIVED and alerts, but S1 does not skip ALLOCATED -> COMPLETED;
// the read model derives the receipt from the group projection. This is the
// path that previously failed with "cannot move order from ALLOCATED to
// COMPLETED" and rolled back the group update.
func TestAC27ALateReceivedReopensClosedGroup(t *testing.T) {
	db := orderTestDB(t)
	const orderNo = "ORD-AC27A-LATE-R"
	seedAC27ATwoGroupOrder(t, db, orderNo)
	if _, err := db.Exec(`DELETE FROM order_fulfillment_groups WHERE order_no = ? AND group_no = 'G2'`, orderNo); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE order_fulfillment_groups SET status = ? WHERE order_no = ? AND group_no = 'G1'`, statusAllocated, orderNo); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO order_shipping_permits
		(order_no, fulfillment_group_no, state, shipment_no) VALUES (?, 'G1', ?, ?)`,
		orderNo, permitConsumed, "SHIP-LATE-R"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO order_refund_admissions
		(refund_id, order_no, group_no, result, state, amount_cent)
		VALUES ('R-LATE-R', ?, 'G1', ?, ?, 500)`,
		orderNo, refundResultPre, refundResultPre); err != nil {
		t.Fatal(err)
	}

	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	before := lateShipmentCounterValue(t)
	if err := svc.applyShipmentStatusGroup(context.Background(), orderNo, "G1", statusCompleted, statusShipped); err != nil {
		t.Fatalf("applyShipmentStatusGroup(received): %v", err)
	}
	after := lateShipmentCounterValue(t)
	if got, want := after-before, 1.0; got != want {
		t.Fatalf("late-shipment counter delta = %v, want %v", got, want)
	}

	groups, err := loadFulfillmentGroups(context.Background(), db, orderNo)
	if err != nil {
		t.Fatal(err)
	}
	g1 := groupedByNo(t, groups, "G1")
	if g1.Status != "RECEIVED" {
		t.Fatalf("G1 status = %s, want RECEIVED", g1.Status)
	}
	if !g1.PreShipAdmission {
		t.Fatal("G1 PRE admission should remain as audit fact")
	}
	var orderStatus, permitState, result, state string
	if err := db.QueryRow(`SELECT status FROM orders WHERE order_no = ?`, orderNo).Scan(&orderStatus); err != nil {
		t.Fatal(err)
	}
	if orderStatus != statusAllocated {
		t.Fatalf("orders.status = %s, want ALLOCATED (no S1 skip)", orderStatus)
	}
	if err := db.QueryRow(`SELECT state FROM order_shipping_permits
		WHERE order_no = ? AND fulfillment_group_no = 'G1'`, orderNo).Scan(&permitState); err != nil {
		t.Fatal(err)
	}
	if permitState != permitConsumed {
		t.Fatalf("permit state = %s, want CONSUMED (not rewritten)", permitState)
	}
	if err := db.QueryRow(`SELECT result, state FROM order_refund_admissions
		WHERE order_no = ? AND group_no = 'G1' AND refund_id = 'R-LATE-R'`, orderNo).Scan(&result, &state); err != nil {
		t.Fatal(err)
	}
	if result != refundResultPre || state != refundResultPre {
		t.Fatalf("PRE row changed: %s/%s", result, state)
	}

	// AC-27A duplicate/replayed event is idempotent: the group is already
	// RECEIVED and S1 is intentionally ALLOCATED, so the second call must return
	// nil without another counter increment or a transition error.
	if err := svc.applyShipmentStatusGroup(context.Background(), orderNo, "G1", statusCompleted, statusShipped); err != nil {
		t.Fatalf("duplicate received event: %v", err)
	}
	if dup := lateShipmentCounterValue(t); dup != after {
		t.Fatalf("duplicate received counter = %v, want %v", dup, after)
	}
}
