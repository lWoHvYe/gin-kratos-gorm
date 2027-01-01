package bff

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"gin-kratos-gorm/internal/platform/httpx"
	"gin-kratos-gorm/internal/platform/metrics"
	aiv1 "github.com/lWoHvYe/mall-ai/contracts/ai/api/gen/mall/ai/v1"

	"github.com/gin-gonic/gin"
)

// AIEventStream is the client side of AIService.Chat. Both BFFs proxy it to SSE.
type AIEventStream interface {
	Recv() (*aiv1.AIChatEvent, error)
}

// synthesizedInterruptError is the frame written when the upstream stream
// breaks mid-turn (SPEC-0042 SSE2-AC-03; C-B cb/wire-mapping turn_id rule).
const synthesizedInterruptError = "assistant stream interrupted"

// Degradation kinds reported for events the C-B v2 vocabulary cannot forward
// (SPEC-0042 SSE2-AC-02, contracts/sse-forwarding.md §3).
const (
	DegradedUnknownType = "unknown-type"       // type outside the v2 vocabulary (incl. v1 "tool")
	DegradedBadPayload  = "bad-payload"        // payload_json present but unparsable
	ReservedInterrupt   = "interrupt-reserved" // known reserved type: warn, no forward, no cut
)

// StreamOption tunes the SSE proxy for a calling service.
type StreamOption func(*streamConfig)

type streamConfig struct {
	service string
	warn    func(msg string, keysAndValues ...any)
}

// WithService labels degradation metrics with the BFF name (gateway/admin).
func WithService(name string) StreamOption {
	return func(cfg *streamConfig) { cfg.service = name }
}

// WithWarn installs the service logger for degradation warnings.
func WithWarn(fn func(msg string, keysAndValues ...any)) StreamOption {
	return func(cfg *streamConfig) { cfg.warn = fn }
}

type aiEvent struct {
	Type            string          `json:"type"`
	Delta           string          `json:"delta,omitempty"`
	Error           string          `json:"error,omitempty"`
	DraftJSON       string          `json:"draft_json,omitempty"`
	AttributionJSON string          `json:"attribution_json,omitempty"`
	TurnID          string          `json:"turn_id,omitempty"`
	ActionID        string          `json:"action_id,omitempty"`
	ActionType      string          `json:"action_type,omitempty"`
	Payload         json.RawMessage `json:"payload,omitempty"`
}

// ProxyAIStream forwards assistant events as SSE per the C-B v2 wire mapping
// (SPEC-0042). It reads the first event before writing headers so quota/provider
// failures still produce a real HTTP status (429/503) instead of a 200 with an
// error frame. Events outside the v2 vocabulary are degraded: skipped with a
// warn + metric, never a stream cut.
func ProxyAIStream(c *gin.Context, stream AIEventStream, opts ...StreamOption) {
	cfg := &streamConfig{service: "unknown"}
	for _, opt := range opts {
		opt(cfg)
	}
	first, err := stream.Recv()
	if err != nil {
		if errors.Is(err, io.EOF) {
			httpx.Error(c, RemoteError(err))
			return
		}
		httpx.Error(c, RemoteError(err))
		return
	}

	lastTurnID := first.GetTurnId()
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)
	flusher, _ := c.Writer.(http.Flusher)

	write := func(ev aiEvent) bool {
		payload, err := json.Marshal(ev)
		if err != nil {
			return false
		}
		if _, err := c.Writer.Write([]byte("data: " + string(payload) + "\n\n")); err != nil {
			return false
		}
		if flusher != nil {
			flusher.Flush()
		}
		return true
	}

	handle := func(ev *aiv1.AIChatEvent) bool {
		turnID := ev.GetTurnId()
		if turnID != "" {
			lastTurnID = turnID
		}
		switch ev.GetType() {
		case "delta":
			return write(aiEvent{Type: "delta", Delta: ev.GetDelta(), TurnID: turnID})
		case "tool_call", "tool_result", "usage":
			payload, ok := rewrapPayload(ev)
			if !ok {
				degrade(cfg, ev.GetType(), DegradedBadPayload)
				return true
			}
			return write(aiEvent{Type: ev.GetType(), TurnID: turnID, Payload: payload})
		case "draft":
			return write(aiEvent{Type: "draft", DraftJSON: ev.GetDraftJson(), TurnID: turnID,
				ActionID: ev.GetActionId(), ActionType: ev.GetActionType()})
		case "attribution":
			return write(aiEvent{Type: "attribution", AttributionJSON: ev.GetAttributionJson(), TurnID: turnID})
		case "interrupt":
			// Reserved vocabulary: stage 2 has no emitter; tolerate on the wire
			// (warn + metric), do not forward a frame the UIs cannot render.
			degrade(cfg, ev.GetType(), ReservedInterrupt)
			return true
		case "error":
			write(aiEvent{Type: "error", Error: ev.GetError(), TurnID: turnID})
			return false
		case "done":
			write(aiEvent{Type: "done", TurnID: turnID})
			return false
		default:
			// Unknown vocabulary (incl. v1 "tool"): skip + observability, no cut.
			degrade(cfg, ev.GetType(), DegradedUnknownType)
			return true
		}
	}
	if !handle(first) {
		return
	}
	for {
		ev, recvErr := stream.Recv()
		if errors.Is(recvErr, io.EOF) {
			return
		}
		if recvErr != nil {
			write(aiEvent{Type: "error", Error: synthesizedInterruptError, TurnID: lastTurnID})
			return
		}
		if ev == nil {
			continue
		}
		if !handle(ev) {
			return
		}
	}
}

// rewrapPayload turns the proto-carried payload_json string into the SSE
// payload object per cb/wire-mapping.md; the BFF never redefines the fields.
func rewrapPayload(ev *aiv1.AIChatEvent) (json.RawMessage, bool) {
	raw := ev.GetPayloadJson()
	if raw == "" || !json.Valid([]byte(raw)) {
		return nil, false
	}
	return json.RawMessage(raw), true
}

func degrade(cfg *streamConfig, eventType, kind string) {
	metrics.AIUnknownEvents.WithLabelValues(cfg.service, kind).Inc()
	if cfg.warn != nil {
		cfg.warn("ai stream event degraded", "service", cfg.service, "type", eventType, "kind", kind)
	}
}
