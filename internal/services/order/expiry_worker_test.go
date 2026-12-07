package order

import (
	"bytes"
	"context"
	"database/sql"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"
)

func setExpired(t *testing.T, db *sql.DB, orderNo string, minutesAgo int) {
	t.Helper()
	if _, err := db.Exec(`UPDATE orders SET expire_at = DATE_SUB(NOW(3), INTERVAL ? MINUTE) WHERE order_no = ?`, minutesAgo, orderNo); err != nil {
		t.Fatal(err)
	}
}

func orderStatusOf(t *testing.T, db *sql.DB, orderNo string) string {
	t.Helper()
	var status string
	if err := db.QueryRow(`SELECT status FROM orders WHERE order_no = ?`, orderNo).Scan(&status); err != nil {
		t.Fatal(err)
	}
	return status
}

// TestRunExpiryCancelsOnlyExpiredPendingOrders runs the real expiry loop and
// asserts: expired PENDING_PAYMENT orders are cancelled; future PENDING_PAYMENT
// and PAID orders are untouched; an expired order whose cancel fails (refund in
// progress) does not block the rest of the batch.
func TestRunExpiryCancelsOnlyExpiredPendingOrders(t *testing.T) {
	db := orderTestDB(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	svc := settlementService(db)

	seedSettlementOrder(t, db, "ORD-EXP-OK", statusPendingPayment, 0, 0, refundStateNone)
	seedSettlementOrder(t, db, "ORD-EXP-FUTURE", statusPendingPayment, 0, 0, refundStateNone)
	seedSettlementOrder(t, db, "ORD-EXP-PAID", statusPaid, 1000, 0, refundStateNone)
	seedSettlementOrder(t, db, "ORD-EXP-REFUNDING", statusPendingPayment, 0, 0, refundStateRefunding)
	// The failing order must sort first: if the worker stopped on its error,
	// the later cancellable order would stay pending.
	setExpired(t, db, "ORD-EXP-REFUNDING", 2)
	setExpired(t, db, "ORD-EXP-OK", 1)
	setExpired(t, db, "ORD-EXP-PAID", 1)

	var logBuf bytes.Buffer
	done := make(chan struct{})
	var stopOnce sync.Once
	stop := func() {
		stopOnce.Do(func() {
			cancel()
			<-done
		})
	}
	defer stop()
	go func() {
		defer close(done)
		RunExpiry(ctx, db, svc, slog.New(slog.NewTextHandler(&logBuf, nil)), 20*time.Millisecond)
	}()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if orderStatusOf(t, db, "ORD-EXP-OK") == statusCancelled {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if got := orderStatusOf(t, db, "ORD-EXP-OK"); got != statusCancelled {
		t.Fatalf("expired pending order = %s, want CANCELLED", got)
	}
	// Let at least one full tick finish before asserting the untouched orders:
	// otherwise the same tick could still cancel them after the poll breaks.
	time.Sleep(200 * time.Millisecond)
	// Stop the worker before reading the shared log buffer (bytes.Buffer is not
	// safe for concurrent use).
	stop()
	if got := orderStatusOf(t, db, "ORD-EXP-FUTURE"); got != statusPendingPayment {
		t.Fatalf("future pending order = %s, want PENDING_PAYMENT", got)
	}
	if got := orderStatusOf(t, db, "ORD-EXP-PAID"); got != statusPaid {
		t.Fatalf("expired paid order = %s, want PAID", got)
	}
	if got := orderStatusOf(t, db, "ORD-EXP-REFUNDING"); got != statusPendingPayment {
		t.Fatalf("expired refunding order = %s, want unchanged PENDING_PAYMENT", got)
	}
	logText := logBuf.String()
	if !strings.Contains(logText, "ORD-EXP-REFUNDING") || !strings.Contains(logText, "refund is in progress") {
		t.Fatalf("missing per-order warn for the failing expiry: %s", logText)
	}
	if !strings.Contains(logText, "expired order scan") {
		t.Fatalf("missing expiry scan log: %s", logText)
	}

	var statusLogs, outbox int
	if err := db.QueryRow(`SELECT COUNT(*) FROM order_status_logs WHERE order_no = 'ORD-EXP-OK' AND to_status = ?`, statusCancelled).Scan(&statusLogs); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM outbox_events WHERE aggregate_id = 'ORD-EXP-OK' AND event_type = 'order.cancelled'`).Scan(&outbox); err != nil {
		t.Fatal(err)
	}
	if statusLogs != 1 || outbox != 1 {
		t.Fatalf("cancel side effects = logs %d / outbox %d, want 1/1", statusLogs, outbox)
	}
}
