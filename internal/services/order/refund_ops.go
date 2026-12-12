package order

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
)

// Refund-ops authorization lifecycle (ADR-0015). The tool is the only writer;
// actions are executed by admin RPCs, never by automatic paths.
const (
	refundOpsActionClaim   = "CLAIM"
	refundOpsActionRearm   = "REARM"
	refundOpsActionAbandon = "ABANDON"
	refundOpsActionRelease = "RELEASE"
	refundOpsActionReplay  = "REPLAY"

	refundOpsDraft          = "DRAFT"
	refundOpsApproved       = "APPROVED"
	refundOpsSecondApproved = "SECOND_APPROVED"
	refundOpsExecuting      = "EXECUTING"
	refundOpsExecuted       = "EXECUTED"
	refundOpsRevoked        = "REVOKED"
	refundOpsExpired        = "EXPIRED"
	refundOpsUnknown        = "UNKNOWN"

	refundOpsReviewThreshold = 100000
)

// RefundOpsAuthorization is the D-24 authorization row. It is append-only
// except for state/timestamps/version.
type RefundOpsAuthorization struct {
	AuthorizationID  string
	OpID             string
	Action           string
	RefundID         string
	OrderNo          string
	GroupNo          string
	AfterSaleNo      string
	BatchID          string
	AmountCent       int64
	State            string
	OperatorID       int64
	ReasonCode       string
	EvidenceRef      string
	Ticket           string
	OwnerApprovalRef string
	AuthorizedAt     sql.NullTime
	ReviewedAt       sql.NullTime
	ExpiresAt        time.Time
	RevokedAt        sql.NullTime
	UsedAt           sql.NullTime
	Version          int64
}

