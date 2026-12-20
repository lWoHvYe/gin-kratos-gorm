package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
	"time"

	pb "gin-kratos-gorm/api/gen/mall/v1"
	"gin-kratos-gorm/internal/platform/apperr"

	"github.com/cloudwego/eino/schema"
)

type singleToolAgent struct {
	toolName string
	run      func(context.Context) (string, error)
	final    string
}

func (a singleToolAgent) Stream(ctx context.Context, _ []*schema.Message) (*schema.StreamReader[*schema.Message], error) {
	out, err := a.run(ctx)
	if err != nil {
		return nil, err
	}
	return schema.StreamReaderFromArray([]*schema.Message{
		schema.ToolMessage(out, "", schema.WithToolName(a.toolName)),
		{Role: schema.Assistant, Content: a.final},
	}), nil
}

func findDraftEvent(t *testing.T, events []*pb.AIChatEvent) *pb.AIChatEvent {
	t.Helper()
	var found *pb.AIChatEvent
	for _, ev := range events {
		if ev.GetType() == "draft" {
			if found != nil {
				t.Fatalf("multiple draft events: %+v", events)
			}
			found = ev
		}
	}
	if found == nil {
		t.Fatalf("no draft event: %+v", events)
	}
	return found
}

func TestCartDraftRequiresSuccessfulTurnAndAllowsPriorDraftConfirmation(t *testing.T) {
	svc, cache := newRedisTurnTestService(t)
	ctx := context.Background()
	uid := int64(922001)
	session := fmt.Sprintf("cart-turn-%d", time.Now().UnixNano())
	drafts := NewCartDraftWriter(cache)
	svc.drafts = drafts
	catalog := &stubCatalog{sku: &pb.Sku{Id: 9, SpuId: 7, PriceCent: 29900, Status: "ENABLED"}}
	tl, err := newDraftCartTool(catalog, stubInventory{available: 6}, drafts)
	if err != nil {
		t.Fatal(err)
	}
	svc.agent = singleToolAgent{toolName: "draft_cart", final: "请确认", run: func(ctx context.Context) (string, error) {
		return runTool(t, tl, ctx, `{"items":[{"sku_id":9,"quantity":2}]}`)
	}}
	stream := &fakeChatStream{ctx: ctx}
	if err := svc.Chat(&pb.AIChatRequest{UserId: uid, SessionId: session, Message: "加入购物车"}, stream); err != nil {
		t.Fatalf("Chat: %v", err)
	}
	draftEvent := findDraftEvent(t, stream.events)
	if draftEvent.GetActionType() != turnActionCartDraft || draftEvent.GetActionId() == "" || draftEvent.GetTurnId() == "" {
		t.Fatalf("draft event missing action identity: %+v", draftEvent)
	}
	var draft struct {
		DraftID string `json:"draft_id"`
	}
	if err := json.Unmarshal([]byte(draftEvent.GetDraftJson()), &draft); err != nil || draft.DraftID == "" {
		t.Fatalf("decode draft event: %q err=%v", draftEvent.GetDraftJson(), err)
	}
	if draft.DraftID != draftEvent.GetActionId() {
		t.Fatalf("cart action id = %q, draft id = %q", draftEvent.GetActionId(), draft.DraftID)
	}
	if _, err := svc.GetCartDraft(ctx, &pb.GetCartDraftRequest{UserId: uid, DraftId: draft.DraftID}); err != nil {
		t.Fatalf("GetCartDraft after successful turn: %v", err)
	}
	if _, err := svc.GetCartDraft(ctx, &pb.GetCartDraftRequest{UserId: uid + 1, DraftId: draft.DraftID}); !apperr.IsCode(err, apperr.CodeNotFound) {
		t.Fatalf("cross-user confirm err = %v, want NotFound", err)
	}
	// A later successful turn by the same owner does not invalidate the still
	// valid draft from the earlier successful turn.
	svc.agent = fakeAgent{chunks: []*schema.Message{{Role: schema.Assistant, Content: "later"}}}
	later := &fakeChatStream{ctx: ctx}
	if err := svc.Chat(&pb.AIChatRequest{UserId: uid, SessionId: session, Message: "later"}, later); err != nil {
		t.Fatalf("later Chat: %v", err)
	}
	if _, err := svc.GetCartDraft(ctx, &pb.GetCartDraftRequest{UserId: uid, DraftId: draft.DraftID}); err != nil {
		t.Fatalf("earlier successful draft rejected after later turn: %v", err)
	}
	if _, err := svc.CompleteCartDraft(ctx, &pb.CompleteCartDraftRequest{UserId: uid, DraftId: draft.DraftID}); err != nil {
		t.Fatalf("CompleteCartDraft: %v", err)
	}
	confirmed, err := svc.GetCartDraft(ctx, &pb.GetCartDraftRequest{UserId: uid, DraftId: draft.DraftID})
	if err != nil || !confirmed.GetConfirmed() {
		t.Fatalf("confirmed draft = %+v err=%v", confirmed, err)
	}

	// A draft from a turn without a done marker and an old unbound record are
	// both not confirmable.
	noDoneID := fmt.Sprintf("no-done-%d", time.Now().UnixNano())
	noDoneRaw, _ := json.Marshal(storedCartDraft{UserID: uid, TurnID: "missing-done-turn", Draft: json.RawMessage(`{"type":"cart_draft"}`)})
	_ = cache.Set(ctx, "ai:cart:draft:"+noDoneID, noDoneRaw, cartDraftTTL).Err()
	if _, err := svc.GetCartDraft(ctx, &pb.GetCartDraftRequest{UserId: uid, DraftId: noDoneID}); !apperr.IsCode(err, apperr.CodeNotFound) {
		t.Fatalf("unfinished-turn draft err = %v, want NotFound", err)
	}
	unboundID := fmt.Sprintf("unbound-%d", time.Now().UnixNano())
	unboundRaw, _ := json.Marshal(storedCartDraft{UserID: uid, Draft: json.RawMessage(`{"type":"cart_draft"}`)})
	_ = cache.Set(ctx, "ai:cart:draft:"+unboundID, unboundRaw, cartDraftTTL).Err()
	if _, err := svc.GetCartDraft(ctx, &pb.GetCartDraftRequest{UserId: uid, DraftId: unboundID}); !apperr.IsCode(err, apperr.CodeNotFound) {
		t.Fatalf("unbound draft err = %v, want NotFound", err)
	}
}

