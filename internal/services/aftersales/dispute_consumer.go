package aftersales

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	pb "gin-kratos-gorm/api/gen/mall/v1"
	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/consumer"
	"gin-kratos-gorm/internal/platform/mq"

	"github.com/nats-io/nats.go"
	"google.golang.org/grpc/metadata"
)

// AC-58: a post-receipt dispute resolved in the customer's favour must enter
// the after-sales flow without rolling back the receipt fact. AfterSales owns
// the entry: it creates a refund-only after-sale in review, and the normal
// approval/refund flow decides the money. The receipt/shipment facts stay in
// Fulfillment and are never touched here.
const disputeUpheldSource = "RESOLVED_UPHELD"

type disputeResolvedEvent struct {
	ShipmentNo string `json:"shipment_no"`
	OrderNo    string `json:"order_no"`
	Source     string `json:"source"`
	Status     string `json:"status"`
}

// RunDisputeConsumer subscribes the shipment dispute resolution fact. Only an
// upheld resolution creates work; a rejected one is a no-op.
func RunDisputeConsumer(ctx context.Context, client *mq.Client, svc *Service, logger *slog.Logger) {
	if client == nil || client.JS == nil {
		return
	}
	err := consumer.Subscribe(ctx, client, logger, consumer.Config{
		Subject: "shop.shipment.dispute.resolved.v1", Durable: "aftersales-dispute-refund",
		Queue: "aftersales-dispute-refund", MaxDeliver: 10,
	}, func(hctx context.Context, msg *nats.Msg) error {
		var event disputeResolvedEvent
		if err := json.Unmarshal(msg.Data, &event); err != nil {
			return consumer.Permanent(err)
		}
		if err := HandleDisputeResolved(hctx, svc, event); err != nil {
			if apperr.IsCode(err, apperr.CodeFailedPrecondition) || apperr.IsCode(err, apperr.CodeInvalidArgument) {
				return consumer.Permanent(err)
			}
			return err
		}
		return nil
	})
	if err != nil {
		logger.Error("subscribe shipment.dispute_resolved", "error", err)
	}
}

// HandleDisputeResolved is the testable handler behind the consumer.
func HandleDisputeResolved(ctx context.Context, svc *Service, event disputeResolvedEvent) error {
	if strings.TrimSpace(event.OrderNo) == "" || strings.TrimSpace(event.ShipmentNo) == "" {
		return consumer.Permanent(fmt.Errorf("dispute event missing order_no/shipment_no"))
	}
	if event.Source != disputeUpheldSource {
		return nil
	}
	return svc.createDisputeAfterSale(ctx, event)
}

// createDisputeAfterSale creates one pending refund-only after-sale per
// (order, shipment), keyed by client_request_id so a redelivery is idempotent.
func (s *Service) createDisputeAfterSale(ctx context.Context, event disputeResolvedEvent) error {
	if s.orders == nil {
		return apperr.Unavailable("order client is not configured for dispute after-sale", nil)
	}
	order, err := s.orders.GetOrder(ctx, &pb.GetOrderRequest{OrderNo: event.OrderNo, Admin: true})
	if err != nil {
		return apperr.Unavailable("load order for dispute after-sale", err)
	}
	if order.GetOrderNo() == "" {
		return apperr.NotFound("order not found")
	}
	if order.GetPayCent() <= 0 || order.GetPaidCent() <= 0 {
		// Zero-amount settlements do not enter this flow (AC-67 owns them).
		return nil
	}
	key := "DISPUTE:" + event.OrderNo + ":" + event.ShipmentNo
	mdCtx := metadata.NewIncomingContext(ctx, metadata.Pairs(clientRequestIDMetadata, key))
	_, err = s.CreateAfterSale(mdCtx, &pb.CreateAfterSaleRequest{
		OrderNo: event.OrderNo, UserId: order.GetUserId(), Type: typeRefundOnly,
		Reason: "DISPUTE_UPHELD: " + event.ShipmentNo, ExpectedAmountCent: order.GetPaidCent(),
	})
	return err
}
