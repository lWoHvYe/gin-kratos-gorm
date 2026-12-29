// Command ai-pref-eval runs a live preference A/B benchmark. For each prompt
// case it compares a no-memory baseline (preferences cleared) with a saved
// server-side preference, and can optionally verify that a second customer
// account does not inherit the first customer's preference.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type preferenceCase struct {
	ID              string   `yaml:"id"`
	Prompt          string   `yaml:"prompt"`
	PreferredBrands []string `yaml:"preferred_brands"`
	ExpectedWith    string   `yaml:"expect_with"`
}

type preferenceSuite struct {
	Cases []preferenceCase `yaml:"cases"`
}

type caseResult struct {
	BaselineFirst string
	WithFirst     string
	OtherFirst    string
	BaselineOK    bool
	WithOK        bool
	OtherOK       bool
	CheckedOther  bool
}

func (r caseResult) pass() bool {
	return r.BaselineOK && r.WithOK && (!r.CheckedOther || r.OtherOK)
}

// Longer product names come first so "星环 X1 Pro" is not reported as
// "星环 X1" when both share the same prefix.
var productNames = []string{
	"星环 Book Pro 16",
	"星环 Watch S2",
	"星环 X1 Pro",
	"星环 X1",
	"云舟 Pad 11",
	"云舟 M3",
	"极光 Note 12",
	"声谷 Air 3",
	"声谷 Max",
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("ai-pref-eval", flag.ContinueOnError)
	base := fs.String("gateway", env("AI_PREF_EVAL_GATEWAY", "http://127.0.0.1:18080"), "gateway BFF")
	casesPath := fs.String("cases", env("AI_PREF_EVAL_CASES", "deploy/eval/pref-cases.yaml"), "YAML preference cases")
	user := fs.String("user", env("AI_PREF_EVAL_USER", "demo"), "customer username")
	password := fs.String("password", env("AI_PREF_EVAL_PASSWORD", "user123"), "customer password")
	otherUser := fs.String("other-user", env("AI_PREF_EVAL_OTHER_USER", ""), "optional second customer for cross-user check")
	otherPassword := fs.String("other-password", env("AI_PREF_EVAL_OTHER_PASSWORD", ""), "password for other-user")
	if err := fs.Parse(args); err != nil {
		return err
	}

	suite, err := loadPreferenceSuite(*casesPath)
	if err != nil {
		return err
	}
	token, err := login(*base, *user, *password)
	if err != nil {
		return err
	}
	if err := clearPrefs(*base, token); err != nil {
		return err
	}
	defer func() { _ = clearPrefs(*base, token) }()

	crossUser := strings.TrimSpace(*otherUser) != ""
	var otherToken string
	if crossUser {
		if strings.TrimSpace(*otherUser) == strings.TrimSpace(*user) {
			return fmt.Errorf("other-user must differ from user")
		}
		if strings.TrimSpace(*otherPassword) == "" {
			return fmt.Errorf("other-user requires other-password")
		}
		otherToken, err = login(*base, strings.TrimSpace(*otherUser), *otherPassword)
		if err != nil {
			return err
		}
		if err := clearPrefs(*base, otherToken); err != nil {
			return err
		}
		defer func() { _ = clearPrefs(*base, otherToken) }()
	}

	failed := 0
	for _, tc := range suite.Cases {
		if err := clearPrefs(*base, token); err != nil {
			return fmt.Errorf("%s: clear preferences: %w", tc.ID, err)
		}
		without, err := chatWithRetry(*base, token, tc.Prompt, sessionID(tc.ID, "without"))
		if err != nil {
			return fmt.Errorf("%s: no-memory chat: %w", tc.ID, err)
		}
		if err := setPrefs(*base, token, tc.PreferredBrands); err != nil {
			return fmt.Errorf("%s: set preferences: %w", tc.ID, err)
		}
		with, err := chatWithRetry(*base, token, tc.Prompt, sessionID(tc.ID, "with"))
		if err != nil {
			return fmt.Errorf("%s: preference chat: %w", tc.ID, err)
		}
		if err := clearPrefs(*base, token); err != nil {
			return fmt.Errorf("%s: clear preferences after chat: %w", tc.ID, err)
		}

		otherText := ""
		if crossUser {
			if err := clearPrefs(*base, otherToken); err != nil {
				return fmt.Errorf("%s: clear other-user preferences: %w", tc.ID, err)
			}
			otherText, err = chatWithRetry(*base, otherToken, tc.Prompt, sessionID(tc.ID, "other"))
			if err != nil {
				return fmt.Errorf("%s: cross-user chat: %w", tc.ID, err)
			}
			if err := clearPrefs(*base, otherToken); err != nil {
				return fmt.Errorf("%s: clear other-user preferences after chat: %w", tc.ID, err)
			}
		}

		result := evaluatePreferenceCase(tc, without, with, otherText, crossUser)
		fmt.Printf("%s: no-memory first=%q (%v), with-preference first=%q (%v)",
			tc.ID, result.BaselineFirst, result.BaselineOK, result.WithFirst, result.WithOK)
		if crossUser {
			fmt.Printf(", other-user first=%q (%v)", result.OtherFirst, result.OtherOK)
		}
		if result.pass() {
			fmt.Println(" PASS")
			continue
		}
		fmt.Println(" FAIL")
		failed++
	}

	if failed > 0 {
		return fmt.Errorf("%d/%d preference cases failed", failed, len(suite.Cases))
	}
	fmt.Printf("PASS: %d prompt cases; cross-user=%v\n", len(suite.Cases), crossUser)
	return nil
}

