package seckill

import (
	"context"
	"strings"
	"testing"

	"gin-kratos-gorm/internal/platform/metrics"

	dto "github.com/prometheus/client_model/go"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func staleQualificationGauge(t *testing.T, statusLabel, orderNoPresent string) float64 {
	t.Helper()
	var metric dto.Metric
	if err := metrics.SeckillQualificationStale.WithLabelValues(statusLabel, orderNoPresent).Write(&metric); err != nil {
		t.Fatalf("read stale gauge %s/%s: %v", statusLabel, orderNoPresent, err)
	}
	return metric.GetGauge().GetValue()
}

func staleOperatorQueryCounts(t *testing.T, h *expiryHarness) map[[2]string]int {
	t.Helper()
	rows, err := h.env.db.QueryContext(context.Background(), StaleQualificationQuery)
	if err != nil {
		t.Fatalf("execute stale operator query: %v", err)
	}
	defer func() { _ = rows.Close() }()
	counts := make(map[[2]string]int)
	for rows.Next() {
		var statusLabel, orderNoPresent string
		var count int
		if err := rows.Scan(&statusLabel, &orderNoPresent, &count); err != nil {
			t.Fatalf("scan stale operator query: %v", err)
		}
		counts[[2]string{statusLabel, orderNoPresent}] = count
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate stale operator query: %v", err)
	}
	return counts
}

// The stale gauge uses fixed thresholds ORDERING >5m and EXPIRING >2m, exposes
// status and order_no presence, clears when the row is no longer stale, and is
// backed by a read-only operator query that distinguishes empty order_no.
func TestSeckillQualificationRecoveryStaleMetricDistinguishesOrderNoAndThresholds(t *testing.T) {
	h := newExpiryHarness(t)

	_, orderingAbsent := h.seedQualification(t, "ORDERING", "")
	h.setUpdatedAtSecondsAgo(t, orderingAbsent, 360)
	_, orderingPresent := h.seedQualification(t, "ORDERING", "ORD-STALE")
	h.setUpdatedAtSecondsAgo(t, orderingPresent, 360)
	_, orderingBelow := h.seedQualification(t, "ORDERING", "")
	h.setUpdatedAtSecondsAgo(t, orderingBelow, 240)
	_, orderingFresh := h.seedQualification(t, "ORDERING", "")
	h.setUpdatedAtSecondsAgo(t, orderingFresh, 0)

	_, expiringAbsent := h.seedQualification(t, "EXPIRING", "")
	h.setUpdatedAtSecondsAgo(t, expiringAbsent, 180)
	_, expiringPresent := h.seedQualification(t, "EXPIRING", "ORD-EXPIRING")
	h.setUpdatedAtSecondsAgo(t, expiringPresent, 180)
	_, expiringBelow := h.seedQualification(t, "EXPIRING", "")
	h.setUpdatedAtSecondsAgo(t, expiringBelow, 90)

	_, issuedOld := h.seedQualification(t, "ISSUED", "")
	h.setUpdatedAtSecondsAgo(t, issuedOld, 600)

	h.svc.refreshStaleQualificationMetrics(context.Background())

	for _, tc := range []struct {
		status  string
		present string
		want    float64
	}{
		{status: "ORDERING", present: "false", want: 1},
		{status: "ORDERING", present: "true", want: 1},
		{status: "EXPIRING", present: "false", want: 1},
		{status: "EXPIRING", present: "true", want: 1},
	} {
		if got := staleQualificationGauge(t, tc.status, tc.present); got != tc.want {
			t.Fatalf("gauge %s/order_no_present=%s = %v, want %v", tc.status, tc.present, got, tc.want)
		}
	}

	trimmed := strings.ToUpper(strings.TrimSpace(StaleQualificationQuery))
	if !strings.HasPrefix(trimmed, "SELECT ") {
		t.Fatalf("StaleQualificationQuery must be a read-only SELECT, got %q", StaleQualificationQuery)
	}
	for _, forbidden := range []string{"UPDATE ", "DELETE ", "INSERT ", "REPLACE "} {
		if strings.Contains(trimmed, forbidden) {
			t.Fatalf("StaleQualificationQuery contains mutating statement %q", forbidden)
		}
	}
	counts := staleOperatorQueryCounts(t, h)
	for _, key := range [][2]string{
		{"ORDERING", "false"}, {"ORDERING", "true"},
		{"EXPIRING", "false"}, {"EXPIRING", "true"},
	} {
		if counts[key] != 1 {
			t.Fatalf("operator query count %v = %d, want 1", key, counts[key])
		}
	}
	if len(counts) != 4 {
		t.Fatalf("operator query returned %d groups, want 4: %+v", len(counts), counts)
	}

	// A row that stops being stale must clear its gauge on the next refresh.
	if _, err := h.env.db.Exec(`UPDATE seckill_qualifications
		SET status='ORDERED', updated_at=NOW(3) WHERE token_hash=?`, orderingAbsent); err != nil {
		t.Fatalf("move stale ORDERING row out of stale state: %v", err)
	}
	h.svc.refreshStaleQualificationMetrics(context.Background())
	if got := staleQualificationGauge(t, "ORDERING", "false"); got != 0 {
		t.Fatalf("ORDERING/false gauge after clearing = %v, want 0", got)
	}
	if got := staleQualificationGauge(t, "ORDERING", "true"); got != 1 {
		t.Fatalf("ORDERING/true gauge after unrelated clear = %v, want 1", got)
	}
}

// Refreshing the stale gauge and running an expiry cycle must not auto-release
// stale ORDERING rows (never expiry candidates) or an EXPIRING row whose Order
// authority cannot be read. No Inventory call, Redis compensation, or final
// state transition occurs from detection alone.
func TestSeckillQualificationRecoveryStaleDetectionDoesNotRelease(t *testing.T) {
	h := newExpiryHarness(t)

	orderingActivity, orderingToken := h.seedQualification(t, "ORDERING", "")
	h.setUpdatedAtSecondsAgo(t, orderingToken, 360)
	h.seedRedisMirror(t, orderingActivity, 7, orderingToken, 4)

	expiringActivity, expiringToken := h.seedQualification(t, "EXPIRING", "")
	h.setUpdatedAtSecondsAgo(t, expiringToken, 180)
	h.seedRedisMirror(t, expiringActivity, 7, expiringToken, 4)

	// Detection-only refresh.
	h.svc.refreshStaleQualificationMetrics(context.Background())
	if got := staleQualificationGauge(t, "ORDERING", "false"); got != 1 {
		t.Fatalf("ORDERING/false gauge = %v, want 1", got)
	}
	if got := staleQualificationGauge(t, "EXPIRING", "false"); got != 1 {
		t.Fatalf("EXPIRING/false gauge = %v, want 1", got)
	}
	if h.inventory.reservationCount() != 0 || h.inventory.holdCount() != 0 {
		t.Fatalf("inventory calls after detection-only refresh = reservation:%d hold:%d, want 0/0", h.inventory.reservationCount(), h.inventory.holdCount())
	}
	ordering := h.state(t, orderingToken)
	if ordering.status != "ORDERING" || ordering.version != 1 {
		t.Fatalf("ORDERING after detection-only refresh = %s version %d, want ORDERING version 1", ordering.status, ordering.version)
	}
	expiring := h.state(t, expiringToken)
	if expiring.status != "EXPIRING" || expiring.version != 1 {
		t.Fatalf("EXPIRING after detection-only refresh = %s version %d, want EXPIRING version 1", expiring.status, expiring.version)
	}
	for _, tc := range []struct {
		activityID int64
		token      string
	}{
		{activityID: orderingActivity, token: orderingToken},
		{activityID: expiringActivity, token: expiringToken},
	} {
		redisState := h.redisState(t, tc.activityID, 7, tc.token)
		if redisState.stock != 4 || !redisState.userPresent || !redisState.tokenPresent {
			t.Fatalf("redis mirror after detection-only refresh = %+v, want unchanged reservation", redisState)
		}
	}

	// An expiry cycle claims the lease-expired EXPIRING row but cannot resolve
	// its Order authority; both stale rows remain and nothing is released.
	h.orders.setError(status.Error(codes.Unavailable, "order authority unavailable"))
	h.svc.expireQualifications(context.Background())

	ordering = h.state(t, orderingToken)
	if ordering.status != "ORDERING" || ordering.version != 1 {
		t.Fatalf("ORDERING after expiry cycle = %s version %d, want ORDERING version 1 (never scanned)", ordering.status, ordering.version)
	}
	expiring = h.state(t, expiringToken)
	if expiring.status != "EXPIRING" || expiring.version != 2 {
		t.Fatalf("EXPIRING after failed Order read = %s version %d, want EXPIRING version 2 (claim only)", expiring.status, expiring.version)
	}
	if h.inventory.reservationCount() != 0 || h.inventory.holdCount() != 0 {
		t.Fatalf("inventory calls after stale expiry cycle = reservation:%d hold:%d, want 0/0", h.inventory.reservationCount(), h.inventory.holdCount())
	}
	for _, tc := range []struct {
		activityID int64
		token      string
	}{
		{activityID: orderingActivity, token: orderingToken},
		{activityID: expiringActivity, token: expiringToken},
	} {
		redisState := h.redisState(t, tc.activityID, 7, tc.token)
		if redisState.stock != 4 || !redisState.userPresent || !redisState.tokenPresent {
			t.Fatalf("redis mirror after stale expiry cycle = %+v, want unchanged reservation", redisState)
		}
	}
}
