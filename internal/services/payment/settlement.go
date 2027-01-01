package payment

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/events"
	"gin-kratos-gorm/internal/platform/id"
	"gin-kratos-gorm/internal/platform/inventoryfail"
	"gin-kratos-gorm/internal/platform/outbox"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

const (
	settlementPending    = "PENDING"
	settlementProcessing = "PROCESSING"
	settlementDone       = "DONE"
	settlementFailed     = "FAILED_PERMANENT"
	settlementMaxAttempt = 10
)

type settlementTask struct {
	PaymentNo  string
	OrderNo    string
	Attempts   int
	GID        string
	CreatedAt  time.Time
	Version    int64
	LeaseOwner string
}

// ensureSettlementTask is called in the same transaction as the SUCCEEDED
// intent/captured write. It never resets a completed task.
func (r *repo) ensureSettlementTask(ctx context.Context, tx *sql.Tx, paymentNo, orderNo string, now time.Time) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO payment_settlement_tasks
		(payment_no, order_no, state, attempts, version, created_at, updated_at)
		VALUES (?, ?, ?, 0, 1, ?, ?)
		ON DUPLICATE KEY UPDATE order_no = VALUES(order_no)`,
		paymentNo, orderNo, settlementPending, now, now)
	return err
}

func (r *repo) settlementTaskByPayment(ctx context.Context, q querier, paymentNo string) (*settlementTask, error) {
	var task settlementTask
	var state string
	err := q.QueryRowContext(ctx, `SELECT payment_no, order_no, state, attempts, dtm_gid, version, lease_owner
		FROM payment_settlement_tasks WHERE payment_no = ?`, paymentNo).
		Scan(&task.PaymentNo, &task.OrderNo, &state, &task.Attempts, &task.GID, &task.Version, &task.LeaseOwner)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// claimSettlementTask leases one pending task. The caller owns it until
// finish/release; a crashed owner is recovered after lease_until.
func claimSettlementTask(ctx context.Context, database *sql.DB, owner string, lease time.Duration) (*settlementTask, error) {
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	var task settlementTask
	err = tx.QueryRowContext(ctx, `SELECT payment_no, order_no, attempts, dtm_gid, created_at, version, lease_owner
		FROM payment_settlement_tasks
		WHERE state IN (?, ?) AND (lease_until IS NULL OR lease_until < NOW(3))
		ORDER BY created_at ASC LIMIT 1 FOR UPDATE SKIP LOCKED`, settlementPending, settlementProcessing).
		Scan(&task.PaymentNo, &task.OrderNo, &task.Attempts, &task.GID, &task.CreatedAt, &task.Version, &task.LeaseOwner)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE payment_settlement_tasks
		SET state = ?, lease_owner = ?, lease_until = DATE_ADD(NOW(3), INTERVAL ? SECOND),
		    version = version + 1, updated_at = NOW(3)
		WHERE payment_no = ? AND state IN (?, ?) AND (lease_until IS NULL OR lease_until < NOW(3))`,
		settlementProcessing, owner, int(lease.Seconds()), task.PaymentNo,
		settlementPending, settlementProcessing); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	task.Version++
	task.LeaseOwner = owner
	return &task, nil
}

// finishSettlementTask is the callback path. A callback may run concurrently
// with the worker, but it must never override FAILED_PERMANENT (manual gate) or
// DONE; it therefore only transitions PENDING/PROCESSING to the target state.
func finishSettlementTask(ctx context.Context, database *sql.DB, paymentNo, state, errMsg string) error {
	_, err := database.ExecContext(ctx, `UPDATE payment_settlement_tasks
		SET state = ?, lease_owner = '', lease_until = NULL, last_error = ?, version = version + 1, updated_at = NOW(3)
		WHERE payment_no = ? AND state IN (?, ?)`, state, errMsg, paymentNo, settlementPending, settlementProcessing)
	return err
}

// finishSettlementTaskForWorker is the worker path, guarded by the claim's
// state/lease/version so a stale worker cannot overwrite a manual replay.
func finishSettlementTaskForWorker(ctx context.Context, database *sql.DB, task *settlementTask, state, errMsg string) error {
	_, err := database.ExecContext(ctx, `UPDATE payment_settlement_tasks
		SET state = ?, lease_owner = '', lease_until = NULL, last_error = ?, version = version + 1, updated_at = NOW(3)
		WHERE payment_no = ? AND state = ? AND lease_owner = ? AND version = ?`,
		state, errMsg, task.PaymentNo, settlementProcessing, task.LeaseOwner, task.Version)
	return err
}

