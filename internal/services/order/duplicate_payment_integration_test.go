package order

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

func TestAC45TccConfirmRejectsSecondPayment(t *testing.T) {
	db := orderTestDB(t)
	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	ctx := context.Background()
	if _, err := db.Exec(`INSERT INTO orders
		(order_no,user_id,status,total_cent,discount_cent,promotion_discount_cent,applied_promotions_json,
		 freight_cent,pay_cent,paid_cent,settlement_payment_no,refunded_cent,refund_status,refund_state,
		 receiver_name,receiver_phone,receiver_address,quote_id,client_request_id,
		 allocation_frozen_at,allocation_hash,package_count,warehouse_count,expire_at,created_at)
		VALUES ('ORD-DUP',1,'PENDING_PAYMENT',10000,0,0,'[]',0,10000,0,'',0,'','NONE',
		 'A','1','R','','',NULL,'',1,1,NOW(3),NOW(3))`); err != nil {
		t.Fatal(err)
	}
	type orderFacts struct {
		status, paymentNo              string
		paid                           int64
		logs, events, admissions, apps int
	}
	snapshot := func() orderFacts {
		t.Helper()
		var f orderFacts
		if err := db.QueryRow(`SELECT status, paid_cent, settlement_payment_no
			FROM orders WHERE order_no = 'ORD-DUP'`).Scan(&f.status, &f.paid, &f.paymentNo); err != nil {
			t.Fatal(err)
		}
		f.logs = countRows(t, db, `SELECT COUNT(*) FROM order_status_logs WHERE order_no = 'ORD-DUP'`)
		f.events = countRows(t, db, `SELECT COUNT(*) FROM outbox_events WHERE aggregate_id = 'ORD-DUP'`)
		f.admissions = countRows(t, db, `SELECT COUNT(*) FROM order_refund_admissions WHERE order_no = 'ORD-DUP'`)
		f.apps = countRows(t, db, `SELECT COUNT(*) FROM refund_applications WHERE order_no = 'ORD-DUP'`)
		return f
	}
	first := &pb.TccPaymentRequest{OrderNo: "ORD-DUP", PaymentNo: "PAY-A", PaidCent: 10000}
	if _, err := svc.TccConfirmMarkPaid(ctx, first); err != nil {
		t.Fatalf("first confirm: %v", err)
	}
	before := snapshot()
	second := &pb.TccPaymentRequest{OrderNo: "ORD-DUP", PaymentNo: "PAY-B", PaidCent: 10000}
	_, err := svc.TccConfirmMarkPaid(ctx, second)
	if err == nil || !strings.Contains(err.Error(), "DUPLICATE_PAYMENT") {
		t.Fatalf("second payment error = %v, want DUPLICATE_PAYMENT", err)
	}
	// AC-45: the rejected second payment must not move the order or write any
	// inventory/outbox/refund/ledger side effect.
	if after := snapshot(); after != before {
		t.Fatalf("second payment side effects: before=%+v after=%+v", before, after)
	}
	// The same payment identity is still idempotent, with no extra side effects.
	if _, err := svc.TccConfirmMarkPaid(ctx, first); err != nil {
		t.Fatalf("same payment retry: %v", err)
	}
	if after := snapshot(); after != before {
		t.Fatalf("same payment retry side effects: before=%+v after=%+v", before, after)
	}
}

func TestTccConfirmIdempotentOnAllocatedSamePayment(t *testing.T) {
	db := orderTestDB(t)
	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	ctx := context.Background()
	if _, err := db.Exec(`INSERT INTO orders
		(order_no,user_id,status,total_cent,discount_cent,promotion_discount_cent,applied_promotions_json,
		 freight_cent,pay_cent,paid_cent,settlement_payment_no,refunded_cent,refund_status,refund_state,
		 receiver_name,receiver_phone,receiver_address,quote_id,client_request_id,
		 allocation_frozen_at,allocation_hash,package_count,warehouse_count,expire_at,created_at)
		VALUES ('ORD-ALLOC','1','ALLOCATED',10000,0,0,'[]',0,10000,10000,'PAY-ALLOC',0,'','NONE',
		 'A','1','R','','',NOW(3),'h',1,1,NOW(3),NOW(3))`); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.TccTryMarkPaid(ctx, &pb.TccPaymentRequest{OrderNo: "ORD-ALLOC", PaymentNo: "PAY-ALLOC", PaidCent: 10000}); err != nil {
		t.Fatalf("same payment try on ALLOCATED: %v", err)
	}
	if _, err := svc.TccTryMarkPaid(ctx, &pb.TccPaymentRequest{OrderNo: "ORD-ALLOC", PaymentNo: "PAY-OTHER", PaidCent: 10000}); err == nil {
		t.Fatal("different payment try on ALLOCATED accepted")
	}
	if _, err := svc.TccConfirmMarkPaid(ctx, &pb.TccPaymentRequest{OrderNo: "ORD-ALLOC", PaymentNo: "PAY-ALLOC", PaidCent: 10000}); err != nil {
		t.Fatalf("same payment on ALLOCATED: %v", err)
	}
	if _, err := svc.TccConfirmMarkPaid(ctx, &pb.TccPaymentRequest{OrderNo: "ORD-ALLOC", PaymentNo: "PAY-OTHER", PaidCent: 10000}); err == nil {
		t.Fatal("different payment on ALLOCATED accepted")
	}
}
