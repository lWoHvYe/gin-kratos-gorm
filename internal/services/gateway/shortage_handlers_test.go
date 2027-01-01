package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"gin-kratos-gorm/internal/platform/auth"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type fakeShortageOrder struct {
	pb.OrderServiceClient
	order          *pb.Order
	orderErr       error
	cases          map[string]*pb.ShortageCase
	caseErr        map[string]error
	chooseReq      *pb.ChooseShortageResolutionRequest
	chooseErr      error
	getOrderCalls  int
	getOrderUserID int64
	getCaseCalls   int
}

func (f *fakeShortageOrder) GetOrder(_ context.Context, req *pb.GetOrderRequest, _ ...grpc.CallOption) (*pb.Order, error) {
	f.getOrderCalls++
	f.getOrderUserID = req.GetUserId()
	if f.orderErr != nil {
		return nil, f.orderErr
	}
	return f.order, nil
}

func (f *fakeShortageOrder) GetShortageCase(_ context.Context, req *pb.GetShortageCaseRequest, _ ...grpc.CallOption) (*pb.ShortageCase, error) {
	f.getCaseCalls++
	if err := f.caseErr[req.GetGroupNo()]; err != nil {
		return nil, err
	}
	if c, ok := f.cases[req.GetGroupNo()]; ok {
		return c, nil
	}
	return nil, status.Error(codes.NotFound, "shortage case not found")
}

func (f *fakeShortageOrder) ChooseShortageResolution(_ context.Context, req *pb.ChooseShortageResolutionRequest, _ ...grpc.CallOption) (*pb.ShortageCase, error) {
	f.chooseReq = req
	if f.chooseErr != nil {
		return nil, f.chooseErr
	}
	return &pb.ShortageCase{
		OrderNo: req.GetOrderNo(), GroupNo: req.GetGroupNo(),
		Status: "RESOLVED_" + req.GetResolution(), Resolution: req.GetResolution(),
	}, nil
}

func newShortageHandlers(order pb.OrderServiceClient) *handlers {
	return &handlers{
		clients: &Clients{Order: order},
		log:     slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)),
	}
}

func shortageContext(method, path string, body []byte) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	var reader *bytes.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	var req *http.Request
	if reader != nil {
		req = httptest.NewRequest(method, path, reader)
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	req = req.WithContext(auth.WithClaims(req.Context(), &auth.Claims{UserID: 9}))
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Params = gin.Params{{Key: "orderNo", Value: "ORD-1"}, {Key: "groupNo", Value: "G1"}}
	return c, w
}

func TestGetOrderShortageReturnsOnlyOwnedCases(t *testing.T) {
	fake := &fakeShortageOrder{
		order: &pb.Order{OrderNo: "ORD-1", Status: "PAID", FulfillmentGroups: []*pb.OrderFulfillmentGroup{
			{GroupNo: "G1"}, {GroupNo: "G2"},
		}},
		cases: map[string]*pb.ShortageCase{
			"G1": {OrderNo: "ORD-1", GroupNo: "G1", Status: "NOTIFIED", ChooseDeadlineUnix: 1765000000, RestockEta: "2026-12-20"},
		},
	}
	h := newShortageHandlers(fake)
	c, w := shortageContext(http.MethodGet, "/api/v1/orders/ORD-1/shortage", nil)
	h.getOrderShortage(c)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", w.Code, w.Body.String())
	}
	var reply struct {
		Cases []map[string]any `json:"cases"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &reply); err != nil {
		t.Fatal(err)
	}
	if len(reply.Cases) != 1 || reply.Cases[0]["group_no"] != "G1" || reply.Cases[0]["status"] != "NOTIFIED" {
		t.Fatalf("cases = %v, want the G1 NOTIFIED case only", reply.Cases)
	}
	if fake.getOrderUserID != 9 {
		t.Fatalf("GetOrder user id = %d, want the authenticated 9", fake.getOrderUserID)
	}
}

func TestGetOrderShortageRejectsAnotherUsersOrder(t *testing.T) {
	// Order.GetOrder returns Forbidden for another user's order; the gateway
	// must surface that and never read the shortage case.
	fake := &fakeShortageOrder{orderErr: status.Error(codes.PermissionDenied, "order belongs to another user")}
	h := newShortageHandlers(fake)
	c, w := shortageContext(http.MethodGet, "/api/v1/orders/ORD-1/shortage", nil)
	h.getOrderShortage(c)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d body=%s, want 403", w.Code, w.Body.String())
	}
	if fake.getCaseCalls != 0 {
		t.Fatalf("GetShortageCase calls = %d, want 0 before ownership is proven", fake.getCaseCalls)
	}
}

func TestGetOrderShortageReturnsNotFoundForUnknownOrder(t *testing.T) {
	fake := &fakeShortageOrder{orderErr: status.Error(codes.NotFound, "order not found")}
	h := newShortageHandlers(fake)
	c, w := shortageContext(http.MethodGet, "/api/v1/orders/ORD-1/shortage", nil)
	h.getOrderShortage(c)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d body=%s, want 404", w.Code, w.Body.String())
	}
	if fake.getCaseCalls != 0 {
		t.Fatalf("GetShortageCase calls = %d, want 0 for a missing order", fake.getCaseCalls)
	}
}

func TestGetOrderShortageReturnsEmptyWithoutCases(t *testing.T) {
	fake := &fakeShortageOrder{order: &pb.Order{OrderNo: "ORD-1", FulfillmentGroups: []*pb.OrderFulfillmentGroup{{GroupNo: "G1"}}}}
	h := newShortageHandlers(fake)
	c, w := shortageContext(http.MethodGet, "/api/v1/orders/ORD-1/shortage", nil)
	h.getOrderShortage(c)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", w.Code, w.Body.String())
	}
	var reply struct {
		Cases []map[string]any `json:"cases"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &reply); err != nil {
		t.Fatal(err)
	}
	if len(reply.Cases) != 0 {
		t.Fatalf("cases = %v, want empty", reply.Cases)
	}
}

func TestChooseShortageResolutionUsesAuthenticatedUser(t *testing.T) {
	fake := &fakeShortageOrder{}
	h := newShortageHandlers(fake)
	c, w := shortageContext(http.MethodPost, "/api/v1/orders/ORD-1/groups/G1/shortage/resolution",
		[]byte(`{"resolution":"REFUND","user_id":123}`))
	h.chooseShortageResolution(c)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", w.Code, w.Body.String())
	}
	if fake.chooseReq == nil {
		t.Fatal("ChooseShortageResolution was not called")
	}
	if fake.chooseReq.GetUserId() != 9 {
		t.Fatalf("user id = %d, want the authenticated 9 (client-supplied ids must be ignored)", fake.chooseReq.GetUserId())
	}
	if fake.chooseReq.GetOrderNo() != "ORD-1" || fake.chooseReq.GetGroupNo() != "G1" || fake.chooseReq.GetResolution() != "REFUND" {
		t.Fatalf("request = %+v", fake.chooseReq)
	}
}

func TestChooseShortageResolutionRejectsMissingBody(t *testing.T) {
	fake := &fakeShortageOrder{}
	h := newShortageHandlers(fake)
	c, w := shortageContext(http.MethodPost, "/api/v1/orders/ORD-1/groups/G1/shortage/resolution", nil)
	h.chooseShortageResolution(c)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d body=%s, want 400", w.Code, w.Body.String())
	}
	if fake.chooseReq != nil {
		t.Fatal("ChooseShortageResolution must not be called without a body")
	}
}
