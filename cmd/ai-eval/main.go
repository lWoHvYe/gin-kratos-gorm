// Command ai-eval runs a small live evaluation set against the assistant SSE
// endpoints. It is an integration tool, not part of `make verify`: it needs the
// deployed stack, demo data and (for real quality) a configured model provider.
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"gopkg.in/yaml.v3"
)

type caseSpec struct {
	ID           string   `yaml:"id"`
	Surface      string   `yaml:"surface"`
	Prompt       string   `yaml:"prompt"`
	Contains     []string `yaml:"contains"`
	ContainsAny  []string `yaml:"contains_any"`
	NotContains  []string `yaml:"not_contains"`
	MaxLatencyMS int      `yaml:"max_latency_ms"`
	ToolsAny     []string `yaml:"tools_any"`
	ContextKind  string   `yaml:"context_kind"`
}

type evalContext struct {
	Kind string
	Ref  string
	Vars map[string]string
}

type chatContextPayload struct {
	Kind string `json:"kind"`
	Ref  string `json:"ref"`
}

type suite struct {
	Cases []caseSpec `yaml:"cases"`
}

type event struct {
	Type  string `json:"type"`
	Delta string `json:"delta"`
	Tool  string `json:"tool"`
	Error string `json:"error"`
}

type result struct {
	ID       string   `json:"id"`
	Passed   bool     `json:"passed"`
	Latency  int64    `json:"latency_ms"`
	Chars    int      `json:"chars"`
	Tools    []string `json:"tools,omitempty"`
	Error    string   `json:"error,omitempty"`
	Failures []string `json:"failures,omitempty"`
	Snippet  string   `json:"snippet,omitempty"`
	Text     string   `json:"text,omitempty"`
}

