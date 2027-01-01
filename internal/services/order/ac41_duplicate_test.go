package order

import (
	"context"
	"strings"
	"sync"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// AC-41: a second successful capture for an already-paid order is rejected with
// the DUPLICATE_PAYMENT code (message-carried per ERRCODE-CLOSE-01) and the
// first effective payment is preserved.
func TestAC41SecondPaymentCarriesDuplicateCode(t *testing.T) {
	db := orderTestDB(t)
	svc := legacyService(db)
	seedTccOrder(t, db, "ORD-AC41", 1000, 1000, 0, 0, "PAY-AC41-A")
	ctx := context.Background()
	_, err := svc.MarkPaid(ctx, &pb.MarkPaidRequest{OrderNo: "ORD-AC41", PaymentNo: "PAY-AC41-B", PaidCent: 1000})
	if err == nil || !strings.Contains(err.Error(), "DUPLICATE_PAYMENT") {
		t.Fatalf("second payment error = %v, want DUPLICATE_PAYMENT", err)
	}
	var settlementNo string
	if err := db.QueryRow(`SELECT settlement_payment_no FROM orders WHERE order_no = 'ORD-AC41'`).Scan(&settlementNo); err != nil {
		t.Fatal(err)
	}
	if settlementNo != "PAY-AC41-A" {
		t.Fatalf("settlement_payment_no = %q, want the first payment", settlementNo)
	}
	if _, err := svc.TccConfirmMarkPaid(ctx, &pb.TccPaymentRequest{OrderNo: "ORD-AC41", PaymentNo: "PAY-AC41-B", PaidCent: 1000}); err == nil || !strings.Contains(err.Error(), "DUPLICATE_PAYMENT") {
		t.Fatalf("TCC confirm second payment error = %v, want DUPLICATE_PAYMENT", err)
	}
}

// AC-41 on the ALLOCATED (already-paid) lifecycle: a second payment gets the
// duplicate code, while the effective payment replays idempotently.
func TestAC41SecondPaymentOnAllocatedCarriesDuplicateCode(t *testing.T) {
	db := orderTestDB(t)
	svc := legacyService(db)
	seedTccOrder(t, db, "ORD-AC41-A2", 1000, 1000, 0, 0, "PAY-AC41-A")
	if _, err := db.Exec(`UPDATE orders SET status = 'ALLOCATED' WHERE order_no = 'ORD-AC41-A2'`); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := svc.MarkPaid(ctx, &pb.MarkPaidRequest{OrderNo: "ORD-AC41-A2", PaymentNo: "PAY-AC41-B", PaidCent: 1000}); err == nil || !strings.Contains(err.Error(), "DUPLICATE_PAYMENT") {
		t.Fatalf("second payment on ALLOCATED error = %v, want DUPLICATE_PAYMENT", err)
	}
	if _, err := svc.MarkPaid(ctx, &pb.MarkPaidRequest{OrderNo: "ORD-AC41-A2", PaymentNo: "PAY-AC41-A", PaidCent: 1000}); err != nil {
		t.Fatalf("effective payment replay on ALLOCATED = %v, want idempotent success", err)
	}
}

// AC-41 third clause: concurrent captures race on the PENDING_PAYMENT -> PAID
// CAS; the loser must get DUPLICATE_PAYMENT (so Payment refunds it), not a
// silent success.
func TestAC41ConcurrentMarkPaidLoserGetsDuplicateCode(t *testing.T) {
	db := orderTestDB(t)
	svc := legacyService(db)
	seedAC39PendingOrder(t, db, "ORD-AC41-C")
	ctx := context.Background()
	payments := []string{"PAY-AC41-C1", "PAY-AC41-C2"}
	results := make([]error, len(payments))
	var wg sync.WaitGroup
	for i, paymentNo := range payments {
		wg.Add(1)
		go func(i int, paymentNo string) {
			defer wg.Done()
			_, results[i] = svc.MarkPaid(ctx, &pb.MarkPaidRequest{OrderNo: "ORD-AC41-C", PaymentNo: paymentNo, PaidCent: 1000})
		}(i, paymentNo)
	}
	wg.Wait()
	success, duplicate := 0, 0
	for _, err := range results {
		switch {
		case err == nil:
			success++
		case strings.Contains(err.Error(), "DUPLICATE_PAYMENT"):
			duplicate++
		default:
			t.Fatalf("unexpected concurrent MarkPaid error: %v", err)
		}
	}
	if success != 1 || duplicate != 1 {
		t.Fatalf("concurrent result = %d success / %d duplicate, want 1/1 (results %v)", success, duplicate, results)
	}
	var settlementNo string
	if err := db.QueryRow(`SELECT settlement_payment_no FROM orders WHERE order_no = 'ORD-AC41-C'`).Scan(&settlementNo); err != nil {
		t.Fatal(err)
	}
	if settlementNo != payments[0] && settlementNo != payments[1] {
		t.Fatalf("settlement_payment_no = %q, want one of the two captures", settlementNo)
	}
}
