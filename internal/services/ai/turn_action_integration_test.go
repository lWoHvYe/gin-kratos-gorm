package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/gen/mall/v1"

	"github.com/cloudwego/eino/schema"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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
		t.Fatalf("cross-user Get err = %v, want NotFound", err)
	}
	if _, err := svc.CompleteCartDraft(ctx, &pb.CompleteCartDraftRequest{UserId: uid + 1, DraftId: draft.DraftID}); !apperr.IsCode(err, apperr.CodeNotFound) {
		t.Fatalf("cross-user Complete err = %v, want NotFound", err)
	}
	if exists, _ := cache.Exists(ctx, "ai:cart:done:"+draft.DraftID).Result(); exists != 0 {
		t.Fatal("cross-user Complete wrote the done key")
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
		t.Fatalf("unfinished-turn Get err = %v, want NotFound", err)
	}
	if _, err := svc.CompleteCartDraft(ctx, &pb.CompleteCartDraftRequest{UserId: uid, DraftId: noDoneID}); !apperr.IsCode(err, apperr.CodeNotFound) {
		t.Fatalf("unfinished-turn Complete err = %v, want NotFound", err)
	}
	if exists, _ := cache.Exists(ctx, "ai:cart:done:"+noDoneID).Result(); exists != 0 {
		t.Fatal("unfinished-turn Complete wrote the done key")
	}
	unboundID := fmt.Sprintf("unbound-%d", time.Now().UnixNano())
	unboundRaw, _ := json.Marshal(storedCartDraft{UserID: uid, Draft: json.RawMessage(`{"type":"cart_draft"}`)})
	_ = cache.Set(ctx, "ai:cart:draft:"+unboundID, unboundRaw, cartDraftTTL).Err()
	if _, err := svc.GetCartDraft(ctx, &pb.GetCartDraftRequest{UserId: uid, DraftId: unboundID}); !apperr.IsCode(err, apperr.CodeNotFound) {
		t.Fatalf("unbound Get err = %v, want NotFound", err)
	}
	if _, err := svc.CompleteCartDraft(ctx, &pb.CompleteCartDraftRequest{UserId: uid, DraftId: unboundID}); !apperr.IsCode(err, apperr.CodeNotFound) {
		t.Fatalf("unbound Complete err = %v, want NotFound", err)
	}
	if exists, _ := cache.Exists(ctx, "ai:cart:done:"+unboundID).Result(); exists != 0 {
		t.Fatal("unbound Complete wrote the done key")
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
	cpBefore, _ := cache.Keys(ctx, "ai:hitl:cp:*").Result()
	doneRaw, err := cache.Get(ctx, turnDoneKey(uid, turnID)).Bytes()
	if err != nil {
		t.Fatalf("capture turn done: %v", err)
	}
	if err := cache.Del(ctx, turnDoneKey(uid, turnID)).Err(); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.StartCampaignDraft(ctx, &pb.StartCampaignDraftRequest{UserId: uid, TurnId: turnID, ActionId: actionID}); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("missing-done Start err = %v, want Conflict", err)
	}
	if err := cache.Set(ctx, turnDoneKey(uid, turnID), doneRaw, time.Minute).Err(); err != nil {
		t.Fatal(err)
	}
	var doneMarker turnDoneMarker
	if err := json.Unmarshal(doneRaw, &doneMarker); err != nil {
		t.Fatal(err)
	}
	doneMarker.Admin = false
	notAdminRaw, _ := json.Marshal(doneMarker)
	if err := cache.Set(ctx, turnDoneKey(uid, turnID), notAdminRaw, time.Minute).Err(); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.StartCampaignDraft(ctx, &pb.StartCampaignDraftRequest{UserId: uid, TurnId: turnID, ActionId: actionID}); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("non-admin turn Start err = %v, want Conflict", err)
	}
	if err := cache.Set(ctx, turnDoneKey(uid, turnID), doneRaw, time.Minute).Err(); err != nil {
		t.Fatal(err)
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
	if after, _ := cache.Keys(ctx, "ai:hitl:cp:*").Result(); len(after) != len(cpBefore) {
		t.Fatalf("negative Start calls created a checkpoint: before=%d after=%d", len(cpBefore), len(after))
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
	if err := cache.Del(ctx, turnDoneKey(uid, turnID), turnActionKey(actionID)).Err(); err != nil {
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
		t.Fatalf("old unbound checkpoint Check err = %v, want Conflict", err)
	}
	if _, err := svc.ResumeCampaignDraft(ctx, req); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("old unbound checkpoint Resume err = %v, want Conflict", err)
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

func TestTurnMultipleRealCartActionsFailWholeTurn(t *testing.T) {
	svc, cache := newRedisTurnTestService(t)
	ctx := context.Background()
	uid := int64(922004)
	session := fmt.Sprintf("two-cart-actions-%d", time.Now().UnixNano())
	svc.drafts = NewCartDraftWriter(cache)
	catalog := &stubCatalog{sku: &pb.Sku{Id: 9, SpuId: 7, PriceCent: 29900, Status: "ENABLED"}}
	tl, err := newDraftCartTool(catalog, stubInventory{available: 6}, svc.drafts)
	if err != nil {
		t.Fatal(err)
	}
	var draftIDs []string
	svc.agent = singleToolAgent{toolName: "draft_cart", final: "请确认", run: func(ctx context.Context) (string, error) {
		var last string
		for i := 0; i < 2; i++ {
			out, err := runTool(t, tl, ctx, `{"items":[{"sku_id":9,"quantity":1}]}`)
			if err != nil {
				return "", err
			}
			var d struct {
				DraftID string `json:"draft_id"`
			}
			if err := json.Unmarshal([]byte(out), &d); err != nil || d.DraftID == "" {
				t.Fatalf("parse draft output: %v %q", err, out)
			}
			draftIDs = append(draftIDs, d.DraftID)
			last = out
		}
		return last, nil
	}}
	stream := &fakeChatStream{ctx: ctx}
	if err := svc.Chat(&pb.AIChatRequest{UserId: uid, SessionId: session, Message: "two drafts"}, stream); err != nil {
		t.Fatalf("Chat: %v", err)
	}
	turnID := ""
	for _, ev := range stream.events {
		if ev.GetTurnId() != "" {
			turnID = ev.GetTurnId()
		}
		if ev.GetType() == "draft" || ev.GetType() == "done" {
			t.Fatalf("double-action turn exposed a draft/done event: %+v", stream.events)
		}
	}
	if turnID == "" || len(draftIDs) != 2 {
		t.Fatalf("turn=%q draftIDs=%v", turnID, draftIDs)
	}
	if sessions := svc.sessions.(*fakeSessions); len(sessions.appended) != 0 {
		t.Fatalf("double-action turn appended history: %+v", sessions.appended)
	}
	if _, ok, err := svc.turns.Done(ctx, uid, turnID); err != nil || ok {
		t.Fatalf("double-action turn has done marker: ok=%v err=%v", ok, err)
	}
	for _, id := range draftIDs {
		if _, err := svc.GetCartDraft(ctx, &pb.GetCartDraftRequest{UserId: uid, DraftId: id}); !apperr.IsCode(err, apperr.CodeNotFound) {
			t.Fatalf("double-action draft %s Get err = %v, want NotFound", id, err)
		}
		if _, err := svc.CompleteCartDraft(ctx, &pb.CompleteCartDraftRequest{UserId: uid, DraftId: id}); !apperr.IsCode(err, apperr.CodeNotFound) {
			t.Fatalf("double-action draft %s Complete err = %v, want NotFound", id, err)
		}
		if exists, _ := cache.Exists(ctx, "ai:cart:done:"+id).Result(); exists != 0 {
			t.Fatalf("double-action draft %s wrote done key", id)
		}
	}
}

func TestTurnMultipleRealCampaignActionsFailWholeTurn(t *testing.T) {
	svc, _ := newRedisTurnTestService(t)
	ctx := context.Background()
	uid := int64(922005)
	session := fmt.Sprintf("two-campaign-actions-%d", time.Now().UnixNano())
	store := newMemoryTurnActionStore()
	svc.actions = store
	tl, err := newCampaignDraftTool()
	if err != nil {
		t.Fatal(err)
	}
	svc.adminAgent = singleToolAgent{toolName: "draft_campaign", final: "请确认", run: func(ctx context.Context) (string, error) {
		var last string
		for i := 0; i < 2; i++ {
			out, err := runTool(t, tl, ctx, `{"name":"双草案","type":"THRESHOLD","threshold_cent":30000,"discount_cent":3000,"days":7}`)
			if err != nil {
				return "", err
			}
			last = out
		}
		return last, nil
	}}
	stream := &fakeChatStream{ctx: ctx}
	if err := svc.Chat(&pb.AIChatRequest{UserId: uid, SessionId: session, Message: "two drafts", Admin: true}, stream); err != nil {
		t.Fatalf("admin Chat: %v", err)
	}
	turnID := ""
	for _, ev := range stream.events {
		if ev.GetTurnId() != "" {
			turnID = ev.GetTurnId()
		}
		if ev.GetType() == "draft" || ev.GetType() == "done" {
			t.Fatalf("double-action turn exposed a draft/done event: %+v", stream.events)
		}
	}
	if turnID == "" {
		t.Fatal("double-action turn has no turn id")
	}
	if sessions := svc.sessions.(*fakeSessions); len(sessions.appended) != 0 {
		t.Fatalf("double-action turn appended history: %+v", sessions.appended)
	}
	if _, ok, err := svc.turns.Done(ctx, uid, turnID); err != nil || ok {
		t.Fatalf("double-action turn has done marker: ok=%v err=%v", ok, err)
	}
	store.mu.Lock()
	var actionIDs []string
	for id, rec := range store.recs {
		if rec.TurnID == turnID {
			actionIDs = append(actionIDs, id)
		}
	}
	store.mu.Unlock()
	if len(actionIDs) != 2 {
		t.Fatalf("double-action store records = %d, want 2", len(actionIDs))
	}
	for _, id := range actionIDs {
		if _, err := svc.StartCampaignDraft(ctx, &pb.StartCampaignDraftRequest{UserId: uid, TurnId: turnID, ActionId: id}); !apperr.IsCode(err, apperr.CodeConflict) {
			t.Fatalf("double-action action %s Start err = %v, want Conflict", id, err)
		}
	}
}

type actionSaveFailStore struct{ turnActionStore }

func (actionSaveFailStore) Save(context.Context, string, turnActionRecord) error {
	return errors.New("redis action save failed")
}

type actionLoadFailStore struct{ turnActionStore }

func (actionLoadFailStore) Load(context.Context, string) (turnActionRecord, bool, error) {
	return turnActionRecord{}, false, errors.New("redis action load failed")
}

type actionClaimFailStore struct{ turnActionStore }

func (actionClaimFailStore) Claim(context.Context, string) (bool, error) {
	return false, errors.New("redis action claim failed")
}

func TestTurnActionSaveFailureFailsClosedBeforeHistory(t *testing.T) {
	svc, _ := newRedisTurnTestService(t)
	ctx := context.Background()
	sessions := svc.sessions.(*fakeSessions)
	svc.actions = actionSaveFailStore{svc.actions}
	tl, err := newCampaignDraftTool()
	if err != nil {
		t.Fatal(err)
	}
	svc.adminAgent = singleToolAgent{toolName: "draft_campaign", final: "请确认", run: func(ctx context.Context) (string, error) {
		return runTool(t, tl, ctx, `{"name":"save-fail","type":"THRESHOLD","threshold_cent":30000,"discount_cent":3000,"days":7}`)
	}}
	stream := &fakeChatStream{ctx: ctx}
	err = svc.Chat(&pb.AIChatRequest{UserId: 922006, SessionId: "action-save-fail", Message: "draft", Admin: true}, stream)
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("action save failure code = %v, want Unavailable", status.Code(err))
	}
	if len(sessions.appended) != 0 {
		t.Fatalf("action save failure appended history: %+v", sessions.appended)
	}
	for _, ev := range stream.events {
		if ev.GetType() == "draft" || ev.GetType() == "done" {
			t.Fatalf("action save failure exposed draft/done: %+v", ev)
		}
	}
}

func TestStartActionLoadClaimAndDoneFailuresFailClosed(t *testing.T) {
	svc, cache := newRedisTurnTestService(t)
	ctx := context.Background()
	uid := int64(922007)
	store := svc.actions
	tl, err := newCampaignDraftTool()
	if err != nil {
		t.Fatal(err)
	}
	svc.adminAgent = singleToolAgent{toolName: "draft_campaign", final: "请确认", run: func(ctx context.Context) (string, error) {
		return runTool(t, tl, ctx, `{"name":"failure-inject","type":"THRESHOLD","threshold_cent":30000,"discount_cent":3000,"days":7}`)
	}}
	stream := &fakeChatStream{ctx: ctx}
	if err := svc.Chat(&pb.AIChatRequest{UserId: uid, SessionId: "start-faults", Message: "draft", Admin: true}, stream); err != nil {
		t.Fatal(err)
	}
	action := findDraftEvent(t, stream.events)
	turnID, actionID := action.GetTurnId(), action.GetActionId()
	cpBefore, _ := cache.Keys(ctx, "ai:hitl:cp:*").Result()
	svc.actions = actionLoadFailStore{store}
	if _, err := svc.StartCampaignDraft(ctx, &pb.StartCampaignDraftRequest{UserId: uid, TurnId: turnID, ActionId: actionID}); !apperr.IsCode(err, apperr.CodeUnavailable) {
		t.Fatalf("action load failure err = %v, want Unavailable", err)
	}
	svc.actions = actionClaimFailStore{store}
	if _, err := svc.StartCampaignDraft(ctx, &pb.StartCampaignDraftRequest{UserId: uid, TurnId: turnID, ActionId: actionID}); !apperr.IsCode(err, apperr.CodeUnavailable) {
		t.Fatalf("action claim failure err = %v, want Unavailable", err)
	}
	svc.actions = store
	realTurns := svc.turns
	svc.turns = doneFailTurnStore{realTurns}
	if _, err := svc.StartCampaignDraft(ctx, &pb.StartCampaignDraftRequest{UserId: uid, TurnId: turnID, ActionId: actionID}); !apperr.IsCode(err, apperr.CodeUnavailable) {
		t.Fatalf("start done read failure err = %v, want Unavailable", err)
	}
	if after, _ := cache.Keys(ctx, "ai:hitl:cp:*").Result(); len(after) != len(cpBefore) {
		t.Fatalf("failed Start storage branches created a checkpoint: before=%d after=%d", len(cpBefore), len(after))
	}
	svc.turns = realTurns
	if _, err := svc.StartCampaignDraft(ctx, &pb.StartCampaignDraftRequest{UserId: uid, TurnId: turnID, ActionId: actionID}); err != nil {
		t.Fatalf("Start after transient load/claim/done failures: %v", err)
	}
}

type acquireFailTurnStore struct{ turnStore }

func (acquireFailTurnStore) Acquire(context.Context, int64, string, string, time.Duration) (bool, error) {
	return false, errors.New("redis acquire failed")
}

func TestTurnAcquireFailureFailsBeforeAgent(t *testing.T) {
	blocker := newBlockingTurnAgent()
	svc := newTestService(t, blocker, &fakeSessions{}, fakeLimiter{allowed: true})
	svc.turns = acquireFailTurnStore{svc.turns}
	stream := &fakeChatStream{ctx: context.Background()}
	err := svc.Chat(&pb.AIChatRequest{UserId: 922008, SessionId: "acquire-fail", Message: "hi"}, stream)
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("acquire failure code = %v, want Unavailable", status.Code(err))
	}
	if blocker.calls.Load() != 0 || len(stream.events) != 0 {
		t.Fatalf("acquire failure called agent or emitted events: calls=%d events=%+v", blocker.calls.Load(), stream.events)
	}
}
