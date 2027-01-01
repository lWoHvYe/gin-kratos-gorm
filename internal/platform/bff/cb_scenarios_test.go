package bff

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"gin-kratos-gorm/internal/platform/metrics"

	"github.com/gin-gonic/gin"
	aiv1 "github.com/lWoHvYe/mall-ai/contracts/ai/api/gen/mall/ai/v1"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"gopkg.in/yaml.v3"
)

// Consumer CDC harness over the shared C-B scenario source
// (github.com/lWoHvYe/mall-ai/contracts/ai cb/scenarios/*.yaml, BINDING
// FROZEN e52bc1c). Same-source rule: never copy the yaml files into this
// repo; resolve the bound module directory via `go list -m` (research R1).
// Translation rules per data-model.md E4 (PRE-REVIEW M1):
//   - consumer scenarios feed input_events and assert expected_consumer_behavior;
//   - `both` scenarios reuse expected_events as input AND expected output;
//   - synthesized errors (x-source: bff-mid-stream-synthesis, or the exact
//     synthesis message with a stream-cut terminal) are REMOVED from the input
//     and replaced by an injected non-EOF Recv failure, so the synthesis
//     branch must actually run (never "pass by pass-through");
//   - events missing turn_id get a fixed `t-<scenario>` id (server-issued);
//   - provider-side invariants not observable from the consumer (see N/A map)
//     are mall-ai's conformance responsibility;
//   - provider-direction scenarios contribute the global guard: no `interrupt`
//     frame may appear in ANY consumer output (stage 2 has no emitter).

const cbModulePath = "github.com/lWoHvYe/mall-ai/contracts/ai"

type cbEvent struct {
	Type            string         `yaml:"type"`
	TurnID          string         `yaml:"turn_id"`
	Delta           *string        `yaml:"delta"`
	Error           *string        `yaml:"error"`
	Payload         map[string]any `yaml:"payload"`
	DraftJSON       string         `yaml:"draft_json"`
	ActionID        string         `yaml:"action_id"`
	ActionType      string         `yaml:"action_type"`
	AttributionJSON string         `yaml:"attribution_json"`
	XSource         string         `yaml:"x-source"`
}

type cbScenario struct {
	ID        string    `yaml:"id"`
	Direction string    `yaml:"direction"`
	Traces    []string  `yaml:"traces"`
	Notes     string    `yaml:"notes"`
	Inputs    []cbEvent `yaml:"input_events"`
	Expected  []cbEvent `yaml:"expected_events"`
	Consumer  *struct {
		Forwarded       []string `yaml:"forwarded"`
		DroppedWithWarn int      `yaml:"dropped_with_warn"`
		StreamBroken    *bool    `yaml:"stream_broken"`
	} `yaml:"expected_consumer_behavior"`
	Invariants []string  `yaml:"invariants"`
	Forbidden  []cbEvent `yaml:"forbidden_events"`
}

func cbScenarioList(t *testing.T) map[string]cbScenario {
	t.Helper()
	cmd := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", cbModulePath)
	cmd.Dir = filepath.Join("..", "..")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go list -m %s: %v: %s", cbModulePath, err, out)
	}
	dir := strings.TrimSpace(string(out))
	if dir == "" {
		t.Fatalf("empty module dir")
	}
	entries, err := os.ReadDir(filepath.Join(dir, "cb", "scenarios"))
	if err != nil {
		t.Fatalf("read scenarios: %v", err)
	}
	scenarios := map[string]cbScenario{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, "cb", "scenarios", e.Name()))
		if err != nil {
			t.Fatalf("read %s: %v", e.Name(), err)
		}
		var s cbScenario
		if err := yaml.Unmarshal(raw, &s); err != nil {
			t.Fatalf("parse %s: %v", e.Name(), err)
		}
		if s.ID == "" {
			t.Fatalf("%s missing id", e.Name())
		}
		scenarios[s.ID] = s
	}
	if len(scenarios) != 7 {
		t.Fatalf("expected 7 bound scenarios, got %d", len(scenarios))
	}
	return scenarios
}

