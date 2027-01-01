package order

import (
	"context"
	"testing"
	"time"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

func refundCaseService(t *testing.T) (*Service, *fakeAllocationPayment) {
	db := refundCaseTestDB(t)
	pay := &fakeAllocationPayment{intents: []*pb.Intent{
		{PaymentNo: "P1", Status: "SUCCEEDED", AmountCent: 100, CapturedCent: 100},
	}}
	return &Service{db: db, now: time.Now, payments: pay}, pay
}

func TestRefundCaseServiceSubmitGetCancel(t *testing.T) {
	svc, _ := refundCaseService(t)
	ctx := context.Background()
	reply, err := svc.SubmitCase(ctx, &pb.RefundCaseSubmitRequest{
		CaseId: "S1", Kind: refundKindAfterSale, OrderNo: "O", Source: "aftersale", AmountCent: 100,
		Items: []*pb.RefundCaseItem{{ItemId: "I1", RefundId: "R1", AmountCent: 100}},
	})
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	if reply.GetState() != refundCaseRequested {
		t.Fatalf("state = %s", reply.GetState())
	}
	got, err := svc.GetCase(ctx, &pb.RefundCaseGetRequest{CaseId: "S1"})
	if err != nil || got.GetCaseId() != "S1" {
		t.Fatalf("get = %+v, %v", got, err)
	}
	if _, err := svc.CancelCase(ctx, &pb.RefundCaseGetRequest{CaseId: "S1"}); err != nil {
		t.Fatalf("cancel: %v", err)
	}
}

func TestRefundCaseServiceTCCBatchAndReview(t *testing.T) {
	svc, _ := refundCaseService(t)
	ctx := context.Background()
	reply, err := svc.CreateTCCBatch(ctx, &pb.TCCBatchCreateRequest{
		BatchId: "B1", OrderNo: "O", Source: "tcc",
		Groups: []*pb.TCCBatchGroup{{GroupNo: "G1", PaymentNo: "P1", RefundId: "R1", AmountCent: 100}},
	})
	if err != nil {
		t.Fatalf("batch: %v", err)
	}
	if reply.GetCaseId() != "B1" {
		t.Fatalf("batch reply = %+v", reply)
	}
	if _, err := svc.AdmissionResult(ctx, "B1:G1", "REVIEW_REQUIRED"); err != nil {
		t.Fatal(err)
	}
	rev, err := svc.CreateReviewCommand(ctx, &pb.RefundReviewCreateRequest{
		CommandId: "CMD", CaseId: "B1:G1", Action: "REARM", AmountCent: 100,
		OperatorId: 10, Ticket: "RVW:B1:G1", ExpiresAt: time.Now().Add(time.Hour).Format(time.RFC3339),
	})
	if err != nil {
		t.Fatalf("review create: %v", err)
	}
	if rev.GetState() != reviewCmdDraft {
		t.Fatalf("review state = %s", rev.GetState())
	}
	if _, err := svc.ApproveReviewCommand(ctx, &pb.RefundReviewDecisionRequest{CommandId: "CMD", UserId: 20}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ExecuteReviewCommand(ctx, &pb.RefundReviewDecisionRequest{CommandId: "CMD", UserId: 10}); err != nil {
		t.Fatal(err)
	}
}

func TestRefundCaseServiceConfirmZero(t *testing.T) {
	svc, _ := refundCaseService(t)
	ctx := context.Background()
	reply, err := svc.SubmitCase(ctx, &pb.RefundCaseSubmitRequest{
		CaseId: "Z-RPC", Kind: "ZERO", OrderNo: "O", Source: "system_zero", AmountCent: 0,
	})
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	if reply.GetState() != refundCaseRequested {
		t.Fatalf("state = %s", reply.GetState())
	}
	got, err := svc.ConfirmZeroCase(ctx, &pb.RefundCaseGetRequest{CaseId: "Z-RPC"})
	if err != nil {
		t.Fatalf("confirm: %v", err)
	}
	if got.GetState() != refundCaseDoneZero {
		t.Fatalf("confirmed state = %s", got.GetState())
	}
}

func TestPaymentCorrectionConsumerCreatesCase(t *testing.T) {
	svc, _ := refundCaseService(t)
	ctx := context.Background()
	payload := []byte(`{"payment_no":"PAY-COR","order_no":"O","amount_cent":100,"reason":"dup"}`)
	if err := handlePaymentCorrection(ctx, svc, payload); err != nil {
		t.Fatalf("correction: %v", err)
	}
	c, err := svc.LoadRefundCase(ctx, "pay:PAY-COR:dup")
	if err != nil {
		t.Fatalf("case: %v", err)
	}
	if c.Kind != refundKindCorrection || c.State != refundCaseAdmitted {
		t.Fatalf("case = %+v", c)
	}
}
