package admin

import (
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/auth"
	"gin-kratos-gorm/internal/platform/config"

	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v3"
)

// TestOpenAPIAdminRoutesExist keeps docs/openapi/admin.yaml honest in the
// reverse direction: every documented route must still be served. Undocumented
// routes are allowed (tracked in docs/architecture-review.md) so the spec can
// grow incrementally without blocking on documentation.
func TestOpenAPIAdminRoutesExist(t *testing.T) {
	gin.SetMode(gin.TestMode)
	manager := auth.NewManager(&config.Config{
		JWTSecret: "0123456789abcdef0123456789abcdef", JWTIssuer: "mall",
		AccessTTL: time.Minute, RefreshTTL: time.Hour,
	})
	engine := NewEngine(nil, manager, &Clients{}, true)

	registered := make(map[string]bool, len(engine.Routes()))
	for _, route := range engine.Routes() {
		if !strings.HasPrefix(route.Path, "/api/admin/v1/") {
			// Health/metrics endpoints are infrastructure, not API contract.
			continue
		}
		registered[route.Method+" "+normalizeParams(route.Path)] = true
	}

	spec := readOpenAPIKeys(t, "../../../docs/openapi/admin.yaml")
	if len(spec) == 0 {
		t.Fatal("admin.yaml has no paths")
	}
	for key := range spec {
		if !registered[key] {
			t.Errorf("documented route is not served: %s", key)
		}
	}
	for key := range registered {
		if !spec[key] {
			t.Errorf("served route is not documented: %s", key)
		}
	}
	if len(spec) != len(registered) {
		t.Fatalf("route count: documented %d, served %d", len(spec), len(registered))
	}
}

var pathParam = regexp.MustCompile(`\{[^}]+\}`)

func normalizeParams(path string) string {
	path = pathParam.ReplaceAllString(path, ":param")
	// Gin also uses :name; collapse it so spec and router compare equal.
	return regexp.MustCompile(`:[A-Za-z_][A-Za-z0-9_]*`).ReplaceAllString(path, ":param")
}

func readOpenAPIKeys(t *testing.T, file string) map[string]bool {
	t.Helper()
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Paths map[string]map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse %s: %v", file, err)
	}
	out := make(map[string]bool)
	verbs := map[string]bool{"get": true, "post": true, "put": true, "patch": true, "delete": true}
	for path, ops := range doc.Paths {
		for method := range ops {
			if verbs[strings.ToLower(method)] {
				out[strings.ToUpper(method)+" "+normalizeParams(path)] = true
			}
		}
	}
	return out
}

func TestOpenAPIAdminNoDuplicateParams(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/openapi/admin.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Paths    map[string]map[string]any `yaml:"paths"`
		Security []map[string][]string     `yaml:"security"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Security) == 0 {
		t.Fatal("admin OpenAPI must declare global bearer security")
	}
	seen := map[string]bool{}
	for path := range doc.Paths {
		if strings.Contains(path, "{param}") || strings.Contains(path, ":") {
			t.Errorf("invalid/duplicate templated path: %s", path)
		}
		n := normalizeParams(path)
		if seen[n] {
			t.Errorf("duplicate normalized path: %s", path)
		}
		seen[n] = true
	}
}

func TestOpenAPIAdminSuccessCodes(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/openapi/admin.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Paths map[string]map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	expected := map[string]string{
		"POST /api/admin/v1/categories":                      "201",
		"POST /api/admin/v1/products":                        "201",
		"POST /api/admin/v1/campaigns":                       "201",
		"POST /api/admin/v1/promotions":                      "201",
		"POST /api/admin/v1/inventory/adjust":                "200",
		"POST /api/admin/v1/orders/{orderNo}/cancel":         "200",
		"POST /api/admin/v1/payments/{paymentNo}/verify":     "200",
		"POST /api/admin/v1/shipments/{shipmentNo}/ship":     "200",
		"POST /api/admin/v1/after-sales/{no}/approve":        "200",
		"POST /api/admin/v1/after-sales/{no}/receive":        "200",
		"POST /api/admin/v1/after-sales/{no}/refund":         "200",
		"POST /api/admin/v1/campaigns/{id}/status":           "200",
		"POST /api/admin/v1/promotions/{id}/status":          "200",
		"POST /api/admin/v1/seckill/activities/{id}/publish": "200",
		"POST /api/admin/v1/seckill/activities/{id}/pause":   "200",
		"POST /api/admin/v1/seckill/activities/{id}/warmup":  "200",
	}
	for key, want := range expected {
		parts := strings.SplitN(key, " ", 2)
		op, ok := doc.Paths[parts[1]][strings.ToLower(parts[0])].(map[string]any)
		if !ok {
			t.Fatalf("missing operation %s", key)
		}
		responses, _ := op["responses"].(map[string]any)
		got := ""
		for code := range responses {
			if strings.HasPrefix(code, "2") {
				got = code
			}
		}
		if got != want {
			t.Errorf("%s success code = %q, want %q", key, got, want)
		}
	}
}
