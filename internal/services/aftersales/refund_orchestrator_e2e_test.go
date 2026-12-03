package aftersales

import (
	"context"
	"database/sql"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"

	pb "gin-kratos-gorm/api/gen/mall/v1"
	ordersvc "gin-kratos-gorm/internal/services/order"

	"google.golang.org/grpc"
)

type fakeRefundCaseService struct {
	pb.RefundCaseServiceClient
	submitCalls  int
	confirmCalls int
	amount       int64
	kind         string
}

func (f *fakeRefundCaseService) SubmitCase(_ context.Context, in *pb.RefundCaseSubmitRequest, _ ...grpc.CallOption) (*pb.RefundCaseReply, error) {
	f.submitCalls++
	f.amount = in.GetAmountCent()
	f.kind = in.GetKind()
	return &pb.RefundCaseReply{CaseId: in.GetCaseId(), RefundId: in.GetRefundId(), State: "REQUESTED", AmountCent: in.GetAmountCent()}, nil
}

func (f *fakeRefundCaseService) ConfirmZeroCase(_ context.Context, in *pb.RefundCaseGetRequest, _ ...grpc.CallOption) (*pb.RefundCaseReply, error) {
	f.confirmCalls++
	return &pb.RefundCaseReply{CaseId: in.GetCaseId(), State: "DONE_ZERO"}, nil
}