func TestAdminCampaignActionStartRequiresSameTurnAndConsumesOnce(t *testing.T) {
	svc, cache := newRedisTurnTestService(t)
	ctx := context.Background()
	uid := int64(922002)
	session := fmt.Sprintf("admin-campaign-%d", time.Now().UnixNano())
	tl, err := newCampaignDraftTool()
	if err != nil {
		t.Fatal(err)
	}
	svc.adminAgent = singleToolAgent{toolName: "draft_campaign", final: "请确认草案", run: func(ctx context.Context) (string, error) {
		return runTool(t, tl, ctx, `{"name":"满300减30","type":"THRESHOLD","threshold_cent":30000,"discount_cent":3000,"days":7,"budget_cent":100000}`)
	}}
	stream := &fakeChatStream{ctx: ctx}
	if err := svc.Chat(&pb.AIChatRequest{UserId: uid, SessionId: session, Message: "做一个促销", Admin: true}, stream); err != nil {
		t.Fatalf("admin Chat: %v", err)
	}
	draftEvent := findDraftEvent(t, stream.events)
	if draftEvent.GetActionType() != turnActionCampaign || draftEvent.GetActionId() == "" || draftEvent.GetTurnId() == "" {
		t.Fatalf("campaign action missing identity: %+v", draftEvent)
	}
	turnID, actionID := draftEvent.GetTurnId(), draftEvent.GetActionId()
	if _, err := svc.StartCampaignDraft(ctx, &pb.StartCampaignDraftRequest{UserId: uid, Name: "ignored", Type: "THRESHOLD", ThresholdCent: 1, DiscountCent: 1}); !apperr.IsCode(err, apperr.CodeInvalidArgument) {
		t.Fatalf("legacy Start fields without action err = %v, want InvalidArgument", err)
	}
	if _, err := svc.StartCampaignDraft(ctx, &pb.StartCampaignDraftRequest{UserId: uid + 1, TurnId: turnID, ActionId: actionID}); !apperr.IsCode(err, apperr.CodeNotFound) {
		t.Fatalf("wrong-owner Start err = %v, want NotFound", err)
	}
	if _, err := svc.StartCampaignDraft(ctx, &pb.StartCampaignDraftRequest{UserId: uid, TurnId: turnID, ActionId: "missing-action"}); !apperr.IsCode(err, apperr.CodeNotFound) {
		t.Fatalf("wrong-action Start err = %v, want NotFound", err)
	}
	otherTurn := fmt.Sprintf("other-turn-%d", time.Now().UnixNano())
	if ok, err := svc.turns.Acquire(ctx, uid, "other-session", otherTurn, time.Minute); err != nil || !ok {
		t.Fatalf("acquire other turn: ok=%v err=%v", ok, err)
	}
	if ok, err := svc.turns.Commit(ctx, uid, "other-session", true, otherTurn, time.Minute); err != nil || !ok {
		t.Fatalf("commit other turn: ok=%v err=%v", ok, err)
	}
	_ = svc.turns.Release(ctx, uid, "other-session", otherTurn)
	if _, err := svc.StartCampaignDraft(ctx, &pb.StartCampaignDraftRequest{UserId: uid, TurnId: otherTurn, ActionId: actionID}); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("turn-mismatch Start err = %v, want Conflict", err)
	}

	// Two concurrent Starts must create at most one checkpoint.
	type startResult struct {
		reply *pb.CampaignDraftReply
		err   error
	}
	results := make(chan startResult, 2)
	for i := 0; i < 2; i++ {
		go func() {
			reply, err := svc.StartCampaignDraft(ctx, &pb.StartCampaignDraftRequest{UserId: uid, TurnId: turnID, ActionId: actionID})
			results <- startResult{reply: reply, err: err}
		}()
	}
	var started *pb.CampaignDraftReply
	conflicts := 0
	for i := 0; i < 2; i++ {
		r := <-results
		if r.err == nil {
			if started != nil {
				t.Fatalf("two concurrent Start calls created checkpoints")
			}
			started = r.reply
			continue
		}
		if !apperr.IsCode(r.err, apperr.CodeConflict) {
			t.Fatalf("concurrent Start error = %v, want Conflict", r.err)
		}
		conflicts++
	}
	if started == nil || conflicts != 1 {
		t.Fatalf("concurrent Start: started=%v conflicts=%d", started, conflicts)
	}
	if _, err := svc.StartCampaignDraft(ctx, &pb.StartCampaignDraftRequest{UserId: uid, TurnId: turnID, ActionId: actionID}); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("repeat Start err = %v, want Conflict", err)
	}

	// Check/Resume validate captured checkpoint metadata, not the now-expired
	// live done/action records.
	if err := cache.Del(ctx, turnDoneKey(turnID), turnActionKey(actionID)).Err(); err != nil {
		t.Fatal(err)
	}
	req := draftRequestFromOutput(t, uid, started.GetCheckpointId(), started.GetDraftJson())
	if _, err := svc.CheckCampaignDraft(ctx, req); err != nil {
		t.Fatalf("Check after deleting live turn/action state: %v", err)
	}
	if _, err := svc.ResumeCampaignDraft(ctx, req); err != nil {
		t.Fatalf("Resume after deleting live turn/action state: %v", err)
	}
}

