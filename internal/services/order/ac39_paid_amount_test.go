package order

import (
	"context"
	"testing"

	pb "gin-kratos-gorm/api/gen/mall/v1"
)

// AC-39: MarkPaid accepts only paid_cent == pay_cent. An underpay is as invalid
// as an overpay: it must not write PAID or touch inventory.
func TestAC39MarkPaidRequiresExactAmount(t *testing.T) {
	db := orderTestDB(t)
	svc := legacyService(db)
	if _, err := db.Exec(`INSERT INTO orders
		(order_no,user_id,status,total_cent,discount_cent,promotion_discount_cent,applied_promotions_json,
		 freight_cent,pay_cent,paid_cent,settlement_payment_no,refunded_cent,refund_status,refund_state,
		 receiver_name,receiver_phone,receiver_address,quote_id,client_request_id,
		 allocation_frozen_at,allocation_hash,package_count,warehouse_count,expire_at,created_at)
		VALUES ('ORD-AC39',1,'PENDING_PAYMENT',1000,0,0,'[]',0,1000,0,'',0,'','NONE',
		 'A','1','R','','',NULL,'',1,1,NOW(3),NOW(3))`); err != nil {
		t.Fatal(err)
	}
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
