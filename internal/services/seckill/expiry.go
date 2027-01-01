package seckill

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/id"
	"gin-kratos-gorm/internal/platform/metrics"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	// seckillExpiryLeaseSeconds is the EXPIRING retry lease measured from
	// updated_at. A fresh claim is not taken over before this lease expires.
	seckillExpiryLeaseSeconds = 60
	// seckillExpiryBatchLimit bounds one scan; each item is handled
	// independently so a non-first candidate cannot be masked by an earlier
	// success.
	seckillExpiryBatchLimit = 200

	expiryStatusExpiring  = "EXPIRING"
	expiryStatusOrdering  = "ORDERING"
	expiryStatusOrdered   = "ORDERED"
	expiryStatusCancelled = "CANCELLED"
	expiryStatusExpired   = "EXPIRED"

	expiryOrderPendingPayment = "PENDING_PAYMENT"
	expiryOrderCancelled      = "CANCELLED"
)

// seckillExpiryRowTimeout bounds the Order/Inventory/Redis calls and the final
// database write for one EXPIRING row. Production stays at 20s, strictly below
// the 60s lease; it is a variable only so tests can shorten the budget.
var seckillExpiryRowTimeout = 20 * time.Second

var expiryPaidLikeOrderStatuses = map[string]struct{}{
	"PAID":               {},
	"ALLOCATED":          {},
	"SHIPPED":            {},
	"COMPLETED":          {},
	"REFUNDING":          {},
	"PARTIALLY_REFUNDED": {},
	"REFUNDED":           {},
	"CLOSED":             {},
}

// expiryClaimablePredicate is shared by candidate selection and the atomic
// claim. ORDERING is deliberately absent: a qualification owned by the Worker
// is never an expiry candidate. EXPIRING rows become claimable again only after
// the 60s updated_at lease has expired, which permits version-fenced takeover.
const expiryClaimablePredicate = `((status IN ('ISSUED','FAILED') AND expires_at <= NOW(3))
	OR (status='EXPIRING' AND updated_at < DATE_SUB(NOW(3), INTERVAL 60 SECOND)))`

const (
	selectExpiryCandidatesSQL = `SELECT token_hash FROM seckill_qualifications
		WHERE ` + expiryClaimablePredicate + `
		ORDER BY id LIMIT 200`
	selectExpiryClaimSQL = `SELECT version, status FROM seckill_qualifications
		WHERE token_hash=? AND ` + expiryClaimablePredicate + ` FOR UPDATE`
	updateExpiryClaimSQL = `UPDATE seckill_qualifications
		SET status='EXPIRING', version=version+1
		WHERE token_hash=? AND version=? AND ` + expiryClaimablePredicate
)

// StaleQualificationQuery is the read-only operator query behind
// mall_seckill_qualification_stale. It reports stale ORDERING rows (>5m) and
// stale EXPIRING rows (>2m), split by whether order_no is already persisted.
// Detection is observational only: it never releases stock or changes state.
const StaleQualificationQuery = `SELECT status,
	CASE WHEN order_no = '' THEN 'false' ELSE 'true' END AS order_no_present,
	COUNT(*) AS total
FROM seckill_qualifications
WHERE (status = 'ORDERING' AND updated_at < DATE_SUB(NOW(3), INTERVAL 5 MINUTE))
   OR (status = 'EXPIRING' AND updated_at < DATE_SUB(NOW(3), INTERVAL 2 MINUTE))
GROUP BY status, order_no_present
ORDER BY status, order_no_present`

var staleQualificationLabels = []struct {
	status  string
	present string
}{
	{status: expiryStatusOrdering, present: "true"},
	{status: expiryStatusOrdering, present: "false"},
	{status: expiryStatusExpiring, present: "true"},
	{status: expiryStatusExpiring, present: "false"},
}

type expiryQualificationRow struct {
	activityID int64
	userID     int64
	tokenHash  string
	status     string
	orderNo    string
	paymentNo  string
	version    int64
}

