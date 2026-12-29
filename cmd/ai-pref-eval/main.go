// Command ai-pref-eval runs a live preference A/B benchmark. For each prompt
// case it compares a no-memory baseline (preferences cleared) with a saved
// server-side preference. With a second customer account it checks that the
// second account does not inherit the first account's still-saved preference.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const httpTimeout = 130 * time.Second

var httpClient = &http.Client{Timeout: httpTimeout}

type preferenceCase struct {
	ID              string   `yaml:"id"`
	Family          string   `yaml:"family"`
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

// Longer names come before their prefixes (for example "星环 X1 Pro" before
// "星环 X1") so a shared prefix is reported as the longer product.
var productNames = []string{
	"星环 Book Pro 16",
	"星环 X1 Pro",
	"星环 X1",
	"星环 Watch S2",
	"云舟 Pad 11",
	"云舟 M3",
	"极光 Note 12",
	"声谷 Air 3",
	"声谷 Max",
	"远峰 Air 14",
	"远峰 View 27",
	"清风 452L 十字对开门冰箱",
	"清风 10kg 洗烘一体洗衣机",
	"清风 1.5 匹新一级能效空调",
	"山野 精品咖啡豆 500g",
	"山野 每日坚果 30 袋",
	"素研 玻尿酸保湿面霜 50g",
	"眠川 天然乳胶护颈枕",
}

func main() {
	os.Exit(exitCode(os.Args[1:]))
}

func exitCode(args []string) int {
	err := run(args)
	if err == nil || errors.Is(err, flag.ErrHelp) {
		return 0
	}
	fmt.Fprintln(os.Stderr, err)
	return 2
}

func run(args []string) (err error) {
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
	defer func() {
		if cerr := clearPrefs(*base, token); cerr != nil {
			wrapped := fmt.Errorf("final clear primary preferences: %w", cerr)
			if err == nil {
				err = wrapped
			} else {
				err = errors.Join(err, wrapped)
			}
		}
	}()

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
		defer func() {
			if cerr := clearPrefs(*base, otherToken); cerr != nil {
				wrapped := fmt.Errorf("final clear other-user preferences: %w", cerr)
				if err == nil {
					err = wrapped
				} else {
					err = errors.Join(err, wrapped)
				}
			}
		}()
	}

	failed := 0
	seenFamilies := map[string]bool{}
	for _, tc := range suite.Cases {
		seenFamilies[tc.Family] = true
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

		otherText := ""
		if crossUser {
			if err := clearPrefs(*base, otherToken); err != nil {
				return fmt.Errorf("%s: clear other-user preferences: %w", tc.ID, err)
			}
			// The primary customer's preference is intentionally still saved
			// here: the second customer must not see it.
			otherText, err = chatWithRetry(*base, otherToken, tc.Prompt, sessionID(tc.ID, "other"))
			if err != nil {
				return fmt.Errorf("%s: cross-user chat: %w", tc.ID, err)
			}
			if err := clearPrefs(*base, otherToken); err != nil {
				return fmt.Errorf("%s: clear other-user preferences after chat: %w", tc.ID, err)
			}
		}
		if err := clearPrefs(*base, token); err != nil {
			return fmt.Errorf("%s: clear preferences after chat: %w", tc.ID, err)
		}

		result := evaluatePreferenceCase(tc, without, with, otherText, crossUser)
		fmt.Printf("%s [%s]: no-memory first=%q (%v), with-preference first=%q (%v)",
			tc.ID, tc.Family, result.BaselineFirst, result.BaselineOK, result.WithFirst, result.WithOK)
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
	fmt.Printf("PASS: %d prompt cases across %d families; cross-user=%v\n", len(suite.Cases), len(seenFamilies), crossUser)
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
		if strings.TrimSpace(c.ID) == "" || strings.TrimSpace(c.Family) == "" || strings.TrimSpace(c.Prompt) == "" || strings.TrimSpace(c.ExpectedWith) == "" || len(c.PreferredBrands) == 0 {
			return preferenceSuite{}, fmt.Errorf("case %d is missing id/family/prompt/expect_with/preferred_brands", i)
		}
		if seen[c.ID] {
			return preferenceSuite{}, fmt.Errorf("duplicate preference case id %q", c.ID)
		}
		seen[c.ID] = true
		if found, ok := firstProduct(c.ExpectedWith); !ok || found != c.ExpectedWith {
			return preferenceSuite{}, fmt.Errorf("case %q expect_with %q is not a recognized product", c.ID, c.ExpectedWith)
		}
		if !productHasAnyBrand(c.ExpectedWith, c.PreferredBrands) {
			return preferenceSuite{}, fmt.Errorf("case %q expect_with %q does not match preferred brands", c.ID, c.ExpectedWith)
		}
	}
	return suite, nil
}

func evaluatePreferenceCase(c preferenceCase, baseline, with, other string, checkOther bool) caseResult {
	baselineFirst, baselineFound := firstProduct(baseline)
	withFirst, withFound := firstProduct(with)
	result := caseResult{
		BaselineFirst: baselineFirst,
		WithFirst:     withFirst,
		BaselineOK:    baselineFound && !productHasAnyBrand(baselineFirst, c.PreferredBrands),
		WithOK:        withFound && withFirst == c.ExpectedWith,
		OtherOK:       true,
		CheckedOther:  checkOther,
	}
	if checkOther {
		result.OtherFirst, result.OtherOK = firstProduct(other)
		result.OtherOK = result.OtherOK && !productHasAnyBrand(result.OtherFirst, c.PreferredBrands)
	}
	return result
}

func productHasAnyBrand(product string, brands []string) bool {
	if product == "" {
		return false
	}
	for _, brand := range brands {
		if brand = strings.TrimSpace(brand); brand != "" && strings.Contains(product, brand) {
			return true
		}
	}
	return false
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
	resp, err := httpClient.Do(req)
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
	resp, err := httpClient.Do(req)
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
	resp, err := httpClient.Do(req)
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
	resp, err := httpClient.Post(base+"/api/v1/auth/login", "application/json", bytes.NewReader(body))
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
