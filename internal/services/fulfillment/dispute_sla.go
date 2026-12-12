package fulfillment

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"gin-kratos-gorm/internal/platform/metrics"
)

const receiptDisputeSLAInterval = time.Minute

// RunReceiptDisputeSLAWorker refreshes the AC-22 overdue gauge. It is
// read-only: it never closes, resolves or mutates a dispute.
func RunReceiptDisputeSLAWorker(ctx context.Context, db *sql.DB, logger *slog.Logger, interval time.Duration) {
	if interval <= 0 {
		interval = receiptDisputeSLAInterval
	}
	refresh := func() {
		if _, err := refreshReceiptDisputeOverdue(ctx, db); err != nil {
			logger.Error("receipt dispute SLA refresh", "error", err)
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

func refreshReceiptDisputeOverdue(ctx context.Context, db *sql.DB) (int, error) {
	var overdue int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM delivery_disputes
		WHERE status = ? AND deadline_at <= NOW(3)`, disputeOpen).Scan(&overdue); err != nil {
		return 0, err
	}
	metrics.ReceiptDisputeOverdue.Set(float64(overdue))
	return overdue, nil
}
