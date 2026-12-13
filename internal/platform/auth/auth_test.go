package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"gin-kratos-gorm/internal/platform/config"
)

func manager(secret string, ttl time.Duration) *Manager {
	return NewManager(&config.Config{JWTSecret: secret, JWTIssuer: "test", AccessTTL: ttl})
}

func TestPassword(t *testing.T) {
	h, err := HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(h, "correct-horse") {
		t.Fatal("expected match")
	}
	if CheckPassword(h, "wrong") {
		t.Fatal("expected mismatch")
	}
	if _, err := HashPassword("short"); err == nil {
		t.Fatal("expected short password rejection")
	}
	if h, err := HashPassword(strings.Repeat("a", 72)); err != nil || h == strings.Repeat("a", 72) {
		t.Fatalf("72-byte password/hash: %v %q", err, h)
	}
	if _, err := HashPassword(strings.Repeat("a", 73)); err == nil {
		t.Fatal("expected >72-byte password rejection")
	}
}

func TestJWT(t *testing.T) {
	m := manager("0123456789abcdef", time.Hour)
	access, refresh, err := m.Generate(7, []string{"user"})
	if err != nil {
		t.Fatal(err)
	}
	if access == "" || len(refresh) != 64 {
		t.Fatalf("bad tokens: %q %q", access, refresh)
	}
	c, err := m.ParseBearer("Bearer " + access)
	if err != nil {
		t.Fatal(err)
	}
	if c.UserID != 7 || !HasRole(WithClaims(t.Context(), c), "user") {
		t.Fatalf("bad claims: %+v", c)
	}
	if _, err := m.Parse(access); err != nil {
		t.Fatal(err)
	}
	if _, err := manager("fedcba9876543210", time.Hour).Parse(access); err == nil {
		t.Fatal("expected wrong secret failure")
	}
}

func TestJWTRejectsIssuerExpiryTypeAndAlg(t *testing.T) {
	m := manager("0123456789abcdef", time.Hour)
	now := time.Now()
	cases := []struct {
		name  string
		token *jwt.Token
	}{
		{"wrong issuer", jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{UserID: 7, Type: "access", RegisteredClaims: jwt.RegisteredClaims{Issuer: "other", ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour))}})},
		{"expired", jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{UserID: 7, Type: "access", RegisteredClaims: jwt.RegisteredClaims{Issuer: "test", ExpiresAt: jwt.NewNumericDate(now.Add(-time.Minute))}})},
		{"missing expiry", jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{UserID: 7, Type: "access", RegisteredClaims: jwt.RegisteredClaims{Issuer: "test"}})},
		{"refresh type", jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{UserID: 7, Type: "refresh", RegisteredClaims: jwt.RegisteredClaims{Issuer: "test", ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour))}})},
		{"HS512", jwt.NewWithClaims(jwt.SigningMethodHS512, Claims{UserID: 7, Type: "access", RegisteredClaims: jwt.RegisteredClaims{Issuer: "test", ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour))}})},
	}
	for _, tc := range cases {
		raw, err := tc.token.SignedString([]byte("0123456789abcdef"))
		if err != nil {
			t.Fatalf("%s sign: %v", tc.name, err)
		}
		if _, err := m.Parse(raw); err == nil {
			t.Fatalf("%s token accepted", tc.name)
		}
	}
}