// createRefundOpsAuthorization validates and stores a DRAFT authorization.
func (s *Service) createRefundOpsAuthorization(ctx context.Context, a *RefundOpsAuthorization) error {
	if err := validateRefundOpsAuthorization(a, s.now()); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO refund_ops_authorizations
		(authorization_id, op_id, action, refund_id, order_no, group_no, after_sale_no, batch_id,
		 amount_cent, state, operator_id, reason_code, evidence_ref, ticket, owner_approval_ref,
		 expires_at, version, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,1,NOW(3),NOW(3))`,
		a.AuthorizationID, a.OpID, a.Action, a.RefundID, a.OrderNo, a.GroupNo, a.AfterSaleNo, a.BatchID,
		a.AmountCent, refundOpsDraft, a.OperatorID, a.ReasonCode, a.EvidenceRef, a.Ticket, a.OwnerApprovalRef,
		a.ExpiresAt.UTC())
	if err != nil {
		if isDuplicateKey(err) {
			return apperr.Conflict("REFUND_OPS_DUPLICATE: authorization_id or op_id already exists")
		}
		return apperr.Internal("create refund ops authorization", err)
	}
	return nil
}

func validateRefundOpsAuthorization(a *RefundOpsAuthorization, now time.Time) error {
	switch a.Action {
	case refundOpsActionClaim, refundOpsActionRearm, refundOpsActionAbandon, refundOpsActionRelease, refundOpsActionReplay:
	default:
		return apperr.Invalid("action must be CLAIM|REARM|ABANDON|RELEASE|REPLAY")
	}
	if strings.TrimSpace(a.AuthorizationID) == "" || strings.TrimSpace(a.OpID) == "" {
		return apperr.Invalid("authorization_id and op_id are required")
	}
	if strings.TrimSpace(a.RefundID) == "" || strings.TrimSpace(a.OrderNo) == "" {
		return apperr.Invalid("refund_id and order_no are required")
	}
	if strings.TrimSpace(a.ReasonCode) == "" {
		return apperr.Invalid("reason_code is required")
	}
	if strings.TrimSpace(a.EvidenceRef) == "" {
		return apperr.Invalid("evidence_ref is required")
	}
	if a.Action == refundOpsActionRearm && !strings.HasPrefix(strings.TrimSpace(a.EvidenceRef), "S6:") {
		return apperr.Invalid("re-arm evidence_ref must be an S6 reference")
	}
	if a.Action == refundOpsActionReplay && (strings.HasPrefix(a.RefundID, "tcc:") || strings.HasPrefix(a.RefundID, "legacy:") || strings.TrimSpace(a.BatchID) != "") {
		return apperr.Invalid("REPLAY supports ordinary after_sale_no only")
	}
	if a.AmountCent <= 0 {
		return apperr.Invalid("amount_cent must be positive")
	}
	if !strings.HasPrefix(a.Ticket, "RVW:") {
		return apperr.Invalid("ticket must be RVW:<refund_id>")
	}
	if a.Action == refundOpsActionAbandon && strings.TrimSpace(a.OwnerApprovalRef) == "" {
		return apperr.Invalid("owner_approval_ref is required for ABANDON")
	}
	if !a.ExpiresAt.After(now) {
		return apperr.Invalid("authorization expiry must be in the future")
	}
	if a.ExpiresAt.Sub(now) > 24*time.Hour {
		return apperr.Invalid("authorization expiry must be within 24h")
	}
	return nil
}

// approveRefundOpsAuthorization performs the two independent approval steps.
// authorizer: DRAFT->APPROVED; reviewer: APPROVED->SECOND_APPROVED and only for
// amount >= 100000 cent. A single caller cannot skip the second step.
func (s *Service) approveRefundOpsAuthorization(ctx context.Context, authorizationID, role string, userID int64, tokenID string) error {
	if strings.TrimSpace(authorizationID) == "" || strings.TrimSpace(tokenID) == "" {
		return apperr.Invalid("authorization_id and token_id are required")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return apperr.Internal("begin refund ops approval", err)
	}
	defer func() { _ = tx.Rollback() }()

	var state, action string
	var amount int64
	var opID string
	if err := tx.QueryRowContext(ctx, `SELECT state, action, amount_cent, op_id
		FROM refund_ops_authorizations WHERE authorization_id = ? FOR UPDATE`, authorizationID).
		Scan(&state, &action, &amount, &opID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperr.NotFound("refund ops authorization not found")
		}
		return apperr.Internal("load refund ops authorization", err)
	}
	now := s.now().UTC()
	switch role {
	case "authorizer":
		if state != refundOpsDraft {
			return apperr.Conflict("REFUND_OPS_STATE: authorizer requires DRAFT")
		}
		if _, err := tx.ExecContext(ctx, `UPDATE refund_ops_authorizations
			SET state = ?, authorized_at = ?, version = version + 1, updated_at = NOW(3)
			WHERE authorization_id = ? AND state = ?`, refundOpsApproved, now, authorizationID, refundOpsDraft); err != nil {
			return apperr.Internal("approve refund ops authorization", err)
		}
	case "reviewer":
		if state != refundOpsApproved {
			return apperr.Conflict("REFUND_OPS_STATE: reviewer requires APPROVED")
		}
		if amount < refundOpsReviewThreshold {
			return apperr.Invalid("second review is only required/allowed for amount >= 100000")
		}
		if _, err := tx.ExecContext(ctx, `UPDATE refund_ops_authorizations
			SET state = ?, reviewed_at = ?, version = version + 1, updated_at = NOW(3)
			WHERE authorization_id = ? AND state = ?`, refundOpsSecondApproved, now, authorizationID, refundOpsApproved); err != nil {
			return apperr.Internal("review refund ops authorization", err)
		}
	default:
		return apperr.Invalid("role must be authorizer|reviewer")
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO refund_ops_approvals
		(authorization_id, role, user_id, token_id, approved_at) VALUES (?,?,?,?,?)`,
		authorizationID, role, userID, tokenID, now); err != nil {
		if isDuplicateKey(err) {
			return apperr.Conflict("REFUND_OPS_APPROVED: role already approved")
		}
		return apperr.Internal("record refund ops approval", err)
	}
	if err := tx.Commit(); err != nil {
		return apperr.Internal("commit refund ops approval", err)
	}
	return nil
}

