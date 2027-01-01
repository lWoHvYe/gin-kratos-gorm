package order

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/refundops"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Durable refund-ops command execution (ADR-0015 §11.2). Execute only consumes
// the authorization and enqueues a command; the worker owns the Order-side CAS
// (ORDER_APPLY, authoritative) and the AfterSales ApplyCommand that follows it.
const (
	refundOpsBranchEnqueue              = "ENQUEUE"
	refundOpsBranchOrderApply           = "ORDER_APPLY"
	refundOpsBranchAfterSalesApply      = "AFTERSALES_APPLY"
	refundOpsBranchAfterSalesApplyRetry = "AFTERSALES_APPLY_RETRY"
	refundOpsBranchRelease              = "RELEASE"
	refundOpsBranchRetry                = "RETRY"
	refundOpsResultOK                   = "OK"
	refundOpsResultUnknown              = "UNKNOWN"
	refundOpsResultRejected             = "REJECTED"
	refundOpsResultSkipped              = "SKIPPED"
	refundOpsCommandPending             = "PENDING"
	refundOpsCommandProcessing          = "PROCESSING"
	refundOpsCommandDone                = "DONE"
	refundOpsCommandFailed              = "FAILED"
	refundOpsCommandLease               = 30 * time.Second
	refundOpsCommandBackoffBase         = 5 * time.Second
	refundOpsCommandBackoffMax          = 5 * time.Minute
	refundOpsCommandDetailWidth         = 1024
	refundOpsCommandDefaultInterval     = time.Second
)

// refundOpsCommandPayload is the immutable Execute snapshot. The worker still
// re-reads the authorization row for its business fields.
type refundOpsCommandPayload struct {
	RefundID    string `json:"refund_id"`
	OrderNo     string `json:"order_no"`
	GroupNo     string `json:"group_no,omitempty"`
	AfterSaleNo string `json:"after_sale_no,omitempty"`
	BatchID     string `json:"batch_id,omitempty"`
	AmountCent  int64  `json:"amount_cent"`
	OperatorID  int64  `json:"operator_id"`
}

type refundOpsCommandRow struct {
	OpID            string
	AuthorizationID string
	Action          string
	Payload         string
	Attempts        int
	LeaseOwner      string
}

// refundOpsApplyReject is a deterministic business rejection: the command must
// fail closed (FAILED/UNKNOWN/REJECTED) and never be retried automatically.
type refundOpsApplyReject struct{ reason string }

func (e *refundOpsApplyReject) Error() string { return e.reason }

// errRefundOpsOrderApplied signals a W2 replay: another transaction already
// committed the ORDER_APPLY action, so this transaction must not write again.
var errRefundOpsOrderApplied = errors.New("refund-ops order apply already recorded")

func refundOpsReject(format string, args ...any) error {
	return &refundOpsApplyReject{reason: fmt.Sprintf(format, args...)}
}

