package admin

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
	aiv1 "github.com/lWoHvYe/mall-ai/contracts/ai/api/gen/mall/ai/v1"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

// fakeHitlAI records the state machine calls the BFF makes. It deliberately
// does not validate the draft hash; the AI service integration test covers CAS
// and binding.
type fakeHitlAI struct {
	aiv1.AIServiceClient
	state      string
	aborts     int
	checks     int
	resumes    int
	reasons    []string
	lastStart  *aiv1.StartCampaignDraftRequest
	lastCheck  *aiv1.ResumeCampaignDraftRequest
	lastResume *aiv1.ResumeCampaignDraftRequest
	// hitlDeadlines records the inbound per-call deadline of each HITL unary
	// call (bug bff-ai-timeout: must be the detached ~30s budget, never the
	// engine's 15s requestTimeout).
	hitlDeadlines []time.Time
}

func (f *fakeHitlAI) CheckCampaignDraft(ctx context.Context, in *aiv1.ResumeCampaignDraftRequest, _ ...grpc.CallOption) (*aiv1.Empty, error) {
	if dl, ok := ctx.Deadline(); ok {
		f.hitlDeadlines = append(f.hitlDeadlines, dl)
	}
	f.lastCheck = in
	f.checks++
	if f.state == "INTERRUPTED" || f.state == "FAILED" || f.state == "CONFIRMING" {
		f.state = "CONFIRMING"
	}
	return &aiv1.Empty{}, nil
}

func (f *fakeHitlAI) ResumeCampaignDraft(ctx context.Context, in *aiv1.ResumeCampaignDraftRequest, _ ...grpc.CallOption) (*aiv1.Empty, error) {
	if dl, ok := ctx.Deadline(); ok {
		f.hitlDeadlines = append(f.hitlDeadlines, dl)
	}
	f.lastResume = in
	f.resumes++
	f.state = "SAVED"
	return &aiv1.Empty{}, nil
}

func (f *fakeHitlAI) AbortCampaignDraft(ctx context.Context, in *aiv1.AbortCampaignDraftRequest, _ ...grpc.CallOption) (*aiv1.Empty, error) {
	if dl, ok := ctx.Deadline(); ok {
		f.hitlDeadlines = append(f.hitlDeadlines, dl)
	}
	f.aborts++
	f.state = "FAILED"
	f.reasons = append(f.reasons, in.GetReason())
	return &aiv1.Empty{}, nil
}

// fakePromotionClient fails the first save and then succeeds, so the BFF has to
// record FAILED and allow a retry.
type fakePromotionClient struct {
	pb.PromotionServiceClient
	calls         int
	saveDeadlines []time.Time
}

func (f *fakePromotionClient) CreateCampaignWithRule(ctx context.Context, in *pb.CreateCampaignWithRuleRequest, _ ...grpc.CallOption) (*pb.CampaignWithRule, error) {
	if dl, ok := ctx.Deadline(); ok {
		f.saveDeadlines = append(f.saveDeadlines, dl)
	}
	f.calls++
	if f.calls == 1 {
		return nil, status.Error(codes.Unavailable, "promotion write failed")
	}
	return &pb.CampaignWithRule{Campaign: in.GetCampaign(), Rule: in.GetRule()}, nil
}

func TestConfirmCampaignDraftAbortsWhenSaveFailsAndRetries(t *testing.T) {
	gin.SetMode(gin.TestMode)
	manager := testManager(t)
	ai := &fakeHitlAI{state: "CONFIRMING"}
	promo := &fakePromotionClient{}
	engine := NewEngine(nil, manager, &Clients{AI: ai, Promotion: promo, Identity: &fakeIdentity{user: &pb.User{Id: 1, Status: "ACTIVE", TokenVersion: 0}}}, true)
	token, _, err := manager.Generate(1, []string{"admin"})
	if err != nil {
		t.Fatal(err)
	}
	body := `{"confirm":true,"campaign":{"code":"C-HITL","name":"活动","type":"THRESHOLD","status":"DRAFT"},"rule":{"code":"R-HITL","name":"规则","type":"THRESHOLD","status":"DRAFT"}}`
	post := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/admin/v1/ai/campaign-draft/cp-1/confirm", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		return rec
	}

	first := post()
	if first.Code != http.StatusServiceUnavailable {
		t.Fatalf("first confirm status = %d, body = %s", first.Code, first.Body.String())
	}
	if ai.state != "FAILED" || ai.aborts != 1 {
		t.Fatalf("save failure did not abort: state=%q aborts=%d", ai.state, ai.aborts)
	}
	if len(ai.reasons) != 1 || ai.reasons[0] != "draft save failed" {
		t.Fatalf("abort reason = %v", ai.reasons)
	}

	second := post()
	if second.Code != http.StatusOK {
		t.Fatalf("retry confirm status = %d, body = %s", second.Code, second.Body.String())
	}
	if ai.state != "SAVED" || ai.checks != 2 || ai.resumes != 1 || ai.aborts != 1 {
		t.Fatalf("retry call flow = state:%q checks:%d resumes:%d aborts:%d", ai.state, ai.checks, ai.resumes, ai.aborts)
	}
	if ai.lastCheck == nil || ai.lastResume == nil ||
		ai.lastResume.GetCampaign().GetCode() != "C-HITL" || ai.lastResume.GetRule().GetCode() != "R-HITL" ||
		ai.lastCheck.GetRule().GetName() != ai.lastResume.GetRule().GetName() {
		t.Fatalf("AI draft payload mapping missing: check=%+v resume=%+v", ai.lastCheck, ai.lastResume)
	}
	if !strings.Contains(second.Body.String(), `"checkpoint_state":"SAVED"`) ||
		!strings.Contains(second.Body.String(), `"checkpoint_closed":true`) {
		t.Fatalf("retry body = %s", second.Body.String())
	}
}

