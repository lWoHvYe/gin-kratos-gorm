package order

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// refundOpsApproval is one D-24 approval record. Release needs the approver
// identities and timestamps, not just the authorization state, because the
// commitment release row is the AC-62 audit record.
type refundOpsApproval struct {
	Role       string
	UserID     int64
	ApprovedAt time.Time
}

func loadRefundOpsApprovals(ctx context.Context, q querier, authorizationID string, forUpdate bool) ([]refundOpsApproval, error) {
	query := `SELECT role, user_id, approved_at FROM refund_ops_approvals WHERE authorization_id = ?`
	if forUpdate {
		query += " FOR UPDATE"
	}
	rows, err := q.QueryContext(ctx, query, authorizationID)
	if err != nil {
		return nil, apperr.Internal("load refund ops approvals", err)
	}
	defer func() { _ = rows.Close() }()
	var out []refundOpsApproval
	for rows.Next() {
		var approval refundOpsApproval
		if err := rows.Scan(&approval.Role, &approval.UserID, &approval.ApprovedAt); err != nil {
			return nil, apperr.Internal("scan refund ops approval", err)
		}
		out = append(out, approval)
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal("iterate refund ops approvals", err)
	}
	return out, nil
}

// buildRefundCommitmentReleaseRequest maps the refund-ops authorization and its
// D-24 approvals onto the AC-62 release request. It validates the complete
// authorization before any authorization row is consumed; a missing approval is
// a conflict, never an implicit operator identity.
func buildRefundCommitmentReleaseRequest(a *RefundOpsAuthorization, approvals []refundOpsApproval, actor RefundOpsClaims, now time.Time) (RefundCommitmentReleaseRequest, error) {
	var req RefundCommitmentReleaseRequest
	if a == nil {
		return req, apperr.Conflict("REFUND_OPS_APPROVAL: authorization is missing")
	}
	var authorizer, reviewer *refundOpsApproval
	for i := range approvals {
		approval := &approvals[i]
		switch approval.Role {
		case "authorizer":
			authorizer = approval
		case "reviewer":
			reviewer = approval
		}
	}
	if authorizer == nil {
		return req, apperr.Conflict("REFUND_OPS_APPROVAL: authorizer approval is missing")
	}
	req = RefundCommitmentReleaseRequest{
		ReleaseID:       strings.TrimSpace(a.AuthorizationID),
		RefundID:        strings.TrimSpace(a.RefundID),
		OrderNo:         strings.TrimSpace(a.OrderNo),
		GroupNo:         strings.TrimSpace(a.GroupNo),
		AmountCent:      a.AmountCent,
		AuthorizationID: strings.TrimSpace(a.AuthorizationID),
		Operator:        strconv.FormatInt(actor.UserID, 10),
		AuthorizedBy:    strconv.FormatInt(authorizer.UserID, 10),
		ReasonCode:      strings.ToUpper(strings.TrimSpace(a.ReasonCode)),
		EvidenceRef:     strings.TrimSpace(a.EvidenceRef),
		AuthorizedAt:    authorizer.ApprovedAt,
		ExpiresAt:       a.ExpiresAt,
	}
	if actor.UserID == authorizer.UserID {
		return req, apperr.Conflict("REFUND_OPS_APPROVAL: operator must differ from authorizer")
	}
	if a.AmountCent >= refundOpsReviewThreshold {
		if reviewer == nil {
			return req, apperr.Conflict("REFUND_OPS_APPROVAL: amount >= 100000 requires a second reviewer")
		}
		if actor.UserID == reviewer.UserID {
			return req, apperr.Conflict("REFUND_OPS_APPROVAL: operator must differ from reviewer")
		}
		req.ReviewedBy = strconv.FormatInt(reviewer.UserID, 10)
		req.ReviewedAt = reviewer.ApprovedAt
	}
	if err := validateReleaseAuthorization(req, now); err != nil {
		return req, err
	}
	return req, nil
}

