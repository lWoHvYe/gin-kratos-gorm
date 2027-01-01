package order

import (
	"context"
	"testing"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"google.golang.org/grpc"
)

type fakeAllocationPayment struct {
	intents []*pb.Intent
}

func (f *fakeAllocationPayment) GetIntent(context.Context, *pb.GetIntentRequest, ...grpc.CallOption) (*pb.Intent, error) {
	return nil, apperr.NotFound("not found")
}
func (f *fakeAllocationPayment) ListOrderIntents(context.Context, *pb.ListOrderIntentsRequest, ...grpc.CallOption) (*pb.IntentList, error) {
	return &pb.IntentList{Intents: f.intents}, nil
}
func (f *fakeAllocationPayment) GetRefundByKey(context.Context, *pb.GetRefundByKeyRequest, ...grpc.CallOption) (*pb.Refund, error) {
	return nil, apperr.NotFound("not found")
}
func (f *fakeAllocationPayment) RefundBatch(context.Context, *pb.RefundBatchRequest, ...grpc.CallOption) (*pb.RefundBatchReply, error) {
	return nil, apperr.Unavailable("not configured", nil)
}
func (f *fakeAllocationPayment) Refund(context.Context, *pb.RefundRequest, ...grpc.CallOption) (*pb.Empty, error) {
	return nil, apperr.Unavailable("not configured", nil)
}

func TestPlanRefundAllocations(t *testing.T) {
	svc := &Service{payments: &fakeAllocationPayment{intents: []*pb.Intent{
		{PaymentNo: "P1", Status: "SUCCEEDED", AmountCent: 600, CapturedCent: 600, RefundedCent: 100},
		{PaymentNo: "P2", Status: "SUCCEEDED", AmountCent: 400, CapturedCent: 400},
		{PaymentNo: "P3", Status: "FAILED", AmountCent: 999, CapturedCent: 0},
		{PaymentNo: "P4", Status: "SUCCEEDED", AmountCent: 500, CapturedCent: 500, NonEffective: true},
	}}}
	allocs, err := svc.PlanRefundAllocations(context.Background(), "O", 700)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if len(allocs) != 2 || allocs[0].PaymentNo != "P1" || allocs[0].AmountCent != 500 || allocs[1].PaymentNo != "P2" || allocs[1].AmountCent != 200 {
		t.Fatalf("allocs = %+v", allocs)
	}
	if _, err := svc.PlanRefundAllocations(context.Background(), "O", 1000); !apperr.IsCode(err, apperr.CodeFailedPrecondition) {
		t.Fatalf("insufficient = %v", err)
	}
}