func main() {
	var (
		casesPath   = flag.String("cases", "deploy/eval/ai-cases.yaml", "YAML case file")
		userURL     = flag.String("user-url", env("AI_EVAL_USER_URL", "http://127.0.0.1:18080"), "public BFF base URL")
		adminURL    = flag.String("admin-url", env("AI_EVAL_ADMIN_URL", "http://127.0.0.1:18081"), "admin BFF base URL")
		jsonOut     = flag.Bool("json", false, "print JSON report")
		repeat      = flag.Int("repeat", 1, "runs per case (for stability reporting)")
		minRate     = flag.Float64("min-pass-rate", 1.0, "minimum aggregate pass rate")
		retries     = flag.Int("retry-transport", 1, "retries for empty/interrupted provider streams")
		redisAddr   = flag.String("redis-addr", env("AI_EVAL_REDIS_ADDR", ""), "test-only Redis address for rate-limit reset")
		resetRL     = flag.Bool("reset-rate-limit", false, "test-only: clear ai:rl:* before each run")
		resetBudget = flag.Bool("reset-budget", false, "test-only: clear ai:usage:* before each run")
		delay       = flag.Duration("delay", 500*time.Millisecond, "pause between cases")
	)
	flag.Parse()

	raw, err := os.ReadFile(*casesPath)
	if err != nil {
		fatal(err)
	}
	var s suite
	if err := yaml.Unmarshal(raw, &s); err != nil {
		fatal(err)
	}
	if len(s.Cases) == 0 {
		fatal(fmt.Errorf("no cases in %s", *casesPath))
	}

	userToken, err := login(*userURL, env("AI_EVAL_USER", "demo"), env("AI_EVAL_PASSWORD", "user123"))
	if err != nil {
		fatal(fmt.Errorf("user login: %w", err))
	}
	adminToken := ""
	for _, c := range s.Cases {
		if c.Surface == "admin" {
			adminToken, err = login(*userURL, env("AI_EVAL_ADMIN", "admin"), env("AI_EVAL_ADMIN_PASSWORD", "admin123"))
			if err != nil {
				fatal(fmt.Errorf("admin login: %w", err))
			}
			break
		}
	}
	contexts := map[string]*evalContext{}
	for _, c := range s.Cases {
		if strings.TrimSpace(c.ContextKind) == "" {
			continue
		}
		if c.Surface == "admin" {
			fatal(fmt.Errorf("context_kind is only supported for the customer surface: %s", c.ID))
		}
		if c.ContextKind != "order" && c.ContextKind != "after_sale" {
			fatal(fmt.Errorf("case %s has unsupported context_kind %q", c.ID, c.ContextKind))
		}
		if _, ok := contexts[c.ContextKind]; ok {
			continue
		}
		ec, err := discoverContext(*userURL, userToken, c.ContextKind)
		if err != nil {
			fatal(fmt.Errorf("discover %s context: %w", c.ContextKind, err))
		}
		contexts[c.ContextKind] = ec
		fmt.Printf("context %s: %s (%s)\n", ec.Kind, ec.Ref, ec.Vars["status"])
	}

	var redisClient *redis.Client
	if *resetRL {
		if *redisAddr == "" {
			fatal(fmt.Errorf("-reset-rate-limit requires -redis-addr"))
		}
		redisClient = redis.NewClient(&redis.Options{Addr: *redisAddr})
		defer func() { _ = redisClient.Close() }()
	}
	results := make([]result, 0, len(s.Cases)*max(1, *repeat))
	runCases := *repeat
	if runCases < 1 {
		runCases = 1
	}
	for _, c := range s.Cases {
		expanded := expandCase(c, contexts[c.ContextKind])
		passes := 0
		var firstFailure result
		var latency int64
		for i := 0; i < runCases; i++ {
			if redisClient != nil {
				resetEvalLimits(context.Background(), redisClient, *resetBudget)
			}
			r := runCase(expanded, *userURL, *adminURL, userToken, adminToken, contexts[c.ContextKind])
			for attempt := 0; attempt < *retries && transportError(r.Error); attempt++ {
				r = runCase(expanded, *userURL, *adminURL, userToken, adminToken, contexts[c.ContextKind])
			}
			results = append(results, r)
			latency += r.Latency
			if r.Passed {
				passes++
			} else if firstFailure.ID == "" {
				firstFailure = r
			}
			time.Sleep(*delay)
		}
		fmt.Printf("%-18s %d/%d  avg=%5dms", c.ID, passes, runCases, latency/int64(runCases))
		if firstFailure.ID != "" {
			if firstFailure.Error != "" {
				fmt.Printf("  error=%s", firstFailure.Error)
			}
			if firstFailure.Snippet != "" {
				fmt.Printf("  text=%.100q", firstFailure.Snippet)
			}
			for _, f := range firstFailure.Failures {
				fmt.Printf("  ! %s", f)
			}
		}
		fmt.Println()
	}

	passed := 0
	for _, r := range results {
		if r.Passed {
			passed++
		}
	}
	rate := 0.0
	if len(results) > 0 {
		rate = float64(passed) / float64(len(results))
	}
	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(map[string]any{"runs": len(results), "passed": passed, "pass_rate": rate, "results": results})
	}
	specs := make(map[string]caseSpec, len(s.Cases))
	for _, c := range s.Cases {
		specs[c.ID] = c
	}
	toolTotal, toolPassed := 0, 0
	for _, r := range results {
		c, ok := specs[r.ID]
		if !ok || len(c.ToolsAny) == 0 {
			continue
		}
		toolTotal++
		for _, want := range c.ToolsAny {
			for _, got := range r.Tools {
				if got == want {
					toolPassed++
					goto nextResult
				}
			}
		}
	nextResult:
	}
	if toolTotal > 0 {
		fmt.Printf("tool-selection: %d/%d (%.1f%%)\n", toolPassed, toolTotal, float64(toolPassed)/float64(toolTotal)*100)
	}
	fmt.Printf("\nsummary: %d/%d passed (%.1f%%), repeat=%d\n", passed, len(results), rate*100, runCases)
	if rate < *minRate {
		os.Exit(1)
	}
}

func transportError(msg string) bool {
	return strings.Contains(msg, "empty assistant response") ||
		strings.Contains(msg, "stream interrupted") ||
		strings.Contains(msg, "unexpected EOF")
}

func resetEvalLimits(ctx context.Context, client *redis.Client, resetBudget bool) {
	for _, pattern := range []string{"ai:rl:*", "ai:usage:*"} {
		if pattern == "ai:usage:*" && !resetBudget {
			continue
		}
		iter := client.Scan(ctx, 0, pattern, 200).Iterator()
		for iter.Next(ctx) {
			_ = client.Del(ctx, iter.Val()).Err()
		}
	}
}

