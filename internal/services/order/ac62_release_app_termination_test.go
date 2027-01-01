package order

import (
	"context"
	"strings"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// TestAC62ReleaseRequiresAppTermination covers AC-62 ②/①: a TCC
// refund_applications row must be FAILED_PERMANENT (Step 1 abandon) for the
// FAILED_PERMANENT/MANUAL_ABANDON trigger, or REJECTED/CANCELLED for the
// USER_WITHDRAW/BUSINESS_REJECT trigger. A PENDING application must never be
// released by a bare MANUAL_ABANDON reason, and release must preserve the
// application's original termination record.
func TestAC62ReleaseRequiresAppTermination(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name       string
		orderNo    string
		paymentNo  string
		appState   string
		reasonCode string
		wantOK     bool
	}{
		{"pending-manual-abandon", "ORD-AC62-1", "PAY-AC62-1", "PENDING", "MANUAL_ABANDON", false},
		{"failed-manual-abandon", "ORD-AC62-2", "PAY-AC62-2", "FAILED_PERMANENT", "MANUAL_ABANDON", true},
		{"rejected-user-withdraw", "ORD-AC62-3", "PAY-AC62-3", "REJECTED", "USER_WITHDRAW", true},
		{"failed-user-withdraw", "ORD-AC62-4", "PAY-AC62-4", "FAILED_PERMANENT", "USER_WITHDRAW", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, _, _, refundID := tccReviewFixture(t, tc.orderNo, tc.paymentNo)
			db := svc.db
			if _, err := svc.TccCancelMarkPaid(ctx, &pb.TccPaymentRequest{
				OrderNo: tc.orderNo, PaymentNo: tc.paymentNo, PaidCent: 10000,
			}); err == nil {
				t.Fatal("expected TCC MANUAL_HOLD first")
			}
			if _, err := db.Exec(`UPDATE refund_applications
				SET state = ?, version = version + 1, updated_at = NOW(3)
				WHERE refund_id = ?`, tc.appState, refundID); err != nil {
				t.Fatalf("set application state: %v", err)
			}

			req := releaseRequest(refundID, 10000)
			req.OrderNo = tc.orderNo
			req.GroupNo = "G1"
			req.ReasonCode = tc.reasonCode

			res, err := svc.ReleaseRefundCommitment(ctx, req)
			if tc.wantOK {
				if err != nil {
					t.Fatalf("release: %v", err)
				}
				if res.State != commitmentReleased {
					t.Fatalf("release state = %s, want RELEASED", res.State)
				}
			} else {
				if err == nil {
					t.Fatal("release accepted an application that is not in a legal termination state")
				}
				if !strings.Contains(err.Error(), "REFUND_RELEASE_NOT_AUTHORIZED") {
					t.Fatalf("release error = %v, want REFUND_RELEASE_NOT_AUTHORIZED", err)
				}
				var state string
				if err := db.QueryRow(`SELECT state FROM order_refund_commitments WHERE refund_id = ?`, refundID).Scan(&state); err != nil {
					t.Fatal(err)
				}
				if state != commitmentReserved {
					t.Fatalf("commitment = %s, want RESERVED after rejected release", state)
				}
				var releases int
				if err := db.QueryRow(`SELECT COUNT(*) FROM refund_commitment_releases WHERE refund_id = ?`, refundID).Scan(&releases); err != nil {
					t.Fatal(err)
				}
				if releases != 0 {
					t.Fatalf("release rows = %d, want 0", releases)
				}
			}

			// AC-62 postcondition: release never rewrites the application's
			// original termination record (FAILED_PERMANENT or REJECTED).
			var appState string
			if err := db.QueryRow(`SELECT state FROM refund_applications WHERE refund_id = ?`, refundID).Scan(&appState); err != nil {
				t.Fatal(err)
			}
			if appState != tc.appState {
				t.Fatalf("application state = %s, want %s preserved", appState, tc.appState)
			}
			// Release must not touch the admission (still REVIEW) either.
			var admResult, admState string
			if err := db.QueryRow(`SELECT result, state FROM order_refund_admissions WHERE refund_id = ?`, refundID).
				Scan(&admResult, &admState); err != nil {
				t.Fatal(err)
			}
			if admResult != refundReviewRequired || admState != refundPending {
				t.Fatalf("admission = %s/%s, want REVIEW_REQUIRED/PENDING_REMOTE", admResult, admState)
			}
		})
	}
}
