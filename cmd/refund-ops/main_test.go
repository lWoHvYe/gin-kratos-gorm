package main

import (
	"context"
	"os"
	"strings"
	"testing"

	pb "gin-kratos-gorm/api/gen/mall/v1"

	"google.golang.org/grpc"
)

type fakeClient struct {
	queueReq   *pb.RefundOpsQueueRequest
	requestReq *pb.RefundOpsRequestAction
	executeReq *pb.RefundOpsExecuteRequest
}

func (f *fakeClient) Queue(_ context.Context, in *pb.RefundOpsQueueRequest, _ ...grpc.CallOption) (*pb.RefundOpsQueueReply, error) {
	f.queueReq = in
	return &pb.RefundOpsQueueReply{Items: []*pb.RefundOpsQueueItem{{RefundId: "R1"}}}, nil
}
func (f *fakeClient) Request(_ context.Context, in *pb.RefundOpsRequestAction, _ ...grpc.CallOption) (*pb.RefundOpsActionReply, error) {
	f.requestReq = in
	return &pb.RefundOpsActionReply{AuthorizationId: in.GetAuthorizationId(), State: "DRAFT"}, nil
}
func (f *fakeClient) Approve(context.Context, *pb.RefundOpsApproveRequest, ...grpc.CallOption) (*pb.RefundOpsActionReply, error) {
	return &pb.RefundOpsActionReply{}, nil
}
func (f *fakeClient) Review(context.Context, *pb.RefundOpsReviewRequest, ...grpc.CallOption) (*pb.RefundOpsActionReply, error) {
	return &pb.RefundOpsActionReply{}, nil
}
func (f *fakeClient) Claim(context.Context, *pb.RefundOpsClaimRequest, ...grpc.CallOption) (*pb.RefundOpsActionReply, error) {
	return &pb.RefundOpsActionReply{}, nil
}
func (f *fakeClient) Execute(_ context.Context, in *pb.RefundOpsExecuteRequest, _ ...grpc.CallOption) (*pb.RefundOpsActionReply, error) {
	f.executeReq = in
	return &pb.RefundOpsActionReply{AuthorizationId: in.GetAuthorizationId(), State: "EXECUTING"}, nil
}
func (f *fakeClient) Retry(context.Context, *pb.RefundOpsRetryRequest, ...grpc.CallOption) (*pb.RefundOpsActionReply, error) {
	return &pb.RefundOpsActionReply{}, nil
}

func runForTest(t *testing.T, args ...string) (string, *fakeClient) {
	t.Helper()
	fake := &fakeClient{}
	file, err := os.CreateTemp(t.TempDir(), "refund-ops-*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	if err := run(context.Background(), "tok", args, fake, file); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatal(err)
	}
	return string(body), fake
}

func TestRunQueueAndExecute(t *testing.T) {
	body, fake := runForTest(t, "queue", "-limit", "5")
	if fake.queueReq.GetLimit() != 5 || fake.queueReq.GetToken() != "tok" {
		t.Fatalf("queue request = %+v", fake.queueReq)
	}
	if !strings.Contains(body, `"refund_id": "R1"`) {
		t.Fatalf("queue output = %s", body)
	}

	body, fake = runForTest(t, "execute", "-authorization-id", "AUTH-1")
	if fake.executeReq.GetAuthorizationId() != "AUTH-1" || fake.executeReq.GetToken() != "tok" {
		t.Fatalf("execute request = %+v", fake.executeReq)
	}
	if !strings.Contains(body, `"state": "EXECUTING"`) {
		t.Fatalf("execute output = %s", body)
	}
}

func TestRunRequestCarriesD24Fields(t *testing.T) {
	_, fake := runForTest(t, "request",
		"-authorization-id", "AUTH-2", "-op-id", "OP-2", "-action", "ABANDON",
		"-refund-id", "REF-2", "-order-no", "ORD-2", "-group-no", "G1",
		"-after-sale-no", "REF-2", "-amount-cent", "1000",
		"-reason-code", "USER_WITHDRAW", "-evidence-ref", "EV", "-ticket", "RVW:REF-2",
		"-owner-approval-ref", "OWNER", "-expires-at", "2030-01-01T00:00:00Z")
	req := fake.requestReq
	if req.GetAction() != "ABANDON" || req.GetOwnerApprovalRef() != "OWNER" ||
		req.GetAmountCent() != 1000 || req.GetAfterSaleNo() != "REF-2" {
		t.Fatalf("request = %+v", req)
	}
}
