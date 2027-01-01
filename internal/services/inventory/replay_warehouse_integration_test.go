package inventory

import (
	"context"
	"database/sql"
	"sync"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// seedReplayWarehouseFixture creates a PARTIAL cancel operation where the
// same SKU is DONE in W2 and MISSING in W1. This is the G4 residual shape.
func seedReplayWarehouseFixture(t *testing.T, db *sql.DB, orderNo string) (*Service, string) {
	t.Helper()
	svc := &Service{db: db}
	insertStockAt(t, db, 1, 2, 10, 1)
	insertReservationAt(t, db, "RES-"+orderNo+"-W2", orderNo, 1, 2, 1, statusHeld, false)
	summary, err := svc.applyInventoryOperation(context.Background(), opTypeCancel, orderNo, []*pb.OrderItem{
		{SkuId: 1, WarehouseId: 1, Quantity: 1},
		{SkuId: 1, WarehouseId: 2, Quantity: 1},
	})
	if err != nil {
		t.Fatalf("apply initial cancel operation: %v", err)
	}
	if summary.Status != opStatusPartial || summary.Succeeded != 1 || summary.Skipped != 1 || summary.Failed != 0 {
		t.Fatalf("initial summary = %+v, want PARTIAL succeeded=1 skipped=1", summary)
	}
	if got := operationItemRowAt(t, db, summary.OperationID, 1, 1); got != itemStatusMissing {
		t.Fatalf("W1 item = %s, want MISSING", got)
	}
	if got := operationItemRowAt(t, db, summary.OperationID, 1, 2); got != itemStatusDone {
		t.Fatalf("W2 item = %s, want DONE", got)
	}
	return svc, summary.OperationID
}

func seedReplayWarehouseW1Ready(t *testing.T, db *sql.DB, orderNo string) {
	t.Helper()
	insertStockAt(t, db, 1, 1, 10, 1)
	insertReservationAt(t, db, "RES-"+orderNo+"-W1", orderNo, 1, 1, 1, statusHeld, false)
}

type replayWarehouseSnapshot struct {
	status                            string
	total, succeeded, failed, skipped int
	version                           int64
	w1, w2                            string
	attemptsW1, attemptsW2            int
	lastErrorW1, lastErrorW2          string
	stockW1Exists, stockW2Exists      int
	stockW1OnHand, stockW1Reserved    int64
	stockW2OnHand, stockW2Reserved    int64
	ledgerW1, ledgerW2                int
	releasedW1, releasedW2            int
	allLedger, allOutbox              int
}

func replayWarehouseStockState(t *testing.T, db *sql.DB, warehouseID int64) (exists int, onHand, reserved int64) {
	t.Helper()
	if err := db.QueryRow(`SELECT COUNT(*), COALESCE(SUM(on_hand), 0), COALESCE(SUM(reserved), 0)
		FROM inventory_stocks WHERE sku_id = 1 AND warehouse_id = ?`, warehouseID).Scan(&exists, &onHand, &reserved); err != nil {
		t.Fatal(err)
	}
	return exists, onHand, reserved
}

func replayWarehouseItemDetails(t *testing.T, db *sql.DB, operationID string, warehouseID int64) (attempts int, lastError string) {
	t.Helper()
	if err := db.QueryRow(`SELECT attempts, last_error FROM inventory_operation_items
		WHERE operation_id = ? AND sku_id = 1 AND warehouse_id = ?`, operationID, warehouseID).Scan(&attempts, &lastError); err != nil {
		t.Fatal(err)
	}
	return attempts, lastError
}

func takeReplayWarehouseSnapshot(t *testing.T, db *sql.DB, orderNo, operationID string) replayWarehouseSnapshot {
	t.Helper()
	status, total, succeeded, failed, skipped := operationRow(t, db, operationID)
	s := replayWarehouseSnapshot{
		status: status, total: total, succeeded: succeeded, failed: failed, skipped: skipped,
		w1: operationItemRowAt(t, db, operationID, 1, 1),
		w2: operationItemRowAt(t, db, operationID, 1, 2),
	}
	if err := db.QueryRow(`SELECT version FROM inventory_operations WHERE operation_id = ?`, operationID).Scan(&s.version); err != nil {
		t.Fatal(err)
	}
	s.attemptsW1, s.lastErrorW1 = replayWarehouseItemDetails(t, db, operationID, 1)
	s.attemptsW2, s.lastErrorW2 = replayWarehouseItemDetails(t, db, operationID, 2)
	s.stockW1Exists, s.stockW1OnHand, s.stockW1Reserved = replayWarehouseStockState(t, db, 1)
	s.stockW2Exists, s.stockW2OnHand, s.stockW2Reserved = replayWarehouseStockState(t, db, 2)
	s.ledgerW1, s.releasedW1 = replayWarehouseActionCounts(t, db, orderNo, 1)
	s.ledgerW2, s.releasedW2 = replayWarehouseActionCounts(t, db, orderNo, 2)
	if err := db.QueryRow(`SELECT COUNT(*) FROM inventory_ledger WHERE order_no = ?`, orderNo).Scan(&s.allLedger); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM outbox_events`).Scan(&s.allOutbox); err != nil {
		t.Fatal(err)
	}
	return s
}

func replayWarehouseActionCounts(t *testing.T, db *sql.DB, orderNo string, warehouseID int64) (ledgers, releasedEvents int) {
	t.Helper()
	if err := db.QueryRow(`SELECT COUNT(*) FROM inventory_ledger
		WHERE order_no = ? AND sku_id = 1 AND warehouse_id = ? AND entry_type = ?`,
		orderNo, warehouseID, entryRelease).Scan(&ledgers); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM outbox_events
		WHERE event_type = ? AND JSON_UNQUOTE(JSON_EXTRACT(payload, '$.order_no')) = ?
		  AND CAST(JSON_UNQUOTE(JSON_EXTRACT(payload, '$.warehouse_id')) AS SIGNED) = ?`,
		eventReleased, orderNo, warehouseID).Scan(&releasedEvents); err != nil {
		t.Fatal(err)
	}
	return ledgers, releasedEvents
}