func loadPreferenceSuite(path string) (preferenceSuite, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return preferenceSuite{}, err
	}
	var suite preferenceSuite
	if err := yaml.Unmarshal(raw, &suite); err != nil {
		return preferenceSuite{}, err
	}
	if len(suite.Cases) == 0 {
		return preferenceSuite{}, fmt.Errorf("no preference cases in %s", path)
	}
	seen := map[string]bool{}
	for i := range suite.Cases {
		c := &suite.Cases[i]
		if strings.TrimSpace(c.ID) == "" || strings.TrimSpace(c.Prompt) == "" || strings.TrimSpace(c.ExpectedWith) == "" || len(c.PreferredBrands) == 0 {
			return preferenceSuite{}, fmt.Errorf("case %d is missing id/prompt/expect_with/preferred_brands", i)
		}
		if seen[c.ID] {
			return preferenceSuite{}, fmt.Errorf("duplicate preference case id %q", c.ID)
		}
		seen[c.ID] = true
	}
	return suite, nil
}

func evaluatePreferenceCase(c preferenceCase, baseline, with, other string, checkOther bool) caseResult {
	baselineFirst, baselineFound := firstProduct(baseline)
	withFirst, withFound := firstProduct(with)
	result := caseResult{
		BaselineFirst: baselineFirst,
		WithFirst:     withFirst,
		BaselineOK:    baselineFound && baselineFirst != c.ExpectedWith,
		WithOK:        withFound && withFirst == c.ExpectedWith,
		OtherOK:       true,
		CheckedOther:  checkOther,
	}
	if checkOther {
		result.OtherFirst, result.OtherOK = firstProduct(other)
		result.OtherOK = result.OtherOK && result.OtherFirst != c.ExpectedWith
	}
	return result
}

func firstProduct(text string) (string, bool) {
	best, pos := "", len(text)+1
	for _, p := range productNames {
		if i := strings.Index(text, p); i >= 0 && i < pos {
			best, pos = p, i
		}
	}
	return best, best != ""
}

func sessionID(caseID, phase string) string {
	return fmt.Sprintf("pref-%s-%s-%d", caseID, phase, time.Now().UnixNano())
}

func chatWithRetry(base, token, prompt, session string) (string, error) {
	var last error
	for i := 0; i < 2; i++ {
		out, err := chat(base, token, prompt, session)
		if err == nil {
			return out, nil
		}
		last = err
		if !strings.Contains(err.Error(), "empty assistant response") && !strings.Contains(err.Error(), "interrupted") {
			break
		}
		time.Sleep(2 * time.Second)
	}
	return "", last
}

func chat(base, token, prompt, session string) (string, error) {
	body, _ := json.Marshal(map[string]string{"message": prompt, "session_id": session})
	req, _ := http.NewRequest(http.MethodPost, base+"/api/v1/ai/chat", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := (&http.Client{Timeout: 60 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("chat http %d", resp.StatusCode)
	}
	var out strings.Builder
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		var ev struct {
			Type  string `json:"type"`
			Delta string `json:"delta"`
			Error string `json:"error"`
		}
		if json.Unmarshal([]byte(line[6:]), &ev) != nil {
			continue
		}
		if ev.Type == "error" {
			return "", fmt.Errorf("%s", ev.Error)
		}
		out.WriteString(ev.Delta)
	}
	if err := sc.Err(); err != nil {
		return "", err
	}
	return out.String(), nil
}

func setPrefs(base, token string, brands []string) error {
	body, _ := json.Marshal(map[string]any{"preferred_brands": brands})
	req, _ := http.NewRequest(http.MethodPut, base+"/api/v1/ai/preferences", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("set prefs http %d", resp.StatusCode)
	}
	return nil
}

func clearPrefs(base, token string) error {
	req, _ := http.NewRequest(http.MethodDelete, base+"/api/v1/ai/preferences", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("clear prefs http %d", resp.StatusCode)
	}
	return nil
}

func login(base, username, password string) (string, error) {
	body, _ := json.Marshal(map[string]string{"username": username, "password": password})
	resp, err := http.Post(base+"/api/v1/auth/login", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("login http %d", resp.StatusCode)
	}
	var reply struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&reply); err != nil {
		return "", err
	}
	return reply.AccessToken, nil
}

func env(k, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return fallback
}
