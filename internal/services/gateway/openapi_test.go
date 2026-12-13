package gateway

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

// TestOpenAPIDocumentedRoutesExist keeps docs/openapi/gateway.yaml honest in the
// reverse direction: every documented route must still be served. Undocumented
// routes are allowed (tracked in docs/architecture-review.md) so the spec can
// grow incrementally without blocking on documentation.
func TestOpenAPIDocumentedRoutesExist(t *testing.T) {
	gin.SetMode(gin.TestMode)
	manager := auth.NewManager(&config.Config{
		JWTSecret: "0123456789abcdef0123456789abcdef", JWTIssuer: "mall",
		AccessTTL: time.Minute, RefreshTTL: time.Hour,
	})
	engine := NewEngine(nil, manager, &Clients{}, Options{PaymentMockEnabled: true, AIEnabled: true})

	registered := make(map[string]bool, len(engine.Routes()))
	for _, route := range engine.Routes() {
		if !strings.HasPrefix(route.Path, "/api/v1/") {
			// Health/metrics endpoints are infrastructure, not API contract.
			continue
		}
		registered[route.Method+" "+normalizeParams(route.Path)] = true
	}

	spec := readOpenAPIKeys(t, "../../../docs/openapi/gateway.yaml")
	if len(spec) == 0 {
		t.Fatal("gateway.yaml has no paths")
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

func TestOpenAPIPublicSecurityAndDuplicateParams(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/openapi/gateway.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Paths map[string]map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	public := map[string]bool{
		"/api/v1/auth/login": true, "/api/v1/auth/register": true, "/api/v1/auth/refresh": true,
		"/api/v1/auth/logout": true, "/api/v1/categories": true, "/api/v1/brands": true,
		"/api/v1/products": true, "/api/v1/products/{id}": true, "/api/v1/skus/{id}": true,
		"/api/v1/seckill/activities": true, "/api/v1/seckill/activities/{id}": true,
		"/api/v1/ai/status": true,
	}
	for path, ops := range doc.Paths {
		if strings.Contains(path, "{param}") {
			t.Errorf("duplicate templated path in OpenAPI: %s", path)
		}
		if !public[path] {
			continue
		}
		for method, rawOp := range ops {
			if method == "parameters" {
				continue
			}
			op, ok := rawOp.(map[string]any)
			if !ok {
				continue
			}
			security, ok := op["security"].([]any)
			if !ok || len(security) != 0 {
				t.Errorf("public %s %s must have explicit security: []", strings.ToUpper(method), path)
			}
		}
	}
}