func assertReplayWarehouseSnapshotSame(t *testing.T, got, want replayWarehouseSnapshot) {
	t.Helper()
	if got != want {
		t.Fatalf("rejected replay changed state:\n got=%+v\nwant=%+v", got, want)
	}
}

func TestReplaySameSKUWarehouseScopeReplaysSelectedWarehouse(t *testing.T) {
	db := seckillTestDB(t)
	const orderNo = "ORD-REPLAY-WH-SUCCESS"
	svc, operationID := seedReplayWarehouseFixture(t, db, orderNo)
	seedReplayWarehouseW1Ready(t, db, orderNo)
	ledgerW2, releasedW2 := replayWarehouseActionCounts(t, db, orderNo, 2)

	resp, err := svc.ReplayInventoryOperationScoped(context.Background(), &pb.ReplayInventoryOperationScopedRequest{
		OperationId: operationID, SkuIds: []int64{1}, WarehouseIds: []int64{1},
	})
	if err != nil {
		t.Fatalf("scoped replay W1: %v", err)
	}
	if resp.GetStatus() != opStatusSucceeded || resp.GetSucceededItems() != 2 || resp.GetSkippedItems() != 0 || resp.GetFailedItems() != 0 || resp.GetRetryableItems() != 0 {
		t.Fatalf("scoped replay summary = %+v, want SUCCEEDED 2/0/0/0", resp)
	}
	if got := reservationStatusAt(t, db, orderNo, 1, 1); got != statusReleased {
		t.Fatalf("W1 reservation = %s, want RELEASED", got)
	}
	if got := reservationStatusAt(t, db, orderNo, 1, 2); got != statusReleased {
		t.Fatalf("W2 reservation = %s, want RELEASED", got)
	}
	if gotLedger, gotOutbox := replayWarehouseActionCounts(t, db, orderNo, 2); gotLedger != ledgerW2 || gotOutbox != releasedW2 {
		t.Fatalf("W2 actions changed: ledger %d->%d outbox %d->%d", ledgerW2, gotLedger, releasedW2, gotOutbox)
	}
	if got := operationItemRowAt(t, db, operationID, 1, 1); got != itemStatusDone {
		t.Fatalf("W1 item = %s, want DONE", got)
	}
	status, total, succeeded, failed, skipped := operationRow(t, db, operationID)
	if status != opStatusSucceeded || total != 2 || succeeded != 2 || failed != 0 || skipped != 0 {
		t.Fatalf("operation = %s total=%d succeeded=%d failed=%d skipped=%d", status, total, succeeded, failed, skipped)
	}
	assertStockInvariants(t, db)
}

