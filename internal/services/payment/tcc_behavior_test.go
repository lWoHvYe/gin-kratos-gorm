package payment

import (
	"errors"
	"testing"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestTCCSeckillSkipsPricing(t *testing.T) {
	seckill := tccBranchNames(&pb.Order{QuoteId: "seckill:SKU1"})
	if len(seckill) != 2 || seckill[0] != "order" || seckill[1] != "inventory" {
		t.Fatalf("seckill branches = %v", seckill)
	}
	regular := tccBranchNames(&pb.Order{QuoteId: "Q1"})
	if len(regular) != 3 || regular[2] != "pricing" {
		t.Fatalf("regular branches = %v", regular)
	}
}

func TestTCCFailureMapping(t *testing.T) {
	cases := []struct {
		err  error
		code apperr.Code
	}{
		{status.Error(codes.NotFound, "x"), apperr.CodeNotFound},
		{status.Error(codes.FailedPrecondition, "x"), apperr.CodeFailedPrecondition},
		{status.Error(codes.Unavailable, "x"), apperr.CodeUnavailable},
		{status.Error(codes.DeadlineExceeded, "x"), apperr.CodeUnavailable},
		{errors.New("x"), apperr.CodeInternal},
	}
	for _, tc := range cases {
		if got := mapOrderError(tc.err); !apperr.IsCode(got, tc.code) {
			t.Fatalf("map(%v) = %v, want %v", tc.err, got, tc.code)
		}
	}
}
