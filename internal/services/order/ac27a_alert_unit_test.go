package order

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

// AC-27A IF: only an unshipped, non-cancelled group with permit CONSUMED and no
// valid PRE admission is an admission alert. The departure/cancellation guards
// and non-CONSUMED permits must not alert.
func TestAC27AAdmissionAlertPredicate(t *testing.T) {
	cases := []struct {
		name  string
		group *fulfillmentGroup
		want  bool
	}{
		{name: "nil", group: nil, want: false},
		{
			name:  "consumed without valid pre alerts",
			group: &fulfillmentGroup{Status: statusAllocated, PermitState: permitConsumed},
			want:  true,
		},
		{
			name:  "consumed with valid pre does not alert",
			group: &fulfillmentGroup{Status: statusAllocated, PermitState: permitConsumed, PreShipAdmission: true},
			want:  false,
		},
		{
			name:  "shipped guard wins",
			group: &fulfillmentGroup{Status: "SHIPPED", PermitState: permitConsumed},
			want:  false,
		},
		{
			name:  "received guard wins",
			group: &fulfillmentGroup{Status: "RECEIVED", PermitState: permitConsumed},
			want:  false,
		},
		{
			name:  "cancelled guard wins",
			group: &fulfillmentGroup{Status: statusCancelled, PermitState: permitConsumed},
			want:  false,
		},
		{
			name:  "revoked permit does not alert",
			group: &fulfillmentGroup{Status: statusAllocated, PermitState: permitRevoked},
			want:  false,
		},
		{
			name:  "none permit does not alert",
			group: &fulfillmentGroup{Status: statusAllocated, PermitState: permitNone},
			want:  false,
		},
		{
			name:  "granted permit does not alert",
			group: &fulfillmentGroup{Status: statusAllocated, PermitState: permitGranted},
			want:  false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ac27aNeedsAdmissionAlert(tc.group); got != tc.want {
				t.Fatalf("ac27aNeedsAdmissionAlert(%+v) = %v, want %v", tc.group, got, tc.want)
			}
		})
	}
}

// The read-path observer increments exactly once per group needing attention;
// a valid PRE and the guards contribute nothing.
func TestAC27AAdmissionAlertCounter(t *testing.T) {
	before := ac27aAlertCounterValue(t)
	groups := []*fulfillmentGroup{
		{GroupNo: "G1", Status: statusAllocated, PermitState: permitConsumed},
		{GroupNo: "G2", Status: statusAllocated, PermitState: permitConsumed, PreShipAdmission: true},
		{GroupNo: "G3", Status: "SHIPPED", PermitState: permitConsumed},
		{GroupNo: "G4", Status: statusCancelled, PermitState: permitConsumed},
		{GroupNo: "G5", Status: statusAllocated, PermitState: permitRevoked},
		{GroupNo: "G6", Status: statusAllocated, PermitState: permitNone},
	}
	observeAC27AAdmissionAlerts(groups)
	after := ac27aAlertCounterValue(t)
	if got, want := after-before, 1.0; got != want {
		t.Fatalf("alert counter delta = %v, want %v", got, want)
	}
}

func ac27aAlertCounterValue(t *testing.T) float64 {
	t.Helper()
	families, err := prometheus.DefaultGatherer.Gather()
	if err != nil {
		t.Fatal(err)
	}
	for _, family := range families {
		if family.GetName() != "mall_order_ac27a_consumed_without_valid_pre_total" {
			continue
		}
		rows := family.GetMetric()
		if len(rows) == 0 {
			return 0
		}
		return rows[0].GetCounter().GetValue()
	}
	t.Fatal("AC-27A alert counter is not registered")
	return 0
}