func TestReplaySameSKUWarehouseScopeStillMissingReturnsPartial(t *testing.T) {
	db := seckillTestDB(t)
	const orderNo = "ORD-REPLAY-WH-STILL-MISSING"
	svc, operationID := seedReplayWarehouseFixture(t, db, orderNo)
	before := takeReplayWarehouseSnapshot(t, db, orderNo, operationID)

	resp, err := svc.ReplayInventoryOperationScoped(context.Background(), &pb.ReplayInventoryOperationScopedRequest{
		OperationId: operationID, SkuIds: []int64{1}, WarehouseIds: []int64{1},
	})
	if err != nil {
		t.Fatalf("scoped replay still-missing W1 must be accepted: %v", err)
	}
	if resp.GetStatus() != opStatusPartial || resp.GetSkippedItems() != 1 || resp.GetFailedItems() != 0 || resp.GetSucceededItems() != 1 || resp.GetRetryableItems() != 0 {
		t.Fatalf("scoped still-missing summary = %+v, want PARTIAL succeeded=1 skipped=1", resp)
	}
	after := takeReplayWarehouseSnapshot(t, db, orderNo, operationID)
	if after.w1 != itemStatusMissing || after.w2 != itemStatusDone {
		t.Fatalf("after still-missing replay items w1=%s w2=%s", after.w1, after.w2)
	}
	if after.ledgerW2 != before.ledgerW2 || after.releasedW2 != before.releasedW2 {
		t.Fatalf("W2 actions changed by still-missing W1 replay: before=%+v after=%+v", before, after)
	}
	if after.status != opStatusPartial {
		t.Fatalf("operation status = %s, want PARTIAL", after.status)
	}
}

func TestReplaySameSKUWarehouseScopeWarehouseOnly(t *testing.T) {
	db := seckillTestDB(t)
	const orderNo = "ORD-REPLAY-WH-ONLY"
	svc, operationID := seedReplayWarehouseFixture(t, db, orderNo)
	seedReplayWarehouseW1Ready(t, db, orderNo)

	resp, err := svc.ReplayInventoryOperationScoped(context.Background(), &pb.ReplayInventoryOperationScopedRequest{
		OperationId: operationID, WarehouseIds: []int64{1},
	})
	if err != nil {
		t.Fatalf("warehouse-only scoped replay: %v", err)
	}
	if resp.GetStatus() != opStatusSucceeded || resp.GetSucceededItems() != 2 {
		t.Fatalf("warehouse-only summary = %+v, want SUCCEEDED succeeded=2", resp)
	}
	if got := operationItemRowAt(t, db, operationID, 1, 1); got != itemStatusDone {
		t.Fatalf("W1 item = %s, want DONE", got)
	}
}

