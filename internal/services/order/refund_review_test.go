package order

import (
	"context"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
)

func reviewCase(t *testing.T, svc *Service, id string, amount int64) {
	t.Helper()
	ctx := context.Background()
	c := &RefundCase{CaseID: id, Kind: refundKindAfterSale, OrderNo: "O", Source: "aftersale", AmountCent: amount}
	if _, err := svc.SubmitRefundCase(ctx, c, []RefundItem{{ItemID: id + "I", RefundID: id + "R", AmountCent: amount}}, []RefundAllocation{{PaymentNo: id + "P", AmountCent: amount}}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AdmissionResult(ctx, id, "REVIEW_REQUIRED"); err != nil {
		t.Fatal(err)
	}
}

func TestReviewCommandApproveExecute(t *testing.T) {
	db := refundCaseTestDB(t)
	svc := &Service{db: db, now: time.Now}
	ctx := context.Background()
	reviewCase(t, svc, "RV1", 100)
	cmd := &RefundReviewCommand{CommandID: "CMD1", CaseID: "RV1", Action: "REARM", AmountCent: 100,
		OperatorID: 10, Ticket: "RVW:RV1", ExpiresAt: time.Now().Add(time.Hour)}
	if err := svc.CreateRefundReviewCommand(ctx, cmd); err != nil {
		t.Fatal(err)
	}
	if err := svc.ApproveRefundReviewCommand(ctx, "CMD1", 20); err != nil {
		t.Fatal(err)
	}
	c, err := svc.ExecuteRefundReviewCommand(ctx, "CMD1", 10)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if c.State != refundCasePendingAdmission {
		t.Fatalf("state = %s", c.State)
	}
}

func TestReviewCommandHighAmountSecondApproval(t *testing.T) {
	db := refundCaseTestDB(t)
	svc := &Service{db: db, now: time.Now}
	ctx := context.Background()
	reviewCase(t, svc, "RV2", 100000)
	cmd := &RefundReviewCommand{CommandID: "CMD2", CaseID: "RV2", Action: "ABANDON", AmountCent: 100000,
		OperatorID: 10, Ticket: "RVW:RV2", OwnerApprovalRef: "OWNER", ExpiresAt: time.Now().Add(time.Hour)}
	if err := svc.CreateRefundReviewCommand(ctx, cmd); err != nil {
		t.Fatal(err)
	}
	if err := svc.ApproveRefundReviewCommand(ctx, "CMD2", 20); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ExecuteRefundReviewCommand(ctx, "CMD2", 10); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("execute without second approval = %v", err)
	}
	if err := svc.SecondApproveRefundReviewCommand(ctx, "CMD2", 20); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("same reviewer/authorizer = %v", err)
	}
	if err := svc.SecondApproveRefundReviewCommand(ctx, "CMD2", 30); err != nil {
		t.Fatalf("second approve: %v", err)
	}
	if _, err := svc.ExecuteRefundReviewCommand(ctx, "CMD2", 10); err != nil {
		t.Fatalf("execute: %v", err)
	}
}

func TestReviewCommandAbandonRequiresOwner(t *testing.T) {
	db := refundCaseTestDB(t)
	svc := &Service{db: db, now: time.Now}
	reviewCase(t, svc, "RV3", 100)
	cmd := &RefundReviewCommand{CommandID: "CMD3", CaseID: "RV3", Action: "ABANDON", AmountCent: 100,
		OperatorID: 10, Ticket: "RVW:RV3", ExpiresAt: time.Now().Add(time.Hour)}
	if err := svc.CreateRefundReviewCommand(context.Background(), cmd); !apperr.IsCode(err, apperr.CodeInvalidArgument) {
		t.Fatalf("abandon without owner = %v", err)
	}
}

func TestClaimRefundCase(t *testing.T) {
	db := refundCaseTestDB(t)
	svc := &Service{db: db, now: time.Now}
	reviewCase(t, svc, "RV4", 100)
	if err := svc.ClaimRefundCase(context.Background(), "RV4", 7, "RVW:RV4"); err != nil {
		t.Fatal(err)
	}
}

func TestReviewCommandExpiredRejected(t *testing.T) {
	db := refundCaseTestDB(t)
	svc := &Service{db: db, now: time.Now}
	ctx := context.Background()
	reviewCase(t, svc, "RVE", 100)
	cmd := &RefundReviewCommand{CommandID: "CMDE", CaseID: "RVE", Action: "REARM", AmountCent: 100,
		OperatorID: 10, Ticket: "RVW:RVE", ExpiresAt: time.Now().Add(time.Hour)}
	if err := svc.CreateRefundReviewCommand(ctx, cmd); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE refund_review_commands SET expires_at = DATE_SUB(NOW(3), INTERVAL 1 MINUTE) WHERE command_id='CMDE'`); err != nil {
		t.Fatal(err)
	}
	if err := svc.ApproveRefundReviewCommand(ctx, "CMDE", 20); !apperr.IsCode(err, apperr.CodeFailedPrecondition) && !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("expired approve = %v", err)
	}
}
