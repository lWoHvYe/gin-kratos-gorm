package order

import (
	"context"
	"database/sql"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

func seedAC39PendingOrder(t *testing.T, db *sql.DB, orderNo string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO orders
		(order_no,user_id,status,total_cent,discount_cent,promotion_discount_cent,applied_promotions_json,
		 freight_cent,pay_cent,paid_cent,settlement_payment_no,refunded_cent,refund_status,refund_state,
		 receiver_name,receiver_phone,receiver_address,quote_id,client_request_id,
		 allocation_frozen_at,allocation_hash,package_count,warehouse_count,expire_at,created_at)
		VALUES (?,1,'PENDING_PAYMENT',1000,0,0,'[]',0,1000,0,'',0,'','NONE',
		 'A','1','R','','',NULL,'',1,1,NOW(3),NOW(3))`, orderNo); err != nil {
		t.Fatal(err)
	}
}

// AC-39: MarkPaid accepts only paid_cent == pay_cent. An underpay is as invalid
// as an overpay: it must not write PAID or touch inventory.
func TestAC39MarkPaidRequiresExactAmount(t *testing.T) {
	db := orderTestDB(t)
	svc := legacyService(db)
	seedAC39PendingOrder(t, db, "ORD-AC39")
	ctx := context.Background()
	for _, paid := range []int64{800, 1200} {
		if _, err := svc.MarkPaid(ctx, &pb.MarkPaidRequest{OrderNo: "ORD-AC39", PaymentNo: "PAY-AC39", PaidCent: paid}); err == nil {
			t.Fatalf("paid=%d was accepted", paid)
		}
		if got := orderStatus(t, db, "ORD-AC39"); got != statusPendingPayment {
			t.Fatalf("order status after paid=%d = %q, want PENDING_PAYMENT", paid, got)
		}
		var paidCent int64
		if err := db.QueryRow(`SELECT paid_cent FROM orders WHERE order_no = 'ORD-AC39'`).Scan(&paidCent); err != nil {
			t.Fatal(err)
		}
		if paidCent != 0 {
			t.Fatalf("paid_cent after paid=%d = %d, want 0", paid, paidCent)
		}
	}
}

// AC-39 also binds the TCC writers: a TCC try/confirm with paid_cent != pay_cent
// must not reach PAID.
func TestAC39TccMarkPaidRequiresExactAmount(t *testing.T) {
	db := orderTestDB(t)
	svc := legacyService(db)
	seedAC39PendingOrder(t, db, "ORD-AC39-T")
	ctx := context.Background()
	req := &pb.TccPaymentRequest{OrderNo: "ORD-AC39-T", PaymentNo: "PAY-AC39-T", PaidCent: 800}
	if _, err := svc.TccTryMarkPaid(ctx, req); err == nil {
		t.Fatal("TccTryMarkPaid accepted an underpay")
	}
	if _, err := svc.TccConfirmMarkPaid(ctx, req); err == nil {
		t.Fatal("TccConfirmMarkPaid accepted an underpay")
	}
	if got := orderStatus(t, db, "ORD-AC39-T"); got != statusPendingPayment {
		t.Fatalf("order status after TCC underpay = %q, want PENDING_PAYMENT", got)
	}
}