func TestReplaySameSKUWarehouseScopeIntersection(t *testing.T) {
	db := seckillTestDB(t)
	const orderNo = "ORD-REPLAY-WH-INTERSECTION"
	svc := &Service{db: db}
	for _, sku := range []int64{1, 2} {
		insertStockAt(t, db, sku, 2, 10, 1)
		insertReservationAt(t, db, "RES-"+orderNo+"-"+itoa(sku)+"-W2", orderNo, sku, 2, 1, statusHeld, false)
	}
	summary, err := svc.applyInventoryOperation(context.Background(), opTypeCancel, orderNo, []*pb.OrderItem{
		{SkuId: 1, WarehouseId: 1, Quantity: 1},
		{SkuId: 1, WarehouseId: 2, Quantity: 1},
		{SkuId: 2, WarehouseId: 1, Quantity: 1},
		{SkuId: 2, WarehouseId: 2, Quantity: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	if summary.Status != opStatusPartial || summary.Succeeded != 2 || summary.Skipped != 2 {
		t.Fatalf("initial summary = %+v", summary)
	}
	// Only SKU1/W1 gets a reservation; the intersection selects only this item.
	insertStockAt(t, db, 1, 1, 10, 1)
	insertReservationAt(t, db, "RES-"+orderNo+"-1-W1", orderNo, 1, 1, 1, statusHeld, false)

	resp, err := svc.ReplayInventoryOperationScoped(context.Background(), &pb.ReplayInventoryOperationScopedRequest{
		OperationId: summary.OperationID, SkuIds: []int64{1}, WarehouseIds: []int64{1},
	})
	if err != nil {
		t.Fatalf("intersection scoped replay: %v", err)
	}
	if resp.GetStatus() != opStatusPartial || resp.GetSucceededItems() != 3 || resp.GetSkippedItems() != 1 || resp.GetFailedItems() != 0 {
		t.Fatalf("intersection summary = %+v, want PARTIAL succeeded=3 skipped=1", resp)
	}
	if got := operationItemRowAt(t, db, summary.OperationID, 1, 1); got != itemStatusDone {
		t.Fatalf("SKU1/W1 = %s, want DONE", got)
	}
	if got := operationItemRowAt(t, db, summary.OperationID, 2, 1); got != itemStatusMissing {
		t.Fatalf("SKU2/W1 = %s, want untouched MISSING", got)
	}
	if got := operationItemRowAt(t, db, summary.OperationID, 2, 2); got != itemStatusDone {
		t.Fatalf("SKU2/W2 = %s, want untouched DONE", got)
	}
}

func TestReplaySameSKUWarehouseScopeRejectsSelectedDone(t *testing.T) {
	db := seckillTestDB(t)
	const orderNo = "ORD-REPLAY-WH-DONE"
	svc, operationID := seedReplayWarehouseFixture(t, db, orderNo)
	before := takeReplayWarehouseSnapshot(t, db, orderNo, operationID)

	// W2 is the non-first item of the selected range.
	_, err := svc.ReplayInventoryOperationScoped(context.Background(), &pb.ReplayInventoryOperationScopedRequest{
		OperationId: operationID, SkuIds: []int64{1}, WarehouseIds: []int64{1, 2},
	})
	if !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("DONE-in-selection replay err = %v, want CONFLICT", err)
	}
	after := takeReplayWarehouseSnapshot(t, db, orderNo, operationID)
	assertReplayWarehouseSnapshotSame(t, after, before)
}

func TestReplaySameSKUWarehouseScopeRejectsUnknownAndInvalid(t *testing.T) {
	db := seckillTestDB(t)
	const orderNo = "ORD-REPLAY-WH-NEG"
	svc, operationID := seedReplayWarehouseFixture(t, db, orderNo)
	before := takeReplayWarehouseSnapshot(t, db, orderNo, operationID)

	cases := []struct {
		name string
		req  *pb.ReplayInventoryOperationScopedRequest
		want apperr.Code
	}{
		{"unknown sku + valid wh", &pb.ReplayInventoryOperationScopedRequest{OperationId: operationID, SkuIds: []int64{1, 999}, WarehouseIds: []int64{1}}, apperr.CodeNotFound},
		{"unknown warehouse", &pb.ReplayInventoryOperationScopedRequest{OperationId: operationID, SkuIds: []int64{1}, WarehouseIds: []int64{999}}, apperr.CodeNotFound},
		{"non-positive sku", &pb.ReplayInventoryOperationScopedRequest{OperationId: operationID, SkuIds: []int64{0}, WarehouseIds: []int64{1}}, apperr.CodeInvalidArgument},
		{"non-positive warehouse", &pb.ReplayInventoryOperationScopedRequest{OperationId: operationID, SkuIds: []int64{1}, WarehouseIds: []int64{-1}}, apperr.CodeInvalidArgument},
		// unmatched selector precedes the DONE conflict: W2 (DONE) is in the
		// selected warehouse, but SKU 999 does not participate in a match.
		{"unmatched beats DONE", &pb.ReplayInventoryOperationScopedRequest{OperationId: operationID, SkuIds: []int64{1, 999}, WarehouseIds: []int64{2}}, apperr.CodeNotFound},
		{"missing op valid input", &pb.ReplayInventoryOperationScopedRequest{OperationId: "missing-operation", SkuIds: []int64{1}, WarehouseIds: []int64{1}}, apperr.CodeNotFound},
		{"invalid beats missing op", &pb.ReplayInventoryOperationScopedRequest{OperationId: "missing-operation", SkuIds: []int64{1}, WarehouseIds: []int64{0}}, apperr.CodeInvalidArgument},
	}
	for _, tc := range cases {
		_, err := svc.ReplayInventoryOperationScoped(context.Background(), tc.req)
		if !apperr.IsCode(err, tc.want) {
			t.Fatalf("%s: err = %v, want %s", tc.name, err, tc.want)
		}
		after := takeReplayWarehouseSnapshot(t, db, orderNo, operationID)
		assertReplayWarehouseSnapshotSame(t, after, before)
	}

	// Both filters individually exist but the intersection is empty.
	_, err := svc.ReplayInventoryOperationScoped(context.Background(), &pb.ReplayInventoryOperationScopedRequest{
		OperationId: operationID, SkuIds: []int64{1}, WarehouseIds: []int64{2},
	})
	// This one is a DONE selection (not empty) — it must be CONFLICT, not NotFound.
	if !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("existing-intersection DONE err = %v, want CONFLICT", err)
	}
}

func TestReplaySameSKUWarehouseScopeEmptyWarehouseFilterKeepsLegacyConflict(t *testing.T) {
	db := seckillTestDB(t)
	const orderNo = "ORD-REPLAY-WH-EMPTY-FILTER"
	svc, operationID := seedReplayWarehouseFixture(t, db, orderNo)
	before := takeReplayWarehouseSnapshot(t, db, orderNo, operationID)

	_, err := svc.ReplayInventoryOperationScoped(context.Background(), &pb.ReplayInventoryOperationScopedRequest{
		OperationId: operationID, SkuIds: []int64{1},
	})
	if !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("empty warehouse filter must keep legacy SKU-wide CONFLICT, got %v", err)
	}
	after := takeReplayWarehouseSnapshot(t, db, orderNo, operationID)
	assertReplayWarehouseSnapshotSame(t, after, before)
}

