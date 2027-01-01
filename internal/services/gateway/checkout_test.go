package gateway

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

type fakePricing struct {
	pb.PricingServiceClient
	quoteReq *pb.QuoteRequest
}

func (f *fakePricing) CreateQuote(_ context.Context, in *pb.QuoteRequest, _ ...grpc.CallOption) (*pb.Quote, error) {
	f.quoteReq = in
	lines := make([]*pb.QuoteLine, 0, len(in.GetItems()))
	for _, item := range in.GetItems() {
		lines = append(lines, &pb.QuoteLine{SkuId: item.GetSkuId(), Quantity: item.GetQuantity()})
	}
	return &pb.Quote{QuoteId: "Q1", PayCent: 1000, Lines: lines}, nil
}
func (f *fakePricing) GetQuote(context.Context, *pb.GetQuoteRequest, ...grpc.CallOption) (*pb.Quote, error) {
	return &pb.Quote{QuoteId: "Q1", Lines: []*pb.QuoteLine{{SkuId: 1, Quantity: 2}}}, nil
}

type fakeCheckoutOrder struct {
	pb.OrderServiceClient
	err      error
	deadline time.Duration
	req      *pb.CreateOrderRequest
}

func (f *fakeCheckoutOrder) CreateOrder(ctx context.Context, in *pb.CreateOrderRequest, _ ...grpc.CallOption) (*pb.Order, error) {
	f.req = in
	if d, ok := ctx.Deadline(); ok {
		f.deadline = time.Until(d)
	}
	if f.err != nil {
		return nil, f.err
	}
	return &pb.Order{OrderNo: "ORD-1", UserId: in.GetUserId(), PayCent: 1000}, nil
}

type fakeCheckoutPayment struct {
	pb.PaymentServiceClient
	called bool
	req    *pb.CreateIntentRequest
}

func (f *fakeCheckoutPayment) CreateIntent(_ context.Context, in *pb.CreateIntentRequest, _ ...grpc.CallOption) (*pb.Intent, error) {
	f.called = true
	f.req = in
	return &pb.Intent{PaymentNo: "PAY-1"}, nil
}

type fakeCheckoutInventory struct {
	pb.InventoryServiceClient
}

func (f *fakeCheckoutInventory) BatchGetStock(context.Context, *pb.BatchGetStockRequest, ...grpc.CallOption) (*pb.StockList, error) {
	return &pb.StockList{Stocks: []*pb.Stock{{SkuId: 1, Available: 10}}}, nil
}

