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
		{name: "laptop", text: "推荐星环 Book Pro 16 创作本", want: "星环 Book Pro 16"},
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
	if len(suite.Cases) < 3 {
		t.Fatalf("cases = %d, want multiple prompt cases", len(suite.Cases))
	}
	ids := map[string]bool{}
	prompts := map[string]bool{}
	families := map[string]bool{}
	expected := map[string]bool{}
	for _, c := range suite.Cases {
		if ids[c.ID] {
			t.Fatalf("duplicate case id %q", c.ID)
		}
		ids[c.ID] = true
		prompts[c.Prompt] = true
		families[c.Family] = true
		expected[c.ExpectedWith] = true
		if found, ok := firstProduct(c.ExpectedWith); !ok || found != c.ExpectedWith {
			t.Fatalf("case %q expect_with %q is not a recognized product", c.ID, c.ExpectedWith)
		}
		if !productHasAnyBrand(c.ExpectedWith, c.PreferredBrands) {
			t.Fatalf("case %q expect_with %q does not match preferred brands", c.ID, c.ExpectedWith)
		}
	}
	if len(prompts) != len(suite.Cases) {
		t.Fatalf("prompts are not distinct: %+v", prompts)
	}
	if len(families) < 2 {
		t.Fatalf("families = %+v, want more than one prompt family", families)
	}
	if len(expected) < 2 {
		t.Fatalf("expected products = %+v, want more than one preference target", expected)
	}
}

func TestLoadPreferenceSuiteRejectsInvalidCase(t *testing.T) {
	valid := "cases:\n  - id: ok\n    family: phone-recommendation\n    prompt: \"推荐一款手机\"\n    preferred_brands: [\"云舟\"]\n    expect_with: \"云舟 M3\"\n"
	if _, err := writeAndLoadSuite(t, valid); err != nil {
		t.Fatalf("valid suite rejected: %v", err)
	}
	for name, content := range map[string]string{
		"missing family":  strings.Replace(valid, "family: phone-recommendation", "family: \"\"", 1),
		"unknown product": strings.Replace(valid, "expect_with: \"云舟 M3\"", "expect_with: \"不存在的型号\"", 1),
		"brand mismatch":  strings.Replace(valid, "expect_with: \"云舟 M3\"", "expect_with: \"极光 Note 12\"", 1),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := writeAndLoadSuite(t, content); err == nil {
				t.Fatal("invalid case accepted")
			}
		})
	}
}

func writeAndLoadSuite(t *testing.T, content string) (preferenceSuite, error) {
	t.Helper()
	path := t.TempDir() + "/cases.yaml"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return loadPreferenceSuite(path)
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
		{name: "baseline already prefers brand via another product", without: "推荐云舟 Pad 11", with: "推荐云舟 M3", pass: false},
		{name: "preference did not change answer", without: "推荐极光 Note 12", with: "推荐极光 Note 12", pass: false},
		{name: "cross-user receives own baseline", without: "推荐极光 Note 12", with: "推荐云舟 M3", other: "推荐极光 Note 12", cross: true, pass: true, checked: true},
		{name: "cross-user leaked preferred answer", without: "推荐极光 Note 12", with: "推荐云舟 M3", other: "推荐云舟 M3", cross: true, pass: false, checked: true},
		{name: "cross-user leaked another preferred-brand product", without: "推荐极光 Note 12", with: "推荐云舟 M3", other: "推荐云舟 Pad 11", cross: true, pass: false, checked: true},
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
	mu              sync.Mutex
	prefs           map[string][]string
	ignorePrefs     bool
	leakToOther     bool
	failDeleteAfter int
	deleteCount     int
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
			if g.failDeleteAfter > 0 && g.deleteCount >= g.failDeleteAfter {
				http.Error(w, "delete failed", http.StatusInternalServerError)
				return
			}
			g.deleteCount++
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
		if g.leakToOther && user != "demo" && len(g.prefs["demo"]) > 0 {
			brands = append([]string(nil), g.prefs["demo"]...)
		}
		g.mu.Unlock()
		answer := "推荐极光 Note 12"
		if strings.Contains(body.Message, "笔记本") {
			answer = "推荐远峰 Air 14"
			if !g.ignorePrefs && len(brands) > 0 && brands[0] == "星环" {
				answer = "推荐星环 Book Pro 16"
			}
		} else if !g.ignorePrefs && len(brands) > 0 && brands[0] == "云舟" {
			answer = "推荐云舟 M3"
		}
		w.Header().Set("Content-Type", "text/event-stream")
		runes := []rune(answer)
		mid := len(runes) / 2
		for _, part := range []string{string(runes[:mid]), string(runes[mid:])} {
			_, _ = w.Write([]byte("data: " + `{"type":"delta","delta":` + jsonString(part) + "}\n\n"))
		}
		_, _ = w.Write([]byte("data: {\"type\":\"attribution\"}\n\n"))
		_, _ = w.Write([]byte("data: {\"type\":\"done\"}\n\n"))
	default:
		http.NotFound(w, r)
	}
}