type expiryClaim struct {
	version     int64
	priorStatus string
}

// RunQualificationExpiry releases Redis stock held by abandoned qualifications.
// The DB row is the durable state; the Redis compensation is idempotent by
// token hash. Each row is claimed as EXPIRING under a 60s lease and processed
// with a bounded per-row budget; ORDERING rows are never scanned.
func (s *Service) RunQualificationExpiry(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 30 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.expireQualifications(ctx)
		}
	}
}

func (s *Service) expireQualifications(ctx context.Context) {
	s.refreshStaleQualificationMetrics(ctx)
	tokens, err := s.selectExpiryCandidates(ctx)
	if err != nil {
		s.log.Warn("query expired seckill qualifications", "error", err)
		return
	}
	for _, tokenHash := range tokens {
		if ctx.Err() != nil {
			return
		}
		// One bounded context per row: the claim, Order/Inventory/Redis calls
		// and the final conditional write all inherit it. Its deadline is
		// shorter than the EXPIRING lease, so a blocked row cannot prevent a
		// later scan from taking over.
		rowCtx, cancel := context.WithTimeout(ctx, seckillExpiryRowTimeout)
		s.processExpiringQualification(rowCtx, tokenHash)
		cancel()
	}
}

func (s *Service) selectExpiryCandidates(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, selectExpiryCandidatesSQL)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var tokens []string
	for rows.Next() {
		var tokenHash string
		if err := rows.Scan(&tokenHash); err != nil {
			return nil, err
		}
		tokens = append(tokens, tokenHash)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tokens, nil
}

// claimExpiringQualification atomically moves an expired ISSUED/FAILED row to
// EXPIRING, or takes over an EXPIRING row whose lease has expired. The claim
// increments version and the increment is the fence for every later transition
// owned by this caller. A row whose state changed between candidate scan and
// claim is skipped by the conditional SELECT/UPDATE pair.
func (s *Service) claimExpiringQualification(ctx context.Context, tokenHash string) (expiryClaim, bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return expiryClaim{}, false, err
	}
	defer func() { _ = tx.Rollback() }()

	var claim expiryClaim
	err = tx.QueryRowContext(ctx, selectExpiryClaimSQL, tokenHash).Scan(&claim.version, &claim.priorStatus)
	if errors.Is(err, sql.ErrNoRows) {
		return expiryClaim{}, false, nil
	}
	if err != nil {
		return expiryClaim{}, false, err
	}
	res, err := tx.ExecContext(ctx, updateExpiryClaimSQL, tokenHash, claim.version)
	if err != nil {
		return expiryClaim{}, false, err
	}
	if n, err := res.RowsAffected(); err != nil {
		return expiryClaim{}, false, err
	} else if n != 1 {
		return expiryClaim{}, false, nil
	}
	// Thread the incremented version into the caller as the final-write fence.
	if err := tx.QueryRowContext(ctx,
		`SELECT version FROM seckill_qualifications WHERE token_hash=? AND status=?`,
		tokenHash, expiryStatusExpiring).Scan(&claim.version); err != nil {
		return expiryClaim{}, false, err
	}
	if err := tx.Commit(); err != nil {
		return expiryClaim{}, false, err
	}
	return claim, true, nil
}

