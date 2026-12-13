package admin

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gin-kratos-gorm/internal/platform/auth"
	"gin-kratos-gorm/internal/platform/httpx"

	"github.com/gin-gonic/gin"
)

func TestAuditLogsMutationsOnly(t *testing.T) {
	var buf bytes.Buffer
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(httpx.RequestID(), func(c *gin.Context) {
		c.Request = c.Request.WithContext(auth.WithClaims(c.Request.Context(), &auth.Claims{UserID: 7}))
		c.Next()
	}, audit(slog.New(slog.NewTextHandler(&buf, nil))))
	r.POST("/api/admin/v1/x", func(c *gin.Context) { c.Status(http.StatusOK) })
	r.GET("/api/admin/v1/x", func(c *gin.Context) { c.Status(http.StatusOK) })

	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/admin/v1/x", nil))
	if strings.Contains(buf.String(), "admin audit") {
		t.Fatalf("GET must not be audited: %s", buf.String())
	}
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/api/admin/v1/x", nil))
	out := buf.String()
	for _, want := range []string{"admin audit", "user_id=7", "method=POST", "path=/api/admin/v1/x", "status=200", "request_id="} {
		if !strings.Contains(out, want) {
			t.Fatalf("audit missing %q: %s", want, out)
		}
	}
}
