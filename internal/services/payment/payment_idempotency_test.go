package payment

import (
	"context"
	"database/sql"
	"strings"
	"sync"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// idemOrderPort is the Order client used by the idempotency tests. The real
// CreateIntent validates the order owner/status/pay_cent, so the tests wire a
// fake instead of the nil ("Order validation skipped") test mode.
func idemOrderPort() *fakeOrderPort {
	return &fakeOrderPort{order: &pb.Order{
		OrderNo: "ORD-IDEM", UserId: 1, Status: "PENDING_PAYMENT", PayCent: 1000,
	}}
}

// addIntentIdempotencyKey mirrors migrations/payment/0001_init.sql
// uk_payment_intents_idem. paymentTestDB builds a minimal payment_intents
// table and omits this key, so the tests that exercise the idempotency
// contract add it explicitly.
func addIntentIdempotencyKey(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec(`ALTER TABLE payment_intents
		ADD UNIQUE KEY uk_payment_intents_idem (order_no, amount_cent, channel)`); err != nil {
		t.Fatalf("add payment_intents idempotency key: %v", err)
	}
}

// AC-C1: CreateIntent is idempotent by (order_no, amount_cent, channel). A
// retry returns the intent opened by the first call instead of opening a
// second one, while a different key (channel) is a distinct intent.
func TestCreateIntentIdempotentByOrderAmountChannel(t *testing.T) {
	db := paymentTestDB(t)
	addIntentIdempotencyKey(t, db)
	svc := New(db, idemOrderPort(), "", nil)
	ctx := context.Background()

	req := &pb.CreateIntentRequest{OrderNo: "ORD-IDEM", UserId: 1, AmountCent: 1000, Channel: "mock"}
	first, err := svc.CreateIntent(ctx, req)
	if err != nil {
		t.Fatalf("first CreateIntent: %v", err)
	}
	if first.GetPaymentNo() == "" {
		t.Fatal("first CreateIntent returned an empty payment_no")
	}
	second, err := svc.CreateIntent(ctx, req)
	if err != nil {
		t.Fatalf("retry CreateIntent must be idempotent: %v", err)
	}
	if second.GetPaymentNo() != first.GetPaymentNo() {
		t.Fatalf("retry payment_no = %q, want %q", second.GetPaymentNo(), first.GetPaymentNo())
	}
	if got := countPaymentRows(t, db, `SELECT COUNT(*) FROM payment_intents WHERE order_no = 'ORD-IDEM'`); got != 1 {
		t.Fatalf("intents after retry = %d, want 1", got)
	}

	// The idempotency key includes the channel: another channel is a new
	// intent, not a replay.
	other, err := svc.CreateIntent(ctx, &pb.CreateIntentRequest{
		OrderNo: "ORD-IDEM", UserId: 1, AmountCent: 1000, Channel: "alipay",
	})
	if err != nil {
		t.Fatalf("CreateIntent for another channel: %v", err)
	}
	if other.GetPaymentNo() == first.GetPaymentNo() {
		t.Fatalf("different channel reused intent %q", other.GetPaymentNo())
	}
	if got := countPaymentRows(t, db, `SELECT COUNT(*) FROM payment_intents WHERE order_no = 'ORD-IDEM'`); got != 2 {
		t.Fatalf("intents after second channel = %d, want 2", got)
	}
}

// AC-C1: concurrent calls with the same key create exactly one intent; the
// losing inserts must return the winner rather than failing or duplicating.
func TestCreateIntentConcurrentSameKeyReturnsOneIntent(t *testing.T) {
	db := paymentTestDB(t)
	addIntentIdempotencyKey(t, db)
	svc := New(db, idemOrderPort(), "", nil)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const n = 8
	start := make(chan struct{})
	var wg sync.WaitGroup
	nos := make([]string, n)
	errs := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			in, err := svc.CreateIntent(ctx, &pb.CreateIntentRequest{
				OrderNo: "ORD-IDEM-CONC", UserId: 1, AmountCent: 1000, Channel: "mock",
			})
			if err != nil {
				errs[i] = err
				return
			}
			nos[i] = in.GetPaymentNo()
		}(i)
	}
	close(start)
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Fatalf("concurrent CreateIntent[%d]: %v", i, err)
		}
	}
	for i := 1; i < n; i++ {
		if nos[i] != nos[0] {
			t.Fatalf("concurrent payment_no[%d] = %q, want %q", i, nos[i], nos[0])
		}
	}
	if got := countPaymentRows(t, db, `SELECT COUNT(*) FROM payment_intents WHERE order_no = 'ORD-IDEM-CONC'`); got != 1 {
		t.Fatalf("intents after concurrent create = %d, want 1", got)
	}
}

// AC-C2: a channel event id is bound to one payment. Reusing it for another
// payment must conflict before any side effect is applied to that payment.
func TestCallbackEventIDReusedForAnotherPaymentConflicts(t *testing.T) {
	db := paymentTestDB(t)
	settlementTaskTable(t, db)
	seedPaymentIntent(t, db, "PAY-IDEM-A", "ORD-IDEM-A", statusPending, 1000, 0, 0)
	seedPaymentIntent(t, db, "PAY-IDEM-B", "ORD-IDEM-B", statusPending, 1000, 0, 0)
	svc := New(db, idemOrderPort(), "", nil)
	ctx := context.Background()

	first := &pb.CallbackRequest{
		PaymentNo: "PAY-IDEM-A", Channel: "mock", EventId: "EV-IDEM-1",
		AmountCent: 1000, Status: "SUCCEEDED",
	}
	if _, err := svc.Callback(ctx, first); err != nil {
		t.Fatalf("first callback: %v", err)
	}

	reused := &pb.CallbackRequest{
		PaymentNo: "PAY-IDEM-B", Channel: "mock", EventId: "EV-IDEM-1",
		AmountCent: 1000, Status: "SUCCEEDED",
	}
	_, err := svc.Callback(ctx, reused)
	if !apperr.IsCode(err, apperr.CodeConflict) || !strings.Contains(err.Error(), "another payment") {
		t.Fatalf("reused event_id error = %v, want Conflict for another payment", err)
	}

	if got := countPaymentRows(t, db, `SELECT COUNT(*) FROM payment_callbacks WHERE event_id = 'EV-IDEM-1'`); got != 1 {
		t.Fatalf("callbacks for EV-IDEM-1 = %d, want 1", got)
	}
	var status string
	if err := db.QueryRow(`SELECT status FROM payment_intents WHERE payment_no = 'PAY-IDEM-B'`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != statusPending {
		t.Fatalf("PAY-IDEM-B status = %q, want %q", status, statusPending)
	}
	if got := countPaymentRows(t, db, `SELECT COUNT(*) FROM payment_settlement_tasks WHERE payment_no = 'PAY-IDEM-B'`); got != 0 {
		t.Fatalf("settlement tasks for PAY-IDEM-B = %d, want 0", got)
	}
	if got := countPaymentRows(t, db, `SELECT COUNT(*) FROM outbox_events WHERE aggregate_id = 'PAY-IDEM-B'`); got != 0 {
		t.Fatalf("outbox events for PAY-IDEM-B = %d, want 0", got)
	}
}
