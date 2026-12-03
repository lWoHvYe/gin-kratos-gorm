package order

import (
	"context"
	"database/sql"
	"log/slog"
	"time"
)

// RunRefundCaseExecutor scans ADMITTED leaf cases and moves them to EXECUTING
// with a refund.execute outbox event. It is safe to run multiple instances:
// ExecuteRefundCase CAS/idempotency ensures one winner.
func RunRefundCaseExecutor(ctx context.Context, database *sql.DB, svc *Service, logger *slog.Logger, interval time.Duration) {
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
			if err := runRefundCaseOnce(ctx, database, svc, logger); err != nil && logger != nil {
				logger.Error("refund case executor", "error", err)
			}
		}
	}
}

func runRefundCaseOnce(ctx context.Context, database *sql.DB, svc *Service, logger *slog.Logger) error {
	rows, err := database.QueryContext(ctx, `SELECT case_id FROM refund_cases
		WHERE state = ? AND kind <> ? ORDER BY updated_at LIMIT 100`, refundCaseAdmitted, refundKindTCCBatch)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := svc.ExecuteRefundCase(ctx, id); err != nil {
			if logger != nil {
				logger.Warn("refund case execute failed", "case_id", id, "error", err)
			}
		}
	}
	return nil
}