func TestAdminCampaignOldUnboundCheckpointCanNotConfirm(t *testing.T) {
	svc, cache := newRedisTurnTestService(t)
	ctx := context.Background()
	uid := int64(922003)
	cp := fmt.Sprintf("%d-old-cp-%d", uid, time.Now().UnixNano())
	out, err := buildCampaignDraft(campaignDraftInput{Name: "legacy", Type: "THRESHOLD", ThresholdCent: 30000, DiscountCent: 3000, Days: 7})
	if err != nil {
		t.Fatal(err)
	}
	rawOut, _ := json.Marshal(out)
	req := draftRequestFromOutput(t, uid, cp, string(rawOut))
	meta, _ := json.Marshal(map[string]string{
		"campaign_code": out.Campaign.Code, "rule_code": out.Rule.Code,
		"state": "INTERRUPTED", "draft_hash": draftOutputHash(&out),
	})
	_ = cache.Set(ctx, "ai:hitl:owner:"+cp, uid, hitlTTL).Err()
	_ = cache.Set(ctx, "ai:hitl:meta:"+cp, meta, hitlTTL).Err()
	_ = cache.Set(ctx, "ai:hitl:cp:"+cp, "checkpoint", hitlTTL).Err()
	if _, err := svc.CheckCampaignDraft(ctx, req); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("old unbound checkpoint err = %v, want Conflict", err)
	}
}

func TestAIDependenciesStayReadOnly(t *testing.T) {
	check := func(name string, typ reflect.Type, want ...string) {
		t.Helper()
		got := map[string]bool{}
		for i := 0; i < typ.NumMethod(); i++ {
			got[typ.Method(i).Name] = true
		}
		if len(got) != len(want) {
			t.Fatalf("%s methods = %v, want only %v", name, got, want)
		}
		for _, name := range want {
			if !got[name] {
				t.Fatalf("%s lost read method %s (got %v)", name, name, got)
			}
		}
	}
	check("catalog", reflect.TypeOf((*catalogClient)(nil)).Elem(), "GetProduct", "GetSku", "ListProducts")
	check("order", reflect.TypeOf((*orderClient)(nil)).Elem(), "GetOrder", "GetOrderStats", "ListOrders")
	check("after-sales", reflect.TypeOf((*afterSalesClient)(nil)).Elem(), "GetAfterSale", "GetAfterSaleStats", "ListAfterSales")
	check("inventory", reflect.TypeOf((*inventoryClient)(nil)).Elem(), "GetStock", "ListLowStock")
	check("promotion", reflect.TypeOf((*promotionClient)(nil)).Elem(), "EvaluateDraft")
}
