package order

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"
)

func commitmentStateVersion(t *testing.T, db *sql.DB, refundID string) (string, int64) {
	t.Helper()
	var state string
	var version int64
	if err := db.QueryRow(`SELECT state, version FROM order_refund_commitments WHERE refund_id = ?`, refundID).
		Scan(&state, &version); err != nil {
		t.Fatal(err)
	}
	return state, version
}

// AC-62: every rejection path must leave the ledger untouched. Keeping the
// expected (state, version, release rows) in one table means a newly added or
// re-ordered rejection path cannot silently skip the assertion.
func TestAC62ReleaseMatrixZeroState(t *testing.T) {
	type matrixCase struct {
		name             string
		commitment       string
		amount           int64 // defaults to 1000; >= 100000 requires a second reviewer
		mutate           func(req *RefundCommitmentReleaseRequest)
		setup            func(t *testing.T, db *sql.DB)
		afterReq         func(t *testing.T, db *sql.DB, req *RefundCommitmentReleaseRequest)
		wantErr          string // empty means "any error is enough"
		wantState        string
		wantVersion      int64
		wantRelease      int
		wantNoCommitment bool
	}
	cases := []matrixCase{
		{name: "settled commitment", commitment: commitmentSettled, wantErr: "REFUND_COMMITMENT_CONFLICT",
			wantState: commitmentSettled, wantVersion: 1, wantRelease: 0},
		{name: "missing reviewer", commitment: commitmentReserved, amount: 100000,
			mutate:  func(req *RefundCommitmentReleaseRequest) { req.ReviewedBy = "" },
			wantErr: "REFUND_RELEASE_NOT_AUTHORIZED", wantState: commitmentReserved, wantVersion: 1, wantRelease: 0},
		{name: "same-person review", commitment: commitmentReserved, amount: 100000,
			mutate:    func(req *RefundCommitmentReleaseRequest) { req.ReviewedBy = req.AuthorizedBy },
			wantState: commitmentReserved, wantVersion: 1, wantRelease: 0},
		{name: "expired authorization", commitment: commitmentReserved,
			mutate:  func(req *RefundCommitmentReleaseRequest) { req.ExpiresAt = time.Now().UTC().Add(-time.Minute) },
			wantErr: "REFUND_RELEASE_NOT_AUTHORIZED", wantState: commitmentReserved, wantVersion: 1, wantRelease: 0},
		{name: "amount mismatch", commitment: commitmentReserved,
			mutate:  func(req *RefundCommitmentReleaseRequest) { req.AmountCent = 999 },
			wantErr: "REFUND_COMMITMENT_CONFLICT", wantState: commitmentReserved, wantVersion: 1, wantRelease: 0},
		{name: "order mismatch", commitment: commitmentReserved,
			mutate:    func(req *RefundCommitmentReleaseRequest) { req.OrderNo = "ORD-OTHER" },
			wantState: commitmentReserved, wantVersion: 1, wantRelease: 0},
		{name: "group mismatch", commitment: commitmentReserved,
			mutate:    func(req *RefundCommitmentReleaseRequest) { req.GroupNo = "G2" },
			wantState: commitmentReserved, wantVersion: 1, wantRelease: 0},
		{name: "trigger without application", commitment: commitmentReserved,
			mutate:    func(req *RefundCommitmentReleaseRequest) { req.ReasonCode = "BUSINESS_REJECT" },
			wantState: commitmentReserved, wantVersion: 1, wantRelease: 0},
		{name: "trigger with pending application", commitment: commitmentReserved,
			mutate: func(req *RefundCommitmentReleaseRequest) { req.ReasonCode = "BUSINESS_REJECT" },
			setup: func(t *testing.T, db *sql.DB) {
				if _, err := db.Exec(`INSERT INTO refund_applications (refund_id, source, order_no, state)
					VALUES ('R-MATRIX','aftersale','ORD-REL','PENDING')`); err != nil {
					t.Fatal(err)
				}
			},
			wantState: commitmentReserved, wantVersion: 1, wantRelease: 0},
		// Input-validation branches of validateReleaseAuthorization.
		{name: "missing release_id", commitment: commitmentReserved,
			mutate:    func(req *RefundCommitmentReleaseRequest) { req.ReleaseID = "" },
			wantState: commitmentReserved, wantVersion: 1, wantRelease: 0},
		{name: "missing refund_id", commitment: commitmentReserved,
			mutate:    func(req *RefundCommitmentReleaseRequest) { req.RefundID = "" },
			wantState: commitmentReserved, wantVersion: 1, wantRelease: 0},
		{name: "missing authorization_id", commitment: commitmentReserved,
			mutate:    func(req *RefundCommitmentReleaseRequest) { req.AuthorizationID = "" },
			wantState: commitmentReserved, wantVersion: 1, wantRelease: 0},
		{name: "missing operator", commitment: commitmentReserved,
			mutate:    func(req *RefundCommitmentReleaseRequest) { req.Operator = "" },
			wantState: commitmentReserved, wantVersion: 1, wantRelease: 0},
		{name: "missing authorized_by", commitment: commitmentReserved,
			mutate:    func(req *RefundCommitmentReleaseRequest) { req.AuthorizedBy = "" },
			wantState: commitmentReserved, wantVersion: 1, wantRelease: 0},
		{name: "missing evidence_ref", commitment: commitmentReserved,
			mutate:    func(req *RefundCommitmentReleaseRequest) { req.EvidenceRef = "" },
			wantState: commitmentReserved, wantVersion: 1, wantRelease: 0},
		{name: "non-positive amount", commitment: commitmentReserved,
			mutate:    func(req *RefundCommitmentReleaseRequest) { req.AmountCent = 0 },
			wantState: commitmentReserved, wantVersion: 1, wantRelease: 0},
		{name: "illegal reason code", commitment: commitmentReserved,
			mutate:    func(req *RefundCommitmentReleaseRequest) { req.ReasonCode = "NOT_A_REASON" },
			wantState: commitmentReserved, wantVersion: 1, wantRelease: 0},
		{name: "zero authorized_at", commitment: commitmentReserved,
			mutate:    func(req *RefundCommitmentReleaseRequest) { req.AuthorizedAt = time.Time{} },
			wantState: commitmentReserved, wantVersion: 1, wantRelease: 0},
		{name: "future authorized_at", commitment: commitmentReserved,
			mutate:    func(req *RefundCommitmentReleaseRequest) { req.AuthorizedAt = time.Now().UTC().Add(2 * time.Hour) },
			wantState: commitmentReserved, wantVersion: 1, wantRelease: 0},
		{name: "zero expires_at", commitment: commitmentReserved,
			mutate:    func(req *RefundCommitmentReleaseRequest) { req.ExpiresAt = time.Time{} },
			wantState: commitmentReserved, wantVersion: 1, wantRelease: 0},
		{name: "missing reviewed_at over threshold", commitment: commitmentReserved, amount: 100000,
			mutate:    func(req *RefundCommitmentReleaseRequest) { req.ReviewedBy = "director" },
			wantState: commitmentReserved, wantVersion: 1, wantRelease: 0},
		{name: "reviewed_at outside window", commitment: commitmentReserved, amount: 100000,
			mutate: func(req *RefundCommitmentReleaseRequest) {
				req.ReviewedBy = "director"
				req.ReviewedAt = req.AuthorizedAt.Add(-time.Hour)
			},
			wantState: commitmentReserved, wantVersion: 1, wantRelease: 0},
		// State/idempotency branches.
		{name: "commitment not found", wantNoCommitment: true, wantRelease: 0},
		{name: "illegal commitment state", commitment: "PENDING",
			wantState: "PENDING", wantVersion: 1, wantRelease: 0},
		{name: "release_id already used", commitment: commitmentReserved,
			setup: func(t *testing.T, db *sql.DB) {
				if _, err := db.Exec(`INSERT INTO refund_commitment_releases
					(release_id, refund_id, amount_cent, authorization_id, operator, authorized_by,
					 reason_code, evidence_ref, authorized_at)
					VALUES ('REL-R-MATRIX','R-MATRIX',1000,'AUTH-OLD','ops','lead','MANUAL_ABANDON','E',NOW(3))`); err != nil {
					t.Fatal(err)
				}
			},
			wantState: commitmentReserved, wantVersion: 1, wantRelease: 1},
		{name: "refund already released", commitment: commitmentReserved,
			setup: func(t *testing.T, db *sql.DB) {
				if _, err := db.Exec(`INSERT INTO refund_commitment_releases
					(release_id, refund_id, amount_cent, authorization_id, operator, authorized_by,
					 reason_code, evidence_ref, authorized_at)
					VALUES ('REL-OLD','R-MATRIX',1000,'AUTH-OLD','ops','lead','MANUAL_ABANDON','E',NOW(3))`); err != nil {
					t.Fatal(err)
				}
			},
			wantState: commitmentReserved, wantVersion: 1, wantRelease: 1},
		{name: "USER_WITHDRAW with pending application", commitment: commitmentReserved,
			mutate: func(req *RefundCommitmentReleaseRequest) { req.ReasonCode = "USER_WITHDRAW" },
			setup: func(t *testing.T, db *sql.DB) {
				if _, err := db.Exec(`INSERT INTO refund_applications (refund_id, source, order_no, state)
					VALUES ('R-MATRIX','aftersale','ORD-REL','PENDING')`); err != nil {
					t.Fatal(err)
				}
			},
			wantState: commitmentReserved, wantVersion: 1, wantRelease: 0},
		{name: "empty reason_code", commitment: commitmentReserved,
			mutate:    func(req *RefundCommitmentReleaseRequest) { req.ReasonCode = "" },
			wantErr:   "REFUND_RELEASE_NOT_AUTHORIZED",
			wantState: commitmentReserved, wantVersion: 1, wantRelease: 0},
		{name: "release_id exists with same authorization but commitment not released", commitment: commitmentReserved,
			afterReq: func(t *testing.T, db *sql.DB, req *RefundCommitmentReleaseRequest) {
				req.AuthorizedAt = req.AuthorizedAt.UTC().Truncate(time.Millisecond)
				req.ExpiresAt = req.ExpiresAt.UTC().Truncate(time.Millisecond)
				if _, err := db.Exec(`INSERT INTO refund_commitment_releases
					(release_id, refund_id, amount_cent, authorization_id, operator, authorized_by,
					 reviewed_by, reason_code, evidence_ref, authorized_at, expires_at, version)
					VALUES (?, ?, ?, ?, ?, ?, '', ?, ?, ?, ?, 1)`,
					req.ReleaseID, req.RefundID, req.AmountCent, req.AuthorizationID, req.Operator,
					req.AuthorizedBy, req.ReasonCode, req.EvidenceRef, req.AuthorizedAt, req.ExpiresAt); err != nil {
					t.Fatal(err)
				}
			},
			wantErr:   "commitment is not RELEASED",
			wantState: commitmentReserved, wantVersion: 1, wantRelease: 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db := orderTestDB(t)
			svc := legacyService(db)
			amount := tc.amount
			if amount == 0 {
				amount = 1000
			}
			if !tc.wantNoCommitment {
				seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-MATRIX", amount, tc.commitment)
			}
			if tc.setup != nil {
				tc.setup(t, db)
			}
			req := releaseRequest("R-MATRIX", amount)
			if tc.mutate != nil {
				tc.mutate(&req)
			}
			if tc.afterReq != nil {
				tc.afterReq(t, db, &req)
			}
			if _, err := svc.ReleaseRefundCommitment(context.Background(), req); err == nil {
				t.Fatalf("%s: release was accepted, want rejection", tc.name)
			} else if tc.wantErr != "" && !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("%s: error = %v, want %s", tc.name, err, tc.wantErr)
			}
			if !tc.wantNoCommitment {
				state, version := commitmentStateVersion(t, db, "R-MATRIX")
				if state != tc.wantState || version != tc.wantVersion {
					t.Fatalf("%s: commitment = %s/%d, want %s/%d", tc.name, state, version, tc.wantState, tc.wantVersion)
				}
			}
			if n := countRows(t, db, `SELECT COUNT(*) FROM refund_commitment_releases WHERE refund_id = 'R-MATRIX'`); n != tc.wantRelease {
				t.Fatalf("%s: release rows = %d, want %d", tc.name, n, tc.wantRelease)
			}
			if n := countRows(t, db, `SELECT COUNT(*) FROM orders WHERE order_no = 'ORD-REL'`); n != 0 {
				t.Fatalf("%s: rejected release created %d order rows", tc.name, n)
			}
			if n := countRows(t, db, `SELECT COUNT(*) FROM order_shipping_permits WHERE order_no = 'ORD-REL'`); n != 0 {
				t.Fatalf("%s: rejected release created %d permit rows", tc.name, n)
			}
		})
	}
}