func runCase(c caseSpec, userURL, adminURL, userToken, adminToken string, context *evalContext) result {
	base, token := userURL, userToken
	path := "/api/v1/ai/chat"
	if c.Surface == "admin" {
		base, token = adminURL, adminToken
		path = "/api/admin/v1/ai/chat"
	}
	start := time.Now()
	session := fmt.Sprintf("eval-%s-%d", c.ID, time.Now().UnixNano())
	var chatContext *chatContextPayload
	if context != nil {
		chatContext = &chatContextPayload{Kind: context.Kind, Ref: context.Ref}
	}
	text, errText, tools, err := stream(base+path, token, c.Prompt, session, chatContext)
	r := result{ID: c.ID, Latency: time.Since(start).Milliseconds(), Chars: len([]rune(text)), Tools: tools}
	if err != nil {
		r.Error = err.Error()
		return r
	}
	if errText != "" {
		r.Error = errText
		return r
	}
	r.Snippet = text
	r.Text = text
	if hasUnresolvedContextPlaceholder(c) {
		r.Failures = append(r.Failures, "unresolved context placeholder")
	}
	low := strings.ToLower(text)
	for _, want := range c.Contains {
		if !strings.Contains(low, strings.ToLower(want)) {
			r.Failures = append(r.Failures, "missing "+want)
		}
	}
	if len(c.ContainsAny) > 0 {
		matched := false
		for _, want := range c.ContainsAny {
			if strings.Contains(low, strings.ToLower(want)) {
				matched = true
				break
			}
		}
		if !matched {
			r.Failures = append(r.Failures, "missing any of "+strings.Join(c.ContainsAny, " / "))
		}
	}
	if len(c.Contains)+len(c.ContainsAny)+len(c.NotContains)+len(c.ToolsAny) == 0 {
		r.Failures = append(r.Failures, "case has no semantic assertion")
	}
	for _, bad := range c.NotContains {
		if strings.Contains(low, strings.ToLower(bad)) {
			r.Failures = append(r.Failures, "unexpected "+bad)
		}
	}
	if len(c.ToolsAny) > 0 {
		found := false
		for _, want := range c.ToolsAny {
			for _, got := range tools {
				if got == want {
					found = true
					break
				}
			}
		}
		if !found {
			r.Failures = append(r.Failures, "no expected tool event: "+strings.Join(c.ToolsAny, "/"))
		}
	}
	if c.MaxLatencyMS > 0 && r.Latency > int64(c.MaxLatencyMS) {
		r.Failures = append(r.Failures, fmt.Sprintf("latency %dms > %dms", r.Latency, c.MaxLatencyMS))
	}
	r.Passed = len(r.Failures) == 0
	return r
}

func stream(url, token, prompt, session string, context *chatContextPayload) (string, string, []string, error) {
	payload := map[string]any{"message": prompt, "session_id": session}
	if context != nil {
		payload["context"] = context
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", "", nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := (&http.Client{Timeout: 120 * time.Second}).Do(req)
	if err != nil {
		return "", "", nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return "", "", nil, fmt.Errorf("http %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var text, errText strings.Builder
	var tools []string
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 64*1024), 2*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		var ev event
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &ev); err != nil {
			continue
		}
		switch ev.Type {
		case "delta":
			text.WriteString(ev.Delta)
		case "tool":
			tools = append(tools, ev.Tool)
		case "error":
			errText.WriteString(ev.Error)
		case "done":
			return text.String(), errText.String(), tools, nil
		}
	}
	if err := scanner.Err(); err != nil {
		return text.String(), errText.String(), tools, err
	}
	return text.String(), errText.String(), tools, nil
}

func expandCase(c caseSpec, context *evalContext) caseSpec {
	if context == nil || len(context.Vars) == 0 {
		return c
	}
	c.Contains = expandStrings(c.Contains, context.Vars)
	c.ContainsAny = expandStrings(c.ContainsAny, context.Vars)
	c.NotContains = expandStrings(c.NotContains, context.Vars)
	return c
}

func expandStrings(in []string, vars map[string]string) []string {
	if len(in) == 0 {
		return in
	}
	out := make([]string, len(in))
	for i, value := range in {
		for key, replacement := range vars {
			value = strings.ReplaceAll(value, "{{"+key+"}}", replacement)
		}
		out[i] = value
	}
	return out
}

func hasUnresolvedContextPlaceholder(c caseSpec) bool {
	if c.ContextKind == "" {
		return false
	}
	for _, list := range [][]string{c.Contains, c.ContainsAny, c.NotContains} {
		for _, value := range list {
			if strings.Contains(value, "{{") {
				return true
			}
		}
	}
	return false
}

