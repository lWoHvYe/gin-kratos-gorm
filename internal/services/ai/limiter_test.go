package ai

import (
	"context"
	"testing"
	"time"
)

func TestLimiterWithoutRedisIsNoop(t *testing.T) {
	l := newLimiter(nil, 0, 0)
	ok, err := l.Allow(context.Background(), 7)
	if err != nil || !ok {
		t.Fatalf("allow = %v, %v", ok, err)
	}
	l = newLimiter(nil, 1, time.Minute)
	if ok, err := l.Allow(context.Background(), 7); err != nil || !ok {
		t.Fatalf("allow = %v, %v", ok, err)
	}
}