func jsonString(s string) string {
	raw, _ := json.Marshal(s)
	return string(raw)
}

func runFakeGateway(t *testing.T, configure ...func(*fakePreferenceGateway)) (*fakePreferenceGateway, string) {
	t.Helper()
	g := &fakePreferenceGateway{prefs: map[string][]string{}}
	for _, fn := range configure {
		fn(g)
	}
	srv := httptest.NewServer(g)
	t.Cleanup(srv.Close)
	return g, srv.URL
}

func evalArgs(gateway string) []string {
	return []string{
		"-gateway", gateway,
		"-cases", "../../deploy/eval/pref-cases.yaml",
		"-user", "demo", "-password", "pw",
	}
}

func TestRunPreferenceEvalAgainstGateway(t *testing.T) {
	g, gateway := runFakeGateway(t)
	args := append(evalArgs(gateway), "-other-user", "other", "-other-password", "pw")
	if err := run(args); err != nil {
		t.Fatalf("run() error = %v", err)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.prefs) != 0 {
		t.Fatalf("preferences were not cleaned up: %+v", g.prefs)
	}
}

func TestRunPreferenceEvalFailsOnCrossUserLeak(t *testing.T) {
	_, gateway := runFakeGateway(t, func(g *fakePreferenceGateway) { g.leakToOther = true })
	args := append(evalArgs(gateway), "-other-user", "other", "-other-password", "pw")
	err := run(args)
	if err == nil || !strings.Contains(err.Error(), "preference cases failed") {
		t.Fatalf("run() error = %v, want cross-user leakage failures", err)
	}
}

func TestRunPreferenceEvalFailsWhenPreferenceHasNoEffect(t *testing.T) {
	_, gateway := runFakeGateway(t, func(g *fakePreferenceGateway) { g.ignorePrefs = true })
	if err := run(evalArgs(gateway)); err == nil || !strings.Contains(err.Error(), "preference cases failed") {
		t.Fatalf("run() error = %v, want failed cases", err)
	}
}

func TestRunPreferenceEvalSurfacesFinalCleanupFailure(t *testing.T) {
	content := "cases:\n  - id: one\n    family: phone-recommendation\n    prompt: \"推荐一款手机\"\n    preferred_brands: [\"云舟\"]\n    expect_with: \"云舟 M3\"\n"
	path := t.TempDir() + "/cases.yaml"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	// Three deletes succeed (initial clear, per-case clear, after-chat clear);
	// the deferred final cleanup is the fourth and must surface its error.
	_, gateway := runFakeGateway(t, func(g *fakePreferenceGateway) { g.failDeleteAfter = 3 })
	args := []string{
		"-gateway", gateway,
		"-cases", path,
		"-user", "demo", "-password", "pw",
	}
	err := run(args)
	if err == nil || !strings.Contains(err.Error(), "final clear primary preferences") {
		t.Fatalf("run() error = %v, want final cleanup failure", err)
	}
}

func TestRunRejectsInvalidOtherUser(t *testing.T) {
	for _, tc := range []struct {
		name          string
		otherUser     string
		otherPassword string
		wantErr       string
	}{
		{name: "same user", otherUser: "demo", otherPassword: "pw", wantErr: "other-user must differ from user"},
		{name: "missing password", otherUser: "other", wantErr: "other-user requires other-password"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, gateway := runFakeGateway(t)
			args := append(evalArgs(gateway),
				"-other-user", tc.otherUser,
				"-other-password", tc.otherPassword,
			)
			err := run(args)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("run() error = %v, want %q", err, tc.wantErr)
			}
		})
	}
}

func TestExitCodeForHelp(t *testing.T) {
	if code := exitCode([]string{"-h"}); code != 0 {
		t.Fatalf("exitCode(-h) = %d, want 0", code)
	}
}
