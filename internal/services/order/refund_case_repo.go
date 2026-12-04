package order

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"gin-kratos-gorm/internal/platform/apperr"
)

// RefundItem / RefundAllocation are the case children (SPEC-0016).
type RefundItem struct {
	ItemID     string
	RefundID   string
	GroupNo    string
	AmountCent int64
	State      string
}

type RefundAllocation struct {
	PaymentNo  string
	AmountCent int64
	State      string
}

// SubmitRefundCase creates a REQUESTED case with its items/allocations. It is
// idempotent by case_id: a replay with the same identity returns the existing
// case; a different source/order/amount/kind conflicts.
func (s *Service) SubmitRefundCase(ctx context.Context, c *RefundCase, items []RefundItem, allocations []RefundAllocation) (*RefundCase, error) {
	if strings.TrimSpace(c.RefundID) == "" {
		c.RefundID = c.CaseID
	}
	if err := ValidateRefundCase(c); err != nil {
		return nil, apperr.Invalid("%s", err.Error())
	}
	if c.AmountCent > 0 && len(allocations) == 0 && c.Kind != refundKindTCCBatch && c.Kind != refundKindLegacy {
		planned, err := s.PlanRefundAllocations(ctx, c.OrderNo, c.AmountCent)
		if err != nil {
			return nil, err
		}
		allocations = planned
	}
	var itemSum, allocSum int64
	for _, it := range items {
		if it.AmountCent < 0 || strings.TrimSpace(it.RefundID) == "" {
			return nil, apperr.Invalid("refund item requires refund_id and non-negative amount")
		}
		itemSum += it.AmountCent
	}
	for _, a := range allocations {
		if a.AmountCent <= 0 || strings.TrimSpace(a.PaymentNo) == "" {
			return nil, apperr.Invalid("refund allocation requires payment_no and positive amount")
		}
		allocSum += a.AmountCent
	}
	// TCC_BATCH is a parent aggregate: its items/allocations live on children,
	// so it may be created before children and carries no child rows here.
	isTCCParent := c.Kind == refundKindTCCBatch && len(items) == 0 && len(allocations) == 0
	allowNoChildren := isTCCParent || (c.Kind == refundKindLegacy && len(items) == 0 && len(allocations) == 0)
	if !allowNoChildren && c.AmountCent > 0 && itemSum != c.AmountCent {
		return nil, apperr.Invalid("%s", fmt.Sprintf("refund items sum %d must equal case amount %d", itemSum, c.AmountCent))
	}
	if !allowNoChildren && c.AmountCent > 0 && allocSum != c.AmountCent {
		return nil, apperr.Invalid("%s", fmt.Sprintf("refund allocations sum %d must equal case amount %d", allocSum, c.AmountCent))
	}
	if c.AmountCent == 0 && (itemSum != 0 || allocSum != 0) {
		return nil, apperr.Invalid("zero refund case must not carry item/allocation amounts")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, apperr.Internal("begin refund case", err)
	}
	defer func() { _ = tx.Rollback() }()

	existing, err := loadRefundCaseTx(ctx, tx, c.CaseID, true)
	if err == nil {
		if existing.OrderNo != c.OrderNo || existing.AmountCent != c.AmountCent ||
			existing.Source != c.Source || existing.Kind != c.Kind {
			return nil, apperr.Conflict("REFUND_CASE_CONFLICT: case_id reused with different identity")
		}
		if err := tx.Commit(); err != nil {
			return nil, apperr.Internal("commit refund case replay", err)
		}
		return existing, nil
	}
	if !apperr.IsCode(err, apperr.CodeNotFound) {
		return nil, err
	}

	if _, err := tx.ExecContext(ctx, `INSERT INTO refund_cases
		(case_id, refund_id, parent_case_id, kind, order_no, source, amount_cent, state, version,
		 admission_result, commitment_state, payment_no, command_id, last_error)
		VALUES (?,?,?,?,?,?,?,?,1,'NONE','NONE',?, '', '')`,
		c.CaseID, c.RefundID, c.ParentCaseID, c.Kind, c.OrderNo, c.Source, c.AmountCent, refundCaseRequested, c.PaymentNo); err != nil {
		if isDuplicateKey(err) {
			return nil, apperr.Conflict("REFUND_CASE_DUPLICATE: case_id already exists")
		}
		return nil, apperr.Internal("insert refund case", err)
	}
	for _, it := range items {
		if _, err := tx.ExecContext(ctx, `INSERT INTO refund_items
			(item_id, case_id, refund_id, group_no, amount_cent, state) VALUES (?,?,?,?,?,?)`,
			it.ItemID, c.CaseID, it.RefundID, it.GroupNo, it.AmountCent, "PLANNED"); err != nil {
			return nil, apperr.Internal("insert refund item", err)
		}
	}
	for _, a := range allocations {
		if _, err := tx.ExecContext(ctx, `INSERT INTO refund_allocations
			(case_id, payment_no, amount_cent, state) VALUES (?,?,?,?)`,
			c.CaseID, a.PaymentNo, a.AmountCent, "PLANNED"); err != nil {
			return nil, apperr.Internal("insert refund allocation", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, apperr.Internal("commit refund case", err)
	}
	return s.LoadRefundCase(ctx, c.CaseID)
}

func (s *Service) LoadRefundCase(ctx context.Context, caseID string) (*RefundCase, error) {
	return loadRefundCaseTx(ctx, s.db, caseID, false)
}

func loadRefundCaseTx(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, caseID string, forUpdate bool) (*RefundCase, error) {
	query := `SELECT case_id, refund_id, parent_case_id, kind, order_no, source, amount_cent, state, version,
		admission_result, commitment_state, payment_no, command_id
		FROM refund_cases WHERE case_id = ?`
	if forUpdate {
		query += " FOR UPDATE"
	}
	var c RefundCase
	if err := q.QueryRowContext(ctx, query, caseID).Scan(&c.CaseID, &c.RefundID, &c.ParentCaseID, &c.Kind, &c.OrderNo,
		&c.Source, &c.AmountCent, &c.State, &c.Version, &c.AdmissionResult, &c.CommitmentState,
		&c.PaymentNo, &c.CommandID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.NotFound("refund case not found")
		}
		return nil, apperr.Internal("load refund case", err)
	}
	return &c, nil
}

// AdmissionResult applies the Order admission result. PRE/POST -> ADMITTED;
// REVIEW_REQUIRED -> REVIEW_REQUIRED; the row is version-CAS'd.
func (s *Service) AdmissionResult(ctx context.Context, caseID, result string) (*RefundCase, error) {
	var target string
	switch result {
	case "PRE", "POST":
		target = refundCaseAdmitted
	case "REVIEW_REQUIRED":
		target = refundCaseReviewRequired
	default:
		return nil, apperr.Invalid("admission result must be PRE|POST|REVIEW_REQUIRED")
	}
	return s.applyRefundCaseCommand(ctx, caseID, target, "Admission", func(tx *sql.Tx, c *RefundCase) error {
		_, err := tx.ExecContext(ctx, `UPDATE refund_cases SET admission_result = ?, payment_no = COALESCE(NULLIF(payment_no,''), payment_no)
			WHERE case_id = ?`, result, caseID)
		return err
	})
}

// AutoAdmitRefundCase admits a correction/legacy case without an admission
// decision (admission_result stays NONE).
func (s *Service) AutoAdmitRefundCase(ctx context.Context, caseID string) (*RefundCase, error) {
	return s.applyRefundCaseCommand(ctx, caseID, refundCaseAdmitted, "AutoAdmit", nil)
}

// CreatePaymentCorrectionCase creates and auto-admits a Payment correction
// case (mismatch/dup/cancel) with one item/allocation. It never calls Payment.
func (s *Service) CreatePaymentCorrectionCase(ctx context.Context, orderNo, paymentNo string, amount int64, reason string) (*RefundCase, error) {
	if amount <= 0 || strings.TrimSpace(paymentNo) == "" {
		return nil, apperr.Invalid("payment correction requires payment_no and positive amount")
	}
	id := "pay:" + paymentNo + ":" + reason
	c := &RefundCase{CaseID: id, Kind: refundKindCorrection, OrderNo: orderNo, Source: "payment", AmountCent: amount}
	items := []RefundItem{{ItemID: id + ":item", RefundID: id, AmountCent: amount}}
	allocs := []RefundAllocation{{PaymentNo: paymentNo, AmountCent: amount}}
	submitted, err := s.SubmitRefundCase(ctx, c, items, allocs)
	if err != nil {
		return nil, err
	}
	switch submitted.State {
	case refundCaseAdmitted, refundCaseExecuting, refundCaseSucceeded, refundCaseFailed, refundCaseUnknown:
		return submitted, nil
	}
	return s.AutoAdmitRefundCase(ctx, id)
}

// CreateLegacyRefundCase creates a LEGACY case before its payment_no is
// resolved; it cannot execute until ResolveLegacyPayment fills allocations.
func (s *Service) CreateLegacyRefundCase(ctx context.Context, orderNo, refundID string, amount int64) (*RefundCase, error) {
	if amount <= 0 || strings.TrimSpace(refundID) == "" {
		return nil, apperr.Invalid("legacy refund requires refund_id and positive amount")
	}
	c := &RefundCase{CaseID: refundID, Kind: refundKindLegacy, OrderNo: orderNo, Source: "legacy_expired", AmountCent: amount}
	return s.SubmitRefundCase(ctx, c, nil, nil)
}

// ResolveLegacyPayment attaches the resolved payment and allocations, then
// auto-admits the legacy case. It is idempotent by case_id.
func (s *Service) ResolveLegacyRefundPayment(ctx context.Context, caseID, paymentNo string, allocations []RefundAllocation) (*RefundCase, error) {
	if strings.TrimSpace(paymentNo) == "" || len(allocations) == 0 {
		return nil, apperr.Invalid("payment_no and allocations are required")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, apperr.Internal("begin legacy resolve", err)
	}
	defer func() { _ = tx.Rollback() }()
	c, err := loadRefundCaseTx(ctx, tx, caseID, true)
	if err != nil {
		return nil, err
	}
	if c.Kind != refundKindLegacy {
		return nil, apperr.Conflict("REFUND_CASE_KIND: not a legacy case")
	}
	if c.State == refundCaseAdmitted {
		return c, tx.Commit()
	}
	if c.State != refundCaseRequested {
		return nil, apperr.Conflict("REFUND_CASE_STATE: legacy case cannot be resolved from " + c.State)
	}
	var sum int64
	for _, a := range allocations {
		if a.AmountCent <= 0 || strings.TrimSpace(a.PaymentNo) == "" {
			return nil, apperr.Invalid("invalid legacy allocation")
		}
		sum += a.AmountCent
		if _, err := tx.ExecContext(ctx, `INSERT INTO refund_allocations
			(case_id, payment_no, amount_cent, state) VALUES (?,?,?,?)`,
			caseID, a.PaymentNo, a.AmountCent, "PLANNED"); err != nil {
			return nil, apperr.Internal("insert legacy allocation", err)
		}
	}
	if sum != c.AmountCent {
		return nil, apperr.Invalid("legacy allocations must sum to the case amount")
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO refund_items
		(item_id, case_id, refund_id, group_no, amount_cent, state) VALUES (?,?,?,'',?,?)`,
		caseID+":item", caseID, caseID, c.AmountCent, "PLANNED"); err != nil {
		return nil, apperr.Internal("insert legacy item", err)
	}
	c.PaymentNo = paymentNo
	if err := c.Transition(refundCaseAdmitted, "AutoAdmit"); err != nil {
		return nil, apperr.Conflict(err.Error())
	}
	if _, err := tx.ExecContext(ctx, `UPDATE refund_cases SET state = ?, payment_no = ?, version = ?, updated_at = NOW(3)
		WHERE case_id = ? AND version = ?`, c.State, paymentNo, c.Version, caseID, c.Version-1); err != nil {
		return nil, apperr.Internal("update legacy case", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, apperr.Internal("commit legacy resolve", err)
	}
	return c, nil
}

// refundCaseAdmissionResult maps Order's long admission results onto the case
// contract (PRE/POST/REVIEW_REQUIRED). Without this, a real AdmitRefund reply
// (PRE_SHIP_REVOKED/POST_SHIP_ALLOWED) would never transition the case.
func refundCaseAdmissionResult(result string) string {
	switch result {
	case refundResultPre:
		return "PRE"
	case refundResultPost:
		return "POST"
	case refundReviewRequired:
		return "REVIEW_REQUIRED"
	default:
		return result
	}
}

// bindRefundCaseAdmissionTx materializes the admission result onto the case by
// refund_id. It is called inside the admission transaction; the authority is
// order_refund_admissions.
func bindRefundCaseAdmissionTx(ctx context.Context, tx *sql.Tx, refundID, result string) error {
	if strings.TrimSpace(refundID) == "" {
		return nil
	}
	mapped := refundCaseAdmissionResult(result)
	target := ""
	switch mapped {
	case "PRE", "POST":
		target = refundCaseAdmitted
	case refundReviewRequired:
		target = refundCaseReviewRequired
	}
	if target != "" {
		if _, err := tx.ExecContext(ctx, `UPDATE refund_cases
			SET state = ?, version = version + 1, updated_at = NOW(3)
			WHERE refund_id = ? AND state = ?`, target, refundID, refundCaseRequested); err != nil {
			return apperr.Internal("bind refund case state", err)
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE refund_cases
		SET admission_result = ?, updated_at = NOW(3) WHERE refund_id = ?`, mapped, refundID); err != nil {
		return apperr.Internal("bind refund case admission", err)
	}
	return nil
}

func (s *Service) CancelRefundCase(ctx context.Context, caseID string) (*RefundCase, error) {
	return s.applyRefundCaseCommand(ctx, caseID, refundCaseCancelled, "Cancel", nil)
}

func (s *Service) RearmRefundCase(ctx context.Context, caseID string) (*RefundCase, error) {
	return s.applyRefundCaseCommand(ctx, caseID, refundCasePendingAdmission, "Rearm", nil)
}

func (s *Service) AbandonRefundCase(ctx context.Context, caseID string) (*RefundCase, error) {
	return s.applyRefundCaseCommand(ctx, caseID, refundCaseFailed, "Abandon", nil)
}

func (s *Service) OpenTCCBatchCase(ctx context.Context, caseID string) (*RefundCase, error) {
	return s.applyRefundCaseCommand(ctx, caseID, refundCaseOpen, "Open", nil)
}

func (s *Service) ConfirmZeroRefundCase(ctx context.Context, caseID string) (*RefundCase, error) {
	return s.applyRefundCaseCommand(ctx, caseID, refundCaseDoneZero, "ConfirmZero", func(tx *sql.Tx, c *RefundCase) error {
		if c.AmountCent != 0 {
			return apperr.Conflict("REFUND_CASE_NOT_ZERO: only zero-amount cases can be DONE_ZERO")
		}
		return nil
	})
}

func (s *Service) applyRefundCaseCommand(ctx context.Context, caseID, target, command string,
	extra func(*sql.Tx, *RefundCase) error) (*RefundCase, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, apperr.Internal("begin refund case command", err)
	}
	defer func() { _ = tx.Rollback() }()
	c, err := loadRefundCaseTx(ctx, tx, caseID, true)
	if err != nil {
		return nil, err
	}
	if err := c.Transition(target, command); err != nil {
		return nil, apperr.Conflict(err.Error())
	}
	if extra != nil {
		if err := extra(tx, c); err != nil {
			return nil, err
		}
	}
	res, err := tx.ExecContext(ctx, `UPDATE refund_cases SET state = ?, version = ?, updated_at = NOW(3)
		WHERE case_id = ? AND version = ?`, c.State, c.Version, caseID, c.Version-1)
	if err != nil {
		return nil, apperr.Internal("update refund case", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return nil, apperr.Conflict("REFUND_CASE_CAS: concurrent update")
	}
	if err := tx.Commit(); err != nil {
		return nil, apperr.Internal("commit refund case command", err)
	}
	return c, nil
}
