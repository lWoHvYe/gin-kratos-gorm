package admin

import (
	"fmt"
	"strings"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/bff"
	"gin-kratos-gorm/internal/platform/httpx"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"github.com/gin-gonic/gin"
)

func (h *handlers) getSettlementTask(c *gin.Context) {
	paymentNo := strings.TrimSpace(c.Param("paymentNo"))
	if paymentNo == "" {
		httpx.Error(c, apperr.Invalid("paymentNo is required"))
		return
	}
	task, err := h.clients.Payment.GetSettlementTask(c.Request.Context(), &pb.GetSettlementTaskRequest{PaymentNo: paymentNo})
	if err != nil {
		httpx.Error(c, bff.RemoteError(err))
		return
	}
	httpx.OK(c, task)
}

type replaySettlementTaskRequest struct {
	ExpectedVersion int64  `json:"expected_version"`
	Reason          string `json:"reason"`
	Ticket          string `json:"ticket"`
}

func (h *handlers) replaySettlementTask(c *gin.Context) {
	uid, err := adminUserID(c)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	paymentNo := strings.TrimSpace(c.Param("paymentNo"))
	if paymentNo == "" {
		httpx.Error(c, apperr.Invalid("paymentNo is required"))
		return
	}
	var in replaySettlementTaskRequest
	if err := bff.BindJSON(c, &in); err != nil {
		httpx.Error(c, err)
		return
	}
	if in.ExpectedVersion <= 0 {
		httpx.Error(c, apperr.Invalid("expected_version must be positive"))
		return
	}
	task, err := h.clients.Payment.ReplaySettlementTask(c.Request.Context(), &pb.ReplaySettlementTaskRequest{
		PaymentNo: paymentNo, ExpectedVersion: in.ExpectedVersion,
		Operator: fmt.Sprintf("admin:%d", uid), Reason: strings.TrimSpace(in.Reason), Ticket: strings.TrimSpace(in.Ticket),
		RequestId: httpx.RequestIDFrom(c),
	})
	if err != nil {
		httpx.Error(c, bff.RemoteError(err))
		return
	}
	httpx.OK(c, task)
}