func (s *Service) loadExpiringQualification(ctx context.Context, tokenHash string, version int64) (*expiryQualificationRow, error) {
	var row expiryQualificationRow
	err := s.db.QueryRowContext(ctx, `SELECT activity_id, user_id, token_hash, status, order_no, payment_no, version
		FROM seckill_qualifications WHERE token_hash=? AND status=? AND version=?`,
		tokenHash, expiryStatusExpiring, version).
		Scan(&row.activityID, &row.userID, &row.tokenHash, &row.status, &row.orderNo, &row.paymentNo, &row.version)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (s *Service) processExpiringQualification(ctx context.Context, tokenHash string) {
	claim, claimed, err := s.claimExpiringQualification(ctx, tokenHash)
	if err != nil {
		s.log.Warn("claim seckill qualification for expiry", "token_hash", tokenHash,
			"row_budget_ms", seckillExpiryRowTimeout.Milliseconds(), "error", err)
		return
	}
	if !claimed {
		return
	}
	row, err := s.loadExpiringQualification(ctx, tokenHash, claim.version)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			s.log.Warn("load claimed seckill qualification", "token_hash", tokenHash,
				"version", claim.version, "error", err)
		}
		return
	}
	s.log.Info("seckill qualification expiry claimed", "activity_id", row.activityID,
		"token_hash", row.tokenHash, "prior_status", claim.priorStatus,
		"takeover", claim.priorStatus == expiryStatusExpiring,
		"version", row.version, "order_no_present", row.orderNo != "",
		"row_budget_ms", seckillExpiryRowTimeout.Milliseconds())
	s.resolveExpiringQualification(ctx, row)
}

// resolveExpiringQualification resolves authority: Order first, then (only on
// a successful NotFound) Inventory reservation/hold cleanup, Redis mirror
// compensation, and finally the version-fenced terminal write.
func (s *Service) resolveExpiringQualification(ctx context.Context, row *expiryQualificationRow) {
	deterministicOrderNo := id.OrderForSeckill(row.tokenHash)
	order, found, err := s.readExpiryOrder(ctx, deterministicOrderNo, row.userID)
	if err != nil {
		s.log.Warn("seckill qualification expiry order read failed; retaining EXPIRING",
			"activity_id", row.activityID, "token_hash", row.tokenHash, "version", row.version,
			"order_no_present", row.orderNo != "", "row_budget_ms", seckillExpiryRowTimeout.Milliseconds(), "error", err)
		return
	}
	if !found {
		// A stored order number that conflicts with the deterministic order is
		// unresolved evidence: the deterministic read being absent does not
		// prove the stored order is absent. Fail closed and keep EXPIRING.
		if row.orderNo != "" && row.orderNo != deterministicOrderNo {
			s.log.Warn("seckill qualification expiry stored order_no conflicts with absent deterministic order; retaining EXPIRING",
				"activity_id", row.activityID, "token_hash", row.tokenHash, "version", row.version,
				"order_no_present", true)
			return
		}
		s.expireWithoutOrder(ctx, row, deterministicOrderNo)
		return
	}
	if order.GetOrderNo() != "" && order.GetOrderNo() != deterministicOrderNo {
		s.log.Warn("seckill qualification expiry order read returned a conflicting order number; retaining EXPIRING",
			"activity_id", row.activityID, "token_hash", row.tokenHash, "version", row.version, "error", fmt.Sprintf("order_no=%q", order.GetOrderNo()))
		return
	}
	if row.orderNo != "" && row.orderNo != deterministicOrderNo {
		s.log.Info("seckill qualification expiry repairing stored order_no from Order evidence",
			"activity_id", row.activityID, "token_hash", row.tokenHash, "version", row.version)
	}
	switch order.GetStatus() {
	case expiryOrderPendingPayment:
		// The order exists: no Inventory release and no Redis compensation.
		s.finalizeExpiringQualification(ctx, row, expiryStatusOrdering, deterministicOrderNo, "")
	case expiryOrderCancelled:
		// Redis compensation must succeed before CANCELLED is recorded. No
		// Inventory release: Inventory owns cancellation stock movement.
		if !s.persistExpiringOrderNo(ctx, row, deterministicOrderNo) {
			return
		}
		if err := s.compensateErr(ctx, row.activityID, row.userID, row.tokenHash); err != nil {
			s.log.Warn("seckill qualification expiry redis compensation failed; retaining EXPIRING",
				"activity_id", row.activityID, "token_hash", row.tokenHash, "version", row.version, "error", err)
			return
		}
		s.finalizeExpiringQualification(ctx, row, expiryStatusCancelled, deterministicOrderNo, "")
	default:
		if _, paidLike := expiryPaidLikeOrderStatuses[order.GetStatus()]; paidLike {
			// The order exists and is paid/later: no release or compensation.
			paymentNo := s.resolveExpiryPaymentNumber(ctx, deterministicOrderNo, order, row.paymentNo)
			s.finalizeExpiringQualification(ctx, row, expiryStatusOrdered, deterministicOrderNo, paymentNo)
			return
		}
		s.log.Warn("seckill qualification expiry saw an unknown order status; retaining EXPIRING",
			"activity_id", row.activityID, "token_hash", row.tokenHash, "version", row.version,
			"order_status", order.GetStatus(), "order_no_present", row.orderNo != "")
	}
}

