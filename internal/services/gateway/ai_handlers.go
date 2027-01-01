package gateway

import (
	"context"
	"strings"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/bff"
	"gin-kratos-gorm/internal/platform/httpx"
	aiv1 "github.com/lWoHvYe/mall-ai/contracts/ai/api/gen/mall/ai/v1"

	"github.com/gin-gonic/gin"
)

const aiStreamTimeout = 120 * time.Second

const aiChatContextMaxRef = 64

type aiChatContext struct {
	Kind string `json:"kind"`
	Ref  string `json:"ref"`
}

type aiChatRequest struct {
	SessionID string         `json:"session_id"`
	Message   string         `json:"message"`
	Context   *aiChatContext `json:"context"`
}

func (in aiChatRequest) pbContext() (*aiv1.AIChatContext, error) {
	if in.Context == nil {
		return nil, nil
	}
	kind := strings.TrimSpace(in.Context.Kind)
	ref := strings.TrimSpace(in.Context.Ref)
	if (kind != "order" && kind != "after_sale") || ref == "" || len(ref) > aiChatContextMaxRef || strings.ContainsAny(ref, "\r\n\t") {
		return nil, apperr.Invalid("invalid chat context")
	}
	for _, r := range ref {
		if r < 0x20 || r == 0x7f {
			return nil, apperr.Invalid("invalid chat context")
		}
	}
	return &aiv1.AIChatContext{Kind: kind, Ref: ref}, nil
}

// aiChat proxies the assistant's gRPC stream as SSE. user_id always comes from
// the access token; a body field cannot override it.
func (h *handlers) aiChat(c *gin.Context) {
	if !h.aiEnabled || h.clients.AI == nil {
		httpx.Error(c, unavailableAI())
		return
	}
	uid, err := userID(c)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	var in aiChatRequest
	if err := bff.BindJSON(c, &in); err != nil {
		httpx.Error(c, err)
		return
	}
	aiContext, err := in.pbContext()
	if err != nil {
		httpx.Error(c, err)
		return
	}
	// The normal BFF budget is 15s; assistant streams get their own 120s
	// context. WithoutCancel keeps trace values while dropping the short
	// deadline, and a failed Send stops the loop when the client disconnects.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), aiStreamTimeout)
	defer cancel()
	stream, err := h.clients.AI.Chat(ctx, &aiv1.AIChatRequest{
		SessionId: in.SessionID,
		Message:   in.Message,
		UserId:    uid,
		Context:   aiContext,
	})
	if err != nil {
		httpx.Error(c, bff.RemoteError(err))
		return
	}
	defer func() { _ = stream.CloseSend() }()
	bff.ProxyAIStream(c, stream,
		bff.WithService("gateway"),
		bff.WithWarn(h.log.Warn),
	)
}

func unavailableAI() error {
	return apperr.Unavailable("ai assistant is disabled", nil)
}

// aiStatus is public so the storefront can hide the assistant entry when the
// service is disabled; it exposes no provider details.
func (h *handlers) aiStatus(c *gin.Context) {
	httpx.OK(c, gin.H{"enabled": h.aiEnabled && h.clients.AI != nil})
}

type aiFeedbackRequest struct {
	SessionID string `json:"session_id"`
	Rating    int32  `json:"rating"`
	Comment   string `json:"comment"`
}

func (h *handlers) aiFeedback(c *gin.Context) {
	if !h.aiEnabled || h.clients.AI == nil {
		httpx.Error(c, unavailableAI())
		return
	}
	uid, err := userID(c)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	var in aiFeedbackRequest
	if err := bff.BindJSON(c, &in); err != nil {
		httpx.Error(c, err)
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), 5*time.Second)
	defer cancel()
	if _, err := h.clients.AI.SubmitFeedback(ctx, &aiv1.AIFeedbackRequest{
		SessionId: in.SessionID, Rating: in.Rating, Comment: in.Comment, UserId: uid,
	}); err != nil {
		httpx.Error(c, apperr.Unavailable("record assistant feedback: "+err.Error(), err))
		return
	}
	httpx.OK(c, gin.H{"status": "OK"})
}
