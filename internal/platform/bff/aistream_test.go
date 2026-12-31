package bff

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	aiv1 "github.com/lWoHvYe/mall-ai/contracts/ai/api/gen/mall/ai/v1"

	"github.com/gin-gonic/gin"
)

type fakeAIEventStream struct {
	events    []*aiv1.AIChatEvent
	index     int
	recvErrAt int
	recvErr   error
}

func (f *fakeAIEventStream) Recv() (*aiv1.AIChatEvent, error) {
	if f.recvErr != nil && f.index == f.recvErrAt {
		return nil, f.recvErr
	}
	if f.index >= len(f.events) {
		return nil, io.EOF
	}
	event := f.events[f.index]
	f.index++
	return event, nil
}

func TestProxyAIStreamForwardsAttribution(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/v1/ai/chat", nil)
	stream := &fakeAIEventStream{events: []*aiv1.AIChatEvent{
		{Type: "delta", Delta: "你好"},
		{Type: "attribution", AttributionJson: `{"brands":["云舟"],"source":"explicit_profile"}`},
		{Type: "done"},
	}}
	ProxyAIStream(ctx, stream)
	body := recorder.Body.String()
	if !strings.Contains(body, `"type":"attribution"`) || !strings.Contains(body, "explicit_profile") {
		t.Fatalf("attribution not proxied: %s", body)
	}
	if !strings.Contains(body, `"type":"delta"`) || !strings.Contains(body, `"type":"done"`) {
		t.Fatalf("stream order lost: %s", body)
	}
	if strings.Index(body, `"type":"attribution"`) > strings.Index(body, `"type":"done"`) {
		t.Fatalf("attribution after done: %s", body)
	}
}

func TestProxyAIStreamForwardsTurnActionAndKeepsTurnIDOnSynthesizedError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/v1/ai/chat", nil)
	stream := &fakeAIEventStream{events: []*aiv1.AIChatEvent{
		{Type: "delta", Delta: "draft", TurnId: "turn-1"},
		{Type: "draft", DraftJson: `{"draft_id":"d1"}`, TurnId: "turn-1", ActionId: "d1", ActionType: "cart_draft"},
		{Type: "attribution", AttributionJson: `{"brands":["云舟"]}`, TurnId: "turn-1"},
		{Type: "done", TurnId: "turn-1"},
	}}
	ProxyAIStream(ctx, stream)
	body := recorder.Body.String()
	for _, want := range []string{`"turn_id":"turn-1"`, `"action_id":"d1"`, `"action_type":"cart_draft"`, `"type":"done"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("SSE missing %q: %s", want, body)
		}
	}

	broken := httptest.NewRecorder()
	bctx, _ := gin.CreateTestContext(broken)
	bctx.Request = httptest.NewRequest(http.MethodPost, "/api/v1/ai/chat", nil)
	errStream := &fakeAIEventStream{
		events:    []*aiv1.AIChatEvent{{Type: "delta", Delta: "part", TurnId: "turn-2"}},
		recvErrAt: 1,
		recvErr:   errors.New("upstream broke"),
	}
	ProxyAIStream(bctx, errStream)
	errBody := broken.Body.String()
	if !strings.Contains(errBody, `"type":"error"`) || !strings.Contains(errBody, `"turn_id":"turn-2"`) {
		t.Fatalf("synthesized error lost turn id: %s", errBody)
	}
}