// executeRefundOpsAction consumes an approved REARM/ABANDON authorization and
// enqueues the durable command in one Order transaction. It returns EXECUTING:
// completion is owned by the command worker, not by this call.
func (s *Service) executeRefundOpsAction(ctx context.Context, authorizationID string, actor RefundOpsClaims) (string, int64, error) {
	authorizationID = strings.TrimSpace(authorizationID)
	if authorizationID == "" {
		return "", 0, apperr.Invalid("authorization_id is required")
	}
	// ADR-0015 §11.2: Execute performs a read-only precheck before consuming the
	// authorization, so an unsafe target is a CONFLICT rather than a consumed
	// authorization that the worker later parks in UNKNOWN. RELEASE has no
	// durable command and is applied in one Order transaction below.
	pre, err := s.loadRefundOpsAuthorization(ctx, authorizationID)
	if err != nil {
		return "", 0, err
	}
	switch pre.Action {
	case refundOpsActionRelease:
		// ADR-0015 §11.4: Execute fails closed without the shared secret even
		// though RELEASE does not sign an ApplyCommand token. Payment/Fulfillment
		// clients are not needed: RELEASE has no durable command or shipment
		// precheck.
		if strings.TrimSpace(s.refundOpsSecret) == "" {
			return "", 0, apperr.Unavailable("refund-ops command execution is not configured",
				errors.New("REFUND_OPS_SECRET is not configured"))
		}
		return s.executeRefundOpsRelease(ctx, pre, actor)
	case refundOpsActionRearm, refundOpsActionAbandon, refundOpsActionReplay:
	default:
		return "", 0, apperr.Conflict("REFUND_OPS_ACTION: only REARM|ABANDON|RELEASE|REPLAY are executable")
	}
	if err := s.refundOpsCommandReady(); err != nil {
		return "", 0, apperr.Unavailable("refund-ops command execution is not configured", err)
	}
	if err := s.validateRefundOpsActorSeparation(ctx, pre, actor); err != nil {
		return "", 0, err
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
	if reason, perr := s.validateRefundOpsTarget(ctx, pre); perr != nil {
		return "", 0, apperr.Unavailable("refund-ops target precheck", perr)
	} else if reason != "" {
		return "", 0, apperr.Conflict("REFUND_OPS_TARGET: " + reason)
	}
	if pre.Action == refundOpsActionReplay {
		if s.refundOrchestratorEnabled {
			return "", 0, apperr.Conflict("REFUND_OPS_REPLAY: refund orchestrator is enabled; no safe failure-case driver")
		}
		if reason, perr := s.precheckRefundOpsReplay(ctx, pre); perr != nil {
			return "", 0, apperr.Unavailable("refund-ops replay precheck", perr)
		} else if reason != "" {
			return "", 0, apperr.Conflict("REFUND_OPS_PRECHECK: " + reason)
		}
	} else if reason, perr := s.precheckRefundOpsCommand(ctx, pre); perr != nil {
		return "", 0, apperr.Unavailable("refund-ops precheck", perr)
	} else if reason != "" {
		return "", 0, apperr.Conflict("REFUND_OPS_PRECHECK: " + reason)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", 0, apperr.Internal("begin refund ops execute", err)
	}
	defer func() { _ = tx.Rollback() }()

	a, err := loadRefundOpsAuthorizationTx(ctx, tx, authorizationID)
	if err != nil {
		return "", 0, err
	}
	switch a.Action {
	case refundOpsActionRearm, refundOpsActionAbandon, refundOpsActionReplay:
	default:
		return "", 0, apperr.Conflict("REFUND_OPS_ACTION: only REARM|ABANDON|REPLAY use a durable command")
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
	if !a.ExpiresAt.After(s.now().UTC()) {
		return "", 0, apperr.Conflict("REFUND_OPS_EXPIRED: authorization expired")
	}
	payload, err := json.Marshal(refundOpsCommandPayload{
		RefundID: a.RefundID, OrderNo: a.OrderNo, GroupNo: a.GroupNo,
		AfterSaleNo: a.AfterSaleNo, BatchID: a.BatchID, AmountCent: a.AmountCent,
		OperatorID: a.OperatorID,
	})
	if err != nil {
		return "", 0, apperr.Internal("marshal refund ops command payload", err)
	}
	res, err := tx.ExecContext(ctx, `UPDATE refund_ops_authorizations
		SET state = ?, used_at = ?, version = version + 1, updated_at = NOW(3)
		WHERE authorization_id = ? AND state IN (?, ?) AND used_at IS NULL`,
		refundOpsExecuting, now, authorizationID, refundOpsApproved, refundOpsSecondApproved)
	if err != nil {
		return "", 0, apperr.Internal("consume refund ops authorization", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return "", 0, apperr.Conflict("REFUND_OPS_STATE: authorization changed while executing")
	}
	if err := insertRefundOpsActionTx(ctx, tx, &refundOpsActionRow{
		OpID: a.OpID, AuthorizationID: a.AuthorizationID, Action: a.Action,
		Branch: refundOpsBranchEnqueue, RefundID: a.RefundID,
		BeforeVersion: a.Version, AfterVersion: a.Version + 1,
		BeforeState: a.State, AfterState: refundOpsExecuting,
		OperatorID: actor.UserID, Result: refundOpsResultOK,
		Detail: "durable command enqueued",
	}); err != nil {
		return "", 0, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO refund_ops_commands
		(op_id, authorization_id, action, payload, status, attempts, next_at,
		 lease_owner, lease_until, last_error, created_at, updated_at)
		VALUES (?,?,?,?,?,0,NOW(3),'',NULL,'',NOW(3),NOW(3))`,
		a.OpID, a.AuthorizationID, a.Action, payload, refundOpsCommandPending); err != nil {
		if isDuplicateKey(err) {
			return "", 0, apperr.Conflict("REFUND_OPS_DUPLICATE: command already exists")
		}
		return "", 0, apperr.Internal("enqueue refund ops command", err)
	}
	if err := tx.Commit(); err != nil {
		return "", 0, apperr.Internal("commit refund ops execute", err)
	}
	if s.log != nil {
		s.log.InfoContext(ctx, "refund-ops command enqueued",
			"op_id", a.OpID, "authorization_id", a.AuthorizationID,
			"action", a.Action, "refund_id", a.RefundID)
	}
	return refundOpsExecuting, a.Version + 1, nil
}

// retryRefundOpsAction requeues the same command after a permanent AfterSales
// failure. It is only legal when Order already applied (auth UNKNOWN +
// ORDER_APPLY OK + command FAILED); the Order CAS is never redone.
func (s *Service) retryRefundOpsAction(ctx context.Context, authorizationID string, actor RefundOpsClaims) (string, int64, error) {
	authorizationID = strings.TrimSpace(authorizationID)
	if authorizationID == "" {
		return "", 0, apperr.Invalid("authorization_id is required")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", 0, apperr.Internal("begin refund ops retry", err)
	}
	defer func() { _ = tx.Rollback() }()

	var state, action, opID, refundID string
	var version int64
	if err := tx.QueryRowContext(ctx, `SELECT state, action, op_id, refund_id, version
		FROM refund_ops_authorizations WHERE authorization_id = ? FOR UPDATE`, authorizationID).
		Scan(&state, &action, &opID, &refundID, &version); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", 0, apperr.NotFound("refund ops authorization not found")
		}
		return "", 0, apperr.Internal("load refund ops authorization", err)
	}
	if state != refundOpsUnknown {
		return "", 0, apperr.Conflict("REFUND_OPS_STATE: retry requires UNKNOWN")
	}
	switch action {
	case refundOpsActionRearm, refundOpsActionAbandon:
	default:
		return "", 0, apperr.Conflict("REFUND_OPS_ACTION: only REARM|ABANDON can retry")
	}
	var applyResult string
	if err := tx.QueryRowContext(ctx, `SELECT result FROM refund_ops_actions
		WHERE op_id = ? AND branch = ? FOR UPDATE`, opID, refundOpsBranchOrderApply).Scan(&applyResult); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", 0, apperr.Conflict("REFUND_OPS_STATE: retry requires an applied ORDER_APPLY")
		}
		return "", 0, apperr.Internal("load refund ops order apply action", err)
	}
	if applyResult != refundOpsResultOK {
		return "", 0, apperr.Conflict("REFUND_OPS_STATE: retry requires ORDER_APPLY OK")
	}
	var commandStatus string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM refund_ops_commands
		WHERE op_id = ? FOR UPDATE`, opID).Scan(&commandStatus); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", 0, apperr.Conflict("REFUND_OPS_STATE: retry requires a command")
		}
		return "", 0, apperr.Internal("load refund ops command", err)
	}
	if commandStatus != refundOpsCommandFailed {
		return "", 0, apperr.Conflict("REFUND_OPS_STATE: retry requires a FAILED command")
	}
	res, err := tx.ExecContext(ctx, `UPDATE refund_ops_commands
		SET status = ?, attempts = 0, next_at = NOW(3), lease_owner = '', lease_until = NULL,
		    updated_at = NOW(3)
		WHERE op_id = ? AND status = ?`, refundOpsCommandPending, opID, refundOpsCommandFailed)
	if err != nil {
		return "", 0, apperr.Internal("requeue refund ops command", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return "", 0, apperr.Conflict("REFUND_OPS_STATE: command changed while retrying")
	}
	if err := insertRefundOpsActionTx(ctx, tx, &refundOpsActionRow{
		OpID: opID, AuthorizationID: authorizationID, Action: action,
		Branch: refundOpsBranchRetry, RefundID: refundID,
		BeforeVersion: version, AfterVersion: version,
		BeforeState: state, AfterState: state,
		OperatorID: actor.UserID, Result: refundOpsResultOK,
		Detail: "AfterSales apply requeued (Order side already applied)",
	}); err != nil {
		return "", 0, err
	}
	if err := tx.Commit(); err != nil {
		return "", 0, apperr.Internal("commit refund ops retry", err)
	}
	return state, version, nil
}

// refundOpsActionRow is one append-only refund_ops_actions row.
type refundOpsActionRow struct {
	OpID            string
	AuthorizationID string
	Action          string
	Branch          string
	RefundID        string
	BeforeVersion   int64
	AfterVersion    int64
	BeforeState     string
	AfterState      string
	OperatorID      int64
	Result          string
	Detail          string
}

// insertRefundOpsActionTx appends one action row. The check+insert keeps the
// table append-only (no UPDATE privilege needed): a concurrent writer wins the
// unique key and this becomes a no-op.
func insertRefundOpsActionTx(ctx context.Context, tx *sql.Tx, a *refundOpsActionRow) error {
	var existing int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM refund_ops_actions
		WHERE op_id = ? AND branch = ? FOR UPDATE`, a.OpID, a.Branch).Scan(&existing); err != nil {
		return apperr.Internal("check refund ops action", err)
	}
	if existing > 0 {
		return nil
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO refund_ops_actions
		(op_id, authorization_id, action, branch, refund_id, before_version, after_version,
		 before_state, after_state, operator_id, result, detail, created_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,NOW(3))`,
		a.OpID, a.AuthorizationID, a.Action, a.Branch, a.RefundID,
		a.BeforeVersion, a.AfterVersion, a.BeforeState, a.AfterState,
		a.OperatorID, a.Result, truncate(a.Detail, refundOpsCommandDetailWidth)); err != nil {
		if isDuplicateKey(err) {
			return nil
		}
		return apperr.Internal("append refund ops action", err)
	}
	return nil
}

func loadRefundOpsAuthorizationTx(ctx context.Context, tx *sql.Tx, authorizationID string) (*RefundOpsAuthorization, error) {
	var a RefundOpsAuthorization
	if err := tx.QueryRowContext(ctx, `SELECT authorization_id, op_id, action, refund_id, order_no,
		group_no, after_sale_no, batch_id, amount_cent, state, operator_id, reason_code, evidence_ref, ticket,
		authorized_at, reviewed_at, expires_at, used_at, version
		FROM refund_ops_authorizations WHERE authorization_id = ? FOR UPDATE`, authorizationID).
		Scan(&a.AuthorizationID, &a.OpID, &a.Action, &a.RefundID, &a.OrderNo, &a.GroupNo,
			&a.AfterSaleNo, &a.BatchID, &a.AmountCent, &a.State, &a.OperatorID, &a.ReasonCode,
			&a.EvidenceRef, &a.Ticket, &a.AuthorizedAt, &a.ReviewedAt, &a.ExpiresAt, &a.UsedAt, &a.Version); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.NotFound("refund ops authorization not found")
		}
		return nil, apperr.Internal("load refund ops authorization", err)
	}
	return &a, nil
}