func TestRefundOrchestratorZeroCase(t *testing.T) {
	db := afterSaleTestDB(t)
	order := &fakeZeroOrderService{order: zeroTestOrder(), db: db, s19: map[string]*pb.AdmitRefundReply{}}
	cases := &fakeRefundCaseService{}
	svc := NewWithOptions(db, nil, &fakePaymentService{captured: 0}, &fakeInventoryService{}, order,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		Options{RefundOrchestratorEnabled: true, RefundCases: cases})
	created, err := svc.CreateAfterSale(context.Background(), &pb.CreateAfterSaleRequest{
		OrderNo: "ORD-ZERO", UserId: 1, Type: typeRefundOnly, AmountCent: 0, Reason: "zero",
		Items: []*pb.AfterSaleItem{{SkuId: 1, Quantity: 1, LineNo: 1, GroupNo: "G1"}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := svc.Approve(context.Background(), &pb.ApproveRequest{AfterSaleNo: created.GetAfterSaleNo(), Approved: true}); err != nil {
		t.Fatalf("approve: %v", err)
	}
	if _, err := svc.Refund(context.Background(), &pb.RefundAfterSaleRequest{AfterSaleNo: created.GetAfterSaleNo()}); err != nil {
		t.Fatalf("refund: %v", err)
	}
	if cases.submitCalls != 1 || cases.confirmCalls != 1 || cases.kind != "ZERO" || cases.amount != 0 {
		t.Fatalf("case = %d/%d/%s/%d", cases.submitCalls, cases.confirmCalls, cases.kind, cases.amount)
	}
	assertZeroRefunded(t, db, created.GetAfterSaleNo())
}

func TestRefundOrchestratorAfterSaleNoDirectPayment(t *testing.T) {
	db := afterSaleTestDB(t)
	order := &fakeOrderService{order: &pb.Order{
		OrderNo: "ORD-AS", UserId: 1, Status: "PAID", PaidCent: 1000, RefundState: "NONE",
		Items: []*pb.OrderItem{{SkuId: 1, Quantity: 1, LineNo: 1, GroupNo: "G1", PriceCent: 600, LinePaidCent: 600, UnitPaidCent: 600, WarehouseId: 1}},
	}}
	payment := &fakePaymentService{captured: 1000}
	cases := &fakeRefundCaseService{}
	svc := NewWithOptions(db, nil, payment, &fakeInventoryService{}, order, slog.New(slog.NewTextHandler(io.Discard, nil)),
		Options{RefundOrchestratorEnabled: true, RefundCases: cases})
	as, err := svc.CreateAfterSale(context.Background(), &pb.CreateAfterSaleRequest{
		OrderNo: "ORD-AS", UserId: 1, Type: typeRefundOnly, AmountCent: 600, Reason: "test",
		Items: []*pb.AfterSaleItem{{SkuId: 1, Quantity: 1, LineNo: 1, GroupNo: "G1"}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := svc.Approve(context.Background(), &pb.ApproveRequest{AfterSaleNo: as.GetAfterSaleNo(), Approved: true, Reason: "test"}); err != nil {
		t.Fatalf("approve: %v", err)
	}

	if _, err := svc.Refund(context.Background(), &pb.RefundAfterSaleRequest{AfterSaleNo: as.GetAfterSaleNo()}); err != nil {
		t.Fatalf("refund: %v", err)
	}
	if cases.submitCalls != 1 || cases.amount != 600 {
		t.Fatalf("case submit = %d/%d", cases.submitCalls, cases.amount)
	}
	if payment.refundCalls != 0 {
		t.Fatalf("direct Payment.RefundOrder called %d times with orchestrator on", payment.refundCalls)
	}
	var afterStatus, taskStatus, pendingState string
	var pendingCent int64
	if err := db.QueryRow(`SELECT status FROM after_sales WHERE after_sale_no=?`, as.GetAfterSaleNo()).Scan(&afterStatus); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT status FROM after_sale_refund_tasks WHERE after_sale_no=?`, as.GetAfterSaleNo()).Scan(&taskStatus); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT state, refund_cent FROM after_sale_refund_cases WHERE after_sale_no=?`, as.GetAfterSaleNo()).
		Scan(&pendingState, &pendingCent); err != nil {
		t.Fatal(err)
	}
	if afterStatus != statusRefunding || taskStatus != taskProcessing || pendingState != "PENDING" || pendingCent != 600 {
		t.Fatalf("waiting state = %s/%s/%s/%d", afterStatus, taskStatus, pendingState, pendingCent)
	}

	if err := svc.applyRefundCaseResult(context.Background(), as.GetAfterSaleNo(), "SUCCEEDED", []string{"RFD-E2E"}); err != nil {
		t.Fatalf("case result: %v", err)
	}
	var refundNo string
	var refunded int64
	if err := db.QueryRow(`SELECT status, refund_no, refunded_cent FROM after_sales WHERE after_sale_no=?`, as.GetAfterSaleNo()).
		Scan(&afterStatus, &refundNo, &refunded); err != nil {
		t.Fatal(err)
	}
	if afterStatus != statusRefunded || refundNo != "RFD-E2E" || refunded != 600 {
		t.Fatalf("after = %s/%s/%d", afterStatus, refundNo, refunded)
	}
	if err := db.QueryRow(`SELECT status FROM after_sale_refund_tasks WHERE after_sale_no=?`, as.GetAfterSaleNo()).Scan(&taskStatus); err != nil {
		t.Fatal(err)
	}
	if taskStatus != taskDone {
		t.Fatalf("task = %s", taskStatus)
	}
	var lineRefunded int64
	if err := db.QueryRow(`SELECT refunded_amount_cent FROM after_sale_line_ledger WHERE order_no='ORD-AS' AND line_no=1`).
		Scan(&lineRefunded); err != nil {
		t.Fatal(err)
	}
	if lineRefunded != 600 {
		t.Fatalf("line ledger = %d", lineRefunded)
	}
	if payment.refundCalls != 0 {
		t.Fatalf("direct Payment.RefundOrder called after case completion: %d", payment.refundCalls)
	}
}

func TestRefundOrchestratorZeroShortage(t *testing.T) {
	db := afterSaleTestDB(t)
	order := &fakeZeroOrderService{order: zeroTestOrder(), db: db, s19: map[string]*pb.AdmitRefundReply{}}
	cases := &fakeRefundCaseService{}
	svc := NewWithOptions(db, nil, &fakePaymentService{captured: 0}, &fakeInventoryService{}, order,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		Options{RefundOrchestratorEnabled: true, RefundCases: cases})
	event := shortageResolvedEvent{
		OrderNo: "ORD-ZERO", GroupNo: "G1", Status: shortageResolved, Resolution: "REFUND",
		ReasonCode: "SHORTAGE_DEFAULT",
		Items: []struct {
			LineNo   int32 `json:"line_no"`
			SkuID    int64 `json:"sku_id"`
			Quantity int32 `json:"quantity"`
		}{{LineNo: 1, SkuID: 1, Quantity: 1}},
	}
	if err := svc.createSystemRefund(context.Background(), event); err != nil {
		t.Fatalf("shortage create: %v", err)
	}
	var afterSaleNo string
	if err := db.QueryRow(`SELECT after_sale_no FROM after_sales WHERE order_no='ORD-ZERO'`).Scan(&afterSaleNo); err != nil {
		t.Fatal(err)
	}
	if err := svc.processRefundTask(context.Background(), afterSaleNo); err != nil {
		t.Fatalf("worker: %v", err)
	}
	if cases.submitCalls != 1 || cases.confirmCalls != 1 || cases.kind != "ZERO" {
		t.Fatalf("zero shortage case = %d/%d/%s", cases.submitCalls, cases.confirmCalls, cases.kind)
	}
	assertZeroRefunded(t, db, afterSaleNo)
}

func TestRefundOrchestratorPositiveShortage(t *testing.T) {
	db := afterSaleTestDB(t)
	order := &fakeOrderService{order: positiveTestOrder(), db: db}
	payment := &fakePaymentService{captured: 1000}
	cases := &fakeRefundCaseService{}
	svc := NewWithOptions(db, nil, payment, &fakeInventoryService{}, order,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		Options{RefundOrchestratorEnabled: true, RefundCases: cases})
	event := shortageResolvedEvent{
		OrderNo: "ORD-POS", GroupNo: "G1", Status: shortageResolved, Resolution: "REFUND",
		ReasonCode: "SHORTAGE_DEFAULT",
		Items: []struct {
			LineNo   int32 `json:"line_no"`
			SkuID    int64 `json:"sku_id"`
			Quantity int32 `json:"quantity"`
		}{{LineNo: 1, SkuID: 1, Quantity: 1}},
	}
	if err := svc.createSystemRefund(context.Background(), event); err != nil {
		t.Fatalf("shortage create: %v", err)
	}
	var afterSaleNo string
	if err := db.QueryRow(`SELECT after_sale_no FROM after_sales WHERE order_no='ORD-POS' AND source='system'`).Scan(&afterSaleNo); err != nil {
		t.Fatal(err)
	}
	if err := svc.processRefundTask(context.Background(), afterSaleNo); err != nil {
		t.Fatalf("worker: %v", err)
	}
	if cases.submitCalls != 1 || cases.amount <= 0 {
		t.Fatalf("positive shortage case = %d/%d", cases.submitCalls, cases.amount)
	}
	if payment.refundCalls != 0 {
		t.Fatalf("direct payment = %d", payment.refundCalls)
	}
	var state string
	if err := db.QueryRow(`SELECT status FROM after_sales WHERE after_sale_no=?`, afterSaleNo).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != statusRefunding {
		t.Fatalf("positive shortage status = %s", state)
	}
}

func TestRefundOrchestratorMissingClientFailsClosed(t *testing.T) {
	db := afterSaleTestDB(t)
	order := &fakeOrderService{order: &pb.Order{
		OrderNo: "ORD-AS", UserId: 1, Status: "PAID", PaidCent: 1000, RefundState: "NONE",
		Items: []*pb.OrderItem{{SkuId: 1, Quantity: 1, LineNo: 1, GroupNo: "G1", PriceCent: 600, LinePaidCent: 600, UnitPaidCent: 600, WarehouseId: 1}},
	}}
	payment := &fakePaymentService{captured: 1000}
	svc := NewWithOptions(db, nil, payment, &fakeInventoryService{}, order,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		Options{RefundOrchestratorEnabled: true, RefundCases: nil})
	as, err := svc.CreateAfterSale(context.Background(), &pb.CreateAfterSaleRequest{
		OrderNo: "ORD-AS", UserId: 1, Type: typeRefundOnly, AmountCent: 600, Reason: "test",
		Items: []*pb.AfterSaleItem{{SkuId: 1, Quantity: 1, LineNo: 1, GroupNo: "G1"}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := svc.Approve(context.Background(), &pb.ApproveRequest{AfterSaleNo: as.GetAfterSaleNo(), Approved: true}); err != nil {
		t.Fatalf("approve: %v", err)
	}
	if _, err := svc.Refund(context.Background(), &pb.RefundAfterSaleRequest{AfterSaleNo: as.GetAfterSaleNo()}); err == nil {
		t.Fatal("expected fail-closed error")
	}
	if payment.refundCalls != 0 {
		t.Fatalf("direct Payment.RefundOrder called %d times", payment.refundCalls)
	}
}

func applyOrderRefundCaseSchema(t *testing.T, db *sql.DB) {
	t.Helper()
	for _, name := range []string{"0027_refund_cases.sql", "0028_refund_case_refund_id.sql"} {
		raw, err := os.ReadFile("../../../migrations/order/" + name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		var lines []string
		for _, line := range strings.Split(string(raw), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "--") {
				continue
			}
			lines = append(lines, line)
		}
		for _, stmt := range strings.Split(strings.Join(lines, "\n"), ";") {
			stmt = strings.TrimSpace(stmt)
			if stmt == "" {
				continue
			}
			if _, err := db.Exec(stmt); err != nil {
				t.Fatalf("apply %s: %v\n%s", name, err, stmt)
			}
		}
	}
}

type realOrderCaseClient struct {
	pb.RefundCaseServiceClient
	svc *ordersvc.Service
}

func (c *realOrderCaseClient) SubmitCase(ctx context.Context, in *pb.RefundCaseSubmitRequest, _ ...grpc.CallOption) (*pb.RefundCaseReply, error) {
	return c.svc.SubmitCase(ctx, in)
}

func (c *realOrderCaseClient) ConfirmZeroCase(ctx context.Context, in *pb.RefundCaseGetRequest, _ ...grpc.CallOption) (*pb.RefundCaseReply, error) {
	return c.svc.ConfirmZeroCase(ctx, in)
}

func TestRefundOrchestratorRealOrderZeroCase(t *testing.T) {
	db := afterSaleTestDB(t)
	applyOrderRefundCaseSchema(t, db)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	osvc := ordersvc.New(db, nil, logger, nil, nil, nil, nil)
	order := &fakeZeroOrderService{order: zeroTestOrder(), db: db, s19: map[string]*pb.AdmitRefundReply{}}
	svc := NewWithOptions(db, nil, &fakePaymentService{captured: 0}, &fakeInventoryService{}, order, logger,
		Options{RefundOrchestratorEnabled: true, RefundCases: &realOrderCaseClient{svc: osvc}})
	created, err := svc.CreateAfterSale(context.Background(), &pb.CreateAfterSaleRequest{
		OrderNo: "ORD-ZERO", UserId: 1, Type: typeRefundOnly, AmountCent: 0, Reason: "zero",
		Items: []*pb.AfterSaleItem{{SkuId: 1, Quantity: 1, LineNo: 1, GroupNo: "G1"}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := svc.Approve(context.Background(), &pb.ApproveRequest{AfterSaleNo: created.GetAfterSaleNo(), Approved: true}); err != nil {
		t.Fatalf("approve: %v", err)
	}
	if _, err := svc.Refund(context.Background(), &pb.RefundAfterSaleRequest{AfterSaleNo: created.GetAfterSaleNo()}); err != nil {
		t.Fatalf("refund: %v", err)
	}
	var state string
	if err := db.QueryRow(`SELECT state FROM refund_cases WHERE case_id=?`, created.GetAfterSaleNo()).Scan(&state); err != nil {
		t.Fatalf("load real case: %v", err)
	}
	if state != "DONE_ZERO" {
		t.Fatalf("real case state = %s", state)
	}
}
