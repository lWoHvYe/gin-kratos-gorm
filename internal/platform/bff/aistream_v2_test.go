package bff

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gin-kratos-gorm/internal/platform/metrics"

	"github.com/gin-gonic/gin"
	aiv1 "github.com/lWoHvYe/mall-ai/contracts/ai/api/gen/mall/ai/v1"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

// Frame-level v2 seam tests (SPEC-0042 SSE2-AC-01/02/04 + data-model E1/E2;
// T005 red-first evidence). Written against the v1 forwarder: these MUST fail
// before the v2 single-point implementation lands.

func v2Run(t *testing.T, events []*aiv1.AIChatEvent) string {
	t.Helper()
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/v1/ai/chat", nil)
	ProxyAIStream(ctx, &fakeAIEventStream{events: events})
	return recorder.Body.String()
}

func TestProxyAIStreamRewrapsPayloadJSONAsObject(t *testing.T) {
	body := v2Run(t, []*aiv1.AIChatEvent{
		{Type: "tool_call", TurnId: "t-1", PayloadJson: `{"name":"search_products","arguments":"{\"query\":\"键盘\"}"}`},
		{Type: "tool_result", TurnId: "t-1", PayloadJson: `{"name":"search_products","ok":true,"summary":"找到 2 件商品","truncated":false}`},
		{Type: "usage", TurnId: "t-1", PayloadJson: `{"prompt_tokens":120,"completion_tokens":45,"total_tokens":165,"cost_cents":3}`},
		{Type: "done", TurnId: "t-1"},
	})
	if strings.Contains(body, "payload_json") {
		t.Fatalf("payload_json leaked to client: %s", body)
	}
	frames := cbParseFrames(t, body)
	byType := map[string]cbFrame{}
	var types []string
	for _, f := range frames {
		byType[f.Type] = f
		types = append(types, f.Type)
	}
	want := strings.Join(types, ",")
	if want != "tool_call,tool_result,usage,done" {
		t.Fatalf("v2 event set not forwarded: %s", want)
	}
	call := byType["tool_call"].Payload
	if call["name"] != "search_products" {
		t.Fatalf("tool_call payload re-wrap missing: %+v", call)
	}
	res := byType["tool_result"].Payload
	if res["name"] != "search_products" || res["ok"] != true || res["truncated"] != false {
		t.Fatalf("tool_result payload fields lost: %+v", res)
	}
	usage := byType["usage"].Payload
	if usage["prompt_tokens"] != float64(120) || usage["total_tokens"] != float64(165) || usage["cost_cents"] != float64(3) {
		t.Fatalf("usage payload fields lost: %+v", usage)
	}
}

func TestProxyAIStreamUnknownTypeDegradesWithObservability(t *testing.T) {
	baseUnknown := testutil.ToFloat64(metrics.AIUnknownEvents.WithLabelValues("unknown", "unknown-type"))
	body := v2Run(t, []*aiv1.AIChatEvent{
		{Type: "delta", Delta: "前半", TurnId: "t-1"},
		{Type: "future_event", TurnId: "t-1", PayloadJson: `{"whatever":true}`},
		{Type: "tool", Tool: "search_products", TurnId: "t-1"}, // v1 retired vocabulary
		{Type: "delta", Delta: "后半", TurnId: "t-1"},
		{Type: "done", TurnId: "t-1"},
	})
	frames := cbParseFrames(t, body)
	var types []string
	for _, f := range frames {
		types = append(types, f.Type)
	}
	if strings.Join(types, ",") != "delta,delta,done" {
		t.Fatalf("unknown/tool degradation must forward [delta,delta,done], got %v", types)
	}
	if strings.Contains(body, `"type":"error"`) {
		t.Fatalf("degradation must not emit error frames: %s", body)
	}
	if got := testutil.ToFloat64(metrics.AIUnknownEvents.WithLabelValues("unknown", "unknown-type")) - baseUnknown; got != 2 {
		t.Fatalf("unknown-type metric must count exactly 2 (future_event + v1 tool), got %v", got)
	}
}