// releaseSettlementTask is the worker path; it increments attempts and applies
// the existing 10-attempt budget. The lease/version CAS makes a stale worker a
// no-op instead of overwriting a replay.
func releaseSettlementTask(ctx context.Context, database *sql.DB, task *settlementTask, cause string) error {
	next := settlementPending
	if task.Attempts+1 >= settlementMaxAttempt {
		next = settlementFailed
	}
	_, err := database.ExecContext(ctx, `UPDATE payment_settlement_tasks
		SET state = ?, attempts = attempts + 1, lease_owner = '', lease_until = NULL,
		    last_error = ?, version = version + 1, updated_at = NOW(3)
		WHERE payment_no = ? AND state = ? AND lease_owner = ? AND version = ?`,
		next, truncateReason(cause), task.PaymentNo, settlementProcessing, task.LeaseOwner, task.Version)
	return err
}

// RunSettlementWorker drives captured payments to settlement. The worker is
// opt-in via PAYMENT_SETTLEMENT_WORKER_ENABLED so the existing synchronous path
// can remain the fallback during rollout.
func RunSettlementWorker(ctx context.Context, database *sql.DB, svc *Service, logger *slog.Logger, interval time.Duration) {
	if interval <= 0 {
		interval = time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := runSettlementOnce(ctx, database, svc, logger); err != nil && logger != nil {
				logger.Error("settlement worker", "error", err)
			}
		}
	}
}

func runSettlementOnce(ctx context.Context, database *sql.DB, svc *Service, logger *slog.Logger) error {
	task, err := claimSettlementTask(ctx, database, "settlement:"+id.Event(), time.Minute)
	if err != nil || task == nil {
		return err
	}
	in, err := newRepo(database).intentByNo(ctx, database, task.PaymentNo, false)
	if err != nil {
		_ = releaseSettlementTask(ctx, database, task, err.Error())
		return err
	}
	if in.Status != statusSucceeded {
		// The callback may not have committed the captured fact yet.
		return releaseSettlementTask(ctx, database, task, "intent is not SUCCEEDED")
	}
	if err := svc.markPaidTCCWithGID(ctx, in, task.GID); err != nil {
		handled, herr := svc.handleSettlementFailure(ctx, in)
		if herr != nil {
			_ = releaseSettlementTask(ctx, database, task, herr.Error())
			return herr
		}
		if !handled {
			// AC-47/D-11: an inventory confirmation that never settles must not
			// retry forever. After the wait limit, cancel the order so the
			// captured money is refunded through the cancel path, and alert.
			if !task.CreatedAt.IsZero() && time.Since(task.CreatedAt) >= d11InventoryWait() && isInventoryFailure(err) {
				callCtx, cancelOrder := context.WithTimeout(ctx, orderCallTimeout)
				_, cerr := svc.orders.CancelOrder(callCtx, &pb.CancelOrderRequest{
					OrderNo: task.OrderNo, Admin: true, Reason: "INVENTORY_NOT_READY",
				})
				cancelOrder()
				if cerr != nil {
					_ = releaseSettlementTask(ctx, database, task, "D-11 cancel failed: "+cerr.Error())
					return cerr
				}
				if logger != nil {
					logger.Error("inventory confirmation exceeded D-11; order cancelled and refund queued",
						"payment_no", task.PaymentNo, "order_no", task.OrderNo)
				}
				handled, herr = svc.handleSettlementFailure(ctx, in)
				if herr != nil {
					_ = releaseSettlementTask(ctx, database, task, herr.Error())
					return herr
				}
			}
		}
		if !handled {
			_ = releaseSettlementTask(ctx, database, task, err.Error())
			return err
		}
		return finishSettlementTaskForWorker(ctx, database, task, settlementDone, "")
	}
	if err := finishSettlementTaskForWorker(ctx, database, task, settlementDone, ""); err != nil {
		if logger != nil {
			logger.Error("mark settlement task done", "payment_no", task.PaymentNo, "error", err)
		}
	}
	return nil
}