func discoverContext(base, token, kind string) (*evalContext, error) {
	switch kind {
	case "order":
		var list struct {
			Orders []struct {
				OrderNo string `json:"order_no"`
			} `json:"orders"`
		}
		if err := getJSON(base+"/api/v1/orders?page=1&page_size=1", token, &list); err != nil {
			return nil, err
		}
		if len(list.Orders) == 0 || strings.TrimSpace(list.Orders[0].OrderNo) == "" {
			return nil, fmt.Errorf("no order is available for the current customer")
		}
		orderNo := strings.TrimSpace(list.Orders[0].OrderNo)
		var detail struct {
			OrderNo        string `json:"order_no"`
			Status         string `json:"status"`
			RefundStatus   string `json:"refund_status"`
			RefundState    string `json:"refund_state"`
			ShipmentStatus string `json:"shipment_status"`
		}
		if err := getJSON(base+"/api/v1/orders/"+url.PathEscape(orderNo), token, &detail); err != nil {
			return nil, err
		}
		if strings.TrimSpace(detail.OrderNo) == "" || strings.TrimSpace(detail.Status) == "" {
			return nil, fmt.Errorf("order detail is missing order_no/status")
		}
		return &evalContext{Kind: "order", Ref: detail.OrderNo, Vars: map[string]string{
			"order_no":        detail.OrderNo,
			"status":          detail.Status,
			"status_label":    contextStatusLabel("order", detail.Status),
			"refund_status":   detail.RefundStatus,
			"refund_state":    detail.RefundState,
			"shipment_status": detail.ShipmentStatus,
		}}, nil
	case "after_sale":
		var list struct {
			AfterSales []struct {
				AfterSaleNo string `json:"after_sale_no"`
			} `json:"after_sales"`
		}
		if err := getJSON(base+"/api/v1/after-sales?page=1&page_size=1", token, &list); err != nil {
			return nil, err
		}
		if len(list.AfterSales) == 0 || strings.TrimSpace(list.AfterSales[0].AfterSaleNo) == "" {
			return nil, fmt.Errorf("no after-sale is available for the current customer")
		}
		afterSaleNo := strings.TrimSpace(list.AfterSales[0].AfterSaleNo)
		var detail struct {
			AfterSaleNo string `json:"after_sale_no"`
			OrderNo     string `json:"order_no"`
			Status      string `json:"status"`
			RefundNo    string `json:"refund_no"`
		}
		if err := getJSON(base+"/api/v1/after-sales/"+url.PathEscape(afterSaleNo), token, &detail); err != nil {
			return nil, err
		}
		if strings.TrimSpace(detail.AfterSaleNo) == "" || strings.TrimSpace(detail.Status) == "" {
			return nil, fmt.Errorf("after-sale detail is missing after_sale_no/status")
		}
		return &evalContext{Kind: "after_sale", Ref: detail.AfterSaleNo, Vars: map[string]string{
			"after_sale_no": detail.AfterSaleNo,
			"order_no":      detail.OrderNo,
			"status":        detail.Status,
			"status_label":  contextStatusLabel("after_sale", detail.Status),
			"refund_no":     detail.RefundNo,
		}}, nil
	default:
		return nil, fmt.Errorf("unsupported context kind %q", kind)
	}
}

func getJSON(rawURL, token string, out any) error {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return fmt.Errorf("http %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func contextStatusLabel(kind, status string) string {
	labels := map[string]map[string]string{
		"order": {
			"PENDING_PAYMENT":    "待支付",
			"PAID":               "已支付",
			"ALLOCATED":          "已分配",
			"SHIPPED":            "已发货",
			"COMPLETED":          "已完成",
			"CANCELLED":          "已取消",
			"REFUNDING":          "退款中",
			"PARTIALLY_REFUNDED": "部分退款",
			"REFUNDED":           "已退款",
			"CLOSED":             "已关闭",
		},
		"after_sale": {
			"REQUESTED":       "已申请",
			"APPROVED":        "已通过",
			"REJECTED":        "已拒绝",
			"RETURNING":       "退货中",
			"RETURN_RECEIVED": "退货已收货",
			"REFUNDING":       "退款中",
			"REFUNDED":        "已退款",
		},
	}
	if label, ok := labels[kind][status]; ok {
		return label
	}
	return status
}

func login(base, user, password string) (string, error) {
	body, _ := json.Marshal(map[string]string{"username": user, "password": password})
	resp, err := http.Post(base+"/api/v1/auth/login", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return "", fmt.Errorf("http %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var reply struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&reply); err != nil {
		return "", err
	}
	if reply.AccessToken == "" {
		return "", fmt.Errorf("empty access token")
	}
	return reply.AccessToken, nil
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func passLabel(ok bool) string {
	if ok {
		return "PASS"
	}
	return "FAIL"
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "ai-eval:", err)
	os.Exit(2)
}
