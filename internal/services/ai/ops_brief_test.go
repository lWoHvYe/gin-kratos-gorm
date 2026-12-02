package ai

import (
	"context"
	"strings"
	"testing"

	pb "gin-kratos-gorm/api/gen/mall/v1"
)

func TestOpsBriefAggregatesAndClampsDays(t *testing.T) {
	svc := &Service{orders: &fakeOrders{}, afterSales: &fakeAfterSales{}, inventory: fakeInventory{}}
	reply, err := svc.OpsBrief(context.Background(), &pb.OpsBriefRequest{Days: 0})
	if err != nil {
		t.Fatal(err)
	}
	if reply.GetTotalOrders() != 4 || reply.GetPaidOrders() != 3 || reply.GetPaidCent() != 12345 {
		t.Fatalf("orders = %+v", reply)
	}
	if reply.GetAfterSales() != 3 || reply.GetRefundedCent() != 500 {
		t.Fatalf("after-sales = %+v", reply)
	}
	if reply.GetLowStock() != 1 || len(reply.GetExceptionLinks()) != 1 || reply.GetExceptionLinks()[0] != "/inventory?sku_id=9" {
		t.Fatalf("low stock = %+v", reply)
	}
	if !strings.Contains(reply.GetSummary(), "过去 1 天") {
		t.Fatalf("summary = %s", reply.GetSummary())
	}
	reply, err = svc.OpsBrief(context.Background(), &pb.OpsBriefRequest{Days: 99})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reply.GetSummary(), "过去 30 天") {
		t.Fatalf("summary = %s", reply.GetSummary())
	}
}

func TestOpsFeedbackValidatesBeforeStorage(t *testing.T) {
	svc := &Service{}
	if _, err := svc.OpsFeedback(context.Background(), &pb.OpsFeedbackRequest{Rating: 2}); err == nil {
		t.Fatal("invalid rating accepted")
	}
	if _, err := svc.OpsFeedback(context.Background(), &pb.OpsFeedbackRequest{Rating: 1, Comment: strings.Repeat("x", 501)}); err == nil {
		t.Fatal("overlong comment accepted")
	}
}
