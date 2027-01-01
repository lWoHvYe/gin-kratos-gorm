package order

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"gin-kratos-gorm/internal/platform/metrics"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"google.golang.org/grpc"
)

type refundExecutionReader interface {
	GetRefundExecutions(context.Context, *pb.GetRefundExecutionsRequest, ...grpc.CallOption) (*pb.RefundExecutionList, error)
}

// RunRefundCaseReconciler resolves UNKNOWN cases by reading Payment's execution
// facts. It never guesses money movement and never compensates.
func RunRefundCaseReconciler(ctx context.Context, db *sql.DB, svc *Service, logger *slog.Logger, interval time.Duration) {
	if interval <= 0 {
		interval = time.Minute
	}
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if err := runRefundCaseReconcileOnce(ctx, db, svc, logger); err != nil && logger != nil {
				logger.Warn("refund case reconcile", "error", err)
			}
		}
	}
}

func runRefundCaseReconcileOnce(ctx context.Context, db *sql.DB, svc *Service, logger *slog.Logger) error {
	refreshRefundCaseMetrics(ctx, db)
	reader, ok := svc.payments.(refundExecutionReader)
	if !ok {
		return nil
	}
	rows, err := db.QueryContext(ctx, `SELECT case_id FROM refund_cases
		WHERE state = ? AND updated_at < DATE_SUB(NOW(3), INTERVAL 1 MINUTE) ORDER BY updated_at LIMIT 100`, refundCaseUnknown)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, id := range ids {
		c, err := svc.LoadRefundCase(ctx, id)
		if err != nil || c.CommandID == "" {
			continue
		}
		list, err := reader.GetRefundExecutions(ctx, &pb.GetRefundExecutionsRequest{CaseId: id})
		if err != nil {
			if logger != nil {
				logger.Warn("read refund executions", "case_id", id, "error", err)
			}
			continue
		}
		allSuccess, anyFailed := len(list.GetExecutions()) > 0, false
		var nos []string
		for _, e := range list.GetExecutions() {
			switch e.GetState() {
			case "SUCCEEDED":
				nos = append(nos, e.GetRefundNos()...)
			case "FAILED_PERMANENT", "FAILED":
				anyFailed = true
				allSuccess = false
			default:
				allSuccess = false
			}
		}
		if !allSuccess && !anyFailed {
			continue
		}
		if allSuccess {
			if _, err := svc.RefundCaseExecuted(ctx, id, c.CommandID, true, true, nos...); err != nil && logger != nil {
				logger.Warn("mark reconciled success", "case_id", id, "error", err)
			}
			continue
		}
		if _, err := svc.RefundCaseExecuted(ctx, id, c.CommandID, false, true); err != nil && logger != nil {
			logger.Warn("mark reconciled failure", "case_id", id, "error", err)
		}
	}
	return nil
}

func refreshRefundCaseMetrics(ctx context.Context, db *sql.DB) {
	rows, err := db.QueryContext(ctx, `SELECT state, COUNT(*) FROM refund_cases GROUP BY state`)
	if err == nil {
		defer func() { _ = rows.Close() }()
		metrics.RefundCaseBacklog.Reset()
		for rows.Next() {
			var state string
			var count float64
			if err := rows.Scan(&state, &count); err == nil {
				metrics.RefundCaseBacklog.WithLabelValues(state).Set(count)
			}
		}
		_ = rows.Err()
	}
	var oldest sql.NullFloat64
	_ = db.QueryRowContext(ctx, `SELECT TIMESTAMPDIFF(SECOND, MIN(updated_at), NOW(3)) FROM refund_cases
		WHERE state NOT IN (?,?,?,?,?)`, refundCaseSucceeded, refundCaseFailed, refundCaseCancelled,
		refundCaseDoneZero, refundCaseDone).Scan(&oldest)
	if oldest.Valid {
		metrics.RefundCaseOldestSeconds.Set(oldest.Float64)
	} else {
		metrics.RefundCaseOldestSeconds.Set(0)
	}
}
