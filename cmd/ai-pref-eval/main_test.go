package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
)

func TestFirstProductPrefersLongerName(t *testing.T) {
	for _, tc := range []struct {
		name string
		text string
		want string
	}{
		{name: "cloud boat", text: "首选云舟 M3，备选极光 Note 12", want: "云舟 M3"},
		{name: "star ring pro", text: "推荐星环 X1 Pro 旗舰", want: "星环 X1 Pro"},
		{name: "star ring base", text: "推荐星环 X1 均衡版", want: "星环 X1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := firstProduct(tc.text)
			if !ok || got != tc.want {
				t.Fatalf("firstProduct(%q) = %q/%v, want %q/true", tc.text, got, ok, tc.want)
			}
		})
	}
}

func TestLoadPreferenceSuite(t *testing.T) {
	suite, err := loadPreferenceSuite("../../deploy/eval/pref-cases.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if len(suite.Cases) < 2 {
		t.Fatalf("cases = %d, want multiple prompt cases", len(suite.Cases))
	}
	ids := map[string]bool{}
	prompts := map[string]bool{}
	for _, c := range suite.Cases {
		if ids[c.ID] {
			t.Fatalf("duplicate case id %q", c.ID)
		}
		ids[c.ID] = true
		prompts[c.Prompt] = true
		if c.ExpectedWith != "云舟 M3" || len(c.PreferredBrands) != 1 || c.PreferredBrands[0] != "云舟" {
			t.Fatalf("case %q has unexpected preference expectation: %+v", c.ID, c)
		}
	}
	if len(prompts) != len(suite.Cases) {
		t.Fatalf("prompts are not distinct: %+v", prompts)
	}
}

func TestLoadPreferenceSuiteRejectsInvalidCase(t *testing.T) {
	path := t.TempDir() + "/cases.yaml"
	content := "cases:\n  - id: bad\n    prompt: \"\"\n    preferred_brands: []\n    expect_with: \"\"\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadPreferenceSuite(path); err == nil {
		t.Fatal("invalid case accepted")
	}
}

func TestEvaluatePreferenceCase(t *testing.T) {
	c := preferenceCase{Prompt: "推荐一款手机", PreferredBrands: []string{"云舟"}, ExpectedWith: "云舟 M3"}
	for _, tc := range []struct {
		name    string
		without string
		with    string
		other   string
		cross   bool
		pass    bool
		checked bool
	}{
		{name: "preference changes baseline", without: "推荐极光 Note 12", with: "推荐云舟 M3", pass: true},
		{name: "baseline already preferred", without: "推荐云舟 M3", with: "推荐云舟 M3", pass: false},
		{name: "preference did not change answer", without: "推荐极光 Note 12", with: "推荐极光 Note 12", pass: false},
		{name: "cross-user receives own baseline", without: "推荐极光 Note 12", with: "推荐云舟 M3", other: "推荐极光 Note 12", cross: true, pass: true, checked: true},
		{name: "cross-user leaked preferred answer", without: "推荐极光 Note 12", with: "推荐云舟 M3", other: "推荐云舟 M3", cross: true, pass: false, checked: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := evaluatePreferenceCase(c, tc.without, tc.with, tc.other, tc.cross)
			if got.pass() != tc.pass || got.CheckedOther != tc.checked {
				t.Fatalf("pass=%v checked=%v, want %v/%v; result=%+v", got.pass(), got.CheckedOther, tc.pass, tc.checked, got)
			}
		})
	}
}

type fakePreferenceGateway struct {
	mu          sync.Mutex
	prefs       map[string][]string
	ignorePrefs bool
}

func (g *fakePreferenceGateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/api/v1/auth/login":
		var body struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Username == "" || body.Password == "" {
			http.Error(w, "bad login", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"access_token": "token-" + body.Username})
	case "/api/v1/ai/preferences":
		user := strings.TrimPrefix(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), "token-")
		g.mu.Lock()
		defer g.mu.Unlock()
		switch r.Method {
		case http.MethodPut:
			var body struct {
				PreferredBrands []string `json:"preferred_brands"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				http.Error(w, "bad preferences", http.StatusBadRequest)
				return
			}
			g.prefs[user] = body.PreferredBrands
		case http.MethodDelete:
			delete(g.prefs, user)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		_, _ = w.Write([]byte(`{"saved":true}`))
	case "/api/v1/ai/chat":
		user := strings.TrimPrefix(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), "token-")
		var body struct {
			Message string `json:"message"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad message", http.StatusBadRequest)
			return
		}
		g.mu.Lock()
		brands := append([]string(nil), g.prefs[user]...)
		g.mu.Unlock()
		answer := "推荐极光 Note 12"
		if !g.ignorePrefs && len(brands) > 0 && brands[0] == "云舟" {
			answer = "推荐云舟 M3"
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: " + `{"type":"delta","delta":` + jsonString(answer) + "}\n\n"))
	default:
		http.NotFound(w, r)
	}
}

func jsonString(s string) string {
	raw, _ := json.Marshal(s)
	return string(raw)
}

func runFakeGateway(t *testing.T, ignorePrefs bool) (*fakePreferenceGateway, string) {
	t.Helper()
	g := &fakePreferenceGateway{prefs: map[string][]string{}, ignorePrefs: ignorePrefs}
	srv := httptest.NewServer(g)
	t.Cleanup(srv.Close)
	return g, srv.URL
}

func TestRunPreferenceEvalAgainstGateway(t *testing.T) {
	g, gateway := runFakeGateway(t, false)
	err := run([]string{
		"-gateway", gateway,
		"-cases", "../../deploy/eval/pref-cases.yaml",
		"-user", "demo", "-password", "pw",
		"-other-user", "other", "-other-password", "pw",
	})
	if err != nil {
		t.Fatalf("run() error = %v", err)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.prefs) != 0 {
		t.Fatalf("preferences were not cleaned up: %+v", g.prefs)
	}
}

func TestRunPreferenceEvalFailsWhenPreferenceHasNoEffect(t *testing.T) {
	_, gateway := runFakeGateway(t, true)
	err := run([]string{
		"-gateway", gateway,
		"-cases", "../../deploy/eval/pref-cases.yaml",
		"-user", "demo", "-password", "pw",
	})
	if err == nil || !strings.Contains(err.Error(), "preference cases failed") {
		t.Fatalf("run() error = %v, want failed cases", err)
	}
}
