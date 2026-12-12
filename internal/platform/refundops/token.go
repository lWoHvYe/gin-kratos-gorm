// Package refundops signs and verifies the short-lived command token that
// Order presents to AfterSales for a refund-ops ApplyCommand (ADR-0015 §11.4).
package refundops

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Claims is bound into the HMAC; every field except ExpiresAt is also checked
// against the RPC payload by the caller.
type Claims struct {
	OpID            string `json:"op_id"`
	AuthorizationID string `json:"authorization_id"`
	RefundID        string `json:"refund_id"`
	Action          string `json:"action"`
	Branch          string `json:"branch"`
	IssuedAtUnix    int64  `json:"issued_at_unix"`
	ExpiresAtUnix   int64  `json:"expires_at_unix"`
}

// TokenTTL is the maximum lifetime of a refund-ops command token.
const TokenTTL = 5 * time.Minute

// maxClockSkew tolerates a small issuer clock lead without accepting a token
// whose validity extends past the 5-minute TTL.
const maxClockSkew = 30 * time.Second

var (
	ErrMissingSecret = errors.New("refund-ops secret is not configured")
	ErrInvalidToken  = errors.New("refund-ops token is invalid")
	ErrExpired       = errors.New("refund-ops token is expired")
)

// Sign returns base64url(payload).base64url(hmac). The secret must be non-empty;
// callers fail closed when it is missing. The token TTL is at most 5 minutes
// (ADR-0015 §11.4).
func Sign(secret string, c Claims) (string, error) {
	return SignAt(secret, c, time.Now())
}

// SignAt is Sign with an explicit clock for tests and deterministic callers.
func SignAt(secret string, c Claims, now time.Time) (string, error) {
	if strings.TrimSpace(secret) == "" {
		return "", ErrMissingSecret
	}
	if c.IssuedAtUnix == 0 {
		c.IssuedAtUnix = now.Unix()
	}
	if err := validateClaims(c); err != nil {
		return "", err
	}
	payload, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(payload)
	return base64.RawURLEncoding.EncodeToString(payload) + "." +
		base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}

// Verify checks the signature with secret (and previous for rotation), then the
// expiry. It deliberately uses hmac.Equal for the signature comparison.
func Verify(secret, previous, token string, now time.Time) (Claims, error) {
	if strings.TrimSpace(secret) == "" {
		return Claims{}, ErrMissingSecret
	}
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return Claims{}, ErrInvalidToken
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return Claims{}, ErrInvalidToken
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Claims{}, ErrInvalidToken
	}
	if !matches(secret, payload, sig) && (strings.TrimSpace(previous) == "" || !matches(previous, payload, sig)) {
		return Claims{}, ErrInvalidToken
	}
	var c Claims
	if err := json.Unmarshal(payload, &c); err != nil {
		return Claims{}, ErrInvalidToken
	}
	if err := validateClaims(c); err != nil {
		return Claims{}, ErrInvalidToken
	}
	if c.IssuedAtUnix > now.Add(maxClockSkew).Unix() {
		return Claims{}, ErrInvalidToken
	}
	if now.Unix() > c.ExpiresAtUnix {
		return Claims{}, ErrExpired
	}
	if now.Unix() > c.IssuedAtUnix+int64(TokenTTL/time.Second) {
		return Claims{}, ErrExpired
	}
	return c, nil
}

func matches(secret string, payload, sig []byte) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(payload)
	return hmac.Equal(mac.Sum(nil), sig)
}

func validateClaims(c Claims) error {
	if c.OpID == "" || c.AuthorizationID == "" || c.RefundID == "" || c.Action == "" || c.Branch == "" {
		return fmt.Errorf("%w: missing claim", ErrInvalidToken)
	}
	if c.Action != "REARM" && c.Action != "ABANDON" && c.Action != "REPLAY" {
		return fmt.Errorf("%w: action", ErrInvalidToken)
	}
	if c.Branch != "APPLY" {
		return fmt.Errorf("%w: branch", ErrInvalidToken)
	}
	if c.IssuedAtUnix <= 0 || c.ExpiresAtUnix <= c.IssuedAtUnix {
		return fmt.Errorf("%w: expiry", ErrInvalidToken)
	}
	if c.ExpiresAtUnix-c.IssuedAtUnix > int64(TokenTTL/time.Second) {
		return fmt.Errorf("%w: ttl exceeds 5m", ErrInvalidToken)
	}
	return nil
}
