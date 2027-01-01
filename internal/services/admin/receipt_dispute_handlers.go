package admin

import (
	"fmt"
	"strconv"
	"strings"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/bff"
	"gin-kratos-gorm/internal/platform/httpx"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"github.com/gin-gonic/gin"
)

type resolveReceiptDisputeRequest struct {
	Resolution string `json:"resolution"`
	Reason     string `json:"reason"`
}

func (h *handlers) resolveReceiptDispute(c *gin.Context) {
	uid, err := adminUserID(c)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	disputeID, err := strconv.ParseInt(strings.TrimSpace(c.Param("id")), 10, 64)
	if err != nil || disputeID <= 0 {
		httpx.Error(c, apperr.Invalid("dispute id is required"))
		return
	}
	var in resolveReceiptDisputeRequest
	if err := bff.BindJSON(c, &in); err != nil {
		httpx.Error(c, err)
		return
	}
	dispute, err := h.clients.Fulfillment.ResolveReceiptDispute(c.Request.Context(), &pb.ResolveReceiptDisputeRequest{
		DisputeId:  disputeID,
		Resolution: strings.TrimSpace(in.Resolution),
		Reason:     strings.TrimSpace(in.Reason),
		// The operator is derived from the admin session, never from the body.
		Operator: fmt.Sprintf("admin:%d", uid),
	})
	if err != nil {
		httpx.Error(c, bff.RemoteError(err))
		return
	}
	httpx.OK(c, dispute)
}
