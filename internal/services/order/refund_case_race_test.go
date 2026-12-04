package order

import (
	"context"
	"database/sql"
	"sync"
	"testing"

	"gin-kratos-gorm/internal/platform/apperr"
)

func TestConcurrentExecuteRefundCaseSingleWinner(t *testing.T) {
	db := refundCaseTestDB(t)
	svc := &Service{db: db}
	ctx := context.Background()
	c := &RefundCase{CaseID: "RACE", Kind: refundKindAfterSale, OrderNo: "O", Source: "aftersale", AmountCent: 10}
	if _, err := svc.SubmitRefundCase(ctx, c, []RefundItem{{ItemID: "RI", RefundID: "RR", AmountCent: 10}}, []RefundAllocation{{PaymentNo: "P", AmountCent: 10}}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AdmissionResult(ctx, "RACE", "PRE"); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, results[i] = svc.ExecuteRefundCase(ctx, "RACE")
		}(i)
	}
	wg.Wait()
	for _, err := range results {
		if err != nil && !apperr.IsCode(err, apperr.CodeConflict) &&
			!apperr.IsCode(err, apperr.CodeFailedPrecondition) {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	// Execute is idempotent: concurrent callers may both observe success via
	// replay, but only one transition/outbox event may be written.
	var state string
	if err := db.QueryRow(`SELECT state FROM refund_cases WHERE case_id='RACE'`).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != refundCaseExecuting {
		t.Fatalf("state = %s", state)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM outbox_events WHERE event_type='refund.execute' AND aggregate_id='RACE'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("execute outbox = %d", count)
	}
}

func concurrentCaseCommand(t *testing.T, db *sql.DB, caseID, reviewState string, fn func(context.Context, string) (*RefundCase, error)) int {
	t.Helper()
	svc := &Service{db: db}
	ctx := context.Background()
	c := &RefundCase{CaseID: caseID, Kind: refundKindAfterSale, OrderNo: "O", Source: "aftersale", AmountCent: 10}
	if _, err := svc.SubmitRefundCase(ctx, c, []RefundItem{{ItemID: caseID + "-I", RefundID: caseID + "-R", AmountCent: 10}}, []RefundAllocation{{PaymentNo: "P", AmountCent: 10}}); err != nil {
		t.Fatal(err)
	}
	if reviewState != "" {
		if _, err := svc.AdmissionResult(ctx, caseID, reviewState); err != nil {
			t.Fatal(err)
		}
	}
	results := make([]error, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, results[i] = fn(ctx, caseID)
		}(i)
	}
	wg.Wait()
	success := 0
	for _, err := range results {
		if err == nil {
			success++
		}
	}
	return success
}

func TestConcurrentRearmAbandonCancelSingleWinner(t *testing.T) {
	db := refundCaseTestDB(t)
	svc := &Service{db: db}
	if got := concurrentCaseCommand(t, db, "REARM", refundReviewRequired, svc.RearmRefundCase); got != 1 {
		t.Fatalf("rearm winners = %d", got)
	}
	if got := concurrentCaseCommand(t, db, "ABANDON", refundReviewRequired, svc.AbandonRefundCase); got != 1 {
		t.Fatalf("abandon winners = %d", got)
	}
	if got := concurrentCaseCommand(t, db, "CANCEL", "", svc.CancelRefundCase); got != 1 {
		t.Fatalf("cancel winners = %d", got)
	}
}
