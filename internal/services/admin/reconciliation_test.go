package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

type fakeReconciliationOrder struct {
	pb.OrderServiceClient
	runs  []*pb.ReconciliationRun
	diffs []*pb.ReconciliationDiff
	err   error
}

func (f *fakeReconciliationOrder) GetReconciliation(context.Context, *pb.ReconciliationRequest, ...grpc.CallOption) (*pb.ReconciliationReply, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &pb.ReconciliationReply{Runs: f.runs, Diffs: f.diffs}, nil
}

type fakeReconciliationPayment struct {
	pb.PaymentServiceClient
	runs  []*pb.ReconciliationRun
	diffs []*pb.ReconciliationDiff
	err   error
}

func (f *fakeReconciliationPayment) GetReconciliation(context.Context, *pb.ReconciliationRequest, ...grpc.CallOption) (*pb.ReconciliationReply, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &pb.ReconciliationReply{Runs: f.runs, Diffs: f.diffs}, nil
}

func TestGetReconciliationAggregatesOrderAndPayment(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := &handlers{clients: &Clients{
		Order: &fakeReconciliationOrder{
			runs: []*pb.ReconciliationRun{{Service: "order", RunDate: "2026-12-05", Checked: 8, Diffs: 1}},
			diffs: []*pb.ReconciliationDiff{{
				RunDate: "2026-12-05", Equation: "1_order_pay", OrderNo: "ORD-1",
				ExpectedCent: 1000, ActualCent: 900, DiffCent: -100,
			}},
		},
		Payment: &fakeReconciliationPayment{
			runs: []*pb.ReconciliationRun{{Service: "payment", RunDate: "2026-12-05", Checked: 7, Diffs: 1}},
			diffs: []*pb.ReconciliationDiff{{
				RunDate: "2026-12-05", Equation: "2_intent_over_refund", OrderNo: "ORD-2",
				ExpectedCent: 0, ActualCent: 100, DiffCent: 100,
			}},
		},
	}}
	req := httptest.NewRequest(http.MethodGet, "/api/admin/v1/reconciliation/2026-12-05", nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Params = gin.Params{{Key: "date", Value: "2026-12-05"}}
	h.getReconciliation(c)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", w.Code, w.Body.String())
	}
	var reply struct {
		RunDate string `json:"run_date"`
		Runs    []struct {
			Service string `json:"service"`
		} `json:"runs"`
		Diffs []struct {
			Service  string `json:"service"`
			Equation string `json:"equation"`
			OrderNo  string `json:"order_no"`
		} `json:"diffs"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &reply); err != nil {
		t.Fatal(err)
	}
	if reply.RunDate != "2026-12-05" || len(reply.Runs) != 2 || len(reply.Diffs) != 2 {
		t.Fatalf("reply = %+v", reply)
	}
	if reply.Runs[0].Service != "order" || reply.Runs[1].Service != "payment" {
		t.Fatalf("runs = %+v", reply.Runs)
	}
	if reply.Diffs[0].Service != "order" || reply.Diffs[0].Equation != "1_order_pay" || reply.Diffs[0].OrderNo != "ORD-1" {
		t.Fatalf("diffs = %+v", reply.Diffs)
	}
	if reply.Diffs[1].Service != "payment" || reply.Diffs[1].Equation != "2_intent_over_refund" {
		t.Fatalf("diffs = %+v", reply.Diffs)
	}
}