// cbHarnessSelfCheck pins the loader/translation plumbing independent of BFF
// behaviour (SSE2-AC-06 precondition): all 7 scenarios load and the synthesis
// removal rule produces inputs without synthesized frames.
func TestCBScenarioHarnessSelfCheck(t *testing.T) {
	scenarios := cbScenarioList(t)
	wantIDs := []string{
		"cb-draft-action", "cb-error-then-no-done", "cb-interrupt-reserved-negative",
		"cb-parallel-tool-calls", "cb-single-tool-roundtrip", "cb-turn-identity",
		"cb-unknown-type-degradation",
	}
	for _, id := range wantIDs {
		if _, ok := scenarios[id]; !ok {
			t.Fatalf("scenario %s missing from bound module", id)
		}
	}
	ti := scenarios["cb-turn-identity"]
	inputs, errAt := cbTranslateInputs(t, ti, "cb-turn-identity")
	if errAt != 3 {
		t.Fatalf("turn-identity synthesis injection index: got %d want 3", errAt)
	}
	if len(inputs) != 3 {
		t.Fatalf("synthesized error must be removed from inputs, got %d events", len(inputs))
	}
	ut := scenarios["cb-unknown-type-degradation"]
	if len(ut.Inputs) != 4 || ut.Consumer == nil || ut.Consumer.DroppedWithWarn != 1 {
		t.Fatalf("unknown-type-degradation malformed: %+v", ut)
	}
}

func cbIsSynthesizedError(ev cbEvent) bool {
	if ev.Type != "error" {
		return false
	}
	if ev.XSource == "bff-mid-stream-synthesis" {
		return true
	}
	return ev.Error != nil && *ev.Error == synthesizedInterruptError
}

// cbTranslateInputs returns the proto input sequence and the Recv-error index
// (-1 = EOF finish) per E4 rules. Both-direction scenarios use
// expected_events as the input sequence (BFF is a 1:1 forwarder there).
func cbTranslateInputs(t *testing.T, s cbScenario, id string) ([]*aiv1.AIChatEvent, int) {
	t.Helper()
	seq := s.Expected
	if s.Direction == "consumer" {
		seq = s.Inputs
	} else if len(s.Inputs) > 0 {
		seq = s.Inputs
	}
	var inputs []*aiv1.AIChatEvent
	errAt := -1
	for _, ev := range seq {
		if cbIsSynthesizedError(ev) {
			if errAt == -1 {
				errAt = len(inputs)
			}
			continue // stream-cut is terminal: drop the rest of the sequence
		}
		if s.Direction == "both" && errAt != -1 {
			continue // events after the synthesized cut are provider-side expectations only
		}
		turnID := ev.TurnID
		if turnID == "" {
			turnID = "t-" + id
		}
		proto := &aiv1.AIChatEvent{
			Type: ev.Type, TurnId: turnID,
			DraftJson: ev.DraftJSON, ActionId: ev.ActionID, ActionType: ev.ActionType,
			AttributionJson: ev.AttributionJSON,
		}
		if ev.Delta != nil {
			proto.Delta = *ev.Delta
		}
		if ev.Error != nil {
			proto.Error = *ev.Error
		}
		if ev.Payload != nil {
			raw, err := json.Marshal(ev.Payload)
			if err != nil {
				t.Fatalf("marshal payload for %s: %v", ev.Type, err)
			}
			proto.PayloadJson = string(raw)
		}
		inputs = append(inputs, proto)
	}
	return inputs, errAt
}

type cbFrame struct {
	Type            string         `json:"type"`
	TurnID          string         `json:"turn_id"`
	Delta           string         `json:"delta"`
	Error           string         `json:"error"`
	DraftJSON       string         `json:"draft_json"`
	ActionID        string         `json:"action_id"`
	ActionType      string         `json:"action_type"`
	AttributionJSON string         `json:"attribution_json"`
	Payload         map[string]any `json:"payload"`
}

func cbParseFrames(t *testing.T, body string) []cbFrame {
	t.Helper()
	var frames []cbFrame
	for _, block := range strings.Split(body, "\n\n") {
		block = strings.TrimSpace(block)
		if block == "" {
			continue
		}
		if !strings.HasPrefix(block, "data: ") {
			t.Fatalf("non-SSE block: %q", block)
		}
		var f cbFrame
		if err := json.Unmarshal([]byte(strings.TrimPrefix(block, "data: ")), &f); err != nil {
			t.Fatalf("bad SSE frame %q: %v", block, err)
		}
		frames = append(frames, f)
	}
	return frames
}

func cbRun(t *testing.T, inputs []*aiv1.AIChatEvent, errAt int) []cbFrame {
	t.Helper()
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/v1/ai/chat", nil)
	stream := &fakeAIEventStream{events: inputs, recvErrAt: errAt}
	if errAt >= 0 {
		stream.recvErr = errors.New("rpc error: code = Unavailable desc = stream cut")
	}
	ProxyAIStream(ctx, stream)
	return cbParseFrames(t, recorder.Body.String())
}

