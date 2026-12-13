package aftersales

import (
	"context"
	"errors"
	"sync"
	"testing"
)

func TestRestockCompletionLastTwoTasksSerialized(t *testing.T) {
	db := afterSaleTestDB(t)
	seedZeroAfterSale(t, db, "AS-RESTOCK", typeReturnRefund, statusRefunding, restockPending, true)
	if _, err := db.Exec(`INSERT INTO after_sale_restock_tasks
		(after_sale_no, sku_id, warehouse_id, group_no, quantity, status, attempts, lease_owner)
		VALUES ('AS-RESTOCK', 1, 1, 'G1', 1, 'PROCESSING', 1, 'w1'),
		       ('AS-RESTOCK', 2, 1, 'G1', 1, 'PROCESSING', 1, 'w1')`); err != nil {
		t.Fatal(err)
	}
	row := &afterSaleRow{orderNo: "ORD-ZERO", userID: 1, typ: typeReturnRefund, status: statusRefunding}
	svc := &Service{db: db}
	var wg sync.WaitGroup
	for sku := int64(1); sku <= 2; sku++ {
		wg.Add(1)
		go func(sku int64) {
			defer wg.Done()
			if err := svc.completeRestockTask(context.Background(), "AS-RESTOCK", sku, 1, "G1", "w1", row); err != nil {
				t.Errorf("complete sku %d: %v", sku, err)
			}
		}(sku)
	}
	wg.Wait()
	var state string
	if err := db.QueryRow(`SELECT restock_state FROM after_sales WHERE after_sale_no='AS-RESTOCK'`).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != restockDone {
		t.Fatalf("restock_state = %s, want DONE", state)
	}
	var events int
	if err := db.QueryRow(`SELECT COUNT(*) FROM outbox_events WHERE event_type='aftersale.restocked'`).Scan(&events); err != nil {
		t.Fatal(err)
	}
	if events != 1 {
		t.Fatalf("restocked events = %d, want 1", events)
	}
}

func TestRestockCompletionStaleOwnerIgnored(t *testing.T) {
	db := afterSaleTestDB(t)
	seedZeroAfterSale(t, db, "AS-OWNER", typeReturnRefund, statusRefunding, restockPending, true)
	if _, err := db.Exec(`INSERT INTO after_sale_restock_tasks
		(after_sale_no, sku_id, warehouse_id, group_no, quantity, status, attempts, lease_owner)
		VALUES ('AS-OWNER', 1, 1, 'G1', 1, 'PROCESSING', 1, 'w1')`); err != nil {
		t.Fatal(err)
	}
	row := &afterSaleRow{orderNo: "ORD-ZERO", userID: 1, typ: typeReturnRefund, status: statusRefunding}
	svc := &Service{db: db}
	if err := svc.completeRestockTask(context.Background(), "AS-OWNER", 1, 1, "G1", "stale", row); err != nil {
		t.Fatal(err)
	}
	var task, state string
	if err := db.QueryRow(`SELECT status FROM after_sale_restock_tasks WHERE after_sale_no='AS-OWNER' AND sku_id=1`).Scan(&task); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT restock_state FROM after_sales WHERE after_sale_no='AS-OWNER'`).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if task != taskProcessing || state != restockPending {
		t.Fatalf("stale owner mutated task/state = %s/%s", task, state)
	}
}

func TestRestockReleaseStaleOwnerIgnored(t *testing.T) {
	db := afterSaleTestDB(t)
	seedZeroAfterSale(t, db, "AS-REL-OWNER", typeReturnRefund, statusRefunding, restockPending, true)
	if _, err := db.Exec(`INSERT INTO after_sale_restock_tasks
		(after_sale_no, sku_id, warehouse_id, group_no, quantity, status, attempts, lease_owner)
		VALUES ('AS-REL-OWNER', 1, 1, 'G1', 1, 'PROCESSING', 8, 'w1')`); err != nil {
		t.Fatal(err)
	}
	svc := &Service{db: db}
	svc.releaseRestockTask(context.Background(), "AS-REL-OWNER", 1, 1, "G1", "stale", errors.New("boom"))
	var task, state string
	if err := db.QueryRow(`SELECT status FROM after_sale_restock_tasks WHERE after_sale_no='AS-REL-OWNER' AND sku_id=1`).Scan(&task); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT restock_state FROM after_sales WHERE after_sale_no='AS-REL-OWNER'`).Scan(&state); err != nil {
		t.Fatal(err)
	}
	var events int
	if err := db.QueryRow(`SELECT COUNT(*) FROM outbox_events WHERE event_type='aftersale.restock_failed'`).Scan(&events); err != nil {
		t.Fatal(err)
	}
	if task != taskProcessing || state != restockPending || events != 0 {
		t.Fatalf("stale release mutated task/state/events = %s/%s/%d", task, state, events)
	}
}