// claimRefundReview records owner/ticket without changing business state.
func (s *Service) claimRefundReview(ctx context.Context, refundID string, ownerID int64, ticket string) error {
	if strings.TrimSpace(refundID) == "" || ownerID <= 0 || !strings.HasPrefix(ticket, "RVW:") {
		return apperr.Invalid("refund_id, owner and RVW ticket are required")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return apperr.Internal("begin refund review claim", err)
	}
	defer func() { _ = tx.Rollback() }()
	var version int64
	err = tx.QueryRowContext(ctx, `SELECT version FROM refund_review_claims WHERE refund_id = ? FOR UPDATE`, refundID).Scan(&version)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if _, err := tx.ExecContext(ctx, `INSERT INTO refund_review_claims
			(refund_id, owner_id, ticket, claimed_at, version) VALUES (?,?,?,NOW(3),1)`,
			refundID, ownerID, ticket); err != nil {
			return apperr.Internal("insert refund review claim", err)
		}
	case err != nil:
		return apperr.Internal("load refund review claim", err)
	default:
		if _, err := tx.ExecContext(ctx, `UPDATE refund_review_claims
			SET owner_id = ?, ticket = ?, claimed_at = NOW(3), version = version + 1
			WHERE refund_id = ? AND version = ?`, ownerID, ticket, refundID, version); err != nil {
			return apperr.Internal("update refund review claim", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return apperr.Internal("commit refund review claim", err)
	}
	return nil
}

// RefundOpsQueueItem is the read-only review queue row.
type RefundOpsQueueItem struct {
	RefundID   string
	OrderNo    string
	GroupNo    string
	AmountCent int64
	Result     string
	State      string
	Version    int64
	OwnerID    int64
	Ticket     string
	ClaimedAt  sql.NullTime
}

func (s *Service) refundOpsQueue(ctx context.Context, limit int) ([]RefundOpsQueueItem, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	rows, err := s.db.QueryContext(ctx, `SELECT a.refund_id, a.order_no, a.group_no, a.amount_cent,
		a.result, a.state, a.version, COALESCE(c.owner_id, 0), COALESCE(c.ticket, ''), c.claimed_at
		FROM order_refund_admissions a
		LEFT JOIN refund_review_claims c ON c.refund_id = a.refund_id
		WHERE a.result = 'REVIEW_REQUIRED' AND a.state = 'PENDING_REMOTE'
		ORDER BY a.updated_at ASC LIMIT ?`, limit)
	if err != nil {
		return nil, apperr.Internal("query refund review queue", err)
	}
	defer func() { _ = rows.Close() }()
	var out []RefundOpsQueueItem
	for rows.Next() {
		var it RefundOpsQueueItem
		if err := rows.Scan(&it.RefundID, &it.OrderNo, &it.GroupNo, &it.AmountCent, &it.Result, &it.State,
			&it.Version, &it.OwnerID, &it.Ticket, &it.ClaimedAt); err != nil {
			return nil, apperr.Internal("scan refund review queue", err)
		}
		out = append(out, it)
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal("iterate refund review queue", err)
	}
	return out, nil
}

// consumeRefundOpsAuthorization atomically moves an approved authorization to
// EXECUTING. The action RPC must call it inside the business transaction.
func consumeRefundOpsAuthorization(ctx context.Context, tx *sql.Tx, authorizationID string, now time.Time) error {
	var state string
	var amount int64
	var expires time.Time
	if err := tx.QueryRowContext(ctx, `SELECT state, amount_cent, expires_at FROM refund_ops_authorizations
		WHERE authorization_id = ? FOR UPDATE`, authorizationID).Scan(&state, &amount, &expires); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperr.NotFound("refund ops authorization not found")
		}
		return apperr.Internal("load refund ops authorization", err)
	}
	if state != refundOpsApproved && state != refundOpsSecondApproved {
		return apperr.Conflict("REFUND_OPS_STATE: authorization is not approved")
	}
	if amount >= refundOpsReviewThreshold && state != refundOpsSecondApproved {
		return apperr.Conflict("REFUND_OPS_APPROVAL: amount >= 100000 requires SECOND_APPROVED")
	}
	if !expires.After(now) {
		return apperr.Conflict("REFUND_OPS_EXPIRED: authorization expired")
	}
	if _, err := tx.ExecContext(ctx, `UPDATE refund_ops_authorizations
		SET state = ?, used_at = ?, version = version + 1, updated_at = NOW(3)
		WHERE authorization_id = ? AND state IN (?,?) AND used_at IS NULL`,
		refundOpsExecuting, now, authorizationID, refundOpsApproved, refundOpsSecondApproved); err != nil {
		return apperr.Internal("consume refund ops authorization", err)
	}
	return nil
}

func validateRefundOpsExecution(a *RefundOpsAuthorization) error {
	if a.State != refundOpsApproved && a.State != refundOpsSecondApproved {
		return fmt.Errorf("authorization state %s cannot execute", a.State)
	}
	if a.AmountCent >= refundOpsReviewThreshold && a.State != refundOpsSecondApproved {
		return fmt.Errorf("amount >= 100000 requires SECOND_APPROVED")
	}
	return nil
}