func (s *Service) readExpiryOrder(ctx context.Context, orderNo string, userID int64) (*pb.Order, bool, error) {
	if s.orders == nil {
		return nil, false, errors.New("seckill order client is not configured")
	}
	order, err := s.orders.GetOrder(ctx, &pb.GetOrderRequest{OrderNo: orderNo, UserId: userID})
	if err != nil {
		if expiryNotFoundError(err) {
			// A successful committed-primary NotFound is the only absence proof.
			return nil, false, nil
		}
		return nil, false, err
	}
	if order == nil {
		return nil, false, errors.New("order read returned no order")
	}
	return order, true, nil
}

func expiryNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	if status.Code(err) == codes.NotFound {
		return true
	}
	return apperr.IsCode(err, apperr.CodeNotFound)
}

func (s *Service) expireWithoutOrder(ctx context.Context, row *expiryQualificationRow, deterministicOrderNo string) {
	if s.inventory == nil {
		s.log.Warn("seckill qualification expiry inventory client is not configured; retaining EXPIRING",
			"activity_id", row.activityID, "token_hash", row.tokenHash, "version", row.version)
		return
	}
	// Resolve the SKU from the DB authority. A missing/unreadable activity must
	// fail closed rather than guess a release target.
	var skuID int64
	if err := s.db.QueryRowContext(ctx, `SELECT sku_id FROM seckill_activities WHERE id=?`, row.activityID).Scan(&skuID); err != nil {
		s.log.Warn("seckill qualification expiry activity lookup failed; retaining EXPIRING",
			"activity_id", row.activityID, "token_hash", row.tokenHash, "version", row.version, "error", err)
		return
	}
	if skuID <= 0 {
		s.log.Warn("seckill qualification expiry activity has no SKU; retaining EXPIRING",
			"activity_id", row.activityID, "token_hash", row.tokenHash, "version", row.version)
		return
	}
	// ReleaseSeckillReservation removes an orphan reservation/mapping. NotFound
	// means no reservation exists and is not by itself proof; any other error
	// (Conflict/Unavailable/...) fails closed.
	if _, err := s.inventory.ReleaseSeckillReservation(ctx, &pb.ReleaseSeckillReservationRequest{
		OrderNo: deterministicOrderNo, SkuId: skuID,
	}); err != nil && !expiryNotFoundError(err) {
		s.log.Warn("seckill qualification expiry release reservation failed; retaining EXPIRING",
			"activity_id", row.activityID, "token_hash", row.tokenHash, "version", row.version, "error", err)
		return
	}
	// ReleaseSeckillHold must prove there is no active/ambiguous mapping under
	// the stock-row lock. Only a successful disposition advances.
	if _, err := s.inventory.ReleaseSeckillHold(ctx, &pb.ReleaseSeckillHoldRequest{
		ActivityId: row.activityID, Quantity: 1, RefNo: row.tokenHash,
	}); err != nil {
		s.log.Warn("seckill qualification expiry release hold failed; retaining EXPIRING",
			"activity_id", row.activityID, "token_hash", row.tokenHash, "version", row.version, "error", err)
		return
	}
	if err := s.compensateErr(ctx, row.activityID, row.userID, row.tokenHash); err != nil {
		s.log.Warn("seckill qualification expiry redis compensation failed; retaining EXPIRING",
			"activity_id", row.activityID, "token_hash", row.tokenHash, "version", row.version, "error", err)
		return
	}
	s.finalizeExpiringQualification(ctx, row, expiryStatusExpired, "", "")
}

