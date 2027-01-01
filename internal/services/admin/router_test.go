package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/auth"
	"gin-kratos-gorm/internal/platform/config"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
	aiv1 "github.com/lWoHvYe/mall-ai/contracts/ai/api/gen/mall/ai/v1"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type fakeOrderClient struct {
	pb.OrderServiceClient
	gotAdmin bool
	gotOrder string
}

func (f *fakeOrderClient) GetOrder(ctx context.Context, in *pb.GetOrderRequest, _ ...grpc.CallOption) (*pb.Order, error) {
	f.gotAdmin = in.GetAdmin()
	f.gotOrder = in.GetOrderNo()
	return &pb.Order{OrderNo: in.GetOrderNo(), UserId: 7, Status: "PENDING_PAYMENT"}, nil
}

func testManager(t *testing.T) *auth.Manager {
	t.Helper()
	gin.SetMode(gin.TestMode)
	return auth.NewManager(&config.Config{
		JWTSecret:  "0123456789abcdef0123456789abcdef",
		JWTIssuer:  "mall",
		AccessTTL:  time.Minute,
		RefreshTTL: time.Hour,
	})
}

func TestAdminOrderDetailRoute(t *testing.T) {
	manager := testManager(t)
	fake := &fakeOrderClient{}
	engine := NewEngine(nil, manager, &Clients{Order: fake, Identity: &fakeIdentity{user: &pb.User{Id: 1, Status: "ACTIVE", TokenVersion: 0}}}, false)
	token, _, err := manager.Generate(1, []string{"admin"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/admin/v1/orders/ORD-1", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !fake.gotAdmin || fake.gotOrder != "ORD-1" {
		t.Fatalf("order call = admin:%v no:%q", fake.gotAdmin, fake.gotOrder)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	// Zero values must be present or the admin UI renders blanks/NaN.
	if v, ok := body["refund_status"]; !ok || v != "" {
		t.Fatalf("refund_status = %#v (present=%v)", v, ok)
	}
	if v, ok := body["paid_cent"]; !ok || v != float64(0) {
		t.Fatalf("paid_cent = %#v (present=%v)", v, ok)
	}
}

func TestAdminOrderDetailRequiresAdmin(t *testing.T) {
	manager := testManager(t)
	engine := NewEngine(nil, manager, &Clients{}, true)
	token, _, err := manager.Generate(2, []string{"user"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/admin/v1/orders/ORD-1", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
}

func TestAdminRouteRequiresToken(t *testing.T) {
	manager := testManager(t)
	engine := NewEngine(nil, manager, &Clients{}, false)
	req := httptest.NewRequest(http.MethodGet, "/api/admin/v1/orders/ORD-1", nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

type fakeIdentity struct {
	pb.IdentityServiceClient
	user       *pb.User
	lastStatus *pb.SetUserStatusRequest
}

func (f *fakeIdentity) GetUser(context.Context, *pb.GetUserRequest, ...grpc.CallOption) (*pb.User, error) {
	return f.user, nil
}

func TestAdminRoutesRequireAdminRole(t *testing.T) {
	manager := testManager(t)
	engine := NewEngine(nil, manager, &Clients{}, true)
	token, _, err := manager.Generate(2, []string{"user"})
	if err != nil {
		t.Fatal(err)
	}
	routes := engine.Routes()
	for _, route := range routes {
		if !strings.HasPrefix(route.Path, "/api/admin/v1/") {
			continue
		}
		path := strings.ReplaceAll(route.Path, ":id", "1")
		path = strings.ReplaceAll(path, ":no", "1")
		path = strings.ReplaceAll(path, ":orderNo", "ORD-1")
		path = strings.ReplaceAll(path, ":paymentNo", "PAY-1")
		path = strings.ReplaceAll(path, ":shipmentNo", "SHIP-1")
		path = strings.ReplaceAll(path, ":operationId", "OP-1")
		path = strings.ReplaceAll(path, ":date", "2026-12-13")
		path = strings.ReplaceAll(path, ":checkpoint", "cp-1")
		req := httptest.NewRequest(route.Method, path, strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("%s %s = %d, want 403", route.Method, path, rec.Code)
		}
	}
}

func TestAdminActiveCheckFailsClosedWithoutIdentity(t *testing.T) {
	manager := testManager(t)
	engine := NewEngine(nil, manager, &Clients{}, false)
	token, _, err := manager.Generate(1, []string{"admin"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/admin/v1/orders/ORD-1", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503 (fail closed)", rec.Code)
	}
}

func (f *fakeIdentity) SetUserStatus(_ context.Context, in *pb.SetUserStatusRequest, _ ...grpc.CallOption) (*pb.User, error) {
	f.lastStatus = in
	return &pb.User{Id: in.GetUserId(), Status: in.GetStatus()}, nil
}

func TestAdminSelfDisableNormalizesStatus(t *testing.T) {
	manager := testManager(t)
	id := &fakeIdentity{user: &pb.User{Id: 1, Status: "ACTIVE", TokenVersion: 0}}
	engine := NewEngine(nil, manager, &Clients{Identity: id}, false)
	token, _, err := manager.Generate(1, []string{"admin"})
	if err != nil {
		t.Fatal(err)
	}
	for _, status := range []string{"DISABLED", " disabled", "disabled "} {
		req := httptest.NewRequest(http.MethodPut, "/api/admin/v1/users/1/status", strings.NewReader(`{"status":"`+status+`"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status %q = %d, want 400", status, rec.Code)
		}
	}
	req := httptest.NewRequest(http.MethodPut, "/api/admin/v1/users/2/status", strings.NewReader(`{"status":" disabled "}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || id.lastStatus.GetStatus() != "DISABLED" {
		t.Fatalf("normalized status = %d/%+v", rec.Code, id.lastStatus)
	}
}

type fakeAdminAI struct {
	aiv1.AIServiceClient
	searchErr error
}

func (f *fakeAdminAI) SearchKnowledge(context.Context, *aiv1.KnowledgeSearchRequest, ...grpc.CallOption) (*aiv1.KnowledgeSearchReply, error) {
	return nil, f.searchErr
}

func TestAdminAIRoutesFlagAndErrorMapping(t *testing.T) {
	manager := testManager(t)
	adminToken, _, err := manager.Generate(1, []string{"admin"})
	if err != nil {
		t.Fatal(err)
	}
	id := &fakeIdentity{user: &pb.User{Id: 1, Status: "ACTIVE", TokenVersion: 0}}
	// disabled flag: AI routes are absent
	off := NewEngine(nil, manager, &Clients{Identity: id}, false)
	req := httptest.NewRequest(http.MethodGet, "/api/admin/v1/ai/rag/search?q=x", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	rec := httptest.NewRecorder()
	off.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("AI disabled route = %d, want 404", rec.Code)
	}
	// enabled with nil AI: 503, not panic
	on := NewEngine(nil, manager, &Clients{Identity: id}, true)
	for _, path := range []string{"/api/admin/v1/ai/rag/search?q=x", "/api/admin/v1/ai/ops/latest"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer "+adminToken)
		rec := httptest.NewRecorder()
		on.ServeHTTP(rec, req)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("%s = %d, want 503", path, rec.Code)
		}
	}
	abortReq := httptest.NewRequest(http.MethodPost, "/api/admin/v1/ai/campaign-draft/cp-1/abort", strings.NewReader(`{}`))
	abortReq.Header.Set("Content-Type", "application/json")
	abortReq.Header.Set("Authorization", "Bearer "+adminToken)
	abortRec := httptest.NewRecorder()
	on.ServeHTTP(abortRec, abortReq)
	if abortRec.Code != http.StatusServiceUnavailable {
		t.Fatalf("abort nil AI = %d, want 503", abortRec.Code)
	}
	// downstream InvalidArgument must map to 400, not 503/raw text
	rag := NewEngine(nil, manager, &Clients{Identity: id, AI: &fakeAdminAI{searchErr: status.Error(codes.InvalidArgument, "bad query")}}, true)
	req = httptest.NewRequest(http.MethodGet, "/api/admin/v1/ai/rag/search?q=x", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	rec = httptest.NewRecorder()
	rag.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("rag error = %d body=%s", rec.Code, rec.Body.String())
	}
}
