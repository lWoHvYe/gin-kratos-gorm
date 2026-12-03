package order

import (
	"context"
	"testing"
)

func admittedRefundCase(t *testing.T, db interface{}) *RefundCase {
	t.Helper()
	return nil
}

func TestExecuteAndResultRefundCase(t *testing.T) {
	db := refundCaseTestDB(t)
	svc := &Service{db: db}
	ctx := context.Background()
	c := &RefundCase{CaseID: "E1", Kind: refundKindAfterSale, OrderNo: "O", Source: "aftersale", AmountCent: 100}
	if _, err := svc.SubmitRefundCase(ctx, c, []RefundItem{{ItemID: "EI", RefundID: "ER", AmountCent: 100}}, []RefundAllocation{{PaymentNo: "P", AmountCent: 100}}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AdmissionResult(ctx, "E1", "PRE"); err != nil {
		t.Fatal(err)
	}
	exec, err := svc.ExecuteRefundCase(ctx, "E1")
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if exec.State != refundCaseExecuting || exec.CommandID != "rfc:E1" {
		t.Fatalf("exec = %+v", exec)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM outbox_events WHERE event_type = 'refund.execute'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("outbox rows = %d", n)
	}
	// Idempotent replay.
	if _, err := svc.ExecuteRefundCase(ctx, "E1"); err != nil {
		t.Fatalf("replay: %v", err)
	}
	if _, err := svc.RefundCaseExecuted(ctx, "E1", "rfc:E1", true, false); err != nil {
		t.Fatalf("result: %v", err)
	}
	got, _ := svc.LoadRefundCase(ctx, "E1")
	if got.State != refundCaseSucceeded {
		t.Fatalf("state = %s", got.State)
	}
}

func TestRefundCaseExecutedTerminalFailure(t *testing.T) {
	db := refundCaseTestDB(t)
	svc := &Service{db: db}
	ctx := context.Background()
	c := &RefundCase{CaseID: "E2", Kind: refundKindAfterSale, OrderNo: "O", Source: "aftersale", AmountCent: 50}
	if _, err := svc.SubmitRefundCase(ctx, c, []RefundItem{{ItemID: "E2I", RefundID: "E2R", AmountCent: 50}}, []RefundAllocation{{PaymentNo: "P2", AmountCent: 50}}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AdmissionResult(ctx, "E2", "POST"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ExecuteRefundCase(ctx, "E2"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RefundCaseExecuted(ctx, "E2", "rfc:E2", false, true); err != nil {
		t.Fatalf("terminal result: %v", err)
	}
	got, _ := svc.LoadRefundCase(ctx, "E2")
	if got.State != refundCaseFailed {
		t.Fatalf("state = %s", got.State)
	}
}