func TestReplaySameSKUWarehouseScopeDedupesSelectors(t *testing.T) {
	db := seckillTestDB(t)
	const orderNo = "ORD-REPLAY-WH-DEDUPE"
	svc, operationID := seedReplayWarehouseFixture(t, db, orderNo)
	seedReplayWarehouseW1Ready(t, db, orderNo)

	resp, err := svc.ReplayInventoryOperationScoped(context.Background(), &pb.ReplayInventoryOperationScopedRequest{
		OperationId: operationID, SkuIds: []int64{1, 1}, WarehouseIds: []int64{1, 1},
	})
	if err != nil || resp.GetStatus() != opStatusSucceeded {
		t.Fatalf("dedupe scoped replay err=%v summary=%+v", err, resp)
	}
	if got := operationItemRowAt(t, db, operationID, 1, 1); got != itemStatusDone {
		t.Fatalf("W1 item = %s, want DONE", got)
	}
}

func TestReplaySameSKUWarehouseScopeRepeatAfterSuccessConflicts(t *testing.T) {
	db := seckillTestDB(t)
	const orderNo = "ORD-REPLAY-WH-REPEAT"
	svc, operationID := seedReplayWarehouseFixture(t, db, orderNo)
	seedReplayWarehouseW1Ready(t, db, orderNo)
	req := &pb.ReplayInventoryOperationScopedRequest{
		OperationId: operationID, SkuIds: []int64{1}, WarehouseIds: []int64{1},
	}
	if _, err := svc.ReplayInventoryOperationScoped(context.Background(), req); err != nil {
		t.Fatalf("first scoped replay: %v", err)
	}
	before := takeReplayWarehouseSnapshot(t, db, orderNo, operationID)
	if _, err := svc.ReplayInventoryOperationScoped(context.Background(), req); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("repeat scoped replay err = %v, want CONFLICT", err)
	}
	after := takeReplayWarehouseSnapshot(t, db, orderNo, operationID)
	assertReplayWarehouseSnapshotSame(t, after, before)
}

func seedReplayConfirmWarehouseFixture(t *testing.T, db *sql.DB, orderNo string) (*Service, string) {
	t.Helper()
	svc := &Service{db: db}
	insertStockAt(t, db, 1, 2, 10, 1)
	insertReservationAt(t, db, "RES-"+orderNo+"-W2", orderNo, 1, 2, 1, statusHeld, false)
	summary, err := svc.applyInventoryOperation(context.Background(), opTypeConfirm, orderNo, []*pb.OrderItem{
		{SkuId: 1, WarehouseId: 1, Quantity: 1},
		{SkuId: 1, WarehouseId: 2, Quantity: 1},
	})
	if err != nil {
		t.Fatalf("apply initial confirm operation: %v", err)
	}
	if summary.Status != opStatusPartial || summary.Succeeded != 1 || summary.Failed != 1 || summary.Skipped != 0 {
		t.Fatalf("initial confirm summary = %+v, want PARTIAL succeeded=1 failed=1", summary)
	}
	if got := operationItemRowAt(t, db, summary.OperationID, 1, 1); got != itemStatusFailedPermanent {
		t.Fatalf("W1 item = %s, want FAILED_PERMANENT", got)
	}
	if got := operationItemRowAt(t, db, summary.OperationID, 1, 2); got != itemStatusDone {
		t.Fatalf("W2 item = %s, want DONE", got)
	}
	return svc, summary.OperationID
}

func TestReplaySameSKUWarehouseScopeFailedPermanentReplays(t *testing.T) {
	db := seckillTestDB(t)
	const orderNo = "ORD-REPLAY-WH-FAILED-PERM"
	svc, operationID := seedReplayConfirmWarehouseFixture(t, db, orderNo)
	seedReplayWarehouseW1Ready(t, db, orderNo)

	resp, err := svc.ReplayInventoryOperationScoped(context.Background(), &pb.ReplayInventoryOperationScopedRequest{
		OperationId: operationID, SkuIds: []int64{1}, WarehouseIds: []int64{1},
	})
	if err != nil {
		t.Fatalf("scoped replay failed-permanent W1: %v", err)
	}
	if resp.GetStatus() != opStatusSucceeded || resp.GetSucceededItems() != 2 || resp.GetFailedItems() != 0 {
		t.Fatalf("failed-permanent summary = %+v, want SUCCEEDED succeeded=2", resp)
	}
	if got := operationItemRowAt(t, db, operationID, 1, 1); got != itemStatusDone {
		t.Fatalf("W1 item = %s, want DONE", got)
	}
}

