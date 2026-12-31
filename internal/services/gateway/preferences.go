package gateway

import (
	"github.com/gin-gonic/gin"

	"gin-kratos-gorm/internal/platform/bff"
	"gin-kratos-gorm/internal/platform/httpx"
	aiv1 "github.com/lWoHvYe/mall-ai/contracts/ai/api/gen/mall/ai/v1"
)

func (h *handlers) getAIPreferences(c *gin.Context) {
	uid, err := userID(c)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	reply, err := h.clients.AI.GetPreferences(c.Request.Context(), &aiv1.GetAIPreferencesRequest{UserId: uid})
	if err != nil {
		httpx.Error(c, bff.RemoteError(err))
		return
	}
	httpx.OK(c, reply)
}

func (h *handlers) setAIPreferences(c *gin.Context) {
	uid, err := userID(c)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	var prefs aiv1.AIPreferences
	if err := bff.BindJSON(c, &prefs); err != nil {
		httpx.Error(c, err)
		return
	}
	reply, err := h.clients.AI.SetPreferences(c.Request.Context(), &aiv1.SetAIPreferencesRequest{
		UserId: uid, Preferences: &prefs,
	})
	if err != nil {
		httpx.Error(c, bff.RemoteError(err))
		return
	}
	httpx.OK(c, reply)
}

func (h *handlers) clearAIPreferences(c *gin.Context) {
	uid, err := userID(c)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	if _, err := h.clients.AI.ClearPreferences(c.Request.Context(), &aiv1.ClearAIPreferencesRequest{UserId: uid}); err != nil {
		httpx.Error(c, bff.RemoteError(err))
		return
	}
	httpx.OK(c, gin.H{"cleared": true})
}
