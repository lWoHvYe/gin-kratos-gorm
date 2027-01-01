package main

import (
	"context"
	"os"
	"strings"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"google.golang.org/grpc"
)

type fakeClient struct {
	queueReq   *pb.RefundOpsQueueRequest
	requestReq *pb.RefundOpsRequestAction
	executeReq *pb.RefundOpsExecuteRequest
	claimReq   *pb.RefundOpsClaimRequest
	approveReq *pb.RefundOpsApproveRequest
	reviewReq  *pb.RefundOpsReviewRequest
	retryReq   *pb.RefundOpsRetryRequest
}

func (f *fakeClient) Queue(_ context.Context, in *pb.RefundOpsQueueRequest, _ ...grpc.CallOption) (*pb.RefundOpsQueueReply, error) {
	f.queueReq = in
	return &pb.RefundOpsQueueReply{Items: []*pb.RefundOpsQueueItem{{RefundId: "R1"}}}, nil
}
func (f *fakeClient) Request(_ context.Context, in *pb.RefundOpsRequestAction, _ ...grpc.CallOption) (*pb.RefundOpsActionReply, error) {
	f.requestReq = in
	return &pb.RefundOpsActionReply{AuthorizationId: in.GetAuthorizationId(), State: "DRAFT"}, nil
}
func (f *fakeClient) Approve(_ context.Context, in *pb.RefundOpsApproveRequest, _ ...grpc.CallOption) (*pb.RefundOpsActionReply, error) {
	f.approveReq = in
	return &pb.RefundOpsActionReply{}, nil
}
func (f *fakeClient) Review(_ context.Context, in *pb.RefundOpsReviewRequest, _ ...grpc.CallOption) (*pb.RefundOpsActionReply, error) {
	f.reviewReq = in
	return &pb.RefundOpsActionReply{}, nil
}
func (f *fakeClient) Claim(_ context.Context, in *pb.RefundOpsClaimRequest, _ ...grpc.CallOption) (*pb.RefundOpsActionReply, error) {
	f.claimReq = in
	return &pb.RefundOpsActionReply{}, nil
}
func (f *fakeClient) Execute(_ context.Context, in *pb.RefundOpsExecuteRequest, _ ...grpc.CallOption) (*pb.RefundOpsActionReply, error) {
	f.executeReq = in
	return &pb.RefundOpsActionReply{AuthorizationId: in.GetAuthorizationId(), State: "EXECUTING"}, nil
}
func (f *fakeClient) Retry(_ context.Context, in *pb.RefundOpsRetryRequest, _ ...grpc.CallOption) (*pb.RefundOpsActionReply, error) {
	f.retryReq = in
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

func TestRunAllSubcommandsAndRequestFields(t *testing.T) {
	_, fake := runForTest(t, "claim", "-refund-id", "REF-X", "-ticket", "RVW:REF-X")
	if fake.claimReq.GetRefundId() != "REF-X" || fake.claimReq.GetTicket() != "RVW:REF-X" {
		t.Fatalf("claim = %+v", fake.claimReq)
	}
	_, fake = runForTest(t, "approve", "-authorization-id", "AUTH-X")
	if fake.approveReq.GetAuthorizationId() != "AUTH-X" {
		t.Fatalf("approve = %+v", fake.approveReq)
	}
	_, fake = runForTest(t, "review", "-authorization-id", "AUTH-Y")
	if fake.reviewReq.GetAuthorizationId() != "AUTH-Y" {
		t.Fatalf("review = %+v", fake.reviewReq)
	}
	_, fake = runForTest(t, "retry", "-authorization-id", "AUTH-Z")
	if fake.retryReq.GetAuthorizationId() != "AUTH-Z" {
		t.Fatalf("retry = %+v", fake.retryReq)
	}
	_, fake = runForTest(t, "request",
		"-authorization-id", "AUTH-F", "-op-id", "OP-F", "-action", "REARM",
		"-refund-id", "REF-F", "-order-no", "ORD-F", "-group-no", "G2",
		"-after-sale-no", "REF-F", "-batch-id", "BATCH-F", "-amount-cent", "1234",
		"-reason-code", "FAILED_PERMANENT", "-evidence-ref", "EV-F", "-ticket", "RVW:REF-F",
		"-expires-at", "2030-01-02T03:04:05Z")
	req := fake.requestReq
	if req.GetOpId() != "OP-F" || req.GetBatchId() != "BATCH-F" || req.GetExpiresAt() != "2030-01-02T03:04:05Z" ||
		req.GetOrderNo() != "ORD-F" || req.GetGroupNo() != "G2" || req.GetReasonCode() != "FAILED_PERMANENT" {
		t.Fatalf("request = %+v", req)
	}
}

func TestRunReleaseRequestAndSubcommand(t *testing.T) {
	_, fake := runForTest(t, "request",
		"-authorization-id", "AUTH-REL", "-op-id", "OP-REL", "-action", "RELEASE",
		"-refund-id", "REF-REL", "-order-no", "ORD-REL", "-group-no", "G1",
		"-amount-cent", "1000", "-reason-code", "MANUAL_ABANDON", "-evidence-ref", "EV-REL",
		"-ticket", "RVW:REF-REL", "-expires-at", "2030-01-01T00:00:00Z")
	if fake.requestReq.GetAction() != "RELEASE" || fake.requestReq.GetAuthorizationId() != "AUTH-REL" {
		t.Fatalf("RELEASE request = %+v", fake.requestReq)
	}

	body, fake := runForTest(t, "release", "-authorization-id", "AUTH-REL")
	if fake.executeReq.GetAuthorizationId() != "AUTH-REL" || fake.executeReq.GetToken() != "tok" {
		t.Fatalf("release execute request = %+v", fake.executeReq)
	}
	if !strings.Contains(body, `"state": "EXECUTING"`) {
		t.Fatalf("release output = %s", body)
	}
}

func TestRunRejectsUnknownOrMissingCommand(t *testing.T) {
	fake := &fakeClient{}
	file, err := os.CreateTemp(t.TempDir(), "refund-ops-*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	if err := run(context.Background(), "tok", []string{"bogus"}, fake, file); err == nil {
		t.Fatal("unknown subcommand must fail")
	}
	if err := run(context.Background(), "tok", nil, fake, file); err == nil {
		t.Fatal("missing subcommand must fail")
	}
}