// RunRefundOpsCommandWorker is the single Order-side consumer of the durable
// refund-ops queue. It fails closed without the AfterSales client or the shared
// signing secret, so a misconfigured process never claims work.
func RunRefundOpsCommandWorker(ctx context.Context, db *sql.DB, svc *Service, logger *slog.Logger, interval time.Duration) {
	if interval <= 0 {
		interval = refundOpsCommandDefaultInterval
	}
	// Misconfiguration cannot heal at runtime; report once and never claim.
	if err := svc.refundOpsCommandReady(); err != nil {
		if logger != nil {
			logger.Error("refund-ops command worker disabled (fail-closed)", "error", err)
		}
		return
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := svc.runRefundOpsCommandsOnce(ctx, db, logger); err != nil && logger != nil {
				logger.Error("refund-ops command worker", "error", err)
			}
		}
	}
}

func (s *Service) runRefundOpsCommandsOnce(ctx context.Context, db *sql.DB, logger *slog.Logger) error {
	if err := s.refundOpsCommandReady(); err != nil {
		return err
	}
	for {
		cmd, err := claimRefundOpsCommand(ctx, db)
		if err != nil {
			return err
		}
		if cmd == nil {
			return nil
		}
		if err := s.processRefundOpsCommand(ctx, db, cmd, logger); err != nil {
			return err
		}
	}
}

func (s *Service) refundOpsCommandReady() error {
	switch {
	case s.refundTasks == nil:
		return errors.New("refund-ops command worker: AfterSales task client is not configured")
	case strings.TrimSpace(s.refundOpsSecret) == "":
		return errors.New("refund-ops command worker: REFUND_OPS_SECRET is not configured")
	case s.payments == nil:
		return errors.New("refund-ops command worker: Payment client is not configured")
	case s.fulfillment == nil:
		return errors.New("refund-ops command worker: Fulfillment client is not configured")
	}
	return nil
}

func claimRefundOpsCommand(ctx context.Context, db *sql.DB) (*refundOpsCommandRow, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, apperr.Internal("begin refund ops command claim", err)
	}
	defer func() { _ = tx.Rollback() }()
	var cmd refundOpsCommandRow
	err = tx.QueryRowContext(ctx, `SELECT op_id, authorization_id, action, payload, attempts
		FROM refund_ops_commands
		WHERE (status = ? AND next_at <= NOW(3))
		   OR (status = ? AND (lease_until IS NULL OR lease_until < NOW(3)))
		ORDER BY next_at ASC, created_at ASC
		LIMIT 1 FOR UPDATE SKIP LOCKED`, refundOpsCommandPending, refundOpsCommandProcessing).
		Scan(&cmd.OpID, &cmd.AuthorizationID, &cmd.Action, &cmd.Payload, &cmd.Attempts)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, apperr.Internal("claim refund ops command", err)
	}
	cmd.LeaseOwner = fmt.Sprintf("order-refundops:%d:%d", os.Getpid(), time.Now().UnixNano())
	res, err := tx.ExecContext(ctx, `UPDATE refund_ops_commands
		SET status = ?, attempts = attempts + 1, lease_owner = ?,
		    lease_until = DATE_ADD(NOW(3), INTERVAL ? SECOND), updated_at = NOW(3)
		WHERE op_id = ? AND status IN (?, ?)`,
		refundOpsCommandProcessing, cmd.LeaseOwner, int(refundOpsCommandLease/time.Second),
		cmd.OpID, refundOpsCommandPending, refundOpsCommandProcessing)
	if err != nil {
		return nil, apperr.Internal("lease refund ops command", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return nil, nil
	}
	cmd.Attempts++
	if err := tx.Commit(); err != nil {
		return nil, apperr.Internal("commit refund ops command claim", err)
	}
	return &cmd, nil
}

func (s *Service) processRefundOpsCommand(ctx context.Context, db *sql.DB, cmd *refundOpsCommandRow, logger *slog.Logger) error {
	auth, err := s.loadRefundOpsAuthorization(ctx, cmd.AuthorizationID)
	if err != nil {
		if apperr.IsCode(err, apperr.CodeNotFound) {
			return s.failRefundOpsCommand(ctx, db, cmd, cmd.Action, cmd.OpID,
				refundOpsBranchOrderApply, refundOpsResultRejected,
				"authorization row missing", 0, logger, false)
		}
		return s.retryRefundOpsCommand(ctx, db, cmd, err, logger)
	}
	if auth.OpID != cmd.OpID || auth.Action != cmd.Action {
		return s.failRefundOpsCommand(ctx, db, cmd, auth.Action, auth.RefundID,
			refundOpsBranchOrderApply, refundOpsResultRejected,
			"command/authorization mismatch", auth.OperatorID, logger, false)
	}
	if reason, err := s.validateRefundOpsTarget(ctx, auth); err != nil {
		return s.retryRefundOpsCommand(ctx, db, cmd, err, logger)
	} else if reason != "" {
		return s.failRefundOpsCommand(ctx, db, cmd, auth.Action, auth.RefundID,
			refundOpsBranchOrderApply, refundOpsResultRejected, reason, auth.OperatorID, logger, false)
	}
	if auth.Action == refundOpsActionReplay {
		// REPLAY has no Order-side APPLY; AfterSales owns the task reset and
		// the existing refund path owns any later settlement.
		if s.refundOrchestratorEnabled {
			return s.failRefundOpsCommand(ctx, db, cmd, auth.Action, auth.RefundID,
				refundOpsBranchOrderApply, refundOpsResultRejected, "orchestrator enabled", auth.OperatorID, logger, false)
		}
		var caseState string
		if err := s.db.QueryRowContext(ctx, `SELECT state FROM refund_cases WHERE case_id = ? LIMIT 1`, auth.RefundID).Scan(&caseState); err == nil && caseState == "FAILED_PERMANENT" {
			return s.failRefundOpsCommand(ctx, db, cmd, auth.Action, auth.RefundID,
				refundOpsBranchOrderApply, refundOpsResultRejected, "refund case is FAILED_PERMANENT", auth.OperatorID, logger, false)
		} else if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return s.retryRefundOpsCommand(ctx, db, cmd, err, logger)
		}
		if !refundOpsNeedsAfterSalesTask(auth) {
			return s.failRefundOpsCommand(ctx, db, cmd, auth.Action, auth.RefundID,
				refundOpsBranchOrderApply, refundOpsResultRejected, "REPLAY requires an AfterSales task", auth.OperatorID, logger, false)
		}
		return s.applyRefundOpsAfterSales(ctx, db, cmd, auth, logger)
	}
	applied, err := refundOpsOrderApplyRecorded(ctx, s.db, cmd.OpID)
	if err != nil {
		return s.retryRefundOpsCommand(ctx, db, cmd, err, logger)
	}
	if !applied {
		reason, transient := s.precheckRefundOpsCommand(ctx, auth)
		if transient != nil {
			return s.retryRefundOpsCommand(ctx, db, cmd, transient, logger)
		}
		if reason != "" {
			return s.failRefundOpsCommand(ctx, db, cmd, auth.Action, auth.RefundID,
				refundOpsBranchOrderApply, refundOpsResultRejected, reason, auth.OperatorID, logger, false)
		}
		if err := s.applyRefundOpsOrderTx(ctx, db, cmd, auth); err != nil {
			var reject *refundOpsApplyReject
			if errors.As(err, &reject) {
				return s.failRefundOpsCommand(ctx, db, cmd, auth.Action, auth.RefundID,
					refundOpsBranchOrderApply, refundOpsResultRejected, reject.reason, auth.OperatorID, logger, false)
			}
			return s.retryRefundOpsCommand(ctx, db, cmd, err, logger)
		}
	}
	if !refundOpsNeedsAfterSalesTask(auth) {
		return s.completeRefundOpsOrderOnly(ctx, db, cmd, auth, logger)
	}
	return s.applyRefundOpsAfterSales(ctx, db, cmd, auth, logger)
}

