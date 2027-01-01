package payment

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/dtm"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"github.com/dtm-labs/client/dtmgrpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type tccRunner interface {
	TCC(ctx context.Context, gid string, fn func(*dtmgrpc.TccGrpc) error) error
}

type tccConfig struct {
	client       tccRunner
	orderURL     string
	inventoryURL string
	pricingURL   string
	enabled      bool
}

// EnableTCC wires the payment-confirm TCC. It is additive: when disabled or
// unconfigured, Callback keeps using the direct MarkPaid path.
func (s *Service) EnableTCC(client *dtm.Client, orderURL, inventoryURL, pricingURL string, enabled bool) {
	s.tcc = &tccConfig{client: client, orderURL: orderURL, inventoryURL: inventoryURL, pricingURL: pricingURL, enabled: enabled}
}

func (s *Service) markPaidTCC(ctx context.Context, in *intent) error {
	return s.markPaidTCCWithGID(ctx, in, "payment-confirm:"+in.PaymentNo)
}

func (s *Service) markPaidTCCWithGID(ctx context.Context, in *intent, gid string) error {
	if s.tcc == nil || !s.tcc.enabled || s.tcc.client == nil || s.orders == nil {
		return s.markPaidDirect(ctx, in)
	}
	if strings.TrimSpace(gid) == "" {
		gid = "payment-confirm:" + in.PaymentNo
	}
	callCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	order, err := s.orders.GetOrder(callCtx, &pb.GetOrderRequest{OrderNo: in.OrderNo, Admin: true})
	if err != nil {
		return mapOrderError(err)
	}
	if in.CapturedCent != order.GetPayCent() {
		// AC-39: a channel capture that differs from pay_cent never becomes an
		// effective payment; refund it at the payment level.
		return s.refundNonEffective(ctx, in, "mismatch")
	}
	switch order.GetStatus() {
	case "CANCELLED", "CLOSED":
		return s.refundNonEffective(ctx, in, "cancel")
	case "PAID", "ALLOCATED", "SHIPPED", "COMPLETED", "PARTIALLY_REFUNDED", "REFUNDED":
		// AC-41: an order settled by another payment means this capture is the
		// non-effective duplicate and must be refunded, not treated as success.
		if order.GetSettlementPaymentNo() != "" && order.GetSettlementPaymentNo() != in.PaymentNo {
			return s.refundNonEffective(ctx, in, "dup")
		}
		// An empty settlement_payment_no is a legacy PAID row (ADR §4.1): this
		// replay must not be refunded as a duplicate; §4.4 resolution owns it.
		return nil
	}
	req := &pb.TccPaymentRequest{
		OrderNo: in.OrderNo, PaymentNo: in.PaymentNo, UserId: in.UserID,
		PaidCent: capturedAmount(in), QuoteId: order.GetQuoteId(), Items: order.GetItems(),
	}
	orderTry := strings.TrimRight(envOr("ORDER_TCC_TRY_URL", s.tcc.orderURL), "/")
	inventoryTry := strings.TrimRight(envOr("INVENTORY_TCC_TRY_URL", s.tcc.inventoryURL), "/")
	pricingTry := strings.TrimRight(envOr("PRICING_TCC_TRY_URL", s.tcc.pricingURL), "/")
	// Mark the task as TCC-owned so the Admin replay path can reject it; TCC
	// replay needs its own DTM-gid proof (ADR-0032 stop condition).
	if gid == "payment-confirm:"+in.PaymentNo {
		if _, err := s.db.ExecContext(ctx, `UPDATE payment_settlement_tasks
			SET dtm_gid = ?, updated_at = NOW(3) WHERE payment_no = ? AND dtm_gid = ''`,
			gid, in.PaymentNo); err != nil {
			return fmt.Errorf("mark TCC settlement task: %w", err)
		}
	}
	err = s.tcc.client.TCC(callCtx, gid, func(tcc *dtmgrpc.TccGrpc) error {
		// Try runs in this process, while Confirm/Cancel run from the DTM
		// container. In Compose these are different addresses; in Kubernetes
		// both are the same Service DNS name.
		if err := tcc.CallBranch(req, orderTry+"/TccTryMarkPaid", s.tcc.orderURL+"/TccConfirmMarkPaid", s.tcc.orderURL+"/TccCancelMarkPaid", &pb.Empty{}); err != nil {
			return err
		}
		if err := tcc.CallBranch(req, inventoryTry+"/TccTryConfirm", s.tcc.inventoryURL+"/TccConfirm", s.tcc.inventoryURL+"/TccCancelConfirm", &pb.Empty{}); err != nil {
			return err
		}
		for _, branch := range tccBranchNames(order) {
			switch branch {
			case "pricing":
				if err := tcc.CallBranch(req, pricingTry+"/TccTryConsume", s.tcc.pricingURL+"/TccConfirmConsume", s.tcc.pricingURL+"/TccCancelConsume", &pb.Empty{}); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		s.log.Error("payment tcc failed", "payment_no", in.PaymentNo, "order_no", in.OrderNo, "error", err)
		// The order may have been cancelled between settlement and confirm. The
		// captured money must not disappear; refund it idempotently.
		latestCtx, latestCancel := context.WithTimeout(ctx, orderCallTimeout)
		latest, lerr := s.orders.GetOrder(latestCtx, &pb.GetOrderRequest{OrderNo: in.OrderNo, Admin: true})
		latestCancel()
		if lerr == nil {
			if latest.GetPayCent() != in.CapturedCent {
				return s.refundNonEffective(ctx, in, "mismatch")
			}
			if latest.GetStatus() == "CANCELLED" || latest.GetStatus() == "CLOSED" {
				if rerr := s.refundNonEffective(ctx, in, "cancel"); rerr == nil {
					return nil
				}
			}
		}
		return apperr.Unavailable("payment confirmation tcc failed", err)
	}
	return nil
}

// tccBranchNames is the policy for payment-confirm TCC branches. Seckill
// orders have no pricing quote: price is fixed and coupons/promotion stacking
// are bypassed; order and inventory remain mandatory.
func tccBranchNames(order *pb.Order) []string {
	if strings.HasPrefix(order.GetQuoteId(), "seckill:") {
		return []string{"order", "inventory"}
	}
	return []string{"order", "inventory", "pricing"}
}

func (s *Service) markPaidDirect(ctx context.Context, in *intent) error {
	if s.orders == nil {
		s.log.Warn("order client is not configured; skipping MarkPaid", "payment_no", in.PaymentNo)
		return nil
	}
	callCtx, cancel := context.WithTimeout(ctx, orderCallTimeout)
	defer cancel()
	_, err := s.orders.MarkPaid(callCtx, &pb.MarkPaidRequest{OrderNo: in.OrderNo, PaymentNo: in.PaymentNo, PaidCent: capturedAmount(in)})
	if err == nil {
		return nil
	}
	latestCtx, latestCancel := context.WithTimeout(ctx, orderCallTimeout)
	latest, lerr := s.orders.GetOrder(latestCtx, &pb.GetOrderRequest{OrderNo: in.OrderNo, Admin: true})
	latestCancel()
	if lerr == nil {
		if latest.GetPayCent() != in.CapturedCent {
			return s.refundNonEffective(ctx, in, "mismatch")
		}
		if latest.GetStatus() == "CANCELLED" || latest.GetStatus() == "CLOSED" {
			if rerr := s.refundNonEffective(ctx, in, "cancel"); rerr == nil {
				return nil
			}
		}
	}
	return mapOrderError(err)
}

func mapOrderError(err error) error {
	switch status.Code(err) {
	case codes.NotFound:
		return apperr.NotFound("order not found for payment")
	case codes.InvalidArgument, codes.FailedPrecondition:
		return apperr.Failed("order rejected payment confirmation: " + status.Convert(err).Message())
	case codes.Unavailable, codes.DeadlineExceeded:
		return apperr.Unavailable("order service unavailable", err)
	default:
		return apperr.Internal("mark order paid", err)
	}
}

func tccURLs() (orderURL, inventoryURL, pricingURL string) {
	orderURL = envOr("ORDER_TCC_URL", "order:9006/mall.v1.OrderService")
	inventoryURL = envOr("INVENTORY_TCC_URL", "inventory:9003/mall.v1.InventoryService")
	pricingURL = envOr("PRICING_TCC_URL", "pricing:9005/mall.v1.PricingService")
	return
}

func tccEnabled() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("PAYMENT_TCC_ENABLED")))
	return v != "false" && v != "0"
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

// capturedAmount returns the amount the channel actually captured, falling back
// to the intent amount for rows written before captured_cent was tracked.
func capturedAmount(in *intent) int64 {
	if in.CapturedCent > 0 {
		return in.CapturedCent
	}
	return in.AmountCent
}
