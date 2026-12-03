package order

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
)

const (
	reviewCmdDraft          = "DRAFT"
	reviewCmdApproved       = "APPROVED"
	reviewCmdSecondApproved = "SECOND_APPROVED"
	reviewCmdExecuting      = "EXECUTING"
	reviewCmdExecuted       = "EXECUTED"
	reviewCmdRevoked        = "REVOKED"
	reviewCmdExpired        = "EXPIRED"
)

type RefundReviewCommand struct {
	CommandID        string
	CaseID           string
	Action           string
	AmountCent       int64
	State            string
	OperatorID       int64
	AuthorizerID     int64
	ReviewerID       int64
	Ticket           string
	OwnerApprovalRef string
	EvidenceRef      string
	ReasonCode       string
	ExpiresAt        time.Time
	Version          int64
}

// CreateReviewCommand validates and stores a DRAFT review command.
func (s *Service) CreateRefundReviewCommand(ctx context.Context, cmd *RefundReviewCommand) error {
	if cmd == nil || strings.TrimSpace(cmd.CommandID) == "" || strings.TrimSpace(cmd.CaseID) == "" {
		return apperr.Invalid("command_id and case_id are required")
	}
	if cmd.Action != "REARM" && cmd.Action != "ABANDON" && cmd.Action != "RELEASE" {
		return apperr.Invalid("action must be REARM|ABANDON|RELEASE")
	}
	if cmd.OperatorID <= 0 || cmd.AmountCent < 0 || !strings.HasPrefix(cmd.Ticket, "RVW:") {
		return apperr.Invalid("operator, non-negative amount and RVW ticket are required")
	}
	if cmd.Action == "ABANDON" && strings.TrimSpace(cmd.OwnerApprovalRef) == "" {
		return apperr.Invalid("owner_approval_ref is required for ABANDON")
	}
	if cmd.ExpiresAt.IsZero() || !cmd.ExpiresAt.After(s.now()) || cmd.ExpiresAt.Sub(s.now()) > 24*time.Hour {
		return apperr.Invalid("expires_at must be within 24h and in the future")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return apperr.Internal("begin review command", err)
	}
	defer func() { _ = tx.Rollback() }()
	c, err := loadRefundCaseTx(ctx, tx, cmd.CaseID, true)
	if err != nil {
		return err
	}
	if c.State != refundCaseReviewRequired {
		return apperr.Conflict("REFUND_CASE_STATE: review command requires REVIEW_REQUIRED")
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO refund_review_commands
		(command_id, case_id, action, amount_cent, state, operator_id, ticket,
		 owner_approval_ref, evidence_ref, reason_code, expires_at, version)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,1)`,
		cmd.CommandID, cmd.CaseID, cmd.Action, cmd.AmountCent, reviewCmdDraft, cmd.OperatorID,
		cmd.Ticket, cmd.OwnerApprovalRef, cmd.EvidenceRef, cmd.ReasonCode, cmd.ExpiresAt.UTC()); err != nil {
		if isDuplicateKey(err) {
			return apperr.Conflict("REFUND_REVIEW_DUPLICATE: command_id exists")
		}
		return apperr.Internal("insert review command", err)
	}
	return tx.Commit()
}

func (s *Service) approveReviewCommand(ctx context.Context, commandID string, userID int64, second bool) error {
	if userID <= 0 {
		return apperr.Invalid("approver is required")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return apperr.Internal("begin review approval", err)
	}
	defer func() { _ = tx.Rollback() }()
	var state string
	var amount int64
	var authorizer int64
	var expires time.Time
	if err := tx.QueryRowContext(ctx, `SELECT state, amount_cent, authorizer_id, expires_at
		FROM refund_review_commands WHERE command_id = ? FOR UPDATE`, commandID).
		Scan(&state, &amount, &authorizer, &expires); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperr.NotFound("review command not found")
		}
		return apperr.Internal("load review command", err)
	}
	if !expires.After(s.now()) {
		return apperr.Conflict("REFUND_REVIEW_EXPIRED: command expired")
	}
	if !second {
		if state != reviewCmdDraft {
			return apperr.Conflict("REFUND_REVIEW_STATE: authorizer requires DRAFT")
		}
		if _, err := tx.ExecContext(ctx, `UPDATE refund_review_commands
			SET state = ?, authorizer_id = ?, authorized_at = NOW(3), version = version + 1, updated_at = NOW(3)
			WHERE command_id = ? AND state = ?`, reviewCmdApproved, userID, commandID, reviewCmdDraft); err != nil {
			return apperr.Internal("approve review command", err)
		}
	} else {
		if state != reviewCmdApproved {
			return apperr.Conflict("REFUND_REVIEW_STATE: reviewer requires APPROVED")
		}
		if amount < 100000 {
			return apperr.Invalid("second review is only required/allowed for amount >= 100000")
		}
		if authorizer == userID {
			return apperr.Conflict("REFUND_REVIEW_SEPARATION: reviewer must differ from authorizer")
		}
		if _, err := tx.ExecContext(ctx, `UPDATE refund_review_commands
			SET state = ?, reviewer_id = ?, reviewed_at = NOW(3), version = version + 1, updated_at = NOW(3)
			WHERE command_id = ? AND state = ?`, reviewCmdSecondApproved, userID, commandID, reviewCmdApproved); err != nil {
			return apperr.Internal("second review command", err)
		}
	}
	return tx.Commit()
}

func (s *Service) ApproveRefundReviewCommand(ctx context.Context, commandID string, userID int64) error {
	return s.approveReviewCommand(ctx, commandID, userID, false)
}

func (s *Service) SecondApproveRefundReviewCommand(ctx context.Context, commandID string, userID int64) error {
	return s.approveReviewCommand(ctx, commandID, userID, true)
}

// ExecuteReviewCommand applies the approved command to the case in one tx.
func (s *Service) ExecuteRefundReviewCommand(ctx context.Context, commandID string, operatorID int64) (*RefundCase, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, apperr.Internal("begin review execute", err)
	}
	defer func() { _ = tx.Rollback() }()
	var cmd RefundReviewCommand
	var authorizer, reviewer int64
	if err := tx.QueryRowContext(ctx, `SELECT command_id, case_id, action, amount_cent, state, operator_id,
		authorizer_id, reviewer_id, expires_at, version FROM refund_review_commands
		WHERE command_id = ? FOR UPDATE`, commandID).Scan(&cmd.CommandID, &cmd.CaseID, &cmd.Action,
		&cmd.AmountCent, &cmd.State, &cmd.OperatorID, &authorizer, &reviewer, &cmd.ExpiresAt, &cmd.Version); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.NotFound("review command not found")
		}
		return nil, apperr.Internal("load review command", err)
	}
	if cmd.State != reviewCmdApproved && cmd.State != reviewCmdSecondApproved {
		return nil, apperr.Conflict("REFUND_REVIEW_STATE: command is not approved")
	}
	if cmd.AmountCent >= 100000 && cmd.State != reviewCmdSecondApproved {
		return nil, apperr.Conflict("REFUND_REVIEW_APPROVAL: amount >= 100000 requires SECOND_APPROVED")
	}
	if reviewer != 0 && reviewer == authorizer {
		return nil, apperr.Conflict("REFUND_REVIEW_SEPARATION: reviewer equals authorizer")
	}
	if !cmd.ExpiresAt.After(s.now()) {
		return nil, apperr.Conflict("REFUND_REVIEW_EXPIRED: command expired")
	}
	if cmd.Action == "RELEASE" {
		return nil, apperr.Conflict("REFUND_RELEASE_NOT_IMPLEMENTED: release uses commitment path")
	}
	c, err := loadRefundCaseTx(ctx, tx, cmd.CaseID, true)
	if err != nil {
		return nil, err
	}
	var target, command string
	switch cmd.Action {
	case "REARM":
		target, command = refundCasePendingAdmission, "Rearm"
	case "ABANDON":
		target, command = refundCaseFailed, "Abandon"
	default:
		return nil, apperr.Invalid("unsupported action")
	}
	if err := c.Transition(target, command); err != nil {
		return nil, apperr.Conflict(err.Error())
	}
	if _, err := tx.ExecContext(ctx, `UPDATE refund_cases SET state = ?, version = ?, updated_at = NOW(3)
		WHERE case_id = ? AND version = ?`, c.State, c.Version, c.CaseID, c.Version-1); err != nil {
		return nil, apperr.Internal("update review case", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE refund_review_commands
		SET state = ?, used_at = NOW(3), version = version + 1, updated_at = NOW(3)
		WHERE command_id = ? AND state IN (?,?)`,
		reviewCmdExecuted, commandID, reviewCmdApproved, reviewCmdSecondApproved); err != nil {
		return nil, apperr.Internal("complete review command", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, apperr.Internal("commit review execute", err)
	}
	return c, nil
}

// ClaimRefundCase records owner/ticket for the review queue.
func (s *Service) ClaimRefundCase(ctx context.Context, caseID string, ownerID int64, ticket string) error {
	if ownerID <= 0 || !strings.HasPrefix(ticket, "RVW:") {
		return apperr.Invalid("owner and RVW ticket are required")
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO refund_case_claims
		(case_id, owner_id, ticket, claimed_at, version) VALUES (?,?,?,NOW(3),1)
		ON DUPLICATE KEY UPDATE owner_id = VALUES(owner_id), ticket = VALUES(ticket),
		claimed_at = NOW(3), version = version + 1`, caseID, ownerID, ticket)
	if err != nil {
		return apperr.Internal("claim refund case", err)
	}
	return nil
}