func checkoutToken(t *testing.T) string {
	t.Helper()
	m := gatewayTestJWT(t)
	token, _, err := m.Generate(7, []string{"user"}, 3)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func serveCheckout(t *testing.T, engine *gin.Engine, token, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func TestPreviewUsesSelectedCartAndRejectsEmpty(t *testing.T) {
	gin.SetMode(gin.TestMode)
	pricing := &fakePricing{}
	cart := &fakeCart{items: []*pb.CartItem{
		{SkuId: 1, Quantity: 2, Selected: true},
		{SkuId: 2, Quantity: 1, Selected: false},
	}}
	engine := NewEngine(nil, gatewayTestJWT(t), &Clients{Cart: cart, Pricing: pricing, Inventory: &fakeCheckoutInventory{}, Identity: &fakeGatewayIdentity{status: "ACTIVE", version: 3}}, Options{})
	rec := serveCheckout(t, engine, checkoutToken(t), "/api/v1/checkout/preview", `{}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("preview = %d %s", rec.Code, rec.Body.String())
	}
	if pricing.quoteReq.GetUserId() != 7 || len(pricing.quoteReq.GetItems()) != 1 ||
		pricing.quoteReq.GetItems()[0].GetSkuId() != 1 || pricing.quoteReq.GetItems()[0].GetQuantity() != 2 {
		t.Fatalf("quote request = %+v", pricing.quoteReq)
	}
	cart.items[0].Selected = false
	rec = serveCheckout(t, engine, checkoutToken(t), "/api/v1/checkout/preview", `{}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("no selected preview = %d %s", rec.Code, rec.Body.String())
	}
}

func TestPlaceOrderIntentAndBestEffortClear(t *testing.T) {
	gin.SetMode(gin.TestMode)
	order := &fakeCheckoutOrder{}
	payment := &fakeCheckoutPayment{}
	cart := &fakeCart{err: context.DeadlineExceeded}
	engine := NewEngine(nil, gatewayTestJWT(t), &Clients{Order: order, Payment: payment, Cart: cart, Identity: &fakeGatewayIdentity{status: "ACTIVE", version: 3}}, Options{})
	rec := serveCheckout(t, engine, checkoutToken(t), "/api/v1/checkout/place",
		`{"quote_id":"Q1","receiver_name":"N","receiver_phone":"P","receiver_address":"A"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("place = %d %s", rec.Code, rec.Body.String())
	}
	if !payment.called || !cart.cleared {
		t.Fatalf("payment/clear = %v/%v", payment.called, cart.cleared)
	}
	if order.req.GetUserId() != 7 || order.req.GetQuoteId() != "Q1" || order.req.GetClientRequestId() == "" {
		t.Fatalf("order request = %+v", order.req)
	}
	if payment.req.GetOrderNo() != "ORD-1" || payment.req.GetUserId() != 7 || payment.req.GetAmountCent() != 1000 || payment.req.GetChannel() != "MOCK" {
		t.Fatalf("intent request = %+v", payment.req)
	}
	if order.deadline < 30*time.Second || order.deadline > 40*time.Second {
		t.Fatalf("checkout deadline = %v, want ~35s", order.deadline)
	}
}

func TestPlaceOrderStockChangedReturnsNextPreview(t *testing.T) {
	gin.SetMode(gin.TestMode)
	order := &fakeCheckoutOrder{err: apperr.Failed("stock changed").WithDetails(map[string]any{"stock_changed": true})}
	pricing := &fakePricing{}
	payment := &fakeCheckoutPayment{}
	engine := NewEngine(nil, gatewayTestJWT(t), &Clients{Order: order, Pricing: pricing, Payment: payment, Identity: &fakeGatewayIdentity{status: "ACTIVE", version: 3}}, Options{})
	rec := serveCheckout(t, engine, checkoutToken(t), "/api/v1/checkout/place",
		`{"quote_id":"Q1","receiver_name":"N","receiver_phone":"P","receiver_address":"A"}`)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("stock changed = %d %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	details, _ := body["details"].(map[string]any)
	if details["stock_changed"] != true || details["next_preview"] == nil {
		t.Fatalf("details = %#v", details)
	}
	preview, _ := details["next_preview"].(map[string]any)
	if preview["quote_id"] != "Q1" || preview["pay_cent"] != float64(1000) {
		t.Fatalf("next_preview = %#v", preview)
	}
	if payment.called {
		t.Fatal("stock_changed must not create a payment intent")
	}
}

func TestDefaultTimeoutAndClientCancel(t *testing.T) {
	gin.SetMode(gin.TestMode)
	manager := gatewayTestJWT(t)
	token, _, err := manager.Generate(7, []string{"user"}, 3)
	if err != nil {
		t.Fatal(err)
	}
	cart := &fakeCart{}
	engine := NewEngine(nil, manager, &Clients{Cart: cart, Identity: &fakeGatewayIdentity{status: "ACTIVE", version: 3}}, Options{})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/cart", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("cart = %d", rec.Code)
	}
	if cart.deadline < 10*time.Second || cart.deadline > 20*time.Second {
		t.Fatalf("default deadline = %v, want ~15s", cart.deadline)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req = httptest.NewRequest(http.MethodGet, "/api/v1/cart", nil).WithContext(ctx)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if cart.canceled != context.Canceled {
		t.Fatalf("downstream context = %v, want canceled", cart.canceled)
	}
}