func (s *Service) loadRefundOpsAuthorization(ctx context.Context, authorizationID string) (*RefundOpsAuthorization, error) {
	var a RefundOpsAuthorization
	if err := s.db.QueryRowContext(ctx, `SELECT authorization_id, op_id, action, refund_id, order_no,
		group_no, after_sale_no, batch_id, amount_cent, state, operator_id, reason_code, evidence_ref, ticket,
		authorized_at, reviewed_at, expires_at, used_at, version
		FROM refund_ops_authorizations WHERE authorization_id = ?`, authorizationID).
		Scan(&a.AuthorizationID, &a.OpID, &a.Action, &a.RefundID, &a.OrderNo, &a.GroupNo,
			&a.AfterSaleNo, &a.BatchID, &a.AmountCent, &a.State, &a.OperatorID, &a.ReasonCode,
			&a.EvidenceRef, &a.Ticket, &a.AuthorizedAt, &a.ReviewedAt, &a.ExpiresAt, &a.UsedAt, &a.Version); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.NotFound("refund ops authorization not found")
		}
		return nil, apperr.Internal("load refund ops authorization", err)
	}
	return &a, nil
}

func refundOpsOrderApplyRecorded(ctx context.Context, db *sql.DB, opID string) (bool, error) {
	var result string
	err := db.QueryRowContext(ctx, `SELECT result FROM refund_ops_actions
		WHERE op_id = ? AND branch = ?`, opID, refundOpsBranchOrderApply).Scan(&result)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, apperr.Internal("load refund ops order apply action", err)
	}
	return result == refundOpsResultOK, nil
}

// precheckRefundOpsCommand re-reads every external fact before the Order CAS.
// A non-empty reason is a permanent rejection (zero business writes); a
// non-nil transient error means the command is retried with backoff.
func (s *Service) precheckRefundOpsReplay(ctx context.Context, auth *RefundOpsAuthorization) (string, error) {
	if strings.TrimSpace(auth.AfterSaleNo) == "" || strings.TrimSpace(auth.AfterSaleNo) != strings.TrimSpace(auth.RefundID) {
		return "REPLAY requires ordinary after_sale_no == refund_id", nil
	}
	if strings.HasPrefix(auth.RefundID, "tcc:") || strings.HasPrefix(auth.RefundID, "legacy:") || strings.TrimSpace(auth.BatchID) != "" {
		return "REPLAY supports ordinary after_sale_no only", nil
	}
	reply, err := s.refundTasks.Precheck(ctx, &pb.RefundTaskPrecheckRequest{RefundId: auth.RefundID})
	if err != nil {
		if refundOpsApplyErrorRetryable(err) {
			return "", err
		}
		return "refund task precheck rejected: " + err.Error(), nil
	}
	if reply == nil {
		return "", apperr.Unavailable("refund task precheck returned no reply", nil)
	}
	if reply.GetStatus() != "FAILED_PERMANENT" {
		return "REPLAY requires FAILED_PERMANENT, task is " + reply.GetStatus(), nil
	}
	if reply.GetAmountState() != "RELEASED" {
		return "REPLAY requires automatic RELEASED amount_state, got " + reply.GetAmountState(), nil
	}
	if reply.GetAfterSaleStatus() != "REFUNDING" {
		return "REPLAY requires REFUNDING after-sale, got " + reply.GetAfterSaleStatus(), nil
	}
	if reply.GetEffectiveAmountCent() <= 0 || reply.GetEffectiveAmountCent() != auth.AmountCent {
		return "REPLAY amount does not match the after-sale effective amount", nil
	}
	if reply.GetLeaseUntilUnix() > s.now().Unix() {
		return "refund task has an active lease", nil
	}
	if s.payments == nil {
		return "payment client unavailable", nil
	}
	if reason, err := s.precheckRefundOpsPayment(ctx, auth); reason != "" || err != nil {
		return reason, err
	}
	return "", nil
}

func (s *Service) precheckRefundOpsCommand(ctx context.Context, auth *RefundOpsAuthorization) (string, error) {
	if reason, err := s.precheckRefundOpsPayment(ctx, auth); reason != "" || err != nil {
		return reason, err
	}
	if reason, err := s.precheckRefundOpsShipment(ctx, auth); reason != "" || err != nil {
		return reason, err
	}
	if !refundOpsNeedsAfterSalesTask(auth) {
		return "", nil
	}
	return s.precheckRefundOpsTask(ctx, auth)
}

func (s *Service) precheckRefundOpsPayment(ctx context.Context, auth *RefundOpsAuthorization) (string, error) {
	paymentNo, err := s.refundOpsPaymentNo(ctx, auth)
	if err != nil {
		return "", err
	}
	if paymentNo == "" {
		// Fail closed: without the Payment key neither "no successful refund"
		// nor "no refund in flight" is decidable.
		return "payment_no unavailable for " + auth.RefundID, nil
	}
	fact, err := s.payments.GetRefundByKey(ctx, &pb.GetRefundByKeyRequest{
		PaymentNo: paymentNo, RefundId: auth.RefundID,
	})
	if err != nil {
		if apperr.IsCode(err, apperr.CodeNotFound) || grpcCode(err) == codes.NotFound {
			return "", nil
		}
		if isPaymentReadTransient(err) {
			return "", err
		}
		return "payment refund fact read rejected: " + err.Error(), nil
	}
	if fact == nil {
		return "", nil
	}
	if fact.GetRefundId() != auth.RefundID {
		return "payment refund fact key mismatch", nil
	}
	switch fact.GetStatus() {
	case tccRefundStatusSucceeded, tccRefundStatusRefunded:
		return "payment refund already succeeded", nil
	case tccRefundStatusPending, tccRefundStatusProcessing:
		return "payment refund is still in flight", nil
	default:
		// Any residual refund fact means the money path is not provably clear.
		return "payment refund fact present (" + fact.GetStatus() + ")", nil
	}
}

func (s *Service) refundOpsPaymentNo(ctx context.Context, auth *RefundOpsAuthorization) (string, error) {
	if auth.BatchID != "" {
		var paymentNo string
		err := s.db.QueryRowContext(ctx, `SELECT payment_no FROM refund_batches WHERE batch_id = ?`, auth.BatchID).Scan(&paymentNo)
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		if err != nil {
			return "", apperr.Internal("load refund batch payment_no", err)
		}
		return strings.TrimSpace(paymentNo), nil
	}
	var paymentNo string
	err := s.db.QueryRowContext(ctx, `SELECT settlement_payment_no FROM orders WHERE order_no = ?`, auth.OrderNo).Scan(&paymentNo)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", apperr.Internal("load order settlement payment_no", err)
	}
	return strings.TrimSpace(paymentNo), nil
}

func (s *Service) precheckRefundOpsShipment(ctx context.Context, auth *RefundOpsAuthorization) (string, error) {
	reply, err := s.fulfillment.ListShipments(ctx, &pb.ListShipmentsRequest{
		OrderNo: auth.OrderNo, Page: 1, PageSize: 100,
	})
	if err != nil {
		return "", apperr.Unavailable("load shipment facts for refund-ops command", err)
	}
	if reply == nil {
		return "", apperr.Unavailable("shipment facts are missing for refund-ops command", nil)
	}
	if reply.GetTotal() > 100 || int64(len(reply.GetShipments())) != reply.GetTotal() {
		return "shipment facts are incomplete", nil
	}
	group := permitGroup(auth.GroupNo)
	if auth.Action == refundOpsActionRearm {
		return rearmShipmentEvidence(auth, reply.GetShipments(), group)
	}
	for _, shipment := range reply.GetShipments() {
		if shipment == nil {
			return "shipment facts contain an empty shipment", nil
		}
		if shipment.GetStatus() != "SHIPPED" && shipment.GetStatus() != "RECEIVED" {
			continue
		}
		if permitGroup(shipment.GetFulfillmentGroupNo()) != group {
			continue
		}
		return "shipment already left the warehouse (" + shipment.GetStatus() + ")", nil
	}
	return "", nil
}