func TestReplaySameSKUWarehouseScopeStillFailedReturnsFailed(t *testing.T) {
	db := seckillTestDB(t)
	const orderNo = "ORD-REPLAY-WH-STILL-FAILED"
	svc, operationID := seedReplayConfirmWarehouseFixture(t, db, orderNo)
	before := takeReplayWarehouseSnapshot(t, db, orderNo, operationID)

	_, err := svc.ReplayInventoryOperationScoped(context.Background(), &pb.ReplayInventoryOperationScopedRequest{
		OperationId: operationID, SkuIds: []int64{1}, WarehouseIds: []int64{1},
	})
	if !apperr.IsCode(err, apperr.CodeFailedPrecondition) {
		t.Fatalf("still-failed scoped replay err = %v, want FAILED_PRECONDITION", err)
	}
	after := takeReplayWarehouseSnapshot(t, db, orderNo, operationID)
	// The reset did happen before the rerun left W1 failed again; only W2
	// must be unchanged and W1 must remain FAILED_PERMANENT.
	if after.ledgerW2 != before.ledgerW2 || after.releasedW2 != before.releasedW2 {
		t.Fatalf("W2 actions changed by still-failed W1 replay: before=%+v after=%+v", before, after)
	}
	if after.w1 != itemStatusFailedPermanent || after.w2 != itemStatusDone {
		t.Fatalf("items after still-failed replay w1=%s w2=%s", after.w1, after.w2)
	}
}

