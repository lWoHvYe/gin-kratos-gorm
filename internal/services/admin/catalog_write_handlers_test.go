package admin

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type replayInventoryFake struct {
	pb.InventoryServiceClient

	legacyCalls int
	scopedCalls int
	legacyReq   *pb.ReplayInventoryOperationRequest
	scopedReq   *pb.ReplayInventoryOperationScopedRequest
	legacyErr   error
	scopedErr   error
	scopedResp  *pb.ReplayInventoryOperationScopedResponse
}

func (f *replayInventoryFake) ReplayInventoryOperation(_ context.Context, req *pb.ReplayInventoryOperationRequest, _ ...grpc.CallOption) (*pb.Empty, error) {
	f.legacyCalls++
	f.legacyReq = req
	if f.legacyErr != nil {
		return nil, f.legacyErr
	}
	return &pb.Empty{}, nil
}

func (f *replayInventoryFake) ReplayInventoryOperationScoped(_ context.Context, req *pb.ReplayInventoryOperationScopedRequest, _ ...grpc.CallOption) (*pb.ReplayInventoryOperationScopedResponse, error) {
	f.scopedCalls++
	f.scopedReq = req
	if f.scopedErr != nil {
		return nil, f.scopedErr
	}
	if f.scopedResp != nil {
		return f.scopedResp, nil
	}
	return &pb.ReplayInventoryOperationScopedResponse{OperationId: req.GetOperationId()}, nil
}

func replayAdminContext(t *testing.T, handler func(*gin.Context), path, body, operationID string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Params = gin.Params{{Key: "operationId", Value: operationID}}
	handler(c)
	return w
}

func TestReplayInventoryOperationLegacyRouteKeepsOldShape(t *testing.T) {
	fake := &replayInventoryFake{}
	h := &handlers{clients: &Clients{Inventory: fake}}
	w := replayAdminContext(t, h.replayInventoryOperation,
		"/api/admin/v1/inventory/operations/op-1/replay", `{"sku_ids":[1,2]}`, "op-1")
	if w.Code != http.StatusOK {
		t.Fatalf("legacy replay status = %d body=%s", w.Code, w.Body.String())
	}
	if fake.legacyCalls != 1 || fake.scopedCalls != 0 {
		t.Fatalf("legacy calls=%d scoped calls=%d, want 1/0", fake.legacyCalls, fake.scopedCalls)
	}
	if got := fake.legacyReq.GetOperationId(); got != "op-1" {
		t.Fatalf("legacy operation id = %q", got)
	}
	if got := fake.legacyReq.GetSkuIds(); len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Fatalf("legacy sku_ids = %v", got)
	}
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || body["ok"] != true {
		t.Fatalf("legacy response body = %s err=%v", w.Body.String(), err)
	}
}

func TestReplayInventoryOperationLegacyRouteRejectsWarehouseFields(t *testing.T) {
	fake := &replayInventoryFake{}
	h := &handlers{clients: &Clients{Inventory: fake}}
	w := replayAdminContext(t, h.replayInventoryOperation,
		"/api/admin/v1/inventory/operations/op-legacy/replay", `{"sku_ids":[1],"warehouse_ids":[2]}`, "op-legacy")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("legacy route with warehouse_ids status = %d body=%s", w.Code, w.Body.String())
	}
	if fake.legacyCalls != 0 || fake.scopedCalls != 0 {
		t.Fatalf("legacy route with warehouse_ids called downstream: legacy=%d scoped=%d", fake.legacyCalls, fake.scopedCalls)
	}
}