// AC-62: after a successful release, a replayed request is idempotent and a
// changed authorization is rejected without writing a second release row or
// touching the released commitment (only quota is released; order/permit/group
// stay).
func TestAC62ChangedAuthAfterReleaseKeepsSingleRelease(t *testing.T) {
	db := orderTestDB(t)
	svc := legacyService(db)
	ctx := context.Background()
	seedReleaseOrder(t, db, "ORD-REL", 1000, 1000, "PAY-REL", []releaseTestItem{
		{lineNo: 1, skuID: 1, quantity: 1, warehouseID: 1, paidCent: 1000, groupNo: "G1"},
	}, permitRevoked)
	seedReleaseGroup(t, db, "ORD-REL", "G1", 1, "SHIPPED", refundStateNone)
	seedReleaseCommitment(t, db, "ORD-REL", "G1", "R-POST", 1000, commitmentReserved)

	req := releaseRequest("R-POST", 1000)
	if _, err := svc.ReleaseRefundCommitment(ctx, req); err != nil {
		t.Fatal(err)
	}
	if again, err := svc.ReleaseRefundCommitment(ctx, req); err != nil || !again.AlreadyReleased {
		t.Fatalf("idempotent retry = (%+v, %v)", again, err)
	}
	changed := req
	changed.ExpiresAt = req.ExpiresAt.Add(time.Hour)
	if _, err := svc.ReleaseRefundCommitment(ctx, changed); err == nil {
		t.Fatal("changed authorization was accepted")
	}
	changed = req
	changed.ReviewedAt = time.Now().UTC()
	if _, err := svc.ReleaseRefundCommitment(ctx, changed); err == nil {
		t.Fatal("changed reviewed_at was accepted")
	}

	state, version := commitmentStateVersion(t, db, "R-POST")
	if state != commitmentReleased || version != 2 {
		t.Fatalf("commitment after changed-auth rejects = %s/%d, want RELEASED/2", state, version)
	}
	if n := countRows(t, db, `SELECT COUNT(*) FROM refund_commitment_releases WHERE refund_id = 'R-POST'`); n != 1 {
		t.Fatalf("release rows after changed-auth rejects = %d, want 1", n)
	}
	if got := orderStatus(t, db, "ORD-REL"); got != statusPaid {
		t.Fatalf("order status = %q, want PAID", got)
	}
	assertPermitState(t, db, "ORD-REL", "G1", permitRevoked)
	var groupStatus string
	if err := db.QueryRow(`SELECT status FROM order_fulfillment_groups WHERE order_no = 'ORD-REL' AND group_no = 'G1'`).
		Scan(&groupStatus); err != nil {
		t.Fatal(err)
	}
	if groupStatus != "SHIPPED" {
		t.Fatalf("group status = %q, want SHIPPED", groupStatus)
	}
	var refunded int64
	if err := db.QueryRow(`SELECT refunded_cent FROM orders WHERE order_no = 'ORD-REL'`).Scan(&refunded); err != nil {
		t.Fatal(err)
	}
	if refunded != 0 {
		t.Fatalf("order refunded_cent = %d, want 0", refunded)
	}
}
