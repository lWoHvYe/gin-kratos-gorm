package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestExpandContextCaseVariables(t *testing.T) {
	c := caseSpec{
		ContextKind: "order",
		Contains:    []string{"{{order_no}}"},
		ContainsAny: []string{"{{status}}", "{{status_label}}"},
		NotContains: []string{"请提供订单号"},
	}
	expanded := expandCase(c, &evalContext{Vars: map[string]string{
		"order_no":     "ORD-1",
		"status":       "PAID",
		"status_label": "已支付",
	}})
	if expanded.Contains[0] != "ORD-1" {
		t.Fatalf("Contains = %v", expanded.Contains)
	}
	if expanded.ContainsAny[0] != "PAID" || expanded.ContainsAny[1] != "已支付" {
		t.Fatalf("ContainsAny = %v", expanded.ContainsAny)
	}
	if hasUnresolvedContextPlaceholder(expanded) {
		t.Fatalf("expanded case still has placeholders: %+v", expanded)
	}
	if !hasUnresolvedContextPlaceholder(c) {
		t.Fatal("template case was not detected as unresolved")
	}
}

func TestContextStatusLabels(t *testing.T) {
	if got := contextStatusLabel("order", "PAID"); got != "已支付" {
		t.Fatalf("order label = %q", got)
	}
	if got := contextStatusLabel("after_sale", "RETURNING"); got != "退货中" {
		t.Fatalf("after-sale label = %q", got)
	}
	if got := contextStatusLabel("order", "UNKNOWN"); got != "UNKNOWN" {
		t.Fatalf("unknown status should remain raw, got %q", got)
	}
}

func TestDiscoverOrderContext(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/orders":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"orders": []map[string]string{{"order_no": "ORD-1"}},
				"total":  1,
			})
		case "/api/v1/orders/ORD-1":
			_ = json.NewEncoder(w).Encode(map[string]string{
				"order_no": "ORD-1", "status": "PAID", "refund_status": "NONE",
				"refund_state": "NONE", "shipment_status": "UNSHIPPED",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	ctx, err := discoverContext(srv.URL, "token", "order")
	if err != nil {
		t.Fatal(err)
	}
	if ctx.Kind != "order" || ctx.Ref != "ORD-1" || ctx.Vars["order_no"] != "ORD-1" ||
		ctx.Vars["status"] != "PAID" || ctx.Vars["status_label"] != "已支付" {
		t.Fatalf("context = %+v", ctx)
	}
}

func TestDiscoverAfterSaleContext(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/after-sales":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"after_sales": []map[string]string{{"after_sale_no": "AS-1"}},
				"total":       1,
			})
		case "/api/v1/after-sales/AS-1":
			_ = json.NewEncoder(w).Encode(map[string]string{
				"after_sale_no": "AS-1", "order_no": "ORD-1", "status": "RETURNING", "refund_no": "REF-1",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	ctx, err := discoverContext(srv.URL, "token", "after_sale")
	if err != nil {
		t.Fatal(err)
	}
	if ctx.Kind != "after_sale" || ctx.Ref != "AS-1" || ctx.Vars["order_no"] != "ORD-1" ||
		ctx.Vars["status"] != "RETURNING" || ctx.Vars["refund_no"] != "REF-1" {
		t.Fatalf("context = %+v", ctx)
	}
}

func TestDiscoverContextFailsWithoutRecord(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"orders": []any{}, "total": 0})
	}))
	defer srv.Close()
	if _, err := discoverContext(srv.URL, "token", "order"); err == nil {
		t.Fatal("empty order list was accepted")
	}
}

func TestStreamSendsContextOnlyWhenProvided(t *testing.T) {
	gotCh := make(chan map[string]any, 2)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var got map[string]any
		_ = json.NewDecoder(r.Body).Decode(&got)
		gotCh <- got
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"type\":\"delta\",\"delta\":\"ok\"}\n\ndata: {\"type\":\"done\"}\n\n"))
	}))
	defer srv.Close()

	text, errText, _, err := stream(srv.URL, "token", "看看订单", "s1", &chatContextPayload{Kind: "order", Ref: "ORD-1"})
	if err != nil || text != "ok" || errText != "" {
		t.Fatalf("stream with context = %q/%q, %v", text, errText, err)
	}
	got := <-gotCh
	ctx, ok := got["context"].(map[string]any)
	if !ok || ctx["kind"] != "order" || ctx["ref"] != "ORD-1" {
		t.Fatalf("request context = %#v", got["context"])
	}

	_, _, _, err = stream(srv.URL, "token", "你好", "s2", nil)
	if err != nil {
		t.Fatal(err)
	}
	got = <-gotCh
	if _, ok := got["context"]; ok {
		t.Fatalf("no-context request included context: %#v", got)
	}
}
