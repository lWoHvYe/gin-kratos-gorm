package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gin-kratos-gorm/internal/platform/metrics"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
	aiv1 "github.com/lWoHvYe/mall-ai/contracts/ai/api/gen/mall/ai/v1"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"google.golang.org/grpc"
)

// Frame-level SSE coverage for the admin chat route (historical gap closed by
// SPEC-0042 SSE2-AC-05): the shared v2 forwarder runs behind auth/flag, so
// frames, degradation observability and the warn wiring are asserted here.

type adminChatStream struct {
	aiv1.AIService_ChatClient
	events []*aiv1.AIChatEvent
	index  int
}

func (s *adminChatStream) Recv() (*aiv1.AIChatEvent, error) {
	if s.index >= len(s.events) {
		return nil, io.EOF
	}
	ev := s.events[s.index]
	s.index++
	return ev, nil
}

func (s *adminChatStream) CloseSend() error { return nil }

type adminChatClient struct {
	aiv1.AIServiceClient
	got    *aiv1.AIChatRequest
	events []*aiv1.AIChatEvent
}

func (f *adminChatClient) Chat(_ context.Context, in *aiv1.AIChatRequest, _ ...grpc.CallOption) (grpc.ServerStreamingClient[aiv1.AIChatEvent], error) {
	f.got = in
	return &adminChatStream{events: f.events}, nil
}

func TestAdminAIChatSSEFramesAndDegradation(t *testing.T) {
	manager := testManager(t)
	token, _, err := manager.Generate(1, []string{"admin"})
	if err != nil {
		t.Fatal(err)
	}
	ai := &adminChatClient{events: []*aiv1.AIChatEvent{
		{Type: "tool_call", TurnId: "turn-9", PayloadJson: `{"name":"ops_brief","arguments":"{}"}`},
		{Type: "future_type", TurnId: "turn-9"},
		{Type: "interrupt", TurnId: "turn-9", PayloadJson: `{}`},
		{Type: "tool_call", TurnId: "turn-9", PayloadJson: `{oops`}, // provider bug: degrades as bad-payload
		{Type: "usage", TurnId: "turn-9", PayloadJson: `{"prompt_tokens":3,"completion_tokens":4,"total_tokens":7}`},
		{Type: "done", TurnId: "turn-9"},
	}}
	var logs bytes.Buffer
	engine := NewEngine(slog.New(slog.NewTextHandler(&logs, nil)), manager, &Clients{
		Identity: &fakeIdentity{user: &pb.User{Id: 1, Status: "ACTIVE", TokenVersion: 0}},
		AI:       ai,
	}, true)

	baseUnknown := testutil.ToFloat64(metrics.AIUnknownEvents.WithLabelValues("admin", "unknown-type"))
	baseInterrupt := testutil.ToFloat64(metrics.AIUnknownEvents.WithLabelValues("admin", "interrupt-reserved"))
	baseBad := testutil.ToFloat64(metrics.AIUnknownEvents.WithLabelValues("admin", "bad-payload"))

	req := httptest.NewRequest(http.MethodPost, "/api/admin/v1/ai/chat", strings.NewReader(`{"session_id":"s1","message":"hi"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	if ai.got == nil || !ai.got.GetAdmin() {
		t.Fatalf("Admin flag lost: %+v", ai.got)
	}
	body := rec.Body.String()
	var types []string
	var usagePayload map[string]any
	for _, block := range strings.Split(body, "\n\n") {
		block = strings.TrimSpace(block)
		if block == "" {
			continue
		}
		var frame struct {
			Type    string         `json:"type"`
			Payload map[string]any `json:"payload"`
		}
		if err := json.Unmarshal([]byte(strings.TrimPrefix(block, "data: ")), &frame); err != nil {
			t.Fatalf("bad frame %q: %v", block, err)
		}
		types = append(types, frame.Type)
		if frame.Type == "usage" {
			usagePayload = frame.Payload
		}
	}
	if strings.Join(types, ",") != "tool_call,usage,done" {
		t.Fatalf("v2 frames: got %v want [tool_call usage done]", types)
	}
	if usagePayload["total_tokens"] != float64(7) {
		t.Fatalf("payload re-wrap missing behind admin route: %v", usagePayload)
	}
	if got := testutil.ToFloat64(metrics.AIUnknownEvents.WithLabelValues("admin", "unknown-type")) - baseUnknown; got != 1 {
		t.Fatalf("admin unknown-type metric delta: got %v want 1", got)
	}
	if got := testutil.ToFloat64(metrics.AIUnknownEvents.WithLabelValues("admin", "interrupt-reserved")) - baseInterrupt; got != 1 {
		t.Fatalf("admin interrupt-reserved metric delta: got %v want 1", got)
	}
	if got := testutil.ToFloat64(metrics.AIUnknownEvents.WithLabelValues("admin", "bad-payload")) - baseBad; got != 1 {
		t.Fatalf("admin bad-payload metric delta: got %v want 1", got)
	}
	logged := logs.String()
	if !strings.Contains(logged, "ai stream event degraded") || !strings.Contains(logged, "service=admin") || !strings.Contains(logged, "future_type") {
		t.Fatalf("degradation warn missing service/type: %s", logged)
	}
	if !strings.Contains(logged, "kind=bad-payload") {
		t.Fatalf("bad-payload warn missing: %s", logged)
	}
}
