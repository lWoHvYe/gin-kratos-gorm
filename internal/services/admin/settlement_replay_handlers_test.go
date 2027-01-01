package admin

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"gin-kratos-gorm/internal/platform/auth"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

type fakeSettlementPayment struct {
	pb.PaymentServiceClient
	getReq    *pb.GetSettlementTaskRequest
	replayReq *pb.ReplaySettlementTaskRequest
	err       error
}

func (f *fakeSettlementPayment) GetSettlementTask(_ context.Context, req *pb.GetSettlementTaskRequest, _ ...grpc.CallOption) (*pb.SettlementTask, error) {
	f.getReq = req
	if f.err != nil {
		return nil, f.err
	}
	return &pb.SettlementTask{PaymentNo: req.GetPaymentNo(), State: "FAILED_PERMANENT", Version: 3}, nil
}

func (f *fakeSettlementPayment) ReplaySettlementTask(_ context.Context, req *pb.ReplaySettlementTaskRequest, _ ...grpc.CallOption) (*pb.SettlementTask, error) {
	f.replayReq = req
	if f.err != nil {
		return nil, f.err
	}
	return &pb.SettlementTask{PaymentNo: req.GetPaymentNo(), State: "PENDING", Version: 4}, nil
}

func settlementReplayContext(method, path string, body []byte) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(auth.WithClaims(req.Context(), &auth.Claims{UserID: 7, Roles: []string{"admin"}}))
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Params = gin.Params{{Key: "paymentNo", Value: "PAY-1"}}
	return c, w
}

func TestSettlementReplayDerivesOperator(t *testing.T) {
	f := &fakeSettlementPayment{}
	h := &handlers{clients: &Clients{Payment: f}}
	c, w := settlementReplayContext(http.MethodPost, "/api/admin/v1/payments/settlement-tasks/PAY-1/replay",
		[]byte(`{"expected_version":3,"reason":"carrier retry","ticket":"OPS-1"}`))
	h.replaySettlementTask(c)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", w.Code, w.Body.String())
	}
	if f.replayReq.GetOperator() != "admin:7" || f.replayReq.GetExpectedVersion() != 3 || f.replayReq.GetTicket() != "OPS-1" {
		t.Fatalf("replay req = %+v", f.replayReq)
	}
}

func TestSettlementTaskGetAndValidation(t *testing.T) {
	f := &fakeSettlementPayment{}
	h := &handlers{clients: &Clients{Payment: f}}
	c, w := settlementReplayContext(http.MethodGet, "/api/admin/v1/payments/settlement-tasks/PAY-1", nil)
	h.getSettlementTask(c)
	if w.Code != http.StatusOK || f.getReq.GetPaymentNo() != "PAY-1" {
		t.Fatalf("get status=%d req=%+v", w.Code, f.getReq)
	}

	c, w = settlementReplayContext(http.MethodPost, "/api/admin/v1/payments/settlement-tasks/PAY-1/replay",
		[]byte(`{"expected_version":0,"reason":"x","ticket":"T"}`))
	h.replaySettlementTask(c)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("bad version status = %d", w.Code)
	}
}
