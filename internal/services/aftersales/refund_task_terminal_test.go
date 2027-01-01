package aftersales

import (
	"context"
	"strings"
	"testing"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// AC-27 / ADR-0007 §8 (Task state machine): a FAILED_PERMANENT refund task is terminal. The
// explicit Refund RPC must not reopen it; a new after-sale/refund_id is needed.
func TestRefundRPCDoesNotReopenFailedPermanentTask(t *testing.T) {
	db := afterSaleTestDB(t)
	svc, order, payment, _ := newAfterSaleTestService(t, db, "PAID")
	ctx := context.Background()
	first := createAfterSale(t, svc, typeRefundOnly, 600)
	approveAfterSale(t, svc, first.GetAfterSaleNo(), 600)
	// Keep the first attempt failing so the task stays live; otherwise the
	// inline processRefundTask could complete it before we mark it terminal.
	order.blockErr = apperr.Unavailable("order temporarily unavailable", nil)
	if _, err := svc.Refund(ctx, &pb.RefundAfterSaleRequest{AfterSaleNo: first.GetAfterSaleNo()}); err == nil {
		t.Fatal("first refund unexpectedly succeeded")
	}
	order.blockErr = nil
	if _, err := db.Exec(`UPDATE after_sale_refund_tasks
		SET status = 'FAILED_PERMANENT', attempts = 8, last_error = 'permanent',
		    lease_owner = '', lease_until = NULL
		WHERE after_sale_no = ?`, first.GetAfterSaleNo()); err != nil {
		t.Fatal(err)
	}
	beforeCalls := payment.refundCalls
	_, err := svc.Refund(ctx, &pb.RefundAfterSaleRequest{AfterSaleNo: first.GetAfterSaleNo()})
	if !apperr.IsCode(err, apperr.CodeConflict) || !strings.Contains(err.Error(), "REFUND_TASK_TERMINAL") {
		t.Fatalf("reopen error = %v, want REFUND_TASK_TERMINAL conflict", err)
	}
	var taskStatus, afterStatus string
	if err := db.QueryRow(`SELECT status FROM after_sale_refund_tasks WHERE after_sale_no = ?`,
		first.GetAfterSaleNo()).Scan(&taskStatus); err != nil {
		t.Fatal(err)
	}
	if taskStatus != taskFailed {
		t.Fatalf("task = %s, want FAILED_PERMANENT", taskStatus)
	}
	if err := db.QueryRow(`SELECT status FROM after_sales WHERE after_sale_no = ?`,
		first.GetAfterSaleNo()).Scan(&afterStatus); err != nil {
		t.Fatal(err)
	}
	if afterStatus != statusRefunding {
		t.Fatalf("after-sale = %s, want REFUNDING", afterStatus)
	}
	if payment.refundCalls != beforeCalls {
		t.Fatalf("payment calls changed %d -> %d", beforeCalls, payment.refundCalls)
	}

	// A new refund_id (new after-sale) is accepted and gets its own task. Use
	// an amount-only legacy row: the first item's quantity is already consumed.
	second, err := svc.CreateAfterSale(ctx, &pb.CreateAfterSaleRequest{
		OrderNo: "ORD-AS", UserId: 1, Type: typeRefundOnly, AmountCent: 400, Reason: "new refund",
	})
	if err != nil {
		t.Fatalf("new after-sale: %v", err)
	}
	approveAfterSale(t, svc, second.GetAfterSaleNo(), 400)
	if _, err := svc.Refund(ctx, &pb.RefundAfterSaleRequest{AfterSaleNo: second.GetAfterSaleNo()}); err != nil {
		t.Fatalf("new refund_id: %v", err)
	}
	if err := db.QueryRow(`SELECT status FROM after_sale_refund_tasks WHERE after_sale_no = ?`,
		second.GetAfterSaleNo()).Scan(&taskStatus); err != nil {
		t.Fatal(err)
	}
	if taskStatus == taskFailed {
		t.Fatalf("new refund task = FAILED_PERMANENT, want a fresh live task")
	}
}
