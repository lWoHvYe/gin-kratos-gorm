package order

import (
	"context"
	"testing"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

type fakeRefundOpsTokens struct {
	claims RefundOpsClaims
	err    error
}

func (f fakeRefundOpsTokens) ParseRefundOpsToken(string) (RefundOpsClaims, error) {
	return f.claims, f.err
}

func TestRefundOpsRPCFailClosedWithoutParser(t *testing.T) {
	svc := &Service{}
	_, err := svc.Queue(context.Background(), &pb.RefundOpsQueueRequest{Token: "x"})
	if !apperr.IsCode(err, apperr.CodeUnauthenticated) {
		t.Fatalf("queue without parser = %v", err)
	}
}

func TestRefundOpsRPCRejectsNonOpsRole(t *testing.T) {
	svc := &Service{refundOpsTokens: fakeRefundOpsTokens{claims: RefundOpsClaims{UserID: 7, Roles: []string{"user"}, TokenID: "t"}}}
	_, err := svc.Request(context.Background(), &pb.RefundOpsRequestAction{
		Token: "x", AuthorizationId: "A", Action: "REARM", ExpiresAt: "2030-01-01T00:00:00Z",
	})
	if !apperr.IsCode(err, apperr.CodePermissionDenied) {
		t.Fatalf("request as user = %v", err)
	}
}

func TestRefundOpsRPCInvalidExpiry(t *testing.T) {
	svc := &Service{refundOpsTokens: fakeRefundOpsTokens{claims: RefundOpsClaims{UserID: 7, Roles: []string{"ops"}, TokenID: "t"}}}
	_, err := svc.Request(context.Background(), &pb.RefundOpsRequestAction{
		Token: "x", AuthorizationId: "A", Action: "REARM", ExpiresAt: "not-a-time",
	})
	if !apperr.IsCode(err, apperr.CodeInvalidArgument) {
		t.Fatalf("invalid expiry = %v", err)
	}
}
