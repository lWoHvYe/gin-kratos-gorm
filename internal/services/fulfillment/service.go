package fulfillment

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/id"
	"gin-kratos-gorm/internal/platform/mq"
	"gin-kratos-gorm/internal/platform/outbox"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"github.com/go-sql-driver/mysql"
)

// Shipment lifecycle. All transitions are forward-only:
//
//	CREATED -> SHIPPED -> RECEIVED
const (
	statusCreated   = "CREATED"
	statusShipped   = "SHIPPED"
	statusReceived  = "RECEIVED"
	statusCancelled = "CANCELLED"
)

// Outbox subjects, see docs/contracts.md.
const (
	topicShipmentCreated   = "shop.shipment.created.v1"
	topicShipmentShipped   = "shop.shipment.shipped.v1"
	topicShipmentDelivered = "shop.shipment.delivered.v1"
)

// aggregateShipment is the outbox aggregate type for shipments.
const aggregateShipment = "shipment"

type Service struct {
	pb.UnimplementedFulfillmentServiceServer
	db     *sql.DB
	mq     *mq.Client
	log    *slog.Logger
	orders pb.OrderServiceClient

	carrierRegistryEnabled bool
	autoConfirmEnabled     bool
	now                    func() time.Time
}

// Options gates the ADR 0005 capabilities. Both default to false so deployment
// rollback is a configuration change, not a code change.
type Options struct {
	CarrierRegistryEnabled     bool
	DeliveryAutoConfirmEnabled bool
}

func New(db *sql.DB, client *mq.Client, logger *slog.Logger, orders pb.OrderServiceClient) *Service {
	return NewWithOptions(db, client, logger, orders, Options{})
}

func NewWithOptions(db *sql.DB, client *mq.Client, logger *slog.Logger, orders pb.OrderServiceClient, opts Options) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		db: db, mq: client, log: logger, orders: orders,
		carrierRegistryEnabled: opts.CarrierRegistryEnabled,
		autoConfirmEnabled:     opts.DeliveryAutoConfirmEnabled,
		now:                    time.Now,
	}
}

