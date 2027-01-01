package gateway

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/auth"
	"gin-kratos-gorm/internal/platform/config"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type fakeGatewayIdentity struct {
	pb.IdentityServiceClient
	status  string
	version int64
	calls   int
}

func (f *fakeGatewayIdentity) GetUser(context.Context, *pb.GetUserRequest, ...grpc.CallOption) (*pb.User, error) {
	f.calls++
	return &pb.User{Id: 7, Status: f.status, TokenVersion: f.version}, nil
}

type fakeCart struct {
	pb.CartServiceClient
	updated  *pb.UpdateItemRequest
	items    []*pb.CartItem
	err      error
	cleared  bool
	deadline time.Duration
	canceled error
}

func (f *fakeCart) UpdateItem(_ context.Context, in *pb.UpdateItemRequest, _ ...grpc.CallOption) (*pb.Cart, error) {
	f.updated = in
	return &pb.Cart{UserId: in.GetUserId()}, nil
}
func (f *fakeCart) GetCart(ctx context.Context, in *pb.GetCartRequest, _ ...grpc.CallOption) (*pb.Cart, error) {
	if d, ok := ctx.Deadline(); ok {
		f.deadline = time.Until(d)
	}
	f.canceled = ctx.Err()
	return &pb.Cart{UserId: in.GetUserId(), Items: f.items}, f.err
}
func (f *fakeCart) ClearSelected(context.Context, *pb.ClearCartRequest, ...grpc.CallOption) (*pb.Empty, error) {
	f.cleared = true
	return &pb.Empty{}, f.err
}

func gatewayTestJWT(t *testing.T) *auth.Manager {
	t.Helper()
	return auth.NewManager(&config.Config{JWTSecret: "0123456789abcdef0123456789abcdef", JWTIssuer: "mall", AccessTTL: time.Minute, RefreshTTL: time.Hour})
}

func TestAuthedRoutesRejectMissingToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	manager := gatewayTestJWT(t)
	engine := NewEngine(nil, manager, &Clients{}, Options{})
	cases := []struct{ method, path string }{
		{http.MethodGet, "/api/v1/cart"},
		{http.MethodPost, "/api/v1/cart/items"},
		{http.MethodGet, "/api/v1/addresses"},
		{http.MethodGet, "/api/v1/orders"},
		{http.MethodPost, "/api/v1/checkout/place"},
		{http.MethodPost, "/api/v1/after-sales"},
		{http.MethodPost, "/api/v1/orders/ORD-1/receipt-disputes"},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s = %d, want 401", tc.method, tc.path, rec.Code)
		}
	}
}

func TestCartUpdateRewritesUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	manager := gatewayTestJWT(t)
	token, _, err := manager.Generate(7, []string{"user"}, 3)
	if err != nil {
		t.Fatal(err)
	}
	cart := &fakeCart{}
	engine := NewEngine(nil, manager, &Clients{Cart: cart, Identity: &fakeGatewayIdentity{status: "ACTIVE", version: 3}}, Options{})
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/cart/items", strings.NewReader(`{"user_id":999,"sku_id":1,"quantity":0,"selected":false}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if cart.updated == nil || cart.updated.GetUserId() != 7 {
		t.Fatalf("downstream user_id = %+v, want 7", cart.updated)
	}
}

func TestHealthz(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := NewEngine(nil, gatewayTestJWT(t), &Clients{}, Options{})
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "ok") {
		t.Fatalf("healthz = %d %s", rec.Code, rec.Body.String())
	}
}

type fakeInventory struct {
	pb.InventoryServiceClient
	err error
}

func (f *fakeInventory) AllocateOrder(context.Context, *pb.AllocateOrderRequest, ...grpc.CallOption) (*pb.AllocateOrderReply, error) {
	return nil, f.err
}

func TestEnsureStocksShadowMapsRemoteError(t *testing.T) {
	h := &handlers{clients: &Clients{Inventory: &fakeInventory{err: status.Error(codes.InvalidArgument, "bad")}}, warehouseShadow: true}
	err := h.ensureStocks(context.Background(), map[int64]int32{1: 1})
	if !apperr.IsCode(err, apperr.CodeInvalidArgument) {
		t.Fatalf("shadow stock error = %v, want INVALID_ARGUMENT", err)
	}
}

func TestActiveCacheAndStrictBypass(t *testing.T) {
	gin.SetMode(gin.TestMode)
	manager := gatewayTestJWT(t)
	token, _, err := manager.Generate(7, []string{"user"}, 3)
	if err != nil {
		t.Fatal(err)
	}
	identity := &fakeGatewayIdentity{status: "ACTIVE", version: 3}
	cart := &fakeCart{}
	engine := NewEngine(nil, manager, &Clients{Cart: cart, Identity: identity}, Options{})
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/cart", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("cart %d = %d", i, rec.Code)
		}
	}
	if identity.calls != 1 {
		t.Fatalf("active cache calls = %d, want 1", identity.calls)
	}
	identity.status = "DISABLED"
	req := httptest.NewRequest(http.MethodGet, "/api/v1/cart", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("non-strict cache = %d, want cached 200", rec.Code)
	}
	req = httptest.NewRequest(http.MethodPost, "/api/v1/checkout/place", strings.NewReader(`{"quote_id":"Q","receiver_name":"N","receiver_phone":"P","receiver_address":"A"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("strict disabled = %d, want 401", rec.Code)
	}
	if identity.calls != 2 {
		t.Fatalf("strict calls = %d, want 2", identity.calls)
	}
}

func TestGatewayActiveCheckFailsClosedWithoutIdentity(t *testing.T) {
	gin.SetMode(gin.TestMode)
	manager := gatewayTestJWT(t)
	token, _, err := manager.Generate(7, []string{"user"}, 3)
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngine(nil, manager, &Clients{}, Options{})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/cart", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("nil identity = %d, want 503", rec.Code)
	}
}