// rearmShipmentEvidence implements ADR-0015 §4's S6 gate: a real S6 reference
// must match the exact group, a live CREATED waybill always rejects, shipped
// groups require S6:<shipment_no>, and the no-waybill path requires
// S6:NO_WAYBILL:<order>/<group>.
func rearmShipmentEvidence(auth *RefundOpsAuthorization, shipments []*pb.Shipment, group string) (string, error) {
	ref := strings.TrimSpace(auth.EvidenceRef)
	if !strings.HasPrefix(ref, "S6:") {
		return "evidence_ref is not a verifiable S6 reference", nil
	}
	var shipped []*pb.Shipment
	liveCREATED := false
	for _, shipment := range shipments {
		if shipment == nil {
			return "shipment facts contain an empty shipment", nil
		}
		if permitGroup(shipment.GetFulfillmentGroupNo()) != group {
			continue
		}
		switch shipment.GetStatus() {
		case "SHIPPED", "RECEIVED":
			shipped = append(shipped, shipment)
		case "CREATED":
			liveCREATED = true
		}
	}
	if liveCREATED {
		return "live CREATED shipment blocks re-arm", nil
	}
	if ref == "S6:NO_WAYBILL:"+strings.TrimSpace(auth.OrderNo)+"/"+group {
		if len(shipped) != 0 {
			return "S6 NO_WAYBILL evidence contradicts a shipped waybill", nil
		}
		return "", nil
	}
	shipmentNo := strings.TrimPrefix(ref, "S6:")
	for _, shipment := range shipped {
		if shipment.GetShipmentNo() == shipmentNo {
			return "", nil
		}
	}
	return "S6 evidence does not match an exact-group waybill", nil
}

func (s *Service) precheckRefundOpsTask(ctx context.Context, auth *RefundOpsAuthorization) (string, error) {
	reply, err := s.refundTasks.Precheck(ctx, &pb.RefundTaskPrecheckRequest{RefundId: auth.RefundID})
	if err != nil {
		if apperr.IsCode(err, apperr.CodeNotFound) {
			return "refund task not found", nil
		}
		if refundOpsApplyErrorRetryable(err) {
			return "", err
		}
		return "refund task precheck rejected: " + err.Error(), nil
	}
	if reply == nil {
		return "", apperr.Unavailable("refund task precheck returned no reply", nil)
	}
	switch reply.GetStatus() {
	case "DONE", "FAILED_PERMANENT", "REJECTED", "CANCELLED":
		return "refund task is terminal (" + reply.GetStatus() + ")", nil
	}
	if reply.GetLeaseUntilUnix() > s.now().Unix() {
		return "refund task has an active lease", nil
	}
	return "", nil
}

// applyRefundOpsOrderTx is the authoritative Order-side application: the CAS
// and the ORDER_APPLY action commit together. A 0-row CAS for a command whose
// action is already recorded is the W2 replay and succeeds without a second
// business write.
func (s *Service) applyRefundOpsOrderTx(ctx context.Context, db *sql.DB, cmd *refundOpsCommandRow, auth *RefundOpsAuthorization) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return apperr.Internal("begin refund ops order apply", err)
	}
	defer func() { _ = tx.Rollback() }()

	var state string
	var version int64
	if err := tx.QueryRowContext(ctx, `SELECT state, version FROM refund_ops_authorizations
		WHERE authorization_id = ? FOR UPDATE`, auth.AuthorizationID).Scan(&state, &version); err != nil {
		return apperr.Internal("lock refund ops authorization", err)
	}
	recorded, err := refundOpsOrderApplyRecordedTx(ctx, tx, cmd.OpID)
	if err != nil {
		return err
	}
	if recorded {
		return tx.Commit()
	}
	if state != refundOpsExecuting {
		return refundOpsReject("authorization state is %s, want EXECUTING", state)
	}
	if reason, err := validateRefundOpsTargetTx(ctx, tx, auth); err != nil {
		return err
	} else if reason != "" {
		return refundOpsReject("%s", reason)
	}

	var beforeVersion, afterVersion int64
	var beforeState, afterState, detail string
	switch auth.Action {
	case refundOpsActionRearm:
		beforeVersion, beforeState, afterVersion, afterState, detail, err = s.applyRefundOpsRearmTx(ctx, tx, auth)
	case refundOpsActionAbandon:
		beforeVersion, beforeState, afterVersion, afterState, detail, err = s.applyRefundOpsAbandonTx(ctx, tx, auth)
	default:
		return refundOpsReject("unsupported action %s", auth.Action)
	}
	if errors.Is(err, errRefundOpsOrderApplied) {
		return tx.Commit()
	}
	if err != nil {
		return err
	}
	if err := insertRefundOpsActionTx(ctx, tx, &refundOpsActionRow{
		OpID: auth.OpID, AuthorizationID: auth.AuthorizationID, Action: auth.Action,
		Branch: refundOpsBranchOrderApply, RefundID: auth.RefundID,
		BeforeVersion: beforeVersion, AfterVersion: afterVersion,
		BeforeState: beforeState, AfterState: afterState,
		OperatorID: auth.OperatorID, Result: refundOpsResultOK, Detail: detail,
	}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return apperr.Internal("commit refund ops order apply", err)
	}
	return nil
}

func refundOpsOrderApplyRecordedTx(ctx context.Context, tx *sql.Tx, opID string) (bool, error) {
	var result string
	err := tx.QueryRowContext(ctx, `SELECT result FROM refund_ops_actions
		WHERE op_id = ? AND branch = ? FOR UPDATE`, opID, refundOpsBranchOrderApply).Scan(&result)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, apperr.Internal("load refund ops order apply action", err)
	}
	return result == refundOpsResultOK, nil
}

