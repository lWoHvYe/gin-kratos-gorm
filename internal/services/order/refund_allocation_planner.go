package order

import (
	"context"
	"fmt"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// PlanRefundAllocations is the Order-owned allocation planner (ADR-0028). It
// reads Payment's per-intent facts read-only and never lets Payment plan.
func (s *Service) PlanRefundAllocations(ctx context.Context, orderNo string, amount int64) ([]RefundAllocation, error) {
	if s.payments == nil {
		return nil, apperr.Unavailable("payment client is not configured", nil)
	}
	if amount <= 0 {
		return nil, apperr.Invalid("refund amount must be positive")
	}
	list, err := s.payments.ListOrderIntents(ctx, &pb.ListOrderIntentsRequest{OrderNo: orderNo})
	if err != nil {
		return nil, apperr.Unavailable("load payment intents for allocation", err)
	}
	remaining := amount
	out := make([]RefundAllocation, 0, len(list.GetIntents()))
	for _, in := range list.GetIntents() {
		if remaining == 0 {
			break
		}
		if in.GetNonEffective() {
			continue
		}
		if in.GetStatus() != "SUCCEEDED" && in.GetStatus() != "PARTIALLY_REFUNDED" {
			continue
		}
		captured := in.GetCapturedCent()
		if captured <= 0 {
			captured = in.GetAmountCent()
		}
		available := captured - in.GetRefundedCent()
		if available <= 0 {
			continue
		}
		take := available
		if take > remaining {
			take = remaining
		}
		out = append(out, RefundAllocation{PaymentNo: in.GetPaymentNo(), AmountCent: take})
		remaining -= take
	}
	if remaining != 0 {
		return nil, apperr.Failed(fmt.Sprintf("refund amount %d exceeds captured/allocatable payments (%d unallocated)", amount, remaining))
	}
	return out, nil
}