func TestProxyAIStreamInterruptReservedWarnNoForward(t *testing.T) {
	baseInterrupt := testutil.ToFloat64(metrics.AIUnknownEvents.WithLabelValues("unknown", "interrupt-reserved"))
	baseUnknown := testutil.ToFloat64(metrics.AIUnknownEvents.WithLabelValues("unknown", "unknown-type"))
	body := v2Run(t, []*aiv1.AIChatEvent{
		{Type: "delta", Delta: "a", TurnId: "t-1"},
		{Type: "interrupt", TurnId: "t-1", PayloadJson: `{}`},
		{Type: "done", TurnId: "t-1"},
	})
	if strings.Contains(body, `"type":"interrupt"`) {
		t.Fatalf("reserved interrupt must not be forwarded: %s", body)
	}
	if !strings.Contains(body, `"type":"done"`) {
		t.Fatalf("reserved interrupt must not break the stream: %s", body)
	}
	if got := testutil.ToFloat64(metrics.AIUnknownEvents.WithLabelValues("unknown", "interrupt-reserved")) - baseInterrupt; got != 1 {
		t.Fatalf("interrupt-reserved warn counter: got %v want 1", got)
	}
	if got := testutil.ToFloat64(metrics.AIUnknownEvents.WithLabelValues("unknown", "unknown-type")) - baseUnknown; got != 0 {
		t.Fatalf("interrupt is a known reserved type and must not count as unknown-type: got %v", got)
	}
}

func TestProxyAIStreamBadPayloadDegradesWithoutStreamCut(t *testing.T) {
	baseBad := testutil.ToFloat64(metrics.AIUnknownEvents.WithLabelValues("unknown", "bad-payload"))
	body := v2Run(t, []*aiv1.AIChatEvent{
		{Type: "delta", Delta: "a", TurnId: "t-1"},
		{Type: "tool_call", TurnId: "t-1", PayloadJson: `{oops`},
		{Type: "done", TurnId: "t-1"},
	})
	frames := cbParseFrames(t, body)
	var types []string
	for _, f := range frames {
		types = append(types, f.Type)
	}
	if strings.Join(types, ",") != "delta,done" {
		t.Fatalf("bad payload_json must skip the event only, got %v", types)
	}
	if got := testutil.ToFloat64(metrics.AIUnknownEvents.WithLabelValues("unknown", "bad-payload")) - baseBad; got != 1 {
		t.Fatalf("bad-payload metric: got %v want 1", got)
	}
	// 0 side effects: no frame carries a payload for the degraded event and no
	// error frame appears.
	for _, f := range frames {
		if f.Payload != nil || f.Type == "error" {
			t.Fatalf("degraded event produced side-effect frame: %+v", f)
		}
	}
}

func TestProxyAIStreamTerminalUniqueness(t *testing.T) {
	// Regression guard (already green on v1, pinned for v2): nothing after done.
	body := v2Run(t, []*aiv1.AIChatEvent{
		{Type: "done", TurnId: "t-1"},
		{Type: "delta", Delta: "ghost", TurnId: "t-1"},
	})
	if strings.Contains(body, "ghost") {
		t.Fatalf("frame emitted after terminal done: %s", body)
	}
}

func TestProxyAIStreamSynthesizedErrorNeverInventsTurnID(t *testing.T) {
	// SSE2-AC-03 negative: with no known turn id the synthesized error omits
	// turn_id rather than fabricating one (and the forwarded delta omits it too).
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/v1/ai/chat", nil)
	stream := &fakeAIEventStream{
		events:    []*aiv1.AIChatEvent{{Type: "delta", Delta: "x"}}, // no TurnId
		recvErrAt: 1,
		recvErr:   errors.New("rpc error: unavailable"),
	}
	ProxyAIStream(ctx, stream)
	body := recorder.Body.String()
	if !strings.Contains(body, `"type":"error"`) || !strings.Contains(body, synthesizedInterruptError) {
		t.Fatalf("synthesized error missing on unknown-turn stream: %s", body)
	}
	if strings.Contains(body, "turn_id") {
		t.Fatalf("turn_id fabricated on a stream that never issued one: %s", body)
	}
}