// CreateShipment registers a parcel for an order. It is idempotent by order_no:
// a repeated call for an order that already has a shipment returns the existing
// shipment instead of creating a duplicate. Shipment numbers are additionally
// unique, so a retried request can never book the same parcel twice.
func (s *Service) CreateShipment(ctx context.Context, req *pb.CreateShipmentRequest) (*pb.Shipment, error) {
	orderNo := strings.TrimSpace(req.GetOrderNo())
	groupNo := strings.TrimSpace(req.GetFulfillmentGroupNo())
	if groupNo == "" {
		groupNo = "G1"
	}
	items, err := validateCreateShipment(orderNo, req.GetItems())
	if err != nil {
		return nil, err
	}
	carrier := cutFulfillmentRunes(strings.TrimSpace(req.GetCarrier()), 64)
	carrierCode := cutFulfillmentRunes(strings.TrimSpace(req.GetCarrierCode()), 32)
	trackingNo := cutFulfillmentRunes(strings.TrimSpace(req.GetTrackingNo()), 128)
	if s.carrierRegistryEnabled {
		name, err := s.validateCarrier(ctx, carrierCode)
		if err != nil {
			return nil, err
		}
		if carrier == "" {
			carrier = name
		}
	}
	warehouseID := req.GetWarehouseId()
	if order, err := s.orderForGroup(ctx, orderNo, groupNo); err != nil {
		return nil, err
	} else if order != nil {
		if warehouseID <= 0 {
			warehouseID = groupWarehouse(order, groupNo)
		}
		if warehouseID <= 0 {
			warehouseID = 1
		}
		if err := validateShipmentGroup(order, groupNo, warehouseID, items); err != nil {
			return nil, err
		}
	} else if warehouseID <= 0 {
		warehouseID = 1
	}

	existing, err := s.shipmentNoByOrderGroup(ctx, orderNo, groupNo)
	if err != nil {
		return nil, err
	}
	if existing != "" {
		// The order.paid consumer creates a CREATED placeholder. The back office
		// may then supply the real carrier/tracking; update it while the parcel
		// is still CREATED instead of silently discarding those fields.
		if carrier != "" || trackingNo != "" {
			if _, err := s.db.ExecContext(ctx, `UPDATE shipments
				SET carrier = CASE WHEN ? <> '' THEN ? ELSE carrier END,
				    carrier_code = CASE WHEN ? <> '' THEN ? ELSE carrier_code END,
				    tracking_no = CASE WHEN ? <> '' THEN ? ELSE tracking_no END,
				    warehouse_id = ?, version = version + 1, updated_at = ?
				WHERE shipment_no = ? AND status = ?`,
				carrier, carrier, carrierCode, carrierCode, trackingNo, trackingNo,
				warehouseID, time.Now(), existing, statusCreated); err != nil {
				if isDuplicateTracking(err) {
					return nil, apperr.Conflict("carrier tracking number is already used").
						WithDetails(map[string]any{"carrier_code": carrierCode, "tracking_no": trackingNo})
				}
				return nil, apperr.Internal("update pending shipment", err)
			}
		}
		return s.loadShipment(ctx, existing)
	}

	shipmentNo := id.Shipment()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, apperr.Internal("begin create shipment", err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `INSERT INTO shipments
		(shipment_no, order_no, fulfillment_group_no, warehouse_id, carrier, carrier_code, tracking_no, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, shipmentNo, orderNo, groupNo, warehouseID, carrier, carrierCode, trackingNo, statusCreated)
	if err != nil {
		var me *mysql.MySQLError
		if errors.As(err, &me) && me.Number == 1062 && isDuplicateTracking(err) {
			return nil, apperr.Conflict("carrier tracking number is already used").
				WithDetails(map[string]any{"carrier_code": carrierCode, "tracking_no": trackingNo})
		}
		if errors.As(err, &me) && me.Number == 1062 {
			// Concurrent create for the same order: release our transaction and
			// return the shipment that won the race.
			_ = tx.Rollback()
			winner, lookupErr := s.shipmentNoByOrderGroup(ctx, orderNo, groupNo)
			if lookupErr != nil {
				return nil, lookupErr
			}
			if winner != "" {
				return s.loadShipment(ctx, winner)
			}
			return nil, apperr.Conflict("shipment already exists for order " + orderNo + " group " + groupNo)
		}
		return nil, apperr.Internal("create shipment", err)
	}
	shipmentID, err := res.LastInsertId()
	if err != nil {
		return nil, apperr.Internal("shipment id", err)
	}
	for _, it := range items {
		if _, err := tx.ExecContext(ctx, `INSERT INTO shipment_items (shipment_id, sku_id, quantity) VALUES (?, ?, ?)`,
			shipmentID, it.SkuID, it.Quantity); err != nil {
			return nil, apperr.Internal("create shipment item", err)
		}
	}
	payload, err := json.Marshal(shipmentEvent{
		ShipmentNo: shipmentNo, OrderNo: orderNo, FulfillmentGroupNo: groupNo, WarehouseID: warehouseID,
		Carrier: carrier, CarrierCode: carrierCode, TrackingNo: trackingNo, Status: statusCreated, Items: items,
	})
	if err != nil {
		return nil, apperr.Internal("marshal shipment event", err)
	}
	if err := outbox.Append(ctx, tx, outbox.Event{
		Topic: topicShipmentCreated, AggregateType: aggregateShipment,
		AggregateID: shipmentNo, EventType: "shipment.created", Payload: payload,
	}); err != nil {
		return nil, apperr.Internal("append shipment created", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, apperr.Internal("commit create shipment", err)
	}
	return s.loadShipment(ctx, shipmentNo)
}

// Ship moves a shipment from CREATED to SHIPPED and emits
// shop.shipment.shipped.v1. Repeating the call on an already shipped shipment is
// a no-op that returns the current aggregate.
func (s *Service) Ship(ctx context.Context, req *pb.ShipRequest) (*pb.Shipment, error) {
	shipmentNo := strings.TrimSpace(req.GetShipmentNo())
	if shipmentNo == "" {
		return nil, apperr.Invalid("shipment_no is required")
	}
	orderNo, shipmentStatus, groupNo, err := s.shipmentOrder(ctx, shipmentNo)
	if err != nil {
		return nil, err
	}
	if shipmentStatus == statusCancelled {
		return nil, apperr.Failed("shipment was cancelled after the group refund")
	}
	// Legacy/already-shipped parcels are idempotent: do not require a new
	// permit for a shipment that already left CREATED.
	if shipmentStatus != statusCreated {
		return s.advance(ctx, shipmentNo, topicShipmentShipped, "shipment.shipped", shipOutcome)
	}
	if s.carrierRegistryEnabled {
		var carrierCode, trackingNo string
		if err := s.db.QueryRowContext(ctx, `SELECT carrier_code, tracking_no FROM shipments WHERE shipment_no = ?`, shipmentNo).
			Scan(&carrierCode, &trackingNo); err != nil {
			return nil, apperr.Internal("load shipment carrier", err)
		}
		if _, err := s.validateCarrier(ctx, carrierCode); err != nil {
			return nil, err
		}
		if strings.TrimSpace(trackingNo) == "" {
			return nil, apperr.Failed("tracking_no is required before shipping")
		}
	}
	if s.orders == nil {
		return nil, apperr.Unavailable("order client is not configured for shipping permits", nil)
	}
	if _, err := s.orders.AuthorizeShipment(ctx, &pb.ShipmentPermitRequest{
		OrderNo: orderNo, ShipmentNo: shipmentNo, FulfillmentGroupNo: groupNo,
	}); err != nil {
		return nil, apperr.Failed("shipping permit denied: " + err.Error())
	}
	return s.advance(ctx, shipmentNo, topicShipmentShipped, "shipment.shipped", shipOutcome)
}

// CancelCreatedShipment voids a not-yet-shipped parcel after a group refund.
// It is idempotent and deliberately does not touch SHIPPED/RECEIVED parcels.
func (s *Service) CancelCreatedShipment(ctx context.Context, orderNo, groupNo, afterSaleNo string) error {
	orderNo = strings.TrimSpace(orderNo)
	groupNo = strings.TrimSpace(groupNo)
	if groupNo == "" {
		groupNo = "G1"
	}
	if orderNo == "" {
		return apperr.Invalid("order_no is required")
	}
	_, err := s.db.ExecContext(ctx, `UPDATE shipments
		SET status = ?, updated_at = NOW(3)
		WHERE order_no = ? AND fulfillment_group_no = ? AND status = ?`,
		statusCancelled, orderNo, groupNo, statusCreated)
	if err != nil {
		return apperr.Internal("cancel created shipment", err)
	}
	return nil
}

func (s *Service) shipmentOrder(ctx context.Context, shipmentNo string) (string, string, string, error) {
	var orderNo, status, groupNo string
	err := s.db.QueryRowContext(ctx, `SELECT order_no, status, fulfillment_group_no FROM shipments WHERE shipment_no = ?`, shipmentNo).
		Scan(&orderNo, &status, &groupNo)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", "", apperr.NotFound("shipment not found")
	}
	if err != nil {
		return "", "", "", apperr.Internal("load shipment order", err)
	}
	return orderNo, status, groupNo, nil
}

// Receive is retired: receipt must come from a user confirmation, the T+1/T+7
// job or a dispute resolution (ADR 0005 S7/E20). Keeping this RPC would let an
// operator forge receipt, so it fails closed and points at the allowed paths.
func (s *Service) Receive(ctx context.Context, req *pb.ReceiveRequest) (*pb.Shipment, error) {
	return nil, apperr.Failed("direct receipt is not allowed; use ConfirmReceipt, auto-confirm or dispute resolution")
}

func (s *Service) GetShipment(ctx context.Context, req *pb.GetShipmentRequest) (*pb.Shipment, error) {
	shipmentNo := strings.TrimSpace(req.GetShipmentNo())
	if shipmentNo == "" {
		return nil, apperr.Invalid("shipment_no is required")
	}
	return s.loadShipment(ctx, shipmentNo)
}

// GetShipmentByOrder lets the C-end receive flow resolve the parcel from the
// order number, so the client does not need to know the internal shipment_no.
func (s *Service) GetShipmentByOrder(ctx context.Context, req *pb.GetShipmentByOrderRequest) (*pb.Shipment, error) {
	orderNo := strings.TrimSpace(req.GetOrderNo())
	if orderNo == "" {
		return nil, apperr.Invalid("order_no is required")
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM shipments WHERE order_no = ?`, orderNo).Scan(&count); err != nil {
		return nil, apperr.Internal("count order shipments", err)
	}
	if count == 0 {
		return nil, apperr.NotFound("shipment not found for order")
	}
	if count > 1 {
		return nil, apperr.Failed("order has multiple shipments; shipment_no is required")
	}
	shipmentNo, err := s.shipmentNoByOrderNo(ctx, orderNo)
	if err != nil {
		return nil, err
	}
	return s.loadShipment(ctx, shipmentNo)
}

