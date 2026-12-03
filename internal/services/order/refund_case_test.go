package order

import "testing"

func TestRefundCaseTransitions(t *testing.T) {
	tests := []struct {
		from, to, command string
		ok                bool
	}{
		{refundCaseRequested, refundCaseReviewRequired, "Admission", true},
		{refundCaseRequested, refundCaseAdmitted, "Admission", true},
		{refundCaseRequested, refundCaseDoneZero, "ConfirmZero", true},
		{refundCaseReviewRequired, refundCasePendingAdmission, "Rearm", true},
		{refundCaseReviewRequired, refundCaseFailed, "Abandon", true},
		{refundCaseReviewRequired, refundCaseCancelled, "Cancel", true},
		{refundCasePendingAdmission, refundCaseAdmitted, "Admission", true},
		{refundCasePendingAdmission, refundCaseFailed, "AdmissionFailed", true},
		{refundCaseAdmitted, refundCaseExecuting, "Execute", true},
		{refundCaseExecuting, refundCaseSucceeded, "Executed", true},
		{refundCaseExecuting, refundCaseUnknown, "MarkUnknown", true},
		{refundCaseUnknown, refundCaseExecuting, "Reconcile", true},
		{refundCaseSucceeded, refundCaseExecuting, "Execute", false},
		{refundCaseExecuting, refundCaseCancelled, "Cancel", false},
		{refundCaseReviewRequired, refundCaseExecuting, "Execute", false},
		{refundCaseAdmitted, refundCaseSucceeded, "Executed", false},
	}
	for _, tt := range tests {
		c := &RefundCase{CaseID: "C", State: tt.from, Version: 1}
		err := c.Transition(tt.to, tt.command)
		if tt.ok && err != nil {
			t.Fatalf("%s→%s (%s): %v", tt.from, tt.to, tt.command, err)
		}
		if !tt.ok && err == nil {
			t.Fatalf("%s→%s (%s) unexpectedly allowed", tt.from, tt.to, tt.command)
		}
	}
}

func TestRefundCaseTransitionWrongCommand(t *testing.T) {
	c := &RefundCase{CaseID: "C", State: refundCaseAdmitted, Version: 1}
	if err := c.Transition(refundCaseExecuting, "Cancel"); err == nil {
		t.Fatal("wrong command allowed")
	}
}

func TestValidateRefundCase(t *testing.T) {
	good := &RefundCase{CaseID: "C", OrderNo: "O", Kind: refundKindAfterSale, AmountCent: 100}
	if err := ValidateRefundCase(good); err != nil {
		t.Fatal(err)
	}
	if err := ValidateRefundCase(&RefundCase{CaseID: "C", OrderNo: "O", Kind: refundKindZero, AmountCent: 1}); err == nil {
		t.Fatal("positive ZERO allowed")
	}
	if err := ValidateRefundCase(&RefundCase{CaseID: "C", OrderNo: "O", Kind: refundKindTCCGroup, AmountCent: 1}); err == nil {
		t.Fatal("TCC_GROUP without parent allowed")
	}
	if err := ValidateRefundCase(&RefundCase{CaseID: "C", OrderNo: "O", Kind: refundKindAfterSale, AmountCent: 0}); err == nil {
		t.Fatal("zero AFTERSALE allowed")
	}
}
