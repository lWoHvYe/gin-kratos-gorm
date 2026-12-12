package payment

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"gin-kratos-gorm/internal/platform/metrics"
)

const capturedUnsettledAfter = 30 * time.Minute

// RunCapturedUnsettledWorker refreshes the AC-61 overdue-capture gauge. It is
// read-only: it never retries, settles or refunds a task.
func RunCapturedUnsettledWorker(ctx context.Context, db *sql.DB, logger *slog.Logger, interval time.Duration) {
	if logger == nil {
		logger = slog.Default()
	}
	if interval <= 0 {
		interval = time.Minute
	}
	refresh := func() {
		if _, err := refreshCapturedUnsettled(ctx, db); err != nil {
			logger.Error("captured unsettled refresh", "error", err)
		}
		if _, err := refreshSettlementFailed(ctx, db); err != nil {
			logger.Error("settlement failed refresh", "error", err)
		}
	}
	refresh()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			refresh()
		}
	}
}

func refreshCapturedUnsettled(ctx context.Context, db *sql.DB) (int, error) {
	var count int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM payment_settlement_tasks
		WHERE state IN (?, ?) AND created_at <= NOW(3) - INTERVAL ? SECOND`,
		settlementPending, settlementProcessing, int(capturedUnsettledAfter.Seconds())).Scan(&count); err != nil {
		return 0, err
	}
	metrics.PaymentCapturedUnsettled.Set(float64(count))
	return count, nil
}

func refreshSettlementFailed(ctx context.Context, db *sql.DB) (int, error) {
	var count int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM payment_settlement_tasks
		WHERE state = ?`, settlementFailed).Scan(&count); err != nil {
		return 0, err
	}
	metrics.PaymentSettlementFailed.Set(float64(count))
	return count, nil
}
