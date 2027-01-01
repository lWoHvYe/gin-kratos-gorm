package admin

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/auth"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

type fakeResolveFulfillment struct {
	pb.FulfillmentServiceClient
	req *pb.ResolveReceiptDisputeRequest
	err error
}

func (f *fakeResolveFulfillment) ResolveReceiptDispute(_ context.Context, req *pb.ResolveReceiptDisputeRequest, _ ...grpc.CallOption) (*pb.ReceiptDispute, error) {
	f.req = req
	if f.err != nil {
		return nil, f.err
	}
	return &pb.ReceiptDispute{Id: req.GetDisputeId(), Status: req.GetResolution()}, nil
}

func TestResolveReceiptDisputeDerivesOperator(t *testing.T) {
	gin.SetMode(gin.TestMode)
	f := &fakeResolveFulfillment{}
	h := &handlers{clients: &Clients{Fulfillment: f}}
	body := bytes.NewBufferString(`{"resolution":"RESOLVED_UPHELD","reason":"proof invalid"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/admin/v1/receipt-disputes/42/resolve", body)
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(auth.WithClaims(req.Context(), &auth.Claims{UserID: 7}))
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "42"}}
	h.resolveReceiptDispute(c)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", w.Code, w.Body.String())
	}
	if f.req.GetOperator() != "admin:7" || f.req.GetDisputeId() != 42 {
		t.Fatalf("resolve request = %+v", f.req)
	}
}

func TestResolveReceiptDisputeErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cases := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{"invalid resolution", apperr.Invalid("resolution must be RESOLVED_UPHELD or RESOLVED_REJECTED"), http.StatusBadRequest},
		{"missing reason", apperr.Invalid("resolution reason and operator are required"), http.StatusBadRequest},
		{"already resolved", apperr.Failed("dispute is already resolved"), http.StatusUnprocessableEntity},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := &fakeResolveFulfillment{err: tc.err}
			h := &handlers{clients: &Clients{Fulfillment: f}}
			body := bytes.NewBufferString(`{"resolution":"RESOLVED_UPHELD","reason":"x"}`)
			req := httptest.NewRequest(http.MethodPost, "/api/admin/v1/receipt-disputes/42/resolve", body)
			req.Header.Set("Content-Type", "application/json")
			req = req.WithContext(auth.WithClaims(req.Context(), &auth.Claims{UserID: 7}))
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = req
			c.Params = gin.Params{{Key: "id", Value: "42"}}
			h.resolveReceiptDispute(c)
			if w.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", w.Code, tc.wantStatus, w.Body.String())
			}
		})
	}
}