func (f *fakeHitlAI) StartCampaignDraft(_ context.Context, in *aiv1.StartCampaignDraftRequest, _ ...grpc.CallOption) (*aiv1.CampaignDraftReply, error) {
	f.lastStart = in
	return &aiv1.CampaignDraftReply{CheckpointId: "cp-1", DraftJson: `{"campaign":{},"rule":{}}`}, nil
}

func TestStartCampaignDraftForwardsTurnAndActionOnly(t *testing.T) {
	gin.SetMode(gin.TestMode)
	manager := testManager(t)
	ai := &fakeHitlAI{}
	engine := NewEngine(nil, manager, &Clients{
		AI: ai, Promotion: &fakePromotionClient{},
		Identity: &fakeIdentity{user: &pb.User{Id: 1, Status: "ACTIVE", TokenVersion: 0}},
	}, true)
	token, _, err := manager.Generate(1, []string{"admin"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/admin/v1/ai/campaign-draft",
		strings.NewReader(`{"turn_id":"turn-9","action_id":"act-9"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("start status = %d body = %s", rec.Code, rec.Body.String())
	}
	if ai.lastStart == nil || ai.lastStart.GetTurnId() != "turn-9" || ai.lastStart.GetActionId() != "act-9" || ai.lastStart.GetUserId() != 1 {
		t.Fatalf("forwarded start = %+v", ai.lastStart)
	}
}

type startAIGRPCServer struct {
	aiv1.UnimplementedAIServiceServer
	got      *aiv1.StartCampaignDraftRequest
	err      error
	delay    time.Duration
	deadline time.Time
	hasDL    bool
	entered  chan struct{} // closed on first handler entry (arrival sync)
}

func (s *startAIGRPCServer) StartCampaignDraft(ctx context.Context, in *aiv1.StartCampaignDraftRequest) (*aiv1.CampaignDraftReply, error) {
	s.got = in
	if dl, ok := ctx.Deadline(); ok {
		s.deadline, s.hasDL = dl, true
	}
	if s.entered != nil {
		close(s.entered) // read-only field; the test holds its own channel ref
	}
	if s.delay > 0 {
		time.Sleep(s.delay)
	}
	if s.err != nil {
		return nil, s.err
	}
	return &aiv1.CampaignDraftReply{CheckpointId: "cp-grpc", DraftJson: `{"campaign":{},"rule":{}}`}, nil
}

func startAIGRPCServerForTest(t *testing.T, srv *startAIGRPCServer) aiv1.AIServiceClient {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	aiv1.RegisterAIServiceServer(server, srv)
	go func() { _ = server.Serve(lis) }()
	t.Cleanup(server.Stop)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, err := grpc.DialContext(ctx, lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return aiv1.NewAIServiceClient(conn)
}

func TestStartCampaignDraftAdminToGRPCActualSeam(t *testing.T) {
	gin.SetMode(gin.TestMode)
	manager := testManager(t)
	srv := &startAIGRPCServer{}
	client := startAIGRPCServerForTest(t, srv)
	engine := NewEngine(nil, manager, &Clients{
		AI: client, Promotion: &fakePromotionClient{},
		Identity: &fakeIdentity{user: &pb.User{Id: 1, Status: "ACTIVE", TokenVersion: 0}},
	}, true)
	token, _, err := manager.Generate(1, []string{"admin"})
	if err != nil {
		t.Fatal(err)
	}
	post := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/admin/v1/ai/campaign-draft",
			strings.NewReader(`{"turn_id":"turn-grpc","action_id":"action-grpc"}`))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		return rec
	}
	if rec := post(); rec.Code != http.StatusOK {
		t.Fatalf("admin->grpc start = %d body=%s", rec.Code, rec.Body.String())
	}
	if srv.got.GetTurnId() != "turn-grpc" || srv.got.GetActionId() != "action-grpc" || srv.got.GetUserId() != 1 {
		t.Fatalf("gRPC server got = %+v", srv.got)
	}
	// bug bff-ai-timeout: the HITL call must carry the detached ~30s budget,
	// strictly above the engine-wide 15s requestTimeout (which the middleware
	// installed on the incoming request context).
	remaining := time.Until(srv.deadline)
	if !srv.hasDL || remaining < 20*time.Second || remaining > aiHitlTimeout+2*time.Second {
		t.Fatalf("HITL inbound deadline remaining = %v (has=%v), want ~%v (> engine 15s)", remaining, srv.hasDL, aiHitlTimeout)
	}
	for _, tc := range []struct {
		err  error
		want int
	}{
		{status.Error(codes.InvalidArgument, "bad"), http.StatusBadRequest},
		{status.Error(codes.NotFound, "missing"), http.StatusNotFound},
		{status.Error(codes.AlreadyExists, "consumed"), http.StatusConflict},
	} {
		srv.err = tc.err
		if rec := post(); rec.Code != tc.want {
			t.Fatalf("%v mapped to %d, want %d: %s", tc.err, rec.Code, tc.want, rec.Body.String())
		}
	}
}

func TestAIDraftPayloadMappingPreservesReviewedFields(t *testing.T) {
	c := &pb.Campaign{
		Code: "C-1", Name: "活动", Type: "PROMOTION", Status: "DRAFT",
		StartAtUnix: 11, EndAtUnix: 22, Priority: 3, BudgetCent: 4400,
		PerUserLimit: 2, StackMode: "PRIORITY",
	}
	r := &pb.PromotionRule{
		Code: "R-1", Name: "规则", Type: "THRESHOLD", Status: "DRAFT",
		Priority: 4, Exclusive: true, StackGroup: "g", ScopeJson: `{"all":true}`,
		ConditionExpr: "subtotal_cent >= 100", EffectJson: `{"type":"THRESHOLD"}`,
		MaxDiscountCent: 500, BudgetCent: 600, PerUserLimit: 5, AllowWithCoupon: true,
		StartAtUnix: 33, EndAtUnix: 44,
	}
	gotC, gotR := aiDraftPayload(c, r)
	if gotC.GetCode() != c.GetCode() || gotC.GetName() != c.GetName() || gotC.GetType() != c.GetType() ||
		gotC.GetStatus() != c.GetStatus() || gotC.GetStartAtUnix() != c.GetStartAtUnix() ||
		gotC.GetEndAtUnix() != c.GetEndAtUnix() || gotC.GetPriority() != c.GetPriority() ||
		gotC.GetBudgetCent() != c.GetBudgetCent() || gotC.GetPerUserLimit() != c.GetPerUserLimit() ||
		gotC.GetStackMode() != c.GetStackMode() {
		t.Fatalf("campaign mapping mismatch: got %+v", gotC)
	}
	if gotR.GetCode() != r.GetCode() || gotR.GetName() != r.GetName() || gotR.GetType() != r.GetType() ||
		gotR.GetStatus() != r.GetStatus() || gotR.GetPriority() != r.GetPriority() ||
		gotR.GetExclusive() != r.GetExclusive() || gotR.GetStackGroup() != r.GetStackGroup() ||
		gotR.GetScopeJson() != r.GetScopeJson() || gotR.GetConditionExpr() != r.GetConditionExpr() ||
		gotR.GetEffectJson() != r.GetEffectJson() || gotR.GetMaxDiscountCent() != r.GetMaxDiscountCent() ||
		gotR.GetBudgetCent() != r.GetBudgetCent() || gotR.GetPerUserLimit() != r.GetPerUserLimit() ||
		gotR.GetAllowWithCoupon() != r.GetAllowWithCoupon() || gotR.GetStartAtUnix() != r.GetStartAtUnix() ||
		gotR.GetEndAtUnix() != r.GetEndAtUnix() {
		t.Fatalf("rule mapping mismatch: got %+v", gotR)
	}
}

// TestHITLCallsUseDetachedBudget pins the per-call context for every admin
// HITL unary call (Start/Check/Resume/Abort + the save-failure fallback abort):
// deadline must be the detached ~30s budget, never the engine's 15s.
// Bug: bff-ai-timeout (brief 0045-hitl-v2/cross-repo/bff-ai-timeout.md).
func TestHITLCallsUseDetachedBudget(t *testing.T) {
	gin.SetMode(gin.TestMode)
	manager := testManager(t)
	ai := &fakeHitlAI{state: "CONFIRMING"}
	promo := &fakePromotionClient{}
	engine := NewEngine(nil, manager, &Clients{AI: ai, Promotion: promo, Identity: &fakeIdentity{user: &pb.User{Id: 1, Status: "ACTIVE", TokenVersion: 0}}}, true)
	token, _, err := manager.Generate(1, []string{"admin"})
	if err != nil {
		t.Fatal(err)
	}
	post := func(path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		return rec
	}
	if rec := post("/api/admin/v1/ai/campaign-draft", `{"turn_id":"t1","action_id":"a1"}`); rec.Code != http.StatusOK {
		t.Fatalf("start = %d %s", rec.Code, rec.Body.String())
	}
	confirmBody := `{"confirm":true,"campaign":{"code":"C-HITL","name":"活动","type":"THRESHOLD","status":"DRAFT"},"rule":{"code":"R-HITL","name":"规则","type":"THRESHOLD","status":"DRAFT"}}`
	if rec := post("/api/admin/v1/ai/campaign-draft/cp-1/confirm", confirmBody); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("first confirm (save fails -> fallback abort) = %d %s", rec.Code, rec.Body.String())
	}
	if rec := post("/api/admin/v1/ai/campaign-draft/cp-1/confirm", confirmBody); rec.Code != http.StatusOK {
		t.Fatalf("retry confirm = %d %s", rec.Code, rec.Body.String())
	}
	if rec := post("/api/admin/v1/ai/campaign-draft/cp-1/abort", `{}`); rec.Code != http.StatusOK {
		t.Fatalf("abort = %d %s", rec.Code, rec.Body.String())
	}
	// Start is covered by the real gRPC seam test; here we see check(2)+fallback abort(1)+resume(1)+abort(1).
	if len(ai.hitlDeadlines) != 5 {
		t.Fatalf("recorded deadlines = %d, want 5", len(ai.hitlDeadlines))
	}
	// The business save (CreateCampaignWithRule, both attempts) joins the same
	// detached budget (CODE-REVIEW bff-ai-timeout residual fix).
	if len(promo.saveDeadlines) != 2 {
		t.Fatalf("promotion save deadlines = %d, want 2", len(promo.saveDeadlines))
	}
	for i, dl := range append(ai.hitlDeadlines, promo.saveDeadlines...) {
		remaining := time.Until(dl)
		if remaining < 20*time.Second || remaining > aiHitlTimeout+2*time.Second {
			t.Fatalf("call %d deadline remaining = %v, want ~%v (> engine 15s)", i, remaining, aiHitlTimeout)
		}
	}
}

// TestStartCampaignDraftSurvivesClientDisconnect pins WithoutCancel: the admin
// request context is cancelled mid-flight, yet the HITL Start keeps running on
// its own 30s budget and completes. (mall-ai claim-before-create keeps retries
// idempotent: same action -> 409, draft regeneration works — 409 semantics
// unchanged.)
func TestStartCampaignDraftSurvivesClientDisconnect(t *testing.T) {
	gin.SetMode(gin.TestMode)
	manager := testManager(t)
	entered := make(chan struct{})
	srv := &startAIGRPCServer{delay: 300 * time.Millisecond, entered: entered}
	client := startAIGRPCServerForTest(t, srv)
	engine := NewEngine(nil, manager, &Clients{AI: client, Promotion: &fakePromotionClient{},
		Identity: &fakeIdentity{user: &pb.User{Id: 1, Status: "ACTIVE", TokenVersion: 0}}}, true)
	token, _, err := manager.Generate(1, []string{"admin"})
	if err != nil {
		t.Fatal(err)
	}
	reqCtx, cancel := context.WithCancel(context.Background())
	req := httptest.NewRequest(http.MethodPost, "/api/admin/v1/ai/campaign-draft",
		strings.NewReader(`{"turn_id":"turn-dr","action_id":"act-dr"}`)).WithContext(reqCtx)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	done := make(chan struct{})
	go func() { engine.ServeHTTP(rec, req); close(done) }()
	<-entered // the call has arrived and the review is running
	cancel()  // browser/tab goes away mid-review
	<-done
	if rec.Code != http.StatusOK {
		t.Fatalf("HITL start after client disconnect = %d body=%s (must complete on detached budget)", rec.Code, rec.Body.String())
	}
	if srv.got == nil || srv.got.GetTurnId() != "turn-dr" {
		t.Fatalf("server did not receive the call after disconnect: %+v", srv.got)
	}
}
