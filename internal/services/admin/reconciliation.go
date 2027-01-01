package admin

import (
	"context"
	"strings"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/bff"
	"gin-kratos-gorm/internal/platform/httpx"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"github.com/gin-gonic/gin"
)

type reconciliationDiffView struct {
	Service      string `json:"service"`
	RunDate      string `json:"run_date"`
	Equation     string `json:"equation"`
	OrderNo      string `json:"order_no"`
	ExpectedCent int64  `json:"expected_cent"`
	ActualCent   int64  `json:"actual_cent"`
	DiffCent     int64  `json:"diff_cent"`
}

// getReconciliation aggregates the read-only Order and Payment daily
// reconciliation views (ADR-0005 §11.2). The BFF owns no persistence.
func (h *handlers) getReconciliation(c *gin.Context) {
	date := strings.TrimSpace(c.Param("date"))
	if date == "" {
		httpx.Error(c, apperr.Invalid("date is required"))
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout)
	defer cancel()

	orderReply, err := h.clients.Order.GetReconciliation(ctx, &pb.ReconciliationRequest{RunDate: date})
	if err != nil {
		httpx.Error(c, bff.RemoteError(err))
		return
	}
	paymentReply, err := h.clients.Payment.GetReconciliation(ctx, &pb.ReconciliationRequest{RunDate: date})
	if err != nil {
		httpx.Error(c, bff.RemoteError(err))
		return
	}

	runs := make([]any, 0, len(orderReply.GetRuns())+len(paymentReply.GetRuns()))
	for _, run := range append(orderReply.GetRuns(), paymentReply.GetRuns()...) {
		runs = append(runs, httpx.ProtoToMap(run))
	}
	diffs := make([]reconciliationDiffView, 0, len(orderReply.GetDiffs())+len(paymentReply.GetDiffs()))
	appendDiffs := func(service string, in []*pb.ReconciliationDiff) {
		for _, d := range in {
			diffs = append(diffs, reconciliationDiffView{
				Service: service, RunDate: d.GetRunDate(), Equation: d.GetEquation(), OrderNo: d.GetOrderNo(),
				ExpectedCent: d.GetExpectedCent(), ActualCent: d.GetActualCent(), DiffCent: d.GetDiffCent(),
			})
		}
	}
	appendDiffs("order", orderReply.GetDiffs())
	appendDiffs("payment", paymentReply.GetDiffs())

	httpx.OK(c, gin.H{"run_date": date, "runs": runs, "diffs": diffs})
}
