package gateway

import (
	"github.com/gin-gonic/gin"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/auth"
	"gin-kratos-gorm/internal/platform/httpx"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// requireActive revalidates status/token_version at high-risk write entry
// points, so a disabled user's already-issued access token stops working.
func (h *handlers) requireActive(c *gin.Context) { h.activeCheck(c, false) }

func (h *handlers) requireActiveStrict(c *gin.Context) { h.activeCheck(c, true) }

func (h *handlers) activeCheck(c *gin.Context, strict bool) {
	if h.clients == nil || h.clients.Identity == nil {
		httpx.Error(c, apperr.Unavailable("identity client is not configured", nil))
		c.Abort()
		return
	}
	claims, ok := auth.FromContext(c.Request.Context())
	if !ok || claims.UserID == 0 {
		httpx.Error(c, apperr.Unauthenticated("authentication is required"))
		c.Abort()
		return
	}
	if status, cached := h.active.Lookup(int64(claims.UserID), claims.TokenVersion); cached && !strict {
		if status == "ACTIVE" {
			c.Next()
			return
		}
		httpx.Error(c, apperr.Unauthenticated("account is not active"))
		c.Abort()
		return
	}
	user, err := h.clients.Identity.GetUser(c.Request.Context(), &pb.GetUserRequest{UserId: int64(claims.UserID)})
	if err != nil {
		httpx.Error(c, apperr.Unauthenticated("account is not active"))
		c.Abort()
		return
	}
	if user.GetStatus() != "ACTIVE" || user.GetTokenVersion() != claims.TokenVersion {
		httpx.Error(c, apperr.Unauthenticated("account is not active"))
		c.Abort()
		return
	}
	h.active.Set(int64(claims.UserID), claims.TokenVersion, user.GetStatus())
	c.Next()
}
