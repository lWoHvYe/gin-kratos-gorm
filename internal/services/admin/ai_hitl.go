package admin

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/auth"
	"gin-kratos-gorm/internal/platform/bff"
	"gin-kratos-gorm/internal/platform/httpx"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
	aiv1 "github.com/lWoHvYe/mall-ai/contracts/ai/api/gen/mall/ai/v1"
)

// aiHitlTimeout is the per-call budget for admin HITL unary RPCs on the AI
// client. The engine-wide 15s requestTimeout is too short for model-driven
// review; the server allows 120s (AI_GRPC_REQUEST_TIMEOUT) and claim-before-
// create makes an aborted call consume its action. Detaching from the global
// deadline via WithoutCancel mirrors the 120s Chat stream path (SPEC-0022 §3;
// bug bff-ai-timeout, mall-ai brief 0045-hitl-v2/cross-repo/bff-ai-timeout.md).
const aiHitlTimeout = 30 * time.Second

// hitlContext returns a detached context (values kept, short engine deadline
// dropped) with the AI HITL budget. Callers must always cancel.
func hitlContext(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(c.Request.Context()), aiHitlTimeout)
}

func adminUserID(c *gin.Context) (int64, error) {
	claims, ok := auth.FromContext(c.Request.Context())
	if !ok || claims.UserID == 0 {
		return 0, apperr.Unauthenticated("authentication is required")
	}
	return int64(claims.UserID), nil
}

func (h *handlers) startCampaignDraft(c *gin.Context) {
	if h.clients.AI == nil {
		httpx.Error(c, apperr.Unavailable("ai assistant is not configured", nil))
		return
	}
	uid, err := adminUserID(c)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	var in aiv1.StartCampaignDraftRequest
	if err := bff.BindJSON(c, &in); err != nil {
		httpx.Error(c, err)
		return
	}
	in.UserId = uid
	ctx, cancel := hitlContext(c)
	defer cancel()
	reply, err := h.clients.AI.StartCampaignDraft(ctx, &in)
	if err != nil {
		httpx.Error(c, bff.RemoteError(err))
		return
	}
	httpx.OK(c, gin.H{"checkpoint_id": reply.GetCheckpointId(), "draft_json": reply.GetDraftJson()})
}

// confirmCampaignDraft closes the ADK checkpoint first, then saves through the
// existing DRAFT campaign/rule path. The model never writes to the database.
func (h *handlers) confirmCampaignDraft(c *gin.Context) {
	if h.clients.AI == nil {
		httpx.Error(c, apperr.Unavailable("ai assistant is not configured", nil))
		return
	}
	uid, err := adminUserID(c)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	checkpoint := c.Param("checkpoint")
	var in struct {
		Campaign *pb.Campaign      `json:"campaign"`
		Rule     *pb.PromotionRule `json:"rule"`
		Confirm  bool              `json:"confirm"`
	}
	if err := bff.BindJSON(c, &in); err != nil {
		httpx.Error(c, err)
		return
	}
	if !in.Confirm {
		httpx.Error(c, apperr.Invalid("confirm=true is required to save a draft"))
		return
	}
	campaignDraft, ruleDraft := aiDraftPayload(in.Campaign, in.Rule)
	checkCtx, checkCancel := hitlContext(c)
	_, err = h.clients.AI.CheckCampaignDraft(checkCtx, &aiv1.ResumeCampaignDraftRequest{
		UserId: uid, CheckpointId: checkpoint,
		CampaignCode: in.Campaign.GetCode(), RuleCode: in.Rule.GetCode(),
		Campaign: campaignDraft, Rule: ruleDraft,
	})
	checkCancel()
	if err != nil {
		httpx.Error(c, bff.RemoteError(err))
		return
	}
	// The business save joins the same detached budget: after Check consumed
	// part of the window, inheriting the engine's 15s here would fail the
	// already-approved write for time reasons and burn the checkpoint via the
	// fallback abort (CODE-REVIEW bff-ai-timeout residual).
	saveCtx, saveCancel := hitlContext(c)
	created, saved, err := h.saveDraft(saveCtx, in.Campaign, in.Rule)
	saveCancel()
	if err != nil {
		abortCtx, abortCancel := hitlContext(c)
		_, _ = h.clients.AI.AbortCampaignDraft(abortCtx, &aiv1.AbortCampaignDraftRequest{
			UserId: uid, CheckpointId: checkpoint, Reason: "draft save failed",
		})
		abortCancel()
		httpx.Error(c, bff.RemoteError(err))
		return
	}
	closed := true
	resumeCtx, resumeCancel := hitlContext(c)
	_, err = h.clients.AI.ResumeCampaignDraft(resumeCtx, &aiv1.ResumeCampaignDraftRequest{
		UserId: uid, CheckpointId: checkpoint,
		CampaignCode: in.Campaign.GetCode(), RuleCode: in.Rule.GetCode(),
		Campaign: campaignDraft, Rule: ruleDraft,
	})
	resumeCancel()
	if err != nil {
		// The business write is committed; do not hide it. The checkpoint
		// remains open so an operator can inspect/close it separately.
		closed = false
	}
	state := "SAVED"
	if !closed {
		state = "CONFIRMING"
	}
	httpx.OK(c, map[string]any{"campaign": created, "rule": saved, "checkpoint_closed": closed, "checkpoint_state": state})
}

