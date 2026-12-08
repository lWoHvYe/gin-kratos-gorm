package refundops

import (
	"strings"
	"testing"
	"time"
)

func TestSignVerify(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	c := Claims{OpID: "OP-1", AuthorizationID: "AUTH-1", RefundID: "REF-1", Action: "REARM", Branch: "APPLY",
		IssuedAtUnix: now.Unix(), ExpiresAtUnix: now.Add(5 * time.Minute).Unix()}
	token, err := SignAt("secret", c, now)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Verify("secret", "", token, now)
	if err != nil {
		t.Fatal(err)
	}
	if got != c {
		t.Fatalf("claims = %+v, want %+v", got, c)
	}
	if _, err := Verify("other", "", token, now); err == nil {
		t.Fatal("wrong secret accepted")
	}
	if _, err := Verify("secret", "", token, now.Add(6*time.Minute)); err == nil {
		t.Fatal("expired token accepted")
	}
	tooLong := c
	tooLong.ExpiresAtUnix = now.Add(6 * time.Minute).Unix()
	if _, err := SignAt("secret", tooLong, now); err == nil {
		t.Fatal("6m TTL accepted")
	}
	future := c
	future.IssuedAtUnix = now.Add(time.Minute).Unix()
	future.ExpiresAtUnix = future.IssuedAtUnix + 300
	futureToken, err := SignAt("secret", future, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Verify("secret", "", futureToken, now); err == nil {
		t.Fatal("future iat token accepted")
	}
	// Rotation: the previous secret verifies, the current secret signs.
	prev, _ := SignAt("prev", c, now)
	if _, err := Verify("secret", "prev", prev, now); err != nil {
		t.Fatalf("previous secret rejected: %v", err)
	}
}

func TestSignRejectsMissingSecretAndBadClaims(t *testing.T) {
	now := time.Now()
	c := Claims{OpID: "OP-1", AuthorizationID: "AUTH-1", RefundID: "REF-1", Action: "REARM", Branch: "APPLY",
		IssuedAtUnix: now.Unix(), ExpiresAtUnix: now.Add(time.Minute).Unix()}
	if _, err := Sign("", c); err == nil {
		t.Fatal("empty secret accepted")
	}
	bad := c
	bad.Branch = "OTHER"
	if _, err := Sign("secret", bad); err == nil || !strings.Contains(err.Error(), "branch") {
		t.Fatalf("branch error = %v", err)
	}
	if _, err := Verify("secret", "", "not-a-token", time.Now()); err == nil {
		t.Fatal("garbage token accepted")
	}
}