// executeRefundOpsRelease is the ADR-0015 §11.2 RELEASE branch: the
// authorization consumption, the RESERVED->RELEASED commitment transition, the
// release audit row, the RELEASE action and the final EXECUTED state all commit
// in one Order transaction. Any failure rolls the whole authorization back.
func (s *Service) executeRefundOpsRelease(ctx context.Context, pre *RefundOpsAuthorization, actor RefundOpsClaims) (string, int64, error) {
	if pre == nil || pre.Action != refundOpsActionRelease {
		return "", 0, apperr.Conflict("REFUND_OPS_ACTION: RELEASE authorization is required")
	}
	if pre.UsedAt.Valid {
		return "", 0, apperr.Conflict("REFUND_OPS_USED: authorization was already consumed")
	}
	if pre.State != refundOpsApproved && pre.State != refundOpsSecondApproved {
		return "", 0, apperr.Conflict("REFUND_OPS_STATE: authorization is not approved")
	}
	if pre.AmountCent >= refundOpsReviewThreshold && pre.State != refundOpsSecondApproved {
		return "", 0, apperr.Conflict("REFUND_OPS_APPROVAL: amount >= 100000 requires SECOND_APPROVED")
	}
	now := s.now().UTC()
	if !pre.ExpiresAt.After(now) {
		return "", 0, apperr.Conflict("REFUND_OPS_EXPIRED: authorization expired")
	}
	approvals, err := loadRefundOpsApprovals(ctx, s.db, pre.AuthorizationID, false)
	if err != nil {
		return "", 0, err
	}
	if _, err := buildRefundCommitmentReleaseRequest(pre, approvals, actor, now); err != nil {
		return "", 0, err
	}
	ordinary, reason, perr := s.precheckRefundOpsRelease(ctx, pre)
	if perr != nil {
		return "", 0, apperr.Unavailable("refund-ops release precheck", perr)
	}
	if reason != "" {
		return "", 0, apperr.Conflict("REFUND_OPS_PRECHECK: " + reason)
	}
	// AC-62: the Payment refund fact is authoritative. Converge a RESERVED
	// commitment to SETTLED and refuse the release before consuming the auth.
	if settled, err := s.settleCommitmentFromPayment(ctx, pre.RefundID, false); err != nil {
		return "", 0, err
	} else if settled {
		return "", 0, apperr.Conflict("REFUND_COMMITMENT_CONFLICT: commitment was settled from the Payment refund fact")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", 0, apperr.Internal("begin refund ops release", err)
	}
	defer func() { _ = tx.Rollback() }()

	a, err := loadRefundOpsAuthorizationTx(ctx, tx, pre.AuthorizationID)
	if err != nil {
		return "", 0, err
	}
	if a.Action != refundOpsActionRelease {
		return "", 0, apperr.Conflict("REFUND_OPS_ACTION: RELEASE authorization is required")
	}
	if a.UsedAt.Valid {
		return "", 0, apperr.Conflict("REFUND_OPS_USED: authorization was already consumed")
	}
	if a.State != refundOpsApproved && a.State != refundOpsSecondApproved {
		return "", 0, apperr.Conflict("REFUND_OPS_STATE: authorization is not approved")
	}
	if a.AmountCent >= refundOpsReviewThreshold && a.State != refundOpsSecondApproved {
		return "", 0, apperr.Conflict("REFUND_OPS_APPROVAL: amount >= 100000 requires SECOND_APPROVED")
	}
	txNow := s.now().UTC()
	if !a.ExpiresAt.After(txNow) {
		return "", 0, apperr.Conflict("REFUND_OPS_EXPIRED: authorization expired")
	}
	approvals, err = loadRefundOpsApprovals(ctx, tx, a.AuthorizationID, true)
	if err != nil {
		return "", 0, err
	}
	req, err := buildRefundCommitmentReleaseRequest(a, approvals, actor, txNow)
	if err != nil {
		return "", 0, err
	}
	// The AfterSales task mirror is the AC-62 trigger proof for an ordinary
	// after-sale refund (no Order-side refund_applications row). It was checked
	// above; skip only the DB application-state check that cannot apply.
	req.triggerVerified = ordinary
	res, err := tx.ExecContext(ctx, `UPDATE refund_ops_authorizations
		SET state = ?, used_at = ?, version = version + 1, updated_at = NOW(3)
		WHERE authorization_id = ? AND state IN (?, ?) AND used_at IS NULL`,
		refundOpsExecuting, txNow, a.AuthorizationID, refundOpsApproved, refundOpsSecondApproved)
	if err != nil {
		return "", 0, apperr.Internal("consume refund ops release authorization", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return "", 0, apperr.Conflict("REFUND_OPS_STATE: authorization changed while executing")
	}
	release, err := releaseRefundCommitmentTx(ctx, tx, req)
	if err != nil {
		return "", 0, err
	}
	if release.AlreadyReleased {
		return "", 0, apperr.Conflict("REFUND_OPS_STATE: release was already recorded outside Execute")
	}
	if err := insertRefundOpsActionTx(ctx, tx, &refundOpsActionRow{
		OpID: a.OpID, AuthorizationID: a.AuthorizationID, Action: refundOpsActionRelease,
		Branch: refundOpsBranchRelease, RefundID: a.RefundID,
		BeforeVersion: a.Version, AfterVersion: a.Version + 2,
		BeforeState: a.State, AfterState: refundOpsExecuted,
		OperatorID: actor.UserID, Result: refundOpsResultOK,
		Detail: fmt.Sprintf("commitment RESERVED->RELEASED (version %d)", release.Version),
	}); err != nil {
		return "", 0, err
	}
	res, err = tx.ExecContext(ctx, `UPDATE refund_ops_authorizations
		SET state = ?, version = version + 1, updated_at = NOW(3)
		WHERE authorization_id = ? AND state = ? AND used_at IS NOT NULL`,
		refundOpsExecuted, a.AuthorizationID, refundOpsExecuting)
	if err != nil {
		return "", 0, apperr.Internal("complete refund ops release authorization", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return "", 0, apperr.Conflict("REFUND_OPS_STATE: authorization changed while completing release")
	}
	if err := tx.Commit(); err != nil {
		return "", 0, apperr.Internal("commit refund ops release", err)
	}
	if s.log != nil {
		s.log.InfoContext(ctx, "refund-ops release executed",
			"authorization_id", a.AuthorizationID, "op_id", a.OpID,
			"refund_id", a.RefundID, "release_id", release.ReleaseID,
			"amount_cent", release.AmountCent, "operator_id", actor.UserID)
	}
	return refundOpsExecuted, a.Version + 2, nil
}

// precheckRefundOpsRelease closes the ordinary after-sale gap: when the
// authorization has no batch and the refund has no Order-side
// refund_applications row, validateReleaseTrigger cannot verify the AC-62
// trigger. The AfterSales task mirror is then the only evidence, so it must be
// terminal (FAILED_PERMANENT/REJECTED/CANCELLED) before the authorization is
// consumed. A missing client fails closed for ordinary refunds; TCC/legacy keep
// their refund_applications check inside the release transaction.
func (s *Service) precheckRefundOpsRelease(ctx context.Context, auth *RefundOpsAuthorization) (bool, string, error) {
	var appBatch sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT batch_id FROM refund_applications WHERE refund_id = ?`, auth.RefundID).Scan(&appBatch)
	hasApp := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, "", apperr.Internal("load refund application for release precheck", err)
	}
	authBatch := strings.TrimSpace(auth.BatchID)
	if !(authBatch == "" && !hasApp) {
		if !hasApp {
			return false, "refund application missing for the batch", nil
		}
		if strings.TrimSpace(appBatch.String) != authBatch {
			return false, "authorization batch does not match the application", nil
		}
		return false, "", nil
	}
	if s.refundTasks == nil {
		return true, "AfterSales task client is not configured", nil
	}
	reply, err := s.refundTasks.Precheck(ctx, &pb.RefundTaskPrecheckRequest{RefundId: auth.RefundID})
	if err != nil {
		if apperr.IsCode(err, apperr.CodeNotFound) {
			return true, "refund task not found", nil
		}
		if refundOpsApplyErrorRetryable(err) {
			return true, "", err
		}
		return true, "refund task precheck rejected: " + err.Error(), nil
	}
	if reply == nil {
		return true, "", apperr.Unavailable("refund task precheck returned no reply", nil)
	}
	switch reply.GetStatus() {
	case "FAILED_PERMANENT", "REJECTED", "CANCELLED":
		return true, "", nil
	}
	return true, "refund task is not terminal (" + reply.GetStatus() + ")", nil
}