// persistExpiringOrderNo records Order evidence before an external Redis
// compensation runs. It does not increment version, so the captured claim
// version remains the fence for the subsequent status change.
func (s *Service) persistExpiringOrderNo(ctx context.Context, row *expiryQualificationRow, orderNo string) bool {
	if row.orderNo == orderNo {
		return true
	}
	res, err := s.db.ExecContext(ctx, `UPDATE seckill_qualifications SET order_no=?
		WHERE token_hash=? AND status=? AND version=?`,
		orderNo, row.tokenHash, expiryStatusExpiring, row.version)
	if err != nil {
		s.log.Warn("seckill qualification expiry persist order_no", "token_hash", row.tokenHash, "version", row.version, "error", err)
		return false
	}
	n, err := res.RowsAffected()
	if err != nil {
		s.log.Warn("seckill qualification expiry persist order_no rows", "token_hash", row.tokenHash, "version", row.version, "error", err)
		return false
	}
	if n == 1 {
		row.orderNo = orderNo
		return true
	}
	// MySQL reports changed rows, not matched rows. Verify the fence to tell a
	// no-op apart from a lost claim; never compensate after losing the fence.
	var statusNow, orderNoNow string
	var versionNow int64
	if err := s.db.QueryRowContext(ctx, `SELECT status, order_no, version FROM seckill_qualifications WHERE token_hash=?`,
		row.tokenHash).Scan(&statusNow, &orderNoNow, &versionNow); err == nil &&
		statusNow == expiryStatusExpiring && versionNow == row.version && orderNoNow == orderNo {
		row.orderNo = orderNo
		return true
	}
	s.log.Warn("seckill qualification expiry lost claim fence before persisting order_no",
		"token_hash", row.tokenHash, "captured_version", row.version,
		"current_status", statusNow, "current_version", versionNow)
	return false
}

// finalizeExpiringQualification performs every state transition from EXPIRING
// with the captured claim version and inside the row's bounded context. A
// zero-row update means another owner already won; external effects are never
// repeated here.
func (s *Service) finalizeExpiringQualification(ctx context.Context, row *expiryQualificationRow, target, orderNo, paymentNo string) bool {
	var (
		res sql.Result
		err error
	)
	switch target {
	case expiryStatusOrdering:
		res, err = s.db.ExecContext(ctx, `UPDATE seckill_qualifications
			SET status='ORDERING', order_no=?, version=version+1
			WHERE token_hash=? AND status=? AND version=?`,
			orderNo, row.tokenHash, expiryStatusExpiring, row.version)
	case expiryStatusOrdered:
		res, err = s.db.ExecContext(ctx, `UPDATE seckill_qualifications
			SET status='ORDERED', order_no=?, payment_no=IF(payment_no='', ?, payment_no), version=version+1
			WHERE token_hash=? AND status=? AND version=?`,
			orderNo, paymentNo, row.tokenHash, expiryStatusExpiring, row.version)
	case expiryStatusCancelled:
		res, err = s.db.ExecContext(ctx, `UPDATE seckill_qualifications
			SET status='CANCELLED', order_no=?, version=version+1
			WHERE token_hash=? AND status=? AND version=?`,
			orderNo, row.tokenHash, expiryStatusExpiring, row.version)
	case expiryStatusExpired:
		res, err = s.db.ExecContext(ctx, `UPDATE seckill_qualifications
			SET status='EXPIRED', version=version+1
			WHERE token_hash=? AND status=? AND version=?`,
			row.tokenHash, expiryStatusExpiring, row.version)
	default:
		s.log.Error("seckill qualification expiry unknown target status", "target", target, "token_hash", row.tokenHash)
		return false
	}
	if err != nil {
		s.log.Warn("seckill qualification expiry conditional transition failed",
			"token_hash", row.tokenHash, "version", row.version, "target", target, "error", err)
		return false
	}
	n, err := res.RowsAffected()
	if err != nil {
		s.log.Warn("seckill qualification expiry transition rows", "token_hash", row.tokenHash, "version", row.version, "error", err)
		return false
	}
	if n == 0 {
		var statusNow string
		var versionNow int64
		readErr := s.db.QueryRowContext(ctx, `SELECT status, version FROM seckill_qualifications WHERE token_hash=?`, row.tokenHash).
			Scan(&statusNow, &versionNow)
		s.log.Warn("seckill qualification expiry transition lost claim fence",
			"token_hash", row.tokenHash, "captured_version", row.version, "target", target,
			"current_status", statusNow, "current_version", versionNow, "read_error", readErr)
		return false
	}
	s.log.Info("seckill qualification expiry transition", "activity_id", row.activityID,
		"token_hash", row.tokenHash, "from", expiryStatusExpiring, "to", target,
		"version", row.version+1, "order_no_present", row.orderNo != "" || orderNo != "")
	return true
}

