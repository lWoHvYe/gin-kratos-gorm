package seckill

import (
	"testing"
	"time"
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