func cbUnknownTotal(kind string) float64 {
	return testutil.ToFloat64(metrics.AIUnknownEvents.WithLabelValues("unknown", kind))
}

func TestCBScenariosConsumerCDC(t *testing.T) {
	scenarios := cbScenarioList(t)
	ids := make([]string, 0, len(scenarios))
	for id := range scenarios {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	for _, id := range ids {
		s := scenarios[id]
		t.Run(id, func(t *testing.T) {
			if s.Direction == "provider" {
				t.Skipf("provider-direction guard enforced globally via forbidden-event assertion")
			}
			beforeUnknown, beforeBad := cbUnknownTotal("unknown-type"), cbUnknownTotal("bad-payload")
			inputs, errAt := cbTranslateInputs(t, s, id)
			frames := cbRun(t, inputs, errAt)

			types := make([]string, 0, len(frames))
			for _, f := range frames {
				types = append(types, f.Type)
			}
			// Global stage-2 guard: the reserved vocabulary never surfaces.
			for _, f := range frames {
				if f.Type == "interrupt" {
					t.Fatalf("interrupt frame forwarded in stage 2 (forbidden by cb-interrupt-reserved-negative)")
				}
			}

			if s.Consumer != nil {
				if strings.Join(types, ",") != strings.Join(s.Consumer.Forwarded, ",") {
					t.Fatalf("forwarded types: got %v want %v", types, s.Consumer.Forwarded)
				}
				if got := cbUnknownTotal("unknown-type") - beforeUnknown; got != float64(s.Consumer.DroppedWithWarn) {
					t.Fatalf("dropped_with_warn: metric delta got %v want %d", got, s.Consumer.DroppedWithWarn)
				}
				if s.Consumer.StreamBroken != nil && !*s.Consumer.StreamBroken {
					for _, f := range frames {
						if f.Type == "error" {
							t.Fatalf("stream_broken=false but error frame present: %+v", frames)
						}
					}
					if len(types) == 0 || types[len(types)-1] != "done" {
						t.Fatalf("stream must terminate with done, got %v", types)
					}
				}
				return
			}

			// `both`: expected_events doubles as the frame contract. Synthesized
			// positions compare against the BFF-synthesized terminal frame.
			var want []cbEvent
			lastTurn := ""
			for _, ev := range s.Expected {
				if cbIsSynthesizedError(ev) {
					msg := synthesizedInterruptError
					if ev.Error != nil {
						msg = *ev.Error
					}
					want = append(want, cbEvent{Type: "error", Error: &msg, TurnID: lastTurn})
					break
				}
				turnID := ev.TurnID
				if turnID == "" {
					turnID = "t-" + id
				}
				lastTurn = turnID
				ev.TurnID = turnID
				want = append(want, ev)
			}
			if len(frames) != len(want) {
				t.Fatalf("frame count: got %d (%v) want %d", len(frames), types, len(want))
			}
			for i, w := range want {
				got := frames[i]
				if got.Type != w.Type || got.TurnID != w.TurnID {
					t.Fatalf("frame %d identity: got %s/%s want %s/%s", i, got.Type, got.TurnID, w.Type, w.TurnID)
				}
				if w.Delta != nil && got.Delta != *w.Delta {
					t.Fatalf("frame %d delta: got %q want %q", i, got.Delta, *w.Delta)
				}
				if w.Error != nil && got.Error != *w.Error {
					t.Fatalf("frame %d error: got %q want %q", i, got.Error, *w.Error)
				}
				if w.DraftJSON != "" && got.DraftJSON != w.DraftJSON {
					t.Fatalf("frame %d draft_json mismatch", i)
				}
				if w.ActionID != "" && (got.ActionID != w.ActionID || got.ActionType != w.ActionType) {
					t.Fatalf("frame %d action identity mismatch: %+v", i, got)
				}
				if w.Payload != nil && !cbPayloadEqual(got.Payload, w.Payload) {
					t.Fatalf("frame %d payload: got %v want %v (payload_json re-wrap lost?)", i, got.Payload, w.Payload)
				}
			}
			cbAssertInvariants(t, id, s, frames, types)
			if got := cbUnknownTotal("unknown-type") - beforeUnknown; got != 0 {
				t.Fatalf("scenario %s must degrade nothing, unknown-type delta %v", id, got)
			}
			if got := cbUnknownTotal("bad-payload") - beforeBad; got != 0 {
				t.Fatalf("scenario %s must degrade nothing, bad-payload delta %v", id, got)
			}
		})
	}
}

// cbAssertInvariants maps scenario invariants onto consumer-observable checks.
// Consumer-side N/A map (documented per E4 rule 5):
//   - no-aggregation-before-first-delta: the consumer cannot observe provider
//     aggregation; asserted by mall-ai provider conformance (T012/T018).
func cbAssertInvariants(t *testing.T, id string, s cbScenario, frames []cbFrame, types []string) {
	t.Helper()
	index := func(typ string) int {
		for i, ty := range types {
			if ty == typ {
				return i
			}
		}
		return -1
	}
	for _, inv := range s.Invariants {
		switch inv {
		case "no-aggregation-before-first-delta":
			t.Logf("N/A on consumer: provider-side aggregation not observable here (mall-ai conformance owns it)")
		case "turn_id-equal-all-events":
			first := ""
			for i, f := range frames {
				if f.TurnID == "" {
					t.Fatalf("invariant %s: frame %d has empty turn_id", inv, i)
				}
				if first == "" {
					first = f.TurnID
				} else if f.TurnID != first {
					t.Fatalf("invariant %s: frame %d turn_id %s != %s", inv, i, f.TurnID, first)
				}
			}
		case "usage-before-done":
			u, d := index("usage"), index("done")
			if d >= 0 && (u < 0 || u > d) {
				t.Fatalf("invariant %s: usage=%d done=%d", inv, u, d)
			}
		case "error-terminal-no-done":
			e := index("error")
			if e < 0 {
				t.Fatalf("invariant %s: expected synthesized error terminal", inv)
			}
			if e != len(types)-1 {
				t.Fatalf("invariant %s: error not terminal: %v", inv, types)
			}
			if index("done") >= 0 {
				t.Fatalf("invariant %s: done after error", inv)
			}
		case "result-pairs-match-calls-by-name":
			calls, results := map[string]int{}, map[string]int{}
			for _, f := range frames {
				name, _ := f.Payload["name"].(string)
				switch f.Type {
				case "tool_call":
					calls[name]++
				case "tool_result":
					results[name]++
				}
			}
			if len(calls) != len(results) {
				t.Fatalf("invariant %s: %v vs %v", inv, calls, results)
			}
			for k, v := range calls {
				if results[k] != v {
					t.Fatalf("invariant %s: %s %d vs %d", inv, k, v, results[k])
				}
			}
		case "at-most-one-action-event-per-turn":
			if n := indexAll(types, "draft"); n > 1 {
				t.Fatalf("invariant %s: %d draft events", inv, n)
			}
		case "draft-requires-action-identity":
			for _, f := range frames {
				if f.Type == "draft" && (f.ActionID == "" || f.ActionType == "" || f.DraftJSON == "") {
					t.Fatalf("invariant %s: draft lacks identity: %+v", inv, f)
				}
			}
		default:
			t.Fatalf("scenario %s: invariant %q not translatable — extend E4 explicitly", id, inv)
		}
	}
}

func indexAll(types []string, typ string) int {
	n := 0
	for _, ty := range types {
		if ty == typ {
			n++
		}
	}
	return n
}

func cbPayloadEqual(a, b map[string]any) bool {
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	var ma, mb map[string]any
	_ = json.Unmarshal(ja, &ma)
	_ = json.Unmarshal(jb, &mb)
	return cbJSONEqual(ma, mb)
}

func cbJSONEqual(a, b map[string]any) bool {
	ka, kb := make([]string, 0, len(a)), make([]string, 0, len(b))
	for k := range a {
		ka = append(ka, k)
	}
	for k := range b {
		kb = append(kb, k)
	}
	if len(ka) != len(kb) {
		return false
	}
	sort.Strings(ka)
	sort.Strings(kb)
	for i, k := range ka {
		if kb[i] != k {
			return false
		}
		av, bv := a[k], b[k]
		switch av2 := av.(type) {
		case map[string]any:
			bv2, ok := bv.(map[string]any)
			if !ok || !cbJSONEqual(av2, bv2) {
				return false
			}
		case string:
			if bv != av {
				return false
			}
		case bool:
			if bv != av {
				return false
			}
		case float64:
			bf, ok := bv.(float64)
			if !ok || bf != av2 {
				return false
			}
		default:
			if av != bv {
				return false
			}
		}
	}
	return true
}