func (h *handlers) abortCampaignDraft(c *gin.Context) {
	if h.clients.AI == nil {
		httpx.Error(c, apperr.Unavailable("ai assistant is not configured", nil))
		return
	}
	uid, err := adminUserID(c)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	checkpoint := c.Param("checkpoint")
	ctx, cancel := hitlContext(c)
	defer cancel()
	if _, err := h.clients.AI.AbortCampaignDraft(ctx, &aiv1.AbortCampaignDraftRequest{
		UserId: uid, CheckpointId: checkpoint, Reason: c.Query("reason"),
	}); err != nil {
		httpx.Error(c, bff.RemoteError(err))
		return
	}
	httpx.OK(c, gin.H{"state": "FAILED"})
}

// aiDraftPayload maps the business Campaign/PromotionRule shown in the admin UI
// to the AI-owned reviewed-draft snapshot (Q1-B1 C-A contract, mall.ai.v1).
// The field set mirrors requestDraftHash in the AI service, so the reviewed
// draft hash binding keeps the same semantics.
func aiDraftPayload(c *pb.Campaign, r *pb.PromotionRule) (*aiv1.AICampaignDraft, *aiv1.AIPromotionRuleDraft) {
	return &aiv1.AICampaignDraft{
		Code: c.GetCode(), Name: c.GetName(), Type: c.GetType(), Status: c.GetStatus(),
		StartAtUnix: c.GetStartAtUnix(), EndAtUnix: c.GetEndAtUnix(), Priority: c.GetPriority(),
		BudgetCent: c.GetBudgetCent(), PerUserLimit: c.GetPerUserLimit(), StackMode: c.GetStackMode(),
	}, &aiv1.AIPromotionRuleDraft{
		Code: r.GetCode(), Name: r.GetName(), Type: r.GetType(), Status: r.GetStatus(),
		Priority: r.GetPriority(), Exclusive: r.GetExclusive(), StackGroup: r.GetStackGroup(),
		ScopeJson: r.GetScopeJson(), ConditionExpr: r.GetConditionExpr(), EffectJson: r.GetEffectJson(),
		MaxDiscountCent: r.GetMaxDiscountCent(), BudgetCent: r.GetBudgetCent(),
		PerUserLimit: r.GetPerUserLimit(), AllowWithCoupon: r.GetAllowWithCoupon(),
		StartAtUnix: r.GetStartAtUnix(), EndAtUnix: r.GetEndAtUnix(),
	}
}