// resolveExpiryPaymentNumber reads Payment only as best effort: Order status is
// the authority, and a failed payment read must not prevent ORDERED. Existing
// non-empty evidence is never overwritten.
func (s *Service) resolveExpiryPaymentNumber(ctx context.Context, orderNo string, order *pb.Order, existing string) string {
	if strings.TrimSpace(existing) != "" {
		return existing
	}
	if p := strings.TrimSpace(order.GetSettlementPaymentNo()); p != "" {
		return p
	}
	if s.payment == nil {
		return existing
	}
	intents, err := s.payment.ListOrderIntents(ctx, &pb.ListOrderIntentsRequest{OrderNo: orderNo})
	if err != nil {
		s.log.Warn("seckill qualification expiry payment intent read failed; continuing best effort",
			"order_no", orderNo, "error", err)
		return existing
	}
	var succeededNo, anyNo string
	for _, in := range intents.GetIntents() {
		if in == nil {
			continue
		}
		if in.GetOrderNo() != "" && in.GetOrderNo() != orderNo {
			continue
		}
		p := strings.TrimSpace(in.GetPaymentNo())
		if p == "" {
			continue
		}
		if in.GetStatus() == "SUCCEEDED" {
			if in.GetCapturedCent() > 0 {
				return p
			}
			if succeededNo == "" {
				succeededNo = p
			}
		}
		if anyNo == "" {
			anyNo = p
		}
	}
	if succeededNo != "" {
		return succeededNo
	}
	return anyNo
}

// refreshStaleQualificationMetrics refreshes the read-only stale gauge. It
// never releases stock, changes qualification state, or ACKs any message.
func (s *Service) refreshStaleQualificationMetrics(ctx context.Context) {
	rows, err := s.db.QueryContext(ctx, StaleQualificationQuery)
	if err != nil {
		s.log.Warn("query stale seckill qualifications", "error", err)
		return
	}
	defer func() { _ = rows.Close() }()
	observed := make(map[[2]string]float64)
	for rows.Next() {
		var statusLabel, orderNoPresent string
		var count int64
		if err := rows.Scan(&statusLabel, &orderNoPresent, &count); err != nil {
			s.log.Warn("scan stale seckill qualifications", "error", err)
			return
		}
		observed[[2]string{statusLabel, orderNoPresent}] = float64(count)
	}
	if err := rows.Err(); err != nil {
		s.log.Warn("iterate stale seckill qualifications", "error", err)
		return
	}
	for _, label := range staleQualificationLabels {
		count := observed[[2]string{label.status, label.present}]
		metrics.SeckillQualificationStale.WithLabelValues(label.status, label.present).Set(count)
		if count > 0 {
			s.log.Warn("stale seckill qualifications detected",
				"status", label.status, "order_no_present", label.present, "count", count)
		}
	}
}