func TestReplayInventoryOperationScopedRouteReturnsSummary(t *testing.T) {
	fake := &replayInventoryFake{scopedResp: &pb.ReplayInventoryOperationScopedResponse{
		OperationId: "op-scoped", Status: "PARTIAL", TotalItems: 2, SucceededItems: 1,
		FailedItems: 0, SkippedItems: 1, RetryableItems: 0,
	}}
	h := &handlers{clients: &Clients{Inventory: fake}}
	w := replayAdminContext(t, h.replayInventoryOperationScoped,
		"/api/admin/v1/inventory/operations/op-scoped/replay-scoped",
		`{"sku_ids":[1],"warehouse_ids":[1,2]}`, "op-scoped")
	if w.Code != http.StatusOK {
		t.Fatalf("scoped replay status = %d body=%s", w.Code, w.Body.String())
	}
	if fake.scopedCalls != 1 || fake.legacyCalls != 0 {
		t.Fatalf("scoped calls=%d legacy calls=%d, want 1/0", fake.scopedCalls, fake.legacyCalls)
	}
	req := fake.scopedReq
	if req.GetOperationId() != "op-scoped" || len(req.GetSkuIds()) != 1 || len(req.GetWarehouseIds()) != 2 {
		t.Fatalf("scoped request = %+v", req)
	}
	var body struct {
		Status         string `json:"status"`
		TotalItems     int    `json:"total_items"`
		SucceededItems int    `json:"succeeded_items"`
		SkippedItems   int    `json:"skipped_items"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Status != "PARTIAL" || body.TotalItems != 2 || body.SucceededItems != 1 || body.SkippedItems != 1 {
		t.Fatalf("scoped replay body = %+v (%s)", body, w.Body.String())
	}
}

func TestReplayInventoryOperationScopedRouteRejectsUnknownJSONField(t *testing.T) {
	fake := &replayInventoryFake{}
	h := &handlers{clients: &Clients{Inventory: fake}}
	w := replayAdminContext(t, h.replayInventoryOperationScoped,
		"/api/admin/v1/inventory/operations/op-typo/replay-scoped",
		`{"sku_ids":[1],"warehouse_id":2}`, "op-typo")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("unknown field status = %d body=%s", w.Code, w.Body.String())
	}
	if fake.scopedCalls != 0 || fake.legacyCalls != 0 {
		t.Fatalf("unknown field called downstream: scoped=%d legacy=%d", fake.scopedCalls, fake.legacyCalls)
	}
}

func TestReplayInventoryOperationScopedUnimplementedDoesNotFallback(t *testing.T) {
	fake := &replayInventoryFake{scopedErr: status.Error(codes.Unimplemented, "old inventory")}
	h := &handlers{clients: &Clients{Inventory: fake}}
	w := replayAdminContext(t, h.replayInventoryOperationScoped,
		"/api/admin/v1/inventory/operations/op-old/replay-scoped",
		`{"warehouse_ids":[1]}`, "op-old")
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("unimplemented scoped replay status = %d body=%s", w.Code, w.Body.String())
	}
	if fake.scopedCalls != 1 || fake.legacyCalls != 0 {
		t.Fatalf("scoped=1/legacy=0 expected, got %d/%d", fake.scopedCalls, fake.legacyCalls)
	}
}

type replayGRPCServer struct {
	pb.UnimplementedInventoryServiceServer

	scopedReq   *pb.ReplayInventoryOperationScopedRequest
	legacyCalls int
	scopedErr   error
}

func (s *replayGRPCServer) ReplayInventoryOperation(_ context.Context, _ *pb.ReplayInventoryOperationRequest) (*pb.Empty, error) {
	s.legacyCalls++
	return &pb.Empty{}, nil
}

func (s *replayGRPCServer) ReplayInventoryOperationScoped(_ context.Context, req *pb.ReplayInventoryOperationScopedRequest) (*pb.ReplayInventoryOperationScopedResponse, error) {
	s.scopedReq = req
	if s.scopedErr != nil {
		return nil, s.scopedErr
	}
	return &pb.ReplayInventoryOperationScopedResponse{
		OperationId: req.GetOperationId(), Status: "PARTIAL", TotalItems: 2, SucceededItems: 1, SkippedItems: 1,
	}, nil
}

func startReplayGRPCServer(t *testing.T, srv *replayGRPCServer) *grpc.ClientConn {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	pb.RegisterInventoryServiceServer(server, srv)
	go func() { _ = server.Serve(lis) }()
	t.Cleanup(server.Stop)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, err := grpc.DialContext(ctx, lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func TestReplayInventoryOperationAdminToGRPCActualSeam(t *testing.T) {
	srv := &replayGRPCServer{}
	conn := startReplayGRPCServer(t, srv)
	h := &handlers{clients: &Clients{Inventory: pb.NewInventoryServiceClient(conn)}}
	w := replayAdminContext(t, h.replayInventoryOperationScoped,
		"/api/admin/v1/inventory/operations/op-grpc/replay-scoped",
		`{"sku_ids":[1],"warehouse_ids":[1]}`, "op-grpc")
	if w.Code != http.StatusOK {
		t.Fatalf("admin->grpc scoped status = %d body=%s", w.Code, w.Body.String())
	}
	if srv.scopedReq == nil || srv.scopedReq.GetOperationId() != "op-grpc" || len(srv.scopedReq.GetWarehouseIds()) != 1 {
		t.Fatalf("gRPC server got request = %+v", srv.scopedReq)
	}
	if srv.legacyCalls != 0 || !strings.Contains(w.Body.String(), `"status":"PARTIAL"`) {
		t.Fatalf("admin->grpc response body=%s legacy=%d", w.Body.String(), srv.legacyCalls)
	}
}