func TestReplaySameSKUWarehouseScopeEmptyIntersection(t *testing.T) {
	db := seckillTestDB(t)
	const orderNo = "ORD-REPLAY-WH-EMPTY-INTERSECTION"
	svc := &Service{db: db}
	insertStockAt(t, db, 2, 2, 10, 1)
	insertReservationAt(t, db, "RES-"+orderNo+"-2-W2", orderNo, 2, 2, 1, statusHeld, false)
	summary, err := svc.applyInventoryOperation(context.Background(), opTypeCancel, orderNo, []*pb.OrderItem{
		{SkuId: 1, WarehouseId: 1, Quantity: 1},
		{SkuId: 2, WarehouseId: 2, Quantity: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	if summary.Status != opStatusPartial || summary.Succeeded != 1 || summary.Skipped != 1 {
		t.Fatalf("initial summary = %+v", summary)
	}
	// Both SKU 1 and W2 individually exist, but no operation item has both.
	_, err = svc.ReplayInventoryOperationScoped(context.Background(), &pb.ReplayInventoryOperationScopedRequest{
		OperationId: summary.OperationID, SkuIds: []int64{1}, WarehouseIds: []int64{2},
	})
	if !apperr.IsCode(err, apperr.CodeNotFound) {
		t.Fatalf("empty-intersection scoped replay err = %v, want NOT_FOUND", err)
	}
	if got := operationItemRowAt(t, db, summary.OperationID, 1, 1); got != itemStatusMissing {
		t.Fatalf("SKU1/W1 = %s, want untouched MISSING", got)
	}
	if got := operationItemRowAt(t, db, summary.OperationID, 2, 2); got != itemStatusDone {
		t.Fatalf("SKU2/W2 = %s, want untouched DONE", got)
	}
}

func TestReplaySameSKUWarehouseScopePendingItemsContinue(t *testing.T) {
	db := seckillTestDB(t)
	const orderNo = "ORD-REPLAY-WH-PENDING"
	svc := &Service{db: db}
	// W2 can be confirmed (DONE). W1 reservations exist but their stock rows
	// do not, so confirm leaves those items PENDING (transient).
	insertStockAt(t, db, 1, 2, 10, 1)
	insertReservationAt(t, db, "RES-"+orderNo+"-1-W2", orderNo, 1, 2, 1, statusHeld, false)
	insertReservationAt(t, db, "RES-"+orderNo+"-1-W1", orderNo, 1, 1, 1, statusHeld, false)
	insertReservationAt(t, db, "RES-"+orderNo+"-2-W1", orderNo, 2, 1, 1, statusHeld, false)
	summary, err := svc.applyInventoryOperation(context.Background(), opTypeConfirm, orderNo, []*pb.OrderItem{
		{SkuId: 1, WarehouseId: 1, Quantity: 1},
		{SkuId: 1, WarehouseId: 2, Quantity: 1},
		{SkuId: 2, WarehouseId: 1, Quantity: 1},
	})
	if err == nil || !apperr.IsCode(err, apperr.CodeUnavailable) {
		t.Fatalf("initial confirm err = %v, want UNAVAILABLE while items are pending", err)
	}
	if summary.Retryable != 2 {
		t.Fatalf("initial retryable = %d, want 2", summary.Retryable)
	}
	if got := operationItemRowAt(t, db, summary.OperationID, 1, 1); got != itemStatusPending {
		t.Fatalf("SKU1/W1 = %s, want PENDING", got)
	}
	if got := operationItemRowAt(t, db, summary.OperationID, 1, 2); got != itemStatusDone {
		t.Fatalf("SKU1/W2 = %s, want DONE", got)
	}
	if got := operationItemRowAt(t, db, summary.OperationID, 2, 1); got != itemStatusPending {
		t.Fatalf("SKU2/W1 = %s, want PENDING", got)
	}

	// Make both pending items executable again.
	insertStockAt(t, db, 1, 1, 10, 1)
	insertStockAt(t, db, 2, 1, 10, 1)
	resp, err := svc.ReplayInventoryOperationScoped(context.Background(), &pb.ReplayInventoryOperationScopedRequest{
		OperationId: summary.OperationID, SkuIds: []int64{1}, WarehouseIds: []int64{1},
	})
	if err != nil {
		t.Fatalf("scoped replay with pending items: %v", err)
	}
	if resp.GetStatus() != opStatusSucceeded {
		t.Fatalf("pending replay summary = %+v, want SUCCEEDED", resp)
	}
	// SKU2/W1 was not selected, but it was already PENDING: existing protocol
	// resumes all pending items, while selection only controls reset targets.
	if got := operationItemRowAt(t, db, summary.OperationID, 2, 1); got != itemStatusDone {
		t.Fatalf("unselected pending SKU2/W1 = %s, want DONE via existing protocol", got)
	}
	if got := operationItemRowAt(t, db, summary.OperationID, 1, 1); got != itemStatusDone {
		t.Fatalf("selected pending SKU1/W1 = %s, want DONE", got)
	}
}

func waitForReplayLockWaiters(t *testing.T, db *sql.DB, want int) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		var waiting int
		if err := db.QueryRow(`SELECT COUNT(*) FROM performance_schema.data_lock_waits`).Scan(&waiting); err != nil {
			t.Fatalf("observe data_lock_waits: %v", err)
		}
		if waiting >= want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %d blocked replay callers; saw %d data_lock_waits", want, waiting)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestReplaySameSKUWarehouseScopeConcurrent(t *testing.T) {
	db := seckillTestDB(t)
	const orderNo = "ORD-REPLAY-WH-CONCURRENT"
	svc, operationID := seedReplayWarehouseFixture(t, db, orderNo)
	seedReplayWarehouseW1Ready(t, db, orderNo)

	// Hold the operation row in a separate transaction. Both replay callers
	// block on the real FOR UPDATE lock, then race after this commit: an actual
	// overlap window rather than two goroutines that may execute serially.
	lockTx, err := db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var lockedID string
	if err := lockTx.QueryRow(`SELECT operation_id FROM inventory_operations WHERE operation_id = ? FOR UPDATE`, operationID).Scan(&lockedID); err != nil {
		_ = lockTx.Rollback()
		t.Fatal(err)
	}
	type result struct {
		resp *pb.ReplayInventoryOperationScopedResponse
		err  error
	}
	results := make(chan result, 2)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			resp, err := svc.ReplayInventoryOperationScoped(context.Background(), &pb.ReplayInventoryOperationScopedRequest{
				OperationId: operationID, SkuIds: []int64{1}, WarehouseIds: []int64{1},
			})
			results <- result{resp: resp, err: err}
		}()
	}
	close(start)
	waitForReplayLockWaiters(t, db, 2)
	if err := lockTx.Commit(); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
	close(results)

	successes := 0
	for r := range results {
		if r.err == nil {
			successes++
			if r.resp.GetStatus() != opStatusSucceeded {
				t.Fatalf("concurrent scoped summary = %+v, want SUCCEEDED", r.resp)
			}
			continue
		}
		if !apperr.IsCode(r.err, apperr.CodeConflict) {
			t.Fatalf("concurrent scoped replay error = %v, want nil or CONFLICT", r.err)
		}
	}
	if successes == 0 {
		t.Fatal("neither concurrent scoped replay succeeded")
	}
	if got := reservationStatusAt(t, db, orderNo, 1, 1); got != statusReleased {
		t.Fatalf("W1 reservation = %s, want RELEASED", got)
	}
	var w1Ledgers, w1Released, w2Ledgers, w2Released int
	w1Ledgers, w1Released = replayWarehouseActionCounts(t, db, orderNo, 1)
	w2Ledgers, w2Released = replayWarehouseActionCounts(t, db, orderNo, 2)
	if w1Ledgers != 1 || w1Released != 1 || w2Ledgers != 1 || w2Released != 1 {
		t.Fatalf("concurrent action counts W1=%d/%d W2=%d/%d, want exactly 1/1 each", w1Ledgers, w1Released, w2Ledgers, w2Released)
	}
	status, total, succeeded, failed, skipped := operationRow(t, db, operationID)
	if status != opStatusSucceeded || total != 2 || succeeded != 2 || failed != 0 || skipped != 0 {
		t.Fatalf("operation after concurrent replay = %s total=%d succeeded=%d failed=%d skipped=%d", status, total, succeeded, failed, skipped)
	}
	assertStockInvariants(t, db)
}

