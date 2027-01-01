package gateway

import (
	"strings"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/bff"
	"gin-kratos-gorm/internal/platform/httpx"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// getOrderShortage returns the shortage cases of an order the caller owns.
// Order.GetShortageCase is keyed by order_no/group_no and does not check the
// user itself, so the gateway verifies ownership through GetOrder (the same
// path getOrder uses) before reading any case.
func (h *handlers) getOrderShortage(c *gin.Context) {
	uid, err := userID(c)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	orderNo := strings.TrimSpace(c.Param("orderNo"))
	if orderNo == "" {
		httpx.Error(c, apperr.Invalid("orderNo is required"))
		return
	}
	order, err := h.clients.Order.GetOrder(c.Request.Context(), &pb.GetOrderRequest{OrderNo: orderNo, UserId: uid})
	if err != nil {
		httpx.Error(c, bff.RemoteError(err))
		return
	}
	groups := order.GetFulfillmentGroups()
	if len(groups) == 0 {
		// Historical single-group orders have no fulfillment_groups rows; Order
		// resolves the empty group_no to the default group.
		groups = []*pb.OrderFulfillmentGroup{{}}
	}
	cases := make([]any, 0, len(groups))
	for _, group := range groups {
		reply, err := h.clients.Order.GetShortageCase(c.Request.Context(), &pb.GetShortageCaseRequest{
			OrderNo: orderNo, GroupNo: group.GetGroupNo(),
		})
		if err != nil {
			// Most groups have no shortage case; only surface real failures.
			if shortageCaseNotFound(err) {
				continue
			}
			httpx.Error(c, bff.RemoteError(err))
			return
		}
		cases = append(cases, httpx.ProtoToMap(reply))
	}
	httpx.OK(c, gin.H{"cases": cases})
}

type shortageResolutionRequest struct {
	Resolution string `json:"resolution"`
}

// chooseShortageResolution records the caller's WAIT/REFUND choice. The
// downstream RPC owns the state machine and the user check; the gateway passes
// the authenticated user id, never a client-supplied one.
func (h *handlers) chooseShortageResolution(c *gin.Context) {
	uid, err := userID(c)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	orderNo := strings.TrimSpace(c.Param("orderNo"))
	groupNo := strings.TrimSpace(c.Param("groupNo"))
	if orderNo == "" || groupNo == "" {
		httpx.Error(c, apperr.Invalid("orderNo and groupNo are required"))
		return
	}
	var in shortageResolutionRequest
	if err := bff.BindJSON(c, &in); err != nil {
		httpx.Error(c, err)
		return
	}
	reply, err := h.clients.Order.ChooseShortageResolution(c.Request.Context(), &pb.ChooseShortageResolutionRequest{
		OrderNo: orderNo, GroupNo: groupNo, Resolution: in.Resolution, UserId: uid,
	})
	if err != nil {
		httpx.Error(c, bff.RemoteError(err))
		return
	}
	httpx.OK(c, reply)
}

func shortageCaseNotFound(err error) bool {
	if status.Code(err) == codes.NotFound {
		return true
	}
	return apperr.IsCode(err, apperr.CodeNotFound)
}