// advance applies a forward-only transition under a row lock. The outbox row is
// written in the same transaction as the status change, so domain events are
// never lost or emitted for rolled-back updates.
func (s *Service) advance(
	ctx context.Context,
	shipmentNo, topic, eventType string,
	transition func(current string) (next string, changed bool, err error),
) (*pb.Shipment, error) {
	if shipmentNo == "" {
		return nil, apperr.Invalid("shipment_no is required")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, apperr.Internal("begin shipment transition", err)
	}
	defer func() { _ = tx.Rollback() }()

	var (
		shipmentID  int64
		status      string
		orderNo     string
		groupNo     string
		warehouseID int64
		carrier     string
		trackingNo  string
	)
	err = tx.QueryRowContext(ctx, `SELECT id, status, order_no, fulfillment_group_no, warehouse_id, carrier, tracking_no
		FROM shipments WHERE shipment_no = ? FOR UPDATE`, shipmentNo).
		Scan(&shipmentID, &status, &orderNo, &groupNo, &warehouseID, &carrier, &trackingNo)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.NotFound("shipment not found")
	}
	if err != nil {
		return nil, apperr.Internal("lock shipment", err)
	}

	next, changed, err := transition(status)
	if err != nil {
		return nil, err
	}
	if changed {
		items, err := shipmentItemsTx(ctx, tx, shipmentID)
		if err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE shipments SET status = ?, track_status = ?, shipped_at = CASE WHEN ? <> '' THEN COALESCE(shipped_at, NOW(3)) ELSE shipped_at END, version = version + 1 WHERE id = ?`,
			next, trackStatusFor(next), next, shipmentID); err != nil {
			return nil, apperr.Internal("update shipment status", err)
		}
		if next == statusShipped {
			if err := s.upsertAutoConfirmJobTx(ctx, tx, shipmentNo, autoConfirmT7, s.now().Add(7*24*time.Hour)); err != nil {
				return nil, err
			}
		}
		payload, err := json.Marshal(shipmentEvent{
			ShipmentNo: shipmentNo, OrderNo: orderNo, FulfillmentGroupNo: groupNo, WarehouseID: warehouseID,
			Carrier: carrier, TrackingNo: trackingNo, Status: next, Items: items,
		})
		if err != nil {
			return nil, apperr.Internal("marshal shipment event", err)
		}
		if err := outbox.Append(ctx, tx, outbox.Event{
			Topic: topic, AggregateType: aggregateShipment,
			AggregateID: shipmentNo, EventType: eventType, Payload: payload,
		}); err != nil {
			return nil, apperr.Internal("append "+eventType, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, apperr.Internal("commit shipment transition", err)
	}
	return s.loadShipment(ctx, shipmentNo)
}

func (s *Service) shipmentNoByOrderGroup(ctx context.Context, orderNo, groupNo string) (string, error) {
	var shipmentNo string
	err := s.db.QueryRowContext(ctx, `SELECT shipment_no FROM shipments WHERE order_no = ? AND fulfillment_group_no = ?`, orderNo, groupNo).Scan(&shipmentNo)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", apperr.Internal("lookup shipment by order/group", err)
	}
	return shipmentNo, nil
}

func (s *Service) shipmentNoByOrderNo(ctx context.Context, orderNo string) (string, error) {
	var shipmentNo string
	err := s.db.QueryRowContext(ctx, `SELECT shipment_no FROM shipments WHERE order_no = ? ORDER BY id LIMIT 1`, orderNo).Scan(&shipmentNo)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", apperr.Internal("lookup shipment by order", err)
	}
	return shipmentNo, nil
}

func (s *Service) loadShipment(ctx context.Context, shipmentNo string) (*pb.Shipment, error) {
	var (
		sh        pb.Shipment
		createdAt time.Time
	)
	var (
		shippedAt, deliveredAt, disputeDeadline     sql.NullTime
		receiptSource, disputeStatus, disputeReason sql.NullString
		disputeID                                   sql.NullInt64
	)
	err := s.db.QueryRowContext(ctx, `SELECT s.shipment_no, s.order_no, s.fulfillment_group_no, s.warehouse_id,
		s.status, s.carrier, s.tracking_no, s.created_at, s.carrier_code, s.track_status,
		s.shipped_at, s.delivered_at, s.delivery_source, s.exception_state, r.source,
		d.id, d.status, d.deadline_at, d.reason
		FROM shipments s
		LEFT JOIN shipment_receipts r ON r.shipment_no = s.shipment_no
		LEFT JOIN delivery_disputes d ON d.id = (
			SELECT d2.id FROM delivery_disputes d2 WHERE d2.shipment_no = s.shipment_no ORDER BY d2.id DESC LIMIT 1
		)
		WHERE s.shipment_no = ?`, shipmentNo).
		Scan(&sh.ShipmentNo, &sh.OrderNo, &sh.FulfillmentGroupNo, &sh.WarehouseId, &sh.Status,
			&sh.Carrier, &sh.TrackingNo, &createdAt, &sh.CarrierCode, &sh.TrackStatus,
			&shippedAt, &deliveredAt, &sh.DeliverySource, &sh.ExceptionState, &receiptSource,
			&disputeID, &disputeStatus, &disputeDeadline, &disputeReason)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.NotFound("shipment not found")
	}
	if err != nil {
		return nil, apperr.Internal("get shipment", err)
	}
	sh.CreatedAtUnix = createdAt.Unix()
	if shippedAt.Valid {
		sh.ShippedAtUnix = shippedAt.Time.Unix()
	}
	if deliveredAt.Valid {
		sh.DeliveredAtUnix = deliveredAt.Time.Unix()
	}
	if receiptSource.Valid {
		sh.ReceiptState = "CONFIRMED"
	}
	if disputeID.Valid {
		sh.DisputeId = disputeID.Int64
		sh.DisputeStatus = disputeStatus.String
		sh.DisputeReason = disputeReason.String
		if disputeDeadline.Valid {
			sh.DisputeDeadlineAtUnix = disputeDeadline.Time.Unix()
		}
	}
	rows, err := s.db.QueryContext(ctx, `SELECT sku_id, quantity FROM shipment_items WHERE shipment_id =
		(SELECT id FROM shipments WHERE shipment_no = ?) ORDER BY id`, shipmentNo)
	if err != nil {
		return nil, apperr.Internal("list shipment items", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var it pb.ShipmentItem
		if err := rows.Scan(&it.SkuId, &it.Quantity); err != nil {
			return nil, apperr.Internal("scan shipment item", err)
		}
		sh.Items = append(sh.Items, &it)
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal("iterate shipment items", err)
	}
	return &sh, nil
}

func shipmentItemsTx(ctx context.Context, tx *sql.Tx, shipmentID int64) ([]shipmentItem, error) {
	rows, err := tx.QueryContext(ctx, `SELECT sku_id, quantity FROM shipment_items WHERE shipment_id = ? ORDER BY id`, shipmentID)
	if err != nil {
		return nil, apperr.Internal("load shipment items", err)
	}
	defer func() { _ = rows.Close() }()
	items := make([]shipmentItem, 0, 4)
	for rows.Next() {
		var it shipmentItem
		if err := rows.Scan(&it.SkuID, &it.Quantity); err != nil {
			return nil, apperr.Internal("scan shipment item", err)
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal("iterate shipment items", err)
	}
	return items, nil
}

// shipOutcome returns the status after Ship. Retrying on an already shipped
// shipment is idempotent; shipping a received parcel is a client error.
func shipOutcome(current string) (string, bool, error) {
	switch current {
	case statusCreated:
		return statusShipped, true, nil
	case statusShipped:
		return statusShipped, false, nil
	case statusReceived:
		return "", false, apperr.Failed("shipment already received")
	default:
		return "", false, apperr.Failed(fmt.Sprintf("invalid shipment status %q", current))
	}
}

// receiveOutcome returns the status after Receive.
func receiveOutcome(current string) (string, bool, error) {
	switch current {
	case statusShipped:
		return statusReceived, true, nil
	case statusReceived:
		return statusReceived, false, nil
	case statusCreated:
		return "", false, apperr.Failed("shipment has not been shipped yet")
	default:
		return "", false, apperr.Failed(fmt.Sprintf("invalid shipment status %q", current))
	}
}

// shipmentItem is the persisted/event view of a shipment line.
type shipmentItem struct {
	SkuID    int64 `json:"sku_id"`
	Quantity int32 `json:"quantity"`
}

// shipmentEvent is the outbox payload for shop.shipment.* events.
type shipmentEvent struct {
	ShipmentNo         string         `json:"shipment_no"`
	OrderNo            string         `json:"order_no"`
	FulfillmentGroupNo string         `json:"fulfillment_group_no"`
	WarehouseID        int64          `json:"warehouse_id"`
	Carrier            string         `json:"carrier"`
	CarrierCode        string         `json:"carrier_code,omitempty"`
	TrackingNo         string         `json:"tracking_no"`
	Status             string         `json:"status"`
	Items              []shipmentItem `json:"items"`
}

// validateCreateShipment validates the request and merges duplicate SKU lines so
// that one shipment carries at most one row per SKU.
func validateCreateShipment(orderNo string, items []*pb.ShipmentItem) ([]shipmentItem, error) {
	if orderNo == "" {
		return nil, apperr.Invalid("order_no is required")
	}
	if len(items) == 0 {
		return nil, apperr.Invalid("at least one shipment item is required")
	}
	merged := make([]shipmentItem, 0, len(items))
	index := make(map[int64]int, len(items))
	for _, in := range items {
		if in == nil {
			return nil, apperr.Invalid("shipment item must not be nil")
		}
		skuID := in.GetSkuId()
		if skuID <= 0 {
			return nil, apperr.Invalid("sku_id must be positive")
		}
		if in.GetQuantity() <= 0 {
			return nil, apperr.Invalid("quantity must be positive for sku %d", skuID)
		}
		if pos, ok := index[skuID]; ok {
			sum := int64(merged[pos].Quantity) + int64(in.GetQuantity())
			if sum > math.MaxInt32 {
				return nil, apperr.Invalid("quantity overflow for sku %d", skuID)
			}
			merged[pos].Quantity = int32(sum)
			continue
		}
		index[skuID] = len(merged)
		merged = append(merged, shipmentItem{SkuID: skuID, Quantity: in.GetQuantity()})
	}
	return merged, nil
}

// ListShipments is the admin shipment list. It uses the same aggregate loader
// as the detail endpoint so items and status stay consistent.
func (s *Service) ListShipments(ctx context.Context, req *pb.ListShipmentsRequest) (*pb.ShipmentList, error) {
	page, size := req.GetPage(), req.GetPageSize()
	if page <= 0 {
		page = 1
	}
	if size <= 0 || size > 100 {
		size = 20
	}
	where := "WHERE 1 = 1"
	args := []any{}
	if status := strings.TrimSpace(req.GetStatus()); status != "" {
		where += " AND status = ?"
		args = append(args, status)
	}
	if orderNo := strings.TrimSpace(req.GetOrderNo()); orderNo != "" {
		where += " AND order_no = ?"
		args = append(args, orderNo)
	}
	var total int64
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM shipments "+where, args...).Scan(&total); err != nil {
		return nil, apperr.Internal("count shipments", err)
	}
	args = append(args, size, (page-1)*size)
	rows, err := s.db.QueryContext(ctx, "SELECT shipment_no FROM shipments "+where+" ORDER BY id DESC LIMIT ? OFFSET ?", args...)
	if err != nil {
		return nil, apperr.Internal("list shipments", err)
	}
	defer func() { _ = rows.Close() }()
	reply := &pb.ShipmentList{Total: total}
	for rows.Next() {
		var no string
		if err := rows.Scan(&no); err != nil {
			return nil, apperr.Internal("scan shipment", err)
		}
		shipment, err := s.loadShipment(ctx, no)
		if err != nil {
			return nil, err
		}
		reply.Shipments = append(reply.Shipments, shipment)
	}
	return reply, rows.Err()
}

func cutFulfillmentRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max])
}

// orderForGroup is a fail-closed integrity check when an order client is
// configured. Legacy orders with no fulfillment groups are allowed only for G1.
func (s *Service) orderForGroup(ctx context.Context, orderNo, groupNo string) (*pb.Order, error) {
	if s.orders == nil {
		return nil, apperr.Unavailable("order client is not configured for shipment validation", nil)
	}
	order, err := s.orders.GetOrder(ctx, &pb.GetOrderRequest{OrderNo: orderNo, Admin: true})
	if err != nil {
		return nil, apperr.Unavailable("load order for shipment validation: "+err.Error(), err)
	}
	if len(order.GetFulfillmentGroups()) == 0 {
		if groupNo != "G1" {
			return nil, apperr.Failed("order has no fulfillment group " + groupNo)
		}
		return order, nil
	}
	return order, nil
}

func groupWarehouse(order *pb.Order, groupNo string) int64 {
	for _, group := range order.GetFulfillmentGroups() {
		if group.GetGroupNo() == groupNo {
			return group.GetWarehouseId()
		}
	}
	return 0
}

func validateShipmentGroup(order *pb.Order, groupNo string, warehouseID int64, items []shipmentItem) error {
	if len(order.GetFulfillmentGroups()) == 0 {
		return nil
	}
	groupWarehouseID := groupWarehouse(order, groupNo)
	if groupWarehouseID == 0 {
		return apperr.Failed("fulfillment group " + groupNo + " is not part of the order")
	}
	if warehouseID != groupWarehouseID {
		return apperr.Failed(fmt.Sprintf("shipment warehouse %d does not match group %s warehouse %d",
			warehouseID, groupNo, groupWarehouseID))
	}
	allowed := make(map[int64]int64)
	for _, item := range order.GetItems() {
		itemGroup := item.GetGroupNo()
		if itemGroup == "" {
			itemGroup = "G1"
		}
		if itemGroup == groupNo {
			allowed[item.GetSkuId()] += int64(item.GetQuantity())
		}
	}
	requested := make(map[int64]int64)
	for _, item := range items {
		requested[item.SkuID] += int64(item.Quantity)
	}
	for skuID, quantity := range requested {
		if quantity > allowed[skuID] {
			return apperr.Failed(fmt.Sprintf("shipment quantity for sku %d exceeds group %s", skuID, groupNo))
		}
	}
	return nil
}
