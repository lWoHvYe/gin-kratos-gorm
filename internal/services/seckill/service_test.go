package seckill

import (
	"math"
	"strings"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
)

func TestValidateFields(t *testing.T) {
	if err := validateFields(1, 2, 100, 10, 1, 100, 200); err != nil {
		t.Fatalf("valid activity rejected: %v", err)
	}
	cases := []struct {
		name string
		err  error
	}{
		{"campaign", validateFields(0, 2, 100, 10, 1, 100, 200)},
		{"sku", validateFields(1, 0, 100, 10, 1, 100, 200)},
		{"price", validateFields(1, 2, 0, 10, 1, 100, 200)},
		{"stock", validateFields(1, 2, 100, 0, 1, 100, 200)},
		{"limit", validateFields(1, 2, 100, 10, 0, 100, 200)},
		{"window", validateFields(1, 2, 100, 10, 1, 200, 200)},
	}
	for _, tc := range cases {
		if tc.err == nil {
			t.Fatalf("%s: expected validation error", tc.name)
		}
	}
}

func TestValidateFieldsPerUserLimitExactlyOne(t *testing.T) {
	if err := validateFields(1, 2, 100, 10, 1, 100, 200); err != nil {
		t.Fatalf("per_user_limit=1 rejected: %v", err)
	}
	for _, limit := range []int32{0, -1, 2, math.MaxInt32} {
		err := validateFields(1, 2, 100, 10, limit, 100, 200)
		if !apperr.IsCode(err, apperr.CodeInvalidArgument) {
			t.Fatalf("per_user_limit=%d error = %v, want InvalidArgument", limit, err)
		}
		if !strings.Contains(err.Error(), "per_user_limit must be 1") {
			t.Fatalf("per_user_limit=%d error = %q, want explicit must-be-1 message", limit, err)
		}
	}

	// The limit predicate is reached before the later time-window predicate;
	// the exact-1 contract must produce the invalid-limit message in that case.
	err := validateFields(1, 2, 100, 10, 2, 200, 200)
	if !apperr.IsCode(err, apperr.CodeInvalidArgument) || !strings.Contains(err.Error(), "per_user_limit must be 1") {
		t.Fatalf("invalid limit with invalid window error = %v, want invalid per-user-limit error before time window", err)
	}
}

func TestWarmupKeysUseClusterHashTag(t *testing.T) {
	meta, stock := warmupKeys(42)
	if meta != "seckill:{42}:meta" || stock != "seckill:{42}:stock" {
		t.Fatalf("unexpected keys: %q %q", meta, stock)
	}
}

func TestTokenIsDeterministicAndHashed(t *testing.T) {
	s := &Service{tokenSecret: []byte("test-secret")}
	a := &activity{id: 7, version: 3}
	first := s.tokenFor(a, 42)
	second := s.tokenFor(a, 42)
	if first != second {
		t.Fatalf("token must be deterministic for idempotent retries")
	}
	if first == "" || len(hashToken(first)) != 64 {
		t.Fatalf("unexpected token/hash: %q %q", first, hashToken(first))
	}
	if first == s.tokenFor(a, 43) {
		t.Fatalf("token must bind to user")
	}
}

func TestWarmupTTLFor(t *testing.T) {
	now := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	if got := warmupTTLFor(now.Add(3*time.Hour), now); got != 5*time.Hour {
		t.Fatalf("positive warmup ttl = %s, want 5h", got)
	}
	for _, endAt := range []time.Time{now.Add(-warmupTTL), now.Add(-3 * time.Hour)} {
		if got := warmupTTLFor(endAt, now); got != warmupTTL {
			t.Fatalf("clamped warmup ttl for endAt %s = %s, want %s", endAt, got, warmupTTL)
		}
	}
	if got := warmupTTLFor(now.Add(-time.Hour), now); got != time.Hour {
		t.Fatalf("positive remaining warmup ttl = %s, want 1h", got)
	}
}