// handleSettlementFailure turns the two non-retryable settlement outcomes into
// payment-level refunds. It never asks Order to admit a refund: duplicate
// captures and cancelled orders are capture corrections, not fulfillment
// refunds (ADR-0007 D-08/Q-06).
func (s *Service) handleSettlementFailure(ctx context.Context, in *intent) (bool, error) {
	if s.orders == nil {
		return false, nil
	}
	callCtx, cancel := context.WithTimeout(ctx, orderCallTimeout)
	defer cancel()
	order, err := s.orders.GetOrder(callCtx, &pb.GetOrderRequest{OrderNo: in.OrderNo, Admin: true})
	if err != nil {
		return false, err
	}
	switch {
	case settledByAnotherPayment(order, in.PaymentNo):
		return true, s.refundNonEffective(ctx, in, "dup")
	case order.GetStatus() == "CANCELLED":
		return true, s.refundNonEffective(ctx, in, "cancel")
	default:
		return false, nil
	}
}

func (s *Service) refundNonEffective(ctx context.Context, in *intent, reason string) error {
	amount := in.CapturedCent
	if amount <= 0 {
		amount = in.AmountCent
	}
	if amount <= 0 {
		return nil
	}
	key := "pay:" + in.PaymentNo + ":" + reason
	if s.refundOrchestratorEnabled {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return apperr.Internal("begin correction fact", err)
		}
		defer func() { _ = tx.Rollback() }()
		if reason == "dup" || reason == "mismatch" {
			if _, err := tx.ExecContext(ctx, `INSERT INTO payment_duplicate_captures
				(payment_no, order_no, amount_cent, refund_id, state, version)
				VALUES (?, ?, ?, ?, 'PENDING', 1)
				ON DUPLICATE KEY UPDATE refund_id = refund_id`,
				in.PaymentNo, in.OrderNo, amount, key); err != nil {
				return apperr.Internal("record duplicate capture fact", err)
			}
		}
		if err := outbox.Append(ctx, tx, outbox.Event{
			Topic: "shop.refund.correction_requested.v1", AggregateType: "payment",
			AggregateID: in.PaymentNo, EventType: "payment.correction_requested",
			Payload: events.PaymentCorrectionEvent{PaymentNo: in.PaymentNo, OrderNo: in.OrderNo, AmountCent: amount, Reason: reason},
		}); err != nil {
			return apperr.Internal("append correction fact", err)
		}
		return tx.Commit()
	}
	if reason == "dup" || reason == "mismatch" {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO payment_duplicate_captures
			(payment_no, order_no, amount_cent, refund_id, state, version)
			VALUES (?, ?, ?, ?, 'PENDING', 1)
			ON DUPLICATE KEY UPDATE refund_id = refund_id`,
			in.PaymentNo, in.OrderNo, amount, key); err != nil {
			return apperr.Internal("record duplicate capture", err)
		}
	}
	_, err := s.Refund(ctx, &pb.RefundRequest{
		PaymentNo: in.PaymentNo, AmountCent: amount, Reason: "payment " + reason,
		IdempotencyKey: key, NonEffectiveCapture: true,
	})
	if err != nil {
		return err
	}
	if reason == "dup" || reason == "mismatch" {
		_, _ = s.db.ExecContext(ctx, `UPDATE payment_duplicate_captures SET state = 'REFUNDED', version = version + 1 WHERE payment_no = ?`, in.PaymentNo)
	}
	return nil
}

// settledByAnotherPayment reports an order that already reached a paid
// lifecycle state under a different, resolved payment. A legacy PAID row with
// an empty settlement_payment_no is not treated as a duplicate (ADR §4.1/§4.4).
func settledByAnotherPayment(order *pb.Order, paymentNo string) bool {
	switch order.GetStatus() {
	case "PAID", "ALLOCATED", "SHIPPED", "COMPLETED", "PARTIALLY_REFUNDED", "REFUNDED":
		settled := order.GetSettlementPaymentNo()
		return settled != "" && settled != paymentNo
	default:
		return false
	}
}

// d11InventoryWait is the D-11 wait limit for inventory confirmation. It is
// configurable and defaults to two hours (SPEC-0002 §decision D-11).
func d11InventoryWait() time.Duration {
	raw := envOr("INVENTORY_NOT_READY_WAIT", "2h")
	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		return 2 * time.Hour
	}
	return d
}

// isInventoryFailure reports whether the settlement error proves an inventory
// problem. D-11 escalation is only valid for inventory technical failures
// (AC-47); an Order/TCC outage must keep retrying, not cancel the order.
func isInventoryFailure(err error) bool {
	return inventoryfail.Is(err)
}