func TestReplaySameSKUWarehouseScopeCLIHelperReplaysSelected(t *testing.T) {
	db := seckillTestDB(t)
	const orderNo = "ORD-REPLAY-WH-CLI"
	svc, operationID := seedReplayWarehouseFixture(t, db, orderNo)
	seedReplayWarehouseW1Ready(t, db, orderNo)

	summary, err := svc.ReplayInventoryOperationScopedForCLI(context.Background(), operationID, []int64{1}, []int64{1})
	if err != nil {
		t.Fatalf("scoped CLI helper: %v", err)
	}
	if summary.Status != opStatusSucceeded || summary.Succeeded != 2 || summary.Skipped != 0 {
		t.Fatalf("scoped CLI summary = %+v, want SUCCEEDED 2", summary)
	}
	if got := operationItemRowAt(t, db, operationID, 1, 1); got != itemStatusDone {
		t.Fatalf("W1 item = %s, want DONE", got)
	}
}

func TestReplaySameSKUWarehouseScopeNoFiltersUsesLegacy(t *testing.T) {
	db := seckillTestDB(t)
	const orderNo = "ORD-REPLAY-WH-NO-FILTER"
	svc, operationID := seedReplayWarehouseFixture(t, db, orderNo)
	before := takeReplayWarehouseSnapshot(t, db, orderNo, operationID)

	_, err := svc.ReplayInventoryOperationScoped(context.Background(), &pb.ReplayInventoryOperationScopedRequest{
		OperationId: operationID,
	})
	if !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("scoped replay with no filters err = %v, want legacy CONFLICT", err)
	}
	after := takeReplayWarehouseSnapshot(t, db, orderNo, operationID)
	assertReplayWarehouseSnapshotSame(t, after, before)
}

func TestReplayLegacyUnknownSkuAfterDoneKeepsConflictPrecedence(t *testing.T) {
	db := seckillTestDB(t)
	const orderNo = "ORD-REPLAY-LEGACY-ORDER"
	svc, operationID := seedReplayWarehouseFixture(t, db, orderNo)
	before := takeReplayWarehouseSnapshot(t, db, orderNo, operationID)

	// Base behavior: process SKU 1 first, see W2 DONE, return CONFLICT before
	// ever validating the later unknown SKU 999. Both old entry paths keep it.
	_, err := svc.ReplayInventoryOperation(context.Background(), &pb.ReplayInventoryOperationRequest{
		OperationId: operationID, SkuIds: []int64{1, 999},
	})
	if !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("legacy RPC unknown SKU after DONE err = %v, want CONFLICT", err)
	}
	if err := svc.ReplayInventoryOperationForCLI(context.Background(), operationID, []int64{1, 999}); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("legacy CLI unknown SKU after DONE err = %v, want CONFLICT", err)
	}

	// The new scoped contract instead applies unmatched-selector precedence.
	_, err = svc.ReplayInventoryOperationScoped(context.Background(), &pb.ReplayInventoryOperationScopedRequest{
		OperationId: operationID, SkuIds: []int64{1, 999}, WarehouseIds: []int64{1},
	})
	if !apperr.IsCode(err, apperr.CodeNotFound) {
		t.Fatalf("scoped unknown SKU after DONE err = %v, want NOT_FOUND", err)
	}
	_, err = svc.ReplayInventoryOperationScoped(context.Background(), &pb.ReplayInventoryOperationScopedRequest{
		OperationId: operationID, SkuIds: []int64{1, 999},
	})
	if !apperr.IsCode(err, apperr.CodeNotFound) {
		t.Fatalf("scoped no-filter unknown SKU after DONE err = %v, want NOT_FOUND", err)
	}
	after := takeReplayWarehouseSnapshot(t, db, orderNo, operationID)
	assertReplayWarehouseSnapshotSame(t, after, before)
}
