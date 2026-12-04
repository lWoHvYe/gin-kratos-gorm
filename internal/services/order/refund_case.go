package order

import (
	"fmt"
	"strings"
)

// Refund case states (SPEC-0016). Parent TCC batch uses OPEN/DONE/PARTIAL/FAILED.
const (
	refundCaseRequested        = "REQUESTED"
	refundCaseReviewRequired   = "REVIEW_REQUIRED"
	refundCasePendingAdmission = "PENDING_ADMISSION"
	refundCaseAdmitted         = "ADMITTED"
	refundCaseExecuting        = "EXECUTING"
	refundCaseSucceeded        = "SUCCEEDED"
	refundCaseFailed           = "FAILED_PERMANENT"
	refundCaseCancelled        = "CANCELLED"
	refundCaseDoneZero         = "DONE_ZERO"
	refundCaseUnknown          = "UNKNOWN"
	refundCaseOpen             = "OPEN"
	refundCaseDone             = "DONE"
	refundCasePartial          = "PARTIAL"
	refundCaseFailedParent     = "FAILED"

	refundKindAfterSale  = "AFTERSALE"
	refundKindTCCBatch   = "TCC_BATCH"
	refundKindTCCGroup   = "TCC_GROUP"
	refundKindLegacy     = "LEGACY"
	refundKindCorrection = "PAYMENT_CORRECTION"
	refundKindZero       = "ZERO"
	refundKindShortage   = "SHORTAGE"
)

var refundCaseTransitions = map[string]map[string]string{
	refundCaseRequested: {
		refundCaseOpen:             "Open",
		refundCaseReviewRequired:   "Admission",
		refundCasePendingAdmission: "Admission",
		refundCaseAdmitted:         "Admission",
		refundCaseCancelled:        "Cancel",
		refundCaseDoneZero:         "ConfirmZero",
	},
	refundCaseReviewRequired: {
		refundCasePendingAdmission: "Rearm",
		refundCaseFailed:           "Abandon",
		refundCaseCancelled:        "Cancel",
	},
	refundCasePendingAdmission: {
		refundCaseReviewRequired: "Admission",
		refundCaseAdmitted:       "Admission",
		refundCaseFailed:         "AdmissionFailed",
		refundCaseCancelled:      "Cancel",
	},
	refundCaseAdmitted: {
		refundCaseExecuting: "Execute",
		refundCaseCancelled: "Cancel",
	},
	refundCaseExecuting: {
		refundCaseSucceeded: "Executed",
		refundCaseFailed:    "MarkFailed",
		refundCaseUnknown:   "MarkUnknown",
	},
	refundCaseOpen: {
		refundCaseDone:         "Complete",
		refundCasePartial:      "Partial",
		refundCaseFailedParent: "Fail",
	},
	refundCaseUnknown: {
		refundCaseExecuting: "Reconcile",
		refundCaseSucceeded: "Executed",
		refundCaseFailed:    "MarkFailed",
	},
}

// RefundCase is the Order-owned aggregate. It is intentionally pure: repo/RPC
// wiring is added in later phases; every state transition must go through
// Transition.
type RefundCase struct {
	CaseID          string
	RefundID        string
	ParentCaseID    string
	Kind            string
	OrderNo         string
	Source          string
	AmountCent      int64
	State           string
	Version         int64
	AdmissionResult string
	CommitmentState string
	PaymentNo       string
	CommandID       string
}

func (c *RefundCase) Transition(target, command string) error {
	if c == nil {
		return fmt.Errorf("nil refund case")
	}
	want, ok := refundCaseTransitions[c.State][target]
	if !ok {
		return fmt.Errorf("refund case %s cannot transition %s→%s", c.CaseID, c.State, target)
	}
	if command != want && !(c.State == refundCaseRequested && target == refundCaseAdmitted && command == "AutoAdmit") {
		return fmt.Errorf("refund case %s transition %s→%s requires %s, got %s", c.CaseID, c.State, target, want, command)
	}
	c.State = target
	c.Version++
	return nil
}

func (c *RefundCase) Terminal() bool {
	switch c.State {
	case refundCaseSucceeded, refundCaseFailed, refundCaseCancelled, refundCaseDoneZero,
		refundCaseDone, refundCasePartial, refundCaseFailedParent:
		return true
	default:
		return false
	}
}

// ValidateRefundCase checks identity/amount/source invariants before insert.
func ValidateRefundCase(c *RefundCase) error {
	if c == nil || strings.TrimSpace(c.CaseID) == "" || strings.TrimSpace(c.OrderNo) == "" {
		return fmt.Errorf("case_id and order_no are required")
	}
	switch c.Kind {
	case refundKindAfterSale, refundKindTCCBatch, refundKindTCCGroup, refundKindLegacy, refundKindCorrection, refundKindZero, refundKindShortage:
	default:
		return fmt.Errorf("invalid refund kind %q", c.Kind)
	}
	if c.AmountCent < 0 {
		return fmt.Errorf("amount_cent must not be negative")
	}
	if c.AmountCent == 0 && c.Kind != refundKindZero && c.Kind != refundKindShortage {
		return fmt.Errorf("only ZERO/SHORTAGE may have zero amount")
	}
	if c.AmountCent > 0 && c.Kind == refundKindZero {
		return fmt.Errorf("ZERO must have zero amount")
	}
	if c.Kind == refundKindTCCGroup && strings.TrimSpace(c.ParentCaseID) == "" {
		return fmt.Errorf("TCC_GROUP requires parent_case_id")
	}
	if c.State == "" {
		c.State = refundCaseRequested
	}
	return nil
}
