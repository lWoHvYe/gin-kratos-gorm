package aftersales

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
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
	ShipmentNo     string `json:"shipment_no"`
	OrderNo        string `json:"order_no"`
	Source         string `json:"source"`
	Status         string `json:"status"`
	DisputeID      int64  `json:"dispute_id"`
	ResolvedAtUnix int64  `json:"resolved_at_unix"`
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
	resolution := event.Status
	if resolution == "" {
		resolution = event.Source // pre-ADR §18.8 producers
	}
	if resolution != disputeUpheldSource {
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
	key := disputeAfterSaleKey(event)
	mdCtx := metadata.NewIncomingContext(ctx, metadata.Pairs(clientRequestIDMetadata, key))
	_, err = s.CreateAfterSale(mdCtx, &pb.CreateAfterSaleRequest{
		OrderNo: event.OrderNo, UserId: order.GetUserId(), Type: typeRefundOnly,
		Reason: "DISPUTE_UPHELD: " + event.ShipmentNo, ExpectedAmountCent: order.GetPaidCent(),
	})
	return err
}

// disputeAfterSaleKey is the idempotency key. dispute_id is the ADR §18.8
// identity (a reopened dispute is a new after-sale); the shipment fallback
// keeps older events usable. The column is VARCHAR(64), so an over-long key is
// hashed instead of truncated (truncation used to collide across shipments).
func disputeAfterSaleKey(event disputeResolvedEvent) string {
	key := "DISPUTE:" + event.OrderNo + ":" + event.ShipmentNo
	if event.DisputeID > 0 {
		key = fmt.Sprintf("DISPUTE:%d", event.DisputeID)
	}
	if len(key) > 64 {
		sum := sha256.Sum256([]byte(key))
		key = "DISPUTE:" + hex.EncodeToString(sum[:16])
	}
	return key
}
