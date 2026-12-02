package ai

import "testing"

func TestUsageKeysAndItoa(t *testing.T) {
	if got := usageKey(7, "20261202"); got != "ai:usage:20261202:7" {
		t.Fatalf("usageKey = %s", got)
	}
	if got := globalUsageKey("20261202"); got != "ai:usage:20261202:global" {
		t.Fatalf("globalUsageKey = %s", got)
	}
	for _, tc := range []struct {
		n    int64
		want string
	}{{0, "0"}, {7, "7"}, {12345, "12345"}} {
		if got := itoa(tc.n); got != tc.want {
			t.Fatalf("itoa(%d) = %s", tc.n, got)
		}
	}
}
