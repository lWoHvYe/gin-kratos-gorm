package inventory

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"log/slog"
	"reflect"
	"testing"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/consumer"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

func insertStockAt(t *testing.T, db *sql.DB, sku, warehouse, onHand, reserved int64) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO inventory_stocks
		(sku_id, warehouse_id, on_hand, reserved, version) VALUES (?, ?, ?, ?, 1)`,
		sku, warehouse, onHand, reserved); err != nil {
		t.Fatalf("insert stock sku %d W%d: %v", sku, warehouse, err)
	}
}

func insertReservationAt(t *testing.T, db *sql.DB, reservationNo, orderNo string,
	sku, warehouse, quantity int64, status string, expired bool) {
	t.Helper()
	expires := "DATE_ADD(NOW(3), INTERVAL 1 HOUR)"
	if expired {
		expires = "DATE_SUB(NOW(3), INTERVAL 1 MINUTE)"
	}
	if _, err := db.Exec(`INSERT INTO stock_reservations
		(reservation_no, order_no, sku_id, warehouse_id, quantity, status, expires_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, `+expires+`, NOW(3), NOW(3))`,
		reservationNo, orderNo, sku, warehouse, quantity, status); err != nil {
		t.Fatalf("insert reservation %s: %v", reservationNo, err)
	}
}

func reservationStatusAt(t *testing.T, db *sql.DB, orderNo string, sku, warehouse int64) string {
	t.Helper()
	var status string
	if err := db.QueryRow(`SELECT status FROM stock_reservations
		WHERE order_no = ? AND sku_id = ? AND warehouse_id = ?`, orderNo, sku, warehouse).Scan(&status); err != nil {
		t.Fatalf("load reservation %s sku %d W%d: %v", orderNo, sku, warehouse, err)
	}
	return status
}

func stockAt(t *testing.T, db *sql.DB, sku, warehouse int64) (onHand, reserved int64) {
	t.Helper()
	if err := db.QueryRow(`SELECT on_hand, reserved FROM inventory_stocks
		WHERE sku_id = ? AND warehouse_id = ?`, sku, warehouse).Scan(&onHand, &reserved); err != nil {
		t.Fatalf("load stock sku %d W%d: %v", sku, warehouse, err)
	}
	return onHand, reserved
}

func operationItemRowAt(t *testing.T, db *sql.DB, operationID string, sku, warehouse int64) string {
	t.Helper()
	var status string
	if err := db.QueryRow(`SELECT status FROM inventory_operation_items
		WHERE operation_id = ? AND sku_id = ? AND warehouse_id = ?`,
		operationID, sku, warehouse).Scan(&status); err != nil {
		t.Fatalf("load operation item %s sku %d W%d: %v", operationID, sku, warehouse, err)
	}
	return status
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// G2 counterexample: the expired W2 reservation has a same-order/same-SKU W1
// sibling with the same quantity that is NOT expired. The sweep must release
// only W2; it must not release W1 (the pre-fix behavior) as well.
func TestExpiryReleasesExpiredWarehouseNotSiblingW1(t *testing.T) {
	db := seckillTestDB(t)
	const orderNo = "ORD-EXPIRY-SIBLING"
	insertStockAt(t, db, 1, 1, 10, 1)
	insertStockAt(t, db, 1, 2, 10, 1)
	insertReservationAt(t, db, "RES-EXPIRY-W1", orderNo, 1, 1, 1, statusHeld, false)
	insertReservationAt(t, db, "RES-EXPIRY-W2", orderNo, 1, 2, 1, statusHeld, true)

	expireOnce(context.Background(), db, &Service{db: db, log: discardLogger()}, discardLogger())

	if got := reservationStatusAt(t, db, orderNo, 1, 1); got != statusHeld {
		t.Fatalf("unexpired W1 reservation status = %s, want HELD", got)
	}
	if got := reservationStatusAt(t, db, orderNo, 1, 2); got != statusReleased {
		t.Fatalf("expired W2 reservation status = %s, want RELEASED", got)
	}
	if onHand, reserved := stockAt(t, db, 1, 1); onHand != 10 || reserved != 1 {
		t.Fatalf("W1 stock = %d/%d, want 10/1", onHand, reserved)
	}
	if onHand, reserved := stockAt(t, db, 1, 2); onHand != 10 || reserved != 0 {
		t.Fatalf("W2 stock = %d/%d, want 10/0", onHand, reserved)
	}
	var releaseLedgers int
	if err := db.QueryRow(`SELECT COUNT(*) FROM inventory_ledger
		WHERE order_no = ? AND sku_id = 1 AND entry_type = ?`, orderNo, entryRelease).Scan(&releaseLedgers); err != nil {
		t.Fatal(err)
	}
	if releaseLedgers != 1 {
		t.Fatalf("RELEASE ledger rows = %d, want 1 (W2 only)", releaseLedgers)
	}
	var releasedEvents int
	if err := db.QueryRow(`SELECT COUNT(*) FROM outbox_events
		WHERE event_type = ? AND JSON_EXTRACT(payload, '$.order_no') = ?`, eventReleased, orderNo).
		Scan(&releasedEvents); err != nil {
		t.Fatal(err)
	}
	if releasedEvents != 1 {
		t.Fatalf("inventory.released events = %d, want 1", releasedEvents)
	}
}

// G2 counterexample: there is no W1 reservation at all, only an expired W2
// reservation. Release must target W2 instead of logging reservation-not-found.
func TestExpiryReleasesExpiredWarehouseWithNoW1Row(t *testing.T) {
	db := seckillTestDB(t)
	const orderNo = "ORD-EXPIRY-W2-ONLY"
	insertStockAt(t, db, 1, 2, 10, 1)
	insertReservationAt(t, db, "RES-EXPIRY-W2-ONLY", orderNo, 1, 2, 1, statusHeld, true)

	expireOnce(context.Background(), db, &Service{db: db, log: discardLogger()}, discardLogger())

	if got := reservationStatusAt(t, db, orderNo, 1, 2); got != statusReleased {
		t.Fatalf("expired W2 reservation status = %s, want RELEASED", got)
	}
	if onHand, reserved := stockAt(t, db, 1, 2); onHand != 10 || reserved != 0 {
		t.Fatalf("W2 stock = %d/%d, want 10/0", onHand, reserved)
	}
}

// G4: an operation with the same SKU in two warehouses must replay every
// warehouse item selected by that SKU, not only op.item(sku, 0).
func TestReplaySameSKUMultiWarehouseReplaysAllItems(t *testing.T) {
	db := seckillTestDB(t)
	ctx := context.Background()
	const orderNo = "ORD-REPLAY-SAME-SKU"
	svc := &Service{db: db, log: discardLogger()}
	summary, err := svc.applyInventoryOperation(ctx, opTypeCancel, orderNo, []*pb.OrderItem{
		{SkuId: 1, WarehouseId: 1, Quantity: 1},
		{SkuId: 1, WarehouseId: 2, Quantity: 1},
		{SkuId: 2, WarehouseId: 1, Quantity: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	if summary.Status != opStatusPartial || summary.Skipped != 3 {
		t.Fatalf("initial summary = %+v", summary)
	}
	for _, warehouseID := range []int64{1, 2} {
		insertStockAt(t, db, 1, warehouseID, 10, 1)
		insertReservationAt(t, db, "RES-REPLAY-SKU1-W"+itoa(warehouseID), orderNo, 1, warehouseID, 1, statusHeld, false)
	}
	if _, err := svc.ReplayInventoryOperation(ctx, &pb.ReplayInventoryOperationRequest{
		OperationId: summary.OperationID, SkuIds: []int64{1},
	}); err != nil {
		t.Fatalf("replay RPC: %v", err)
	}
	for _, warehouseID := range []int64{1, 2} {
		if got := reservationStatusAt(t, db, orderNo, 1, warehouseID); got != statusReleased {
			t.Fatalf("sku1 W%d status = %s after replay, want RELEASED", warehouseID, got)
		}
		var ledgers int
		if err := db.QueryRow(`SELECT COUNT(*) FROM inventory_ledger
			WHERE order_no = ? AND sku_id = 1 AND warehouse_id = ? AND entry_type = ?`,
			orderNo, warehouseID, entryRelease).Scan(&ledgers); err != nil {
			t.Fatal(err)
		}
		if ledgers != 1 {
			t.Fatalf("sku1 W%d RELEASE ledger rows = %d, want 1", warehouseID, ledgers)
		}
	}
	// SKU2 was not selected and must stay MISSING.
	status, total, succeeded, failed, skipped := operationRow(t, db, summary.OperationID)
	if status != opStatusPartial || total != 3 || succeeded != 2 || failed != 0 || skipped != 1 {
		t.Fatalf("operation after replay = %s total=%d succeeded=%d failed=%d skipped=%d",
			status, total, succeeded, failed, skipped)
	}
	if got, _, _ := operationItemRow(t, db, summary.OperationID, 2); got != itemStatusMissing {
		t.Fatalf("sku2 item status = %s, want MISSING", got)
	}
	var doneItems int
	if err := db.QueryRow(`SELECT COUNT(*) FROM inventory_operation_items
		WHERE operation_id = ? AND sku_id = 1 AND status = ?`, summary.OperationID, itemStatusDone).
		Scan(&doneItems); err != nil {
		t.Fatal(err)
	}
	if doneItems != 2 {
		t.Fatalf("sku1 DONE items = %d, want 2", doneItems)
	}
}

// G4: replay without an explicit SKU list derives SKU IDs from every non-DONE
// item (deduplicated), so both warehouses of the same SKU are reset.
func TestReplaySameSKUWithoutSelectionReplaysAllWarehouseItems(t *testing.T) {
	db := seckillTestDB(t)
	ctx := context.Background()
	const orderNo = "ORD-REPLAY-SAME-SKU-ALL"
	svc := &Service{db: db, log: discardLogger()}
	summary, err := svc.applyInventoryOperation(ctx, opTypeCancel, orderNo, []*pb.OrderItem{
		{SkuId: 1, WarehouseId: 1, Quantity: 1},
		{SkuId: 1, WarehouseId: 2, Quantity: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	if summary.Status != opStatusPartial || summary.Skipped != 2 {
		t.Fatalf("initial summary = %+v", summary)
	}
	for _, warehouseID := range []int64{1, 2} {
		insertStockAt(t, db, 1, warehouseID, 10, 1)
		insertReservationAt(t, db, "RES-REPLAY-ALL-W"+itoa(warehouseID), orderNo, 1, warehouseID, 1, statusHeld, false)
	}
	if _, err := svc.ReplayInventoryOperation(ctx, &pb.ReplayInventoryOperationRequest{
		OperationId: summary.OperationID,
	}); err != nil {
		t.Fatalf("replay RPC without sku_ids: %v", err)
	}
	for _, warehouseID := range []int64{1, 2} {
		if got := reservationStatusAt(t, db, orderNo, 1, warehouseID); got != statusReleased {
			t.Fatalf("sku1 W%d status = %s after replay, want RELEASED", warehouseID, got)
		}
	}
	status, total, succeeded, failed, skipped := operationRow(t, db, summary.OperationID)
	if status != opStatusSucceeded || total != 2 || succeeded != 2 || failed != 0 || skipped != 0 {
		t.Fatalf("operation after replay = %s total=%d succeeded=%d failed=%d skipped=%d",
			status, total, succeeded, failed, skipped)
	}
}

// G4: a DONE item in ANY warehouse of the selected SKU makes SKU-only replay
// ambiguous; the request must conflict and leave every item untouched. The DONE
// row here is W2 (not the first item), which the old op.item(sku, 0) missed.
func TestReplaySameSKUDoneInAnyWarehouseConflicts(t *testing.T) {
	db := seckillTestDB(t)
	ctx := context.Background()
	const orderNo = "ORD-REPLAY-DONE-W2"
	svc := &Service{db: db, log: discardLogger()}
	insertStockAt(t, db, 1, 2, 10, 1)
	insertReservationAt(t, db, "RES-REPLAY-DONE-W2", orderNo, 1, 2, 1, statusHeld, false)
	summary, err := svc.applyInventoryOperation(ctx, opTypeCancel, orderNo, []*pb.OrderItem{
		{SkuId: 1, WarehouseId: 1, Quantity: 1},
		{SkuId: 1, WarehouseId: 2, Quantity: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	if summary.Status != opStatusPartial || summary.Succeeded != 1 || summary.Skipped != 1 {
		t.Fatalf("initial summary = %+v", summary)
	}
	err = svc.ReplayInventoryOperationForCLI(ctx, summary.OperationID, []int64{1})
	if !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("replay with DONE W2 item err = %v, want CONFLICT", err)
	}
	status, total, succeeded, failed, skipped := operationRow(t, db, summary.OperationID)
	if status != opStatusPartial || total != 2 || succeeded != 1 || failed != 0 || skipped != 1 {
		t.Fatalf("operation changed by refused replay = %s total=%d succeeded=%d failed=%d skipped=%d",
			status, total, succeeded, failed, skipped)
	}
	if got := reservationStatusAt(t, db, orderNo, 1, 2); got != statusReleased {
		t.Fatalf("DONE W2 reservation status = %s, want unchanged RELEASED", got)
	}
	var releaseLedgers int
	if err := db.QueryRow(`SELECT COUNT(*) FROM inventory_ledger
		WHERE order_no = ? AND sku_id = 1 AND entry_type = ?`, orderNo, entryRelease).Scan(&releaseLedgers); err != nil {
		t.Fatal(err)
	}
	if releaseLedgers != 1 {
		t.Fatalf("RELEASE ledger rows = %d, want 1 (no double-apply)", releaseLedgers)
	}
	if got := operationItemRowAt(t, db, summary.OperationID, 1, 1); got != itemStatusMissing {
		t.Fatalf("sku1 W1 item status = %s, want unchanged MISSING", got)
	}
}

// G3: the confirm retry event carries warehouse_id. Confirming SKU1 in W2 must
// not confirm the same SKU's HELD reservation in W1.
func TestConfirmConsumerUsesEventWarehouse(t *testing.T) {
	db := seckillTestDB(t)
	const orderNo = "ORD-CONFIRM-EVENT-WH"
	insertStockAt(t, db, 1, 1, 10, 1)
	insertStockAt(t, db, 1, 2, 10, 1)
	insertReservationAt(t, db, "RES-CONFIRM-W1", orderNo, 1, 1, 1, statusHeld, false)
	insertReservationAt(t, db, "RES-CONFIRM-W2", orderNo, 1, 2, 1, statusHeld, false)
	svc := &Service{db: db, log: discardLogger()}
	if err := handleConfirmRequest(context.Background(), svc,
		[]byte(`{"order_no":"ORD-CONFIRM-EVENT-WH","items":[{"sku_id":1,"warehouse_id":2,"quantity":1}]}`)); err != nil {
		t.Fatalf("confirm request: %v", err)
	}
	if got := reservationStatusAt(t, db, orderNo, 1, 1); got != statusHeld {
		t.Fatalf("W1 reservation status = %s, want HELD (not targeted)", got)
	}
	if got := reservationStatusAt(t, db, orderNo, 1, 2); got != statusConfirmed {
		t.Fatalf("W2 reservation status = %s, want CONFIRMED", got)
	}
	if onHand, reserved := stockAt(t, db, 1, 1); onHand != 10 || reserved != 1 {
		t.Fatalf("W1 stock = %d/%d, want 10/1", onHand, reserved)
	}
	if onHand, reserved := stockAt(t, db, 1, 2); onHand != 9 || reserved != 0 {
		t.Fatalf("W2 stock = %d/%d, want 9/0", onHand, reserved)
	}
	var items int
	if err := db.QueryRow(`SELECT COUNT(*) FROM inventory_operation_items oi
		JOIN inventory_operations o ON o.operation_id = oi.operation_id
		WHERE o.order_no = ? AND o.operation_type = ? AND oi.warehouse_id = 2 AND oi.status = ?`,
		orderNo, opTypeConfirm, itemStatusDone).Scan(&items); err != nil {
		t.Fatal(err)
	}
	if items != 1 {
		t.Fatalf("W2 DONE confirm items = %d, want 1", items)
	}
	var confirmLedgers int
	if err := db.QueryRow(`SELECT COUNT(*) FROM inventory_ledger
		WHERE order_no = ? AND sku_id = 1 AND warehouse_id = 2 AND entry_type = ?`,
		orderNo, entryConfirm).Scan(&confirmLedgers); err != nil {
		t.Fatal(err)
	}
	if confirmLedgers != 1 {
		t.Fatalf("W2 CONFIRM ledger rows = %d, want 1", confirmLedgers)
	}
}

// G3 compatibility decision: a legacy confirm payload with no warehouse_id is
// permanently rejected; it is not guessed as W1 and leaves no side effects.
func TestConfirmConsumerMissingWarehouseRejectedWithoutMutation(t *testing.T) {
	db := seckillTestDB(t)
	const orderNo = "ORD-CONFIRM-LEGACY"
	insertStockAt(t, db, 1, 1, 10, 1)
	insertReservationAt(t, db, "RES-CONFIRM-LEGACY", orderNo, 1, 1, 1, statusHeld, false)
	svc := &Service{db: db, log: discardLogger()}
	err := handleConfirmRequest(context.Background(), svc,
		[]byte(`{"order_no":"ORD-CONFIRM-LEGACY","items":[{"sku_id":1,"warehouse_id":1,"quantity":1},{"sku_id":2,"quantity":1}]}`))
	if err == nil || reflect.TypeOf(err) != reflect.TypeOf(consumer.Permanent(errors.New("sentinel"))) {
		t.Fatalf("confirm event missing warehouse_id must be permanent, got %T: %v", err, err)
	}
	if got := reservationStatusAt(t, db, orderNo, 1, 1); got != statusHeld {
		t.Fatalf("legacy confirm event mutated reservation: %s", got)
	}
	if onHand, reserved := stockAt(t, db, 1, 1); onHand != 10 || reserved != 1 {
		t.Fatalf("legacy confirm event mutated stock: %d/%d", onHand, reserved)
	}
	for _, table := range []string{"inventory_operations", "inventory_operation_items", "inventory_ledger", "outbox_events"} {
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("legacy confirm event wrote %d row(s) to %s", count, table)
		}
	}
}
