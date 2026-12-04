package order

import (
	"context"
	"testing"

	"gin-kratos-gorm/internal/platform/metrics"

	"github.com/prometheus/client_golang/prometheus"
)

func TestRefreshRefundCaseMetrics(t *testing.T) {
	db := refundCaseTestDB(t)
	svc := &Service{db: db}
	ctx := context.Background()
	c := &RefundCase{CaseID: "MET", Kind: refundKindAfterSale, OrderNo: "O", Source: "aftersale", AmountCent: 10}
	if _, err := svc.SubmitRefundCase(ctx, c, []RefundItem{{ItemID: "MI", RefundID: "MR", AmountCent: 10}}, []RefundAllocation{{PaymentNo: "P", AmountCent: 10}}); err != nil {
		t.Fatal(err)
	}
	refreshRefundCaseMetrics(ctx, db)
	families, err := prometheus.DefaultGatherer.Gather()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, mf := range families {
		if mf.GetName() != "mall_refund_case_backlog" {
			continue
		}
		for _, m := range mf.GetMetric() {
			for _, l := range m.GetLabel() {
				if l.GetName() == "state" && l.GetValue() == refundCaseRequested && m.GetGauge().GetValue() > 0 {
					found = true
				}
			}
		}
	}
	if !found {
		t.Fatalf("requested backlog metric not set: %v", metrics.RefundCaseBacklog)
	}
}