func (s *Service) applyRefundOpsRearmTx(ctx context.Context, tx *sql.Tx, auth *RefundOpsAuthorization) (int64, string, int64, string, string, error) {
	var result, state string
	var version int64
	if err := tx.QueryRowContext(ctx, `SELECT result, state, version FROM order_refund_admissions
		WHERE refund_id = ? FOR UPDATE`, auth.RefundID).Scan(&result, &state, &version); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, "", 0, "", "", refundOpsReject("admission row missing")
		}
		return 0, "", 0, "", "", apperr.Internal("lock refund admission", err)
	}
	if result != refundReviewRequired || state != refundPending {
		return 0, "", 0, "", "", refundOpsReject("admission is %s/%s, want REVIEW_REQUIRED/PENDING_REMOTE", result, state)
	}
	res, err := tx.ExecContext(ctx, `UPDATE order_refund_admissions
		SET result = ?, version = version + 1, updated_at = NOW(3)
		WHERE refund_id = ? AND result = ? AND state = ?
		  AND NOT EXISTS (SELECT 1 FROM refund_applications
		                   WHERE refund_id = ? AND state IN ('FAILED_PERMANENT','REJECTED','CANCELLED'))`,
		refundPending, auth.RefundID, refundReviewRequired, refundPending, auth.RefundID)
	if err != nil {
		return 0, "", 0, "", "", apperr.Internal("re-arm refund admission", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		recorded, rerr := refundOpsOrderApplyRecordedTx(ctx, tx, auth.OpID)
		if rerr != nil {
			return 0, "", 0, "", "", rerr
		}
		if recorded {
			return 0, "", 0, "", "", errRefundOpsOrderApplied
		}
		return 0, "", 0, "", "", refundOpsReject("refund admission changed during re-arm")
	}
	detail := fmt.Sprintf("admission %s->%s", refundReviewRequired, refundPending)
	if auth.BatchID != "" {
		var batchState string
		if err := tx.QueryRowContext(ctx, `SELECT state FROM refund_batches
			WHERE batch_id = ? FOR UPDATE`, auth.BatchID).Scan(&batchState); err != nil {
			return 0, "", 0, "", "", apperr.Internal("lock refund batch", err)
		}
		if batchState != refundBatchManualHold {
			return 0, "", 0, "", "", refundOpsReject("refund batch is %s, want MANUAL_HOLD", batchState)
		}
		var appState string
		if err := tx.QueryRowContext(ctx, `SELECT state FROM refund_applications
			WHERE refund_id = ? FOR UPDATE`, auth.RefundID).Scan(&appState); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return 0, "", 0, "", "", refundOpsReject("refund application missing")
			}
			return 0, "", 0, "", "", apperr.Internal("lock refund application", err)
		}
		if appState != refundApplicationPending {
			return 0, "", 0, "", "", refundOpsReject("refund application is %s, want PENDING", appState)
		}
		var terminal int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM refund_applications
			WHERE batch_id = ? AND state IN (?,?,?,?)`, auth.BatchID,
			refundApplicationDone, "FAILED_PERMANENT", "REJECTED", "CANCELLED").Scan(&terminal); err != nil {
			return 0, "", 0, "", "", apperr.Internal("check refund batch applications", err)
		}
		if terminal != 0 {
			return 0, "", 0, "", "", refundOpsReject("refund batch has %d terminal applications", terminal)
		}
		res, err = tx.ExecContext(ctx, `UPDATE refund_batches
			SET state = ?, version = version + 1, updated_at = NOW(3)
			WHERE batch_id = ? AND state = ?`, refundBatchAdmitting, auth.BatchID, refundBatchManualHold)
		if err != nil {
			return 0, "", 0, "", "", apperr.Internal("re-arm refund batch", err)
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return 0, "", 0, "", "", refundOpsReject("refund batch changed during re-arm")
		}
		detail += fmt.Sprintf("; batch %s->%s", refundBatchManualHold, refundBatchAdmitting)
	}
	return version, result, version + 1, refundPending, detail, nil
}

func (s *Service) applyRefundOpsAbandonTx(ctx context.Context, tx *sql.Tx, auth *RefundOpsAuthorization) (int64, string, int64, string, string, error) {
	var state string
	var version int64
	if err := tx.QueryRowContext(ctx, `SELECT state, version FROM refund_applications
		WHERE refund_id = ? FOR UPDATE`, auth.RefundID).Scan(&state, &version); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// Ordinary REVIEW has no refund_applications row by design (the
			// AfterSales task is its mirror). The Order-side effect is limited to
			// confirming the admission is still parked; AfterSales applies the
			// task transition.
			if auth.BatchID != "" {
				return 0, "", 0, "", "", refundOpsReject("refund application missing")
			}
			var result, admState string
			var admVersion int64
			if err := tx.QueryRowContext(ctx, `SELECT result, state, version FROM order_refund_admissions
				WHERE refund_id = ? FOR UPDATE`, auth.RefundID).Scan(&result, &admState, &admVersion); err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return 0, "", 0, "", "", refundOpsReject("admission row missing")
				}
				return 0, "", 0, "", "", apperr.Internal("lock refund admission", err)
			}
			if result != refundReviewRequired || admState != refundPending {
				return 0, "", 0, "", "", refundOpsReject("admission is %s/%s, want REVIEW_REQUIRED/PENDING_REMOTE", result, admState)
			}
			return admVersion, result, admVersion, admState, "admission-only (no application row)", nil
		}
		return 0, "", 0, "", "", apperr.Internal("lock refund application", err)
	}
	if state != refundApplicationPending {
		return 0, "", 0, "", "", refundOpsReject("refund application is %s, want PENDING", state)
	}
	if auth.BatchID != "" {
		var batchState string
		if err := tx.QueryRowContext(ctx, `SELECT state FROM refund_batches
			WHERE batch_id = ? FOR UPDATE`, auth.BatchID).Scan(&batchState); err != nil {
			return 0, "", 0, "", "", apperr.Internal("lock refund batch", err)
		}
		if batchState != refundBatchManualHold {
			return 0, "", 0, "", "", refundOpsReject("refund batch is %s, want MANUAL_HOLD", batchState)
		}
	}
	res, err := tx.ExecContext(ctx, `UPDATE refund_applications
		SET state = 'FAILED_PERMANENT', version = version + 1, updated_at = NOW(3)
		WHERE refund_id = ? AND state = ?`, auth.RefundID, refundApplicationPending)
	if err != nil {
		return 0, "", 0, "", "", apperr.Internal("abandon refund application", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		recorded, rerr := refundOpsOrderApplyRecordedTx(ctx, tx, auth.OpID)
		if rerr != nil {
			return 0, "", 0, "", "", rerr
		}
		if recorded {
			return 0, "", 0, "", "", errRefundOpsOrderApplied
		}
		return 0, "", 0, "", "", refundOpsReject("refund application changed during abandon")
	}
	detail := fmt.Sprintf("application %s->FAILED_PERMANENT", refundApplicationPending)
	if auth.BatchID != "" {
		lastError := truncate(fmt.Sprintf("REFUND_OPS_ABANDON op_id=%s authorization_id=%s",
			auth.OpID, auth.AuthorizationID), refundOpsCommandDetailWidth)
		res, err = tx.ExecContext(ctx, `UPDATE refund_batches
			SET last_error = ?, version = version + 1, updated_at = NOW(3)
			WHERE batch_id = ? AND state = ?`, lastError, auth.BatchID, refundBatchManualHold)
		if err != nil {
			return 0, "", 0, "", "", apperr.Internal("update refund batch last_error", err)
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return 0, "", 0, "", "", refundOpsReject("refund batch changed during abandon")
		}
		detail += "; batch stays " + refundBatchManualHold
	}
	return version, state, version + 1, "FAILED_PERMANENT", detail, nil
}

func (s *Service) applyRefundOpsAfterSales(ctx context.Context, db *sql.DB, cmd *refundOpsCommandRow, auth *RefundOpsAuthorization, logger *slog.Logger) error {
	token, err := refundops.Sign(s.refundOpsSecret, refundops.Claims{
		OpID:            auth.OpID,
		AuthorizationID: auth.AuthorizationID,
		RefundID:        auth.RefundID,
		Action:          auth.Action,
		Branch:          "APPLY",
		ExpiresAtUnix:   time.Now().Add(refundops.TokenTTL).Unix(),
	})
	if err != nil {
		return s.failRefundOpsCommand(ctx, db, cmd, auth.Action, auth.RefundID,
			refundOpsBranchAfterSalesApply, refundOpsResultUnknown,
			"sign refund-ops token: "+err.Error(), auth.OperatorID, logger, true)
	}
	reply, err := s.refundTasks.ApplyCommand(ctx, &pb.RefundTaskApplyCommandRequest{
		Token: token, OpId: auth.OpID, RefundId: auth.RefundID,
		Action: auth.Action, OperatorId: auth.OperatorID,
	})
	if err != nil {
		if refundOpsApplyErrorRetryable(err) {
			return s.retryRefundOpsCommand(ctx, db, cmd, err, logger)
		}
		return s.failRefundOpsCommand(ctx, db, cmd, auth.Action, auth.RefundID,
			refundOpsBranchAfterSalesApply, refundOpsResultUnknown, err.Error(), auth.OperatorID, logger, true)
	}
	if reply == nil {
		return s.retryRefundOpsCommand(ctx, db, cmd, errors.New("empty ApplyCommand reply"), logger)
	}
	return s.completeRefundOpsCommand(ctx, db, cmd, auth, reply)
}

func (s *Service) completeRefundOpsCommand(ctx context.Context, db *sql.DB, cmd *refundOpsCommandRow, auth *RefundOpsAuthorization, reply *pb.RefundTaskCommandReply) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return apperr.Internal("begin refund ops command completion", err)
	}
	defer func() { _ = tx.Rollback() }()
	owned, err := lockRefundOpsCommandLeaseTx(ctx, tx, cmd)
	if err != nil {
		return err
	}
	if !owned {
		return tx.Commit()
	}
	branch := refundOpsBranchAfterSalesApply
	if auth.State == refundOpsUnknown {
		branch = refundOpsBranchAfterSalesApplyRetry
	}
	if err := insertRefundOpsActionTx(ctx, tx, &refundOpsActionRow{
		OpID: auth.OpID, AuthorizationID: auth.AuthorizationID, Action: auth.Action,
		Branch: branch, RefundID: auth.RefundID,
		BeforeVersion: auth.Version, AfterVersion: auth.Version + 1,
		BeforeState: auth.State, AfterState: refundOpsExecuted,
		OperatorID: auth.OperatorID, Result: refundOpsResultOK,
		Detail: "AfterSales task " + reply.GetStatus(),
	}); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE refund_ops_authorizations
		SET state = ?, version = version + 1, updated_at = NOW(3)
		WHERE authorization_id = ? AND state IN (?, ?)`,
		refundOpsExecuted, auth.AuthorizationID, refundOpsExecuting, refundOpsUnknown); err != nil {
		return apperr.Internal("complete refund ops authorization", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE refund_ops_commands
		SET status = ?, lease_owner = '', lease_until = NULL, last_error = '', updated_at = NOW(3)
		WHERE op_id = ? AND status = ? AND lease_owner = ?`,
		refundOpsCommandDone, auth.OpID, refundOpsCommandProcessing, cmd.LeaseOwner); err != nil {
		return apperr.Internal("complete refund ops command", err)
	}
	if err := tx.Commit(); err != nil {
		return apperr.Internal("commit refund ops command completion", err)
	}
	if s.log != nil {
		s.log.InfoContext(ctx, "refund-ops command applied",
			"op_id", auth.OpID, "authorization_id", auth.AuthorizationID,
			"action", auth.Action, "refund_id", auth.RefundID,
			"operator_id", auth.OperatorID, "reason", auth.ReasonCode, "ticket", auth.Ticket,
			"before_state", auth.State, "after_state", refundOpsExecuted,
			"after_sales_status", reply.GetStatus(), "after_sales_amount_state", reply.GetAmountState())
	}
	return nil
}

func (s *Service) failRefundOpsCommand(ctx context.Context, db *sql.DB, cmd *refundOpsCommandRow, action, refundID, branch, result, reason string, operatorID int64, logger *slog.Logger, alert bool) error {
	reason = truncate(reason, refundOpsCommandDetailWidth)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return apperr.Internal("begin refund ops command failure", err)
	}
	defer func() { _ = tx.Rollback() }()
	owned, err := lockRefundOpsCommandLeaseTx(ctx, tx, cmd)
	if err != nil {
		return err
	}
	if !owned {
		return tx.Commit()
	}
	if err := insertRefundOpsActionTx(ctx, tx, &refundOpsActionRow{
		OpID: cmd.OpID, AuthorizationID: cmd.AuthorizationID, Action: action,
		Branch: branch, RefundID: refundID,
		BeforeVersion: 0, AfterVersion: 0,
		BeforeState: refundOpsExecuting, AfterState: result,
		OperatorID: operatorID,
		Result:     result, Detail: reason,
	}); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE refund_ops_authorizations
		SET state = ?, version = version + 1, updated_at = NOW(3)
		WHERE authorization_id = ? AND state IN (?, ?)`,
		refundOpsUnknown, cmd.AuthorizationID, refundOpsExecuting, refundOpsUnknown); err != nil {
		return apperr.Internal("unknown refund ops authorization", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE refund_ops_commands
		SET status = ?, last_error = ?, lease_owner = '', lease_until = NULL, updated_at = NOW(3)
		WHERE op_id = ? AND status = ? AND lease_owner = ?`,
		refundOpsCommandFailed, reason, cmd.OpID, refundOpsCommandProcessing, cmd.LeaseOwner); err != nil {
		return apperr.Internal("fail refund ops command", err)
	}
	if err := tx.Commit(); err != nil {
		return apperr.Internal("commit refund ops command failure", err)
	}
	if alert && logger != nil {
		logger.Error("refund-ops command requires manual handling",
			"op_id", cmd.OpID, "authorization_id", cmd.AuthorizationID,
			"action", action, "branch", branch, "result", result, "reason", reason)
	}
	return nil
}

// lockRefundOpsCommandLeaseTx fences a finalization on this worker's lease. A
// worker whose lease expired (another worker owns the row) must not write the
// audit/state rows.
func lockRefundOpsCommandLeaseTx(ctx context.Context, tx *sql.Tx, cmd *refundOpsCommandRow) (bool, error) {
	var status, owner string
	if err := tx.QueryRowContext(ctx, `SELECT status, lease_owner FROM refund_ops_commands
		WHERE op_id = ? FOR UPDATE`, cmd.OpID).Scan(&status, &owner); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, apperr.Internal("lock refund ops command", err)
	}
	return status == refundOpsCommandProcessing && owner == cmd.LeaseOwner, nil
}

func (s *Service) retryRefundOpsCommand(ctx context.Context, db *sql.DB, cmd *refundOpsCommandRow, err error, logger *slog.Logger) error {
	reason := truncate("retryable: "+err.Error(), refundOpsCommandDetailWidth)
	res, uerr := db.ExecContext(ctx, `UPDATE refund_ops_commands
		SET status = ?, next_at = DATE_ADD(NOW(3), INTERVAL ? SECOND),
		    last_error = ?, lease_owner = '', lease_until = NULL, updated_at = NOW(3)
		WHERE op_id = ? AND status = ? AND lease_owner = ?`,
		refundOpsCommandPending, refundOpsCommandBackoffSeconds(cmd.Attempts),
		reason, cmd.OpID, refundOpsCommandProcessing, cmd.LeaseOwner)
	if uerr != nil {
		return apperr.Internal("requeue refund ops command", uerr)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return nil
	}
	if logger != nil {
		logger.Warn("refund-ops command retry scheduled",
			"op_id", cmd.OpID, "attempts", cmd.Attempts, "error", err)
	}
	return nil
}

func refundOpsCommandBackoffSeconds(attempts int) int {
	if attempts < 1 {
		attempts = 1
	}
	backoff := refundOpsCommandBackoffBase
	for i := 1; i < attempts; i++ {
		backoff *= 2
		if backoff >= refundOpsCommandBackoffMax {
			return int(refundOpsCommandBackoffMax / time.Second)
		}
	}
	return int(backoff / time.Second)
}

// refundOpsApplyErrorRetryable classifies ApplyCommand failures. Transport and
// internal failures are retried; deterministic RPC rejections are permanent.
func refundOpsApplyErrorRetryable(err error) bool {
	var ae *apperr.Error
	if errors.As(err, &ae) {
		switch ae.Code {
		case apperr.CodeUnavailable, apperr.CodeInternal, apperr.CodeRateLimited:
			return true
		default:
			return false
		}
	}
	if st, ok := status.FromError(err); ok {
		switch st.Code() {
		case codes.Unavailable, codes.Internal, codes.Unknown, codes.DeadlineExceeded,
			codes.ResourceExhausted, codes.Aborted:
			return true
		default:
			return false
		}
	}
	return false
}

// refundOpsNeedsAfterSalesTask is true only for an ordinary after-sale mirror.
// TCC/legacy refund ids have no AfterSales task; their re-arm/abandon is an
// Order-domain batch/admission command.
func refundOpsNeedsAfterSalesTask(auth *RefundOpsAuthorization) bool {
	return strings.TrimSpace(auth.AfterSaleNo) != ""
}

// validateRefundOpsTarget cross-checks the authorization's order/group/batch
// against the canonical Order rows before any side effect. The authorization is
// operator-supplied; without this check it could point at another aggregate.
func (s *Service) validateRefundOpsTarget(ctx context.Context, auth *RefundOpsAuthorization) (string, error) {
	// ordinary after-sale: refund_id == after_sale_no and the task mirror must
	// exist; TCC/legacy have no task. A missing after_sale_no on an ordinary id
	// would silently turn the command into an Order-only skip, so fail closed.
	isTCC := strings.HasPrefix(auth.RefundID, "tcc:")
	isLegacy := strings.HasPrefix(auth.RefundID, "legacy:")
	if !isTCC && !isLegacy {
		if strings.TrimSpace(auth.AfterSaleNo) == "" {
			return "ordinary after_sale_no is required", nil
		}
		if strings.TrimSpace(auth.AfterSaleNo) != strings.TrimSpace(auth.RefundID) {
			return "ordinary after_sale_no does not match refund_id", nil
		}
	}
	var orderNo, groupNo string
	if err := s.db.QueryRowContext(ctx, `SELECT order_no, group_no FROM order_refund_admissions
		WHERE refund_id = ?`, auth.RefundID).Scan(&orderNo, &groupNo); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "admission row missing", nil
		}
		return "", apperr.Internal("load refund admission target", err)
	}
	if strings.TrimSpace(auth.OrderNo) != strings.TrimSpace(orderNo) ||
		permitGroup(auth.GroupNo) != permitGroup(groupNo) {
		return "authorization order/group does not match the admission", nil
	}
	// The application row is canonical for TCC/legacy batches: it must exist
	// when a batch is supplied and its batch_id must always match the auth.
	var appBatch string
	err := s.db.QueryRowContext(ctx, `SELECT batch_id FROM refund_applications
		WHERE refund_id = ?`, auth.RefundID).Scan(&appBatch)
	switch {
	case err == nil:
		if strings.TrimSpace(appBatch) != strings.TrimSpace(auth.BatchID) {
			return "authorization batch does not match the application", nil
		}
	case errors.Is(err, sql.ErrNoRows):
		if strings.TrimSpace(auth.BatchID) != "" {
			return "refund application missing for the batch", nil
		}
	default:
		return "", apperr.Internal("load refund application target", err)
	}
	if strings.TrimSpace(auth.BatchID) == "" {
		return "", nil
	}
	var batchOrder string
	if err := s.db.QueryRowContext(ctx, `SELECT order_no FROM refund_batches
		WHERE batch_id = ?`, auth.BatchID).Scan(&batchOrder); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "refund batch missing", nil
		}
		return "", apperr.Internal("load refund batch target", err)
	}
	if strings.TrimSpace(batchOrder) != strings.TrimSpace(auth.OrderNo) {
		return "authorization batch does not belong to the order", nil
	}
	return "", nil
}

// validateRefundOpsTargetTx is the locked re-check inside the authoritative
// Order transaction. It prevents a target swap between Execute precheck and the
// CAS (W3).
func validateRefundOpsTargetTx(ctx context.Context, tx *sql.Tx, auth *RefundOpsAuthorization) (string, error) {
	var orderNo, groupNo string
	if err := tx.QueryRowContext(ctx, `SELECT order_no, group_no FROM order_refund_admissions
		WHERE refund_id = ? FOR UPDATE`, auth.RefundID).Scan(&orderNo, &groupNo); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "admission row missing", nil
		}
		return "", apperr.Internal("lock refund admission target", err)
	}
	if strings.TrimSpace(auth.OrderNo) != strings.TrimSpace(orderNo) ||
		permitGroup(auth.GroupNo) != permitGroup(groupNo) {
		return "authorization order/group does not match the admission", nil
	}
	var appBatch string
	err := tx.QueryRowContext(ctx, `SELECT batch_id FROM refund_applications
		WHERE refund_id = ? FOR UPDATE`, auth.RefundID).Scan(&appBatch)
	switch {
	case err == nil:
		if strings.TrimSpace(appBatch) != strings.TrimSpace(auth.BatchID) {
			return "authorization batch does not match the application", nil
		}
	case errors.Is(err, sql.ErrNoRows):
		if strings.TrimSpace(auth.BatchID) != "" {
			return "refund application missing for the batch", nil
		}
	default:
		return "", apperr.Internal("lock refund application target", err)
	}
	if strings.TrimSpace(auth.BatchID) == "" {
		return "", nil
	}
	var batchOrder string
	if err := tx.QueryRowContext(ctx, `SELECT order_no FROM refund_batches
		WHERE batch_id = ? FOR UPDATE`, auth.BatchID).Scan(&batchOrder); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "refund batch missing", nil
		}
		return "", apperr.Internal("lock refund batch target", err)
	}
	if strings.TrimSpace(batchOrder) != strings.TrimSpace(auth.OrderNo) {
		return "authorization batch does not belong to the order", nil
	}
	return "", nil
}

// completeRefundOpsOrderOnly finishes a TCC/legacy command that has no
// AfterSales task. It records SKIPPED explicitly instead of pretending that an
// ApplyCommand ran.
func (s *Service) completeRefundOpsOrderOnly(ctx context.Context, db *sql.DB, cmd *refundOpsCommandRow, auth *RefundOpsAuthorization, logger *slog.Logger) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return apperr.Internal("begin refund ops order-only completion", err)
	}
	defer func() { _ = tx.Rollback() }()
	owned, err := lockRefundOpsCommandLeaseTx(ctx, tx, cmd)
	if err != nil {
		return err
	}
	if !owned {
		return tx.Commit()
	}
	if err := insertRefundOpsActionTx(ctx, tx, &refundOpsActionRow{
		OpID: auth.OpID, AuthorizationID: auth.AuthorizationID, Action: auth.Action,
		Branch: refundOpsBranchAfterSalesApply, RefundID: auth.RefundID,
		BeforeVersion: auth.Version, AfterVersion: auth.Version + 1,
		BeforeState: auth.State, AfterState: refundOpsExecuted,
		OperatorID: auth.OperatorID, Result: refundOpsResultSkipped,
		Detail: "no AfterSales task (TCC/legacy)",
	}); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE refund_ops_authorizations
		SET state = ?, version = version + 1, updated_at = NOW(3)
		WHERE authorization_id = ? AND state IN (?, ?)`,
		refundOpsExecuted, auth.AuthorizationID, refundOpsExecuting, refundOpsUnknown); err != nil {
		return apperr.Internal("complete refund ops authorization (order-only)", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE refund_ops_commands
		SET status = ?, lease_owner = '', lease_until = NULL, last_error = '', updated_at = NOW(3)
		WHERE op_id = ? AND status = ? AND lease_owner = ?`,
		refundOpsCommandDone, auth.OpID, refundOpsCommandProcessing, cmd.LeaseOwner); err != nil {
		return apperr.Internal("complete refund ops command (order-only)", err)
	}
	if err := tx.Commit(); err != nil {
		return apperr.Internal("commit refund ops order-only completion", err)
	}
	if logger != nil {
		logger.Info("refund-ops order-only command completed", "op_id", auth.OpID, "action", auth.Action)
	}
	return nil
}

// validateRefundOpsActorSeparation enforces ADR-0015 §1 for REARM/ABANDON:
// the operator, authorizer and (for >=100000) reviewer must be different
// people. Release uses the same rule while building its release request.
func (s *Service) validateRefundOpsActorSeparation(ctx context.Context, auth *RefundOpsAuthorization, actor RefundOpsClaims) error {
	approvals, err := loadRefundOpsApprovals(ctx, s.db, auth.AuthorizationID, false)
	if err != nil {
		return err
	}
	var authorizer, reviewer *refundOpsApproval
	for i := range approvals {
		switch approvals[i].Role {
		case "authorizer":
			authorizer = &approvals[i]
		case "reviewer":
			reviewer = &approvals[i]
		}
	}
	if authorizer == nil {
		return apperr.Conflict("REFUND_OPS_APPROVAL: authorizer approval is missing")
	}
	if actor.UserID == authorizer.UserID {
		return apperr.Conflict("REFUND_OPS_APPROVAL: operator must differ from authorizer")
	}
	if auth.AmountCent >= refundOpsReviewThreshold {
		if reviewer == nil {
			return apperr.Conflict("REFUND_OPS_APPROVAL: amount >= 100000 requires a second reviewer")
		}
		if reviewer.UserID == authorizer.UserID || reviewer.UserID == actor.UserID {
			return apperr.Conflict("REFUND_OPS_APPROVAL: reviewer must differ from operator/authorizer")
		}
	}
	return nil
}
