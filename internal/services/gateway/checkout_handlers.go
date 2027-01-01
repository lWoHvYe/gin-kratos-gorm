package gateway

import (
	"context"
	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/bff"
	"gin-kratos-gorm/internal/platform/httpx"
	"gin-kratos-gorm/internal/platform/id"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// previewRequest is the body of POST /checkout/preview. The pb.QuoteRequest
// user_id is always replaced with the authenticated user.
type previewRequest struct {
	Items     []checkoutItem `json:"items"`
	AddressID int64          `json:"address_id"`
	CouponID  string         `json:"coupon_id"`
}

type checkoutItem struct {
	SkuID    int64 `json:"sku_id"`
	Quantity int32 `json:"quantity"`
}

func (h *handlers) previewCheckout(c *gin.Context) {
	uid, err := userID(c)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	var in previewRequest
	if err := bff.BindJSON(c, &in); err != nil {
		httpx.Error(c, err)
		return
	}
	items := make([]*pb.QuoteItem, 0, len(in.Items))
	for _, item := range in.Items {
		items = append(items, &pb.QuoteItem{SkuId: item.SkuID, Quantity: item.Quantity})
	}
	if len(items) == 0 {
		// No explicit items: price the selected cart lines. This keeps the
		// server cart as the source of truth for the normal C-end checkout.
		cart, err := h.clients.Cart.GetCart(c.Request.Context(), &pb.GetCartRequest{UserId: uid})
		if err != nil {
			httpx.Error(c, bff.RemoteError(err))
			return
		}
		for _, item := range cart.GetItems() {
			if item.GetSelected() && item.GetQuantity() > 0 {
				items = append(items, &pb.QuoteItem{SkuId: item.GetSkuId(), Quantity: item.GetQuantity()})
			}
		}
		if len(items) == 0 {
			httpx.Error(c, apperr.Invalid("cart has no selected items"))
			return
		}
	}
	totals := make(map[int64]int32, len(items))
	for _, item := range items {
		totals[item.GetSkuId()] += item.GetQuantity()
	}
	if err := h.ensureStocks(c.Request.Context(), totals); err != nil {
		httpx.Error(c, err)
		return
	}
	var allocations []*pb.QuoteAllocation
	if h.warehouseShadow || h.warehouseSplit {
		allocations = h.shadowAllocations(c.Request.Context(), items)
	}
	quote, err := h.clients.Pricing.CreateQuote(c.Request.Context(), &pb.QuoteRequest{
		UserId:      uid,
		Items:       items,
		AddressId:   in.AddressID,
		CouponId:    strings.TrimSpace(in.CouponID),
		Allocations: allocations,
	})
	if err != nil {
		httpx.Error(c, bff.RemoteError(err))
		return
	}
	httpx.OK(c, quote)
}

// placeOrderRequest is the body of POST /checkout/place. The order service
// rebuilds the lines from the quote, so only the quote and receiver are needed.

// placeOrderRequest is the body of POST /checkout/place. The order service
// rebuilds the lines from the quote, so only the quote and receiver are needed.
type placeOrderRequest struct {
	QuoteID         string `json:"quote_id"`
	AddressID       int64  `json:"address_id"`
	ReceiverName    string `json:"receiver_name"`
	ReceiverPhone   string `json:"receiver_phone"`
	ReceiverAddress string `json:"receiver_address"`
	ClientRequestID string `json:"client_request_id"`
}

func (h *handlers) placeOrder(c *gin.Context) {
	uid, err := userID(c)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	var in placeOrderRequest
	if err := bff.BindJSON(c, &in); err != nil {
		httpx.Error(c, err)
		return
	}
	clientRequestID := strings.TrimSpace(in.ClientRequestID)
	if clientRequestID == "" {
		clientRequestID = strings.TrimSpace(c.GetHeader("Idempotency-Key"))
	}
	if clientRequestID == "" {
		clientRequestID = id.Event()
	}
	receiverName, receiverPhone, receiverAddress := strings.TrimSpace(in.ReceiverName), strings.TrimSpace(in.ReceiverPhone), strings.TrimSpace(in.ReceiverAddress)
	if receiverName == "" || receiverPhone == "" || receiverAddress == "" {
		address, err := h.resolveAddress(c.Request.Context(), uid, in.AddressID)
		if err != nil {
			httpx.Error(c, err)
			return
		}
		if receiverName == "" {
			receiverName = address.GetReceiver()
		}
		if receiverPhone == "" {
			receiverPhone = address.GetPhone()
		}
		if receiverAddress == "" {
			receiverAddress = joinAddress(address)
		}
	}
	if receiverName == "" || receiverPhone == "" || receiverAddress == "" {
		httpx.Error(c, apperr.Invalid("receiver_name, receiver_phone and receiver_address are required"))
		return
	}
	order, err := h.clients.Order.CreateOrder(c.Request.Context(), &pb.CreateOrderRequest{
		UserId:          uid,
		QuoteId:         strings.TrimSpace(in.QuoteID),
		AddressId:       in.AddressID,
		ClientRequestId: clientRequestID,
		ReceiverName:    receiverName,
		ReceiverPhone:   receiverPhone,
		ReceiverAddress: receiverAddress,
	})
	if err != nil {
		remote := apperr.From(bff.RemoteError(err))
		if remote != nil && remote.Code == apperr.CodeFailedPrecondition && remote.Details["stock_changed"] == true {
			if next, perr := h.rebuildNextPreview(c.Request.Context(), uid, strings.TrimSpace(in.QuoteID), in.AddressID); perr == nil {
				c.AbortWithStatusJSON(apperr.HTTPStatus(remote), gin.H{
					"code": string(remote.Code), "message": remote.Message,
					"request_id": httpx.RequestIDFrom(c),
					"details":    gin.H{"stock_changed": true, "next_preview": httpx.ProtoToMap(next)},
				})
				return
			}
		}
		httpx.Error(c, remote)
		return
	}
	intent, err := h.clients.Payment.CreateIntent(c.Request.Context(), &pb.CreateIntentRequest{
		OrderNo:    order.GetOrderNo(),
		UserId:     uid,
		AmountCent: order.GetPayCent(),
		Channel:    defaultPaymentChannel,
	})
	if err != nil {
		httpx.Error(c, bff.RemoteError(err))
		return
	}
	// The order is authoritative even if clearing the cart fails; keep the
	// stale cart rather than failing a successful order.
	if _, err := h.clients.Cart.ClearSelected(c.Request.Context(), &pb.ClearCartRequest{UserId: uid}); err != nil {
		if h.log != nil {
			h.log.Warn("clear selected cart after order", "order_no", order.GetOrderNo(), "error", err)
		}
	}
	httpx.Created(c, gin.H{"order": order, "payment": intent})
}

// ---------------------------------------------------------------- orders

func (h *handlers) resolveAddress(ctx context.Context, userID, addressID int64) (*pb.Address, error) {
	if addressID <= 0 {
		return nil, apperr.Invalid("address_id is required when receiver fields are omitted")
	}
	list, err := h.clients.Identity.ListAddresses(ctx, &pb.GetUserRequest{UserId: userID})
	if err != nil {
		return nil, bff.RemoteError(err)
	}
	for _, address := range list.GetAddresses() {
		if address.GetId() == addressID {
			return address, nil
		}
	}
	return nil, apperr.NotFound("address not found")
}

func joinAddress(address *pb.Address) string {
	parts := []string{address.GetProvince(), address.GetCity(), address.GetDistrict(), address.GetDetail()}
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return strings.Join(out, " ")
}

// rebuildNextPreview returns the complete repriced plan in the same response
// when stock changed between preview and order creation (P-17).
func (h *handlers) rebuildNextPreview(ctx context.Context, uid int64, quoteID string, addressID int64) (*pb.Quote, error) {
	if quoteID == "" || h.clients == nil || h.clients.Pricing == nil {
		return nil, apperr.Invalid("quote_id is required for next preview")
	}
	old, err := h.clients.Pricing.GetQuote(ctx, &pb.GetQuoteRequest{QuoteId: quoteID})
	if err != nil {
		return nil, bff.RemoteError(err)
	}
	items := make([]*pb.QuoteItem, 0, len(old.GetLines()))
	index := make(map[int64]int, len(old.GetLines()))
	for _, line := range old.GetLines() {
		if pos, ok := index[line.GetSkuId()]; ok {
			items[pos].Quantity += line.GetQuantity()
			continue
		}
		index[line.GetSkuId()] = len(items)
		items = append(items, &pb.QuoteItem{SkuId: line.GetSkuId(), Quantity: line.GetQuantity()})
	}
	var allocations []*pb.QuoteAllocation
	if h.warehouseShadow || h.warehouseSplit {
		allocations = h.shadowAllocations(ctx, items)
	}
	return h.clients.Pricing.CreateQuote(ctx, &pb.QuoteRequest{
		UserId: uid, Items: items, AddressId: addressID, CouponId: old.GetCouponId(), Allocations: allocations,
	})
}

// shadowAllocations is the phase-2a/2b dual-read: it asks Inventory for a
// warehouse preview and returns quote allocations only when the split is still
// the single warehouse-1 group. Multi-warehouse results are logged and fall
// back to the legacy quote; Order would reject a split quote until phase 3.
func (h *handlers) shadowAllocations(ctx context.Context, items []*pb.QuoteItem) []*pb.QuoteAllocation {
	if h.clients == nil || h.clients.Inventory == nil || h.log == nil {
		return nil
	}
	lines := make([]*pb.AllocateOrderLine, 0, len(items))
	for _, item := range items {
		lines = append(lines, &pb.AllocateOrderLine{SkuId: item.GetSkuId(), Quantity: item.GetQuantity()})
	}
	timeout := 500 * time.Millisecond
	if h.warehouseSplit {
		// ADR 0005 §5.1 grants the allocator a 1.5s budget; the legacy shadow
		// path keeps its short log-only timeout.
		timeout = 1500 * time.Millisecond
	}
	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	reply, err := h.clients.Inventory.AllocateOrder(callCtx, &pb.AllocateOrderRequest{Lines: lines})
	if err != nil {
		h.log.Warn("warehouse allocation shadow failed", "error", err)
		return nil
	}
	allocations := make([]*pb.QuoteAllocation, 0, len(reply.GetAllocations()))
	for _, allocation := range reply.GetAllocations() {
		if allocation.GetWarehouseId() != 1 && !h.warehouseSplit {
			h.log.Warn("warehouse allocation shadow has a split warehouse; quote remains single-group",
				"sku_id", allocation.GetSkuId(), "quantity", allocation.GetQuantity(),
				"warehouse_id", allocation.GetWarehouseId(), "line_no", allocation.GetLineNo())
			return nil
		}
		allocations = append(allocations, &pb.QuoteAllocation{
			LineNo: allocation.GetLineNo(), SkuId: allocation.GetSkuId(),
			WarehouseId: allocation.GetWarehouseId(), Quantity: allocation.GetQuantity(),
			SplitSeq: allocation.GetSplitSeq(),
		})
	}
	h.log.Debug("warehouse allocation shadow prepared quote allocations", "lines", len(allocations),
		"warehouse_split", h.warehouseSplit)
	return allocations
}
