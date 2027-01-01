package aftersales

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/consumer"
	"gin-kratos-gorm/internal/platform/mq"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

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
	GroupNo        string `json:"fulfillment_group_no"`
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
		if err := HandleDisputeResolvedJSON(hctx, svc, msg.Data); err != nil {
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

// HandleDisputeResolvedJSON decodes a raw shipment.dispute_resolved payload and
// runs the handler. It is the seam the cross-service harness (and any
// non-NATS caller) uses without naming the event type.
func HandleDisputeResolvedJSON(ctx context.Context, svc *Service, payload []byte) error {
	var event disputeResolvedEvent
	if err := json.Unmarshal(payload, &event); err != nil {
		return consumer.Permanent(err)
	}
	return HandleDisputeResolved(ctx, svc, event)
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
	groupNo, gerr := disputeGroup(order, event)
	if gerr != nil {
		return gerr
	}
	items, ierr := s.disputeItems(ctx, order, event.OrderNo, groupNo)
	if ierr != nil {
		return ierr
	}
	if len(items) == 0 {
		s.log.Warn("dispute after-sale skipped: no remaining refundable quantity",
			"order_no", event.OrderNo, "shipment_no", event.ShipmentNo, "group_no", groupNo)
		return nil
	}
	refunds, _, _, _, rerr := s.computeLineRefunds(ctx, s.db, order, items, typeRefundOnly, false)
	if rerr != nil {
		return rerr
	}
	var expected int64
	for _, refund := range refunds {
		expected += refund.AmountCent
	}
	key := disputeAfterSaleKey(event)
	mdCtx := metadata.NewIncomingContext(ctx, metadata.Pairs(clientRequestIDMetadata, key))
	_, err = s.CreateAfterSale(mdCtx, &pb.CreateAfterSaleRequest{
		OrderNo: event.OrderNo, UserId: order.GetUserId(), Type: typeRefundOnly,
		Reason: "DISPUTE_UPHELD: " + event.ShipmentNo, Items: items, ExpectedAmountCent: expected,
	})
	return err
}

// disputeAfterSaleKey is the idempotency key. dispute_id is the ADR §18.8
// identity (a reopened dispute is a new after-sale); the shipment fallback
// keeps older events usable. The column is VARCHAR(64), so an over-long key is
// hashed instead of truncated (truncation used to collide across shipments).
func disputeAfterSaleKey(event disputeResolvedEvent) string {
	key := "DISPUTE:S:" + event.ShipmentNo
	if event.DisputeID > 0 {
		key = fmt.Sprintf("DISPUTE:%d", event.DisputeID)
	}
	if len(key) > 64 {
		sum := sha256.Sum256([]byte(key))
		key = "DISPUTE:" + hex.EncodeToString(sum[:16])
	}
	return key
}

// disputeGroup resolves the event's group. A multi-group order without a group
// is ambiguous and fails closed (ADR-0014 §3.4); a single-group order falls back
// to its only group.
func disputeGroup(order *pb.Order, event disputeResolvedEvent) (string, error) {
	groupNo := strings.TrimSpace(event.GroupNo)
	groups := order.GetFulfillmentGroups()
	if groupNo != "" {
		if len(groups) > 0 {
			for _, group := range groups {
				if group.GetGroupNo() == groupNo {
					return groupNo, nil
				}
			}
			return "", apperr.Failed("dispute event group is not part of the order").
				WithDetails(map[string]any{"order_no": event.OrderNo, "group_no": groupNo})
		}
		return groupNo, nil
	}
	if len(groups) > 1 {
		return "", apperr.Failed("dispute event missing fulfillment_group_no for a multi-group order").
			WithDetails(map[string]any{"order_no": event.OrderNo, "shipment_no": event.ShipmentNo})
	}
	if len(groups) == 1 {
		return groups[0].GetGroupNo(), nil
	}
	return "G1", nil
}

// disputeItems builds the after-sale lines from the group's order lines, using
// the remaining refundable quantity (INV-47/AC-64) — the same ledger predicate
// validateAgainstOrder applies. Lines with no remaining quantity are skipped.
func (s *Service) disputeItems(ctx context.Context, order *pb.Order, orderNo, groupNo string) (items []*pb.AfterSaleItem, err error) {
	usedByLine := map[int32]int64{}
	rows, err := s.db.QueryContext(ctx, `SELECT i.line_no, COALESCE(SUM(i.quantity), 0)
		FROM after_sale_items i JOIN after_sales a ON a.id = i.after_sale_id
		WHERE a.order_no = ? AND a.status <> 'REJECTED'
		GROUP BY i.line_no`, orderNo)
	if err != nil {
		return nil, apperr.Internal("sum dispute line quantity", err)
	}
	defer func() {
		if cerr := rows.Close(); cerr != nil && err == nil {
			items = nil
			err = cerr
		}
	}()
	for rows.Next() {
		var lineNo int32
		var used int64
		if err := rows.Scan(&lineNo, &used); err != nil {
			return nil, err
		}
		usedByLine[lineNo] = used
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal("iterate dispute line quantity", err)
	}
	items = make([]*pb.AfterSaleItem, 0, len(order.GetItems()))
	for _, line := range order.GetItems() {
		lineGroup := line.GetGroupNo()
		if lineGroup == "" {
			lineGroup = "G1"
		}
		if lineGroup != groupNo {
			continue
		}
		remaining := int64(line.GetQuantity()) - usedByLine[line.GetLineNo()]
		if remaining <= 0 {
			continue
		}
		warehouseID := line.GetWarehouseId()
		if warehouseID <= 0 {
			warehouseID = 1
		}
		items = append(items, &pb.AfterSaleItem{
			LineNo: line.GetLineNo(), SkuId: line.GetSkuId(), WarehouseId: warehouseID,
			Quantity: int32(remaining), GroupNo: groupNo,
		})
	}
	return items, nil
}
