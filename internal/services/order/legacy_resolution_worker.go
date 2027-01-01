package order

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"strings"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/db"
	"gin-kratos-gorm/internal/platform/events"
	"gin-kratos-gorm/internal/platform/metrics"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// RunLegacyResolutionWorker drives the T2.4 SLA state machine. It is safe on
// multiple replicas: every transition is a versioned CAS after an expiring
// lease claim; a loser reads the winner's state and writes nothing.
func RunLegacyResolutionWorker(ctx context.Context, svc *Service, logger *slog.Logger, interval time.Duration) {
	if interval <= 0 {
		interval = time.Minute
	}
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if err := svc.expireLegacyResolutions(ctx); err != nil {
				logger.Warn("legacy payment resolution tick", "error", err)
			}
		}
	}
}

func (s *Service) expireLegacyResolutions(ctx context.Context) error {
	if err := s.refreshLegacyResolutionGauges(ctx); err != nil {
		s.log.Warn("refresh legacy resolution gauges", "error", err)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT order_no FROM legacy_payment_resolution
		WHERE (state IN (?, ?) AND expires_at <= NOW(3)) OR state = ?
		ORDER BY expires_at LIMIT 100`,
		legacyResolutionStateOpen, legacyResolutionStateResolving, legacyResolutionStateCompensating)
	if err != nil {
		return apperr.Internal("scan expired legacy resolutions", err)
	}
	defer func() { _ = rows.Close() }()
	var orders []string
	for rows.Next() {
		var orderNo string
		if err := rows.Scan(&orderNo); err == nil {
			orders = append(orders, orderNo)
		}
	}
	if err := rows.Err(); err != nil {
		return apperr.Internal("iterate expired legacy resolutions", err)
	}
	for _, orderNo := range orders {
		if !s.claimLegacyResolution(ctx, orderNo) {
			continue
		}
		if err := s.processExpiredLegacyResolution(ctx, orderNo); err != nil && !errors.Is(err, errLegacyCompensationBlocked) {
			s.log.Warn("legacy resolution expiry", "order_no", orderNo, "error", err)
		}
	}
	return nil
}

// claimLegacyResolution takes a short lease without changing the state; the
// terminal CAS still compares the row version, so a stale worker cannot win.
func (s *Service) claimLegacyResolution(ctx context.Context, orderNo string) bool {
	res, err := s.db.ExecContext(ctx, `UPDATE legacy_payment_resolution
		SET lease_owner = ?, lease_until = DATE_ADD(NOW(3), INTERVAL 30 SECOND),
		    version = version + 1, updated_at = NOW(3)
		WHERE order_no = ? AND ((state IN (?, ?) AND expires_at <= NOW(3)) OR state = ?)
		  AND (lease_until IS NULL OR lease_until < NOW(3))`,
		"legacy-worker", orderNo, legacyResolutionStateOpen, legacyResolutionStateResolving,
		legacyResolutionStateCompensating)
	if err != nil {
		return false
	}
	n, _ := res.RowsAffected()
	return n == 1
}

// refreshLegacyResolutionGauges runs inside the existing worker tick; it adds
// no worker/scanner. Stable alert keys are documented in docs/ops.md.
func (s *Service) refreshLegacyResolutionGauges(ctx context.Context) error {
	states := []string{legacyResolutionStateOpen, legacyResolutionStateResolving,
		legacyResolutionStateCompensating, legacyResolutionStateExpiredFinance}
	for _, state := range states {
		metrics.LegacyPaymentResolutionBacklog.WithLabelValues(state).Set(0)
		metrics.LegacyPaymentResolutionOldestSeconds.WithLabelValues(state).Set(0)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT state, COUNT(*),
		COALESCE(TIMESTAMPDIFF(SECOND, MIN(updated_at), NOW(3)), 0)
		FROM legacy_payment_resolution
		WHERE state IN (?, ?, ?, ?)
		GROUP BY state`, states[0], states[1], states[2], states[3])
	if err != nil {
		return apperr.Internal("refresh legacy resolution gauges", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var state string
		var backlog, oldest int64
		if err := rows.Scan(&state, &backlog, &oldest); err != nil {
			return apperr.Internal("scan legacy resolution gauges", err)
		}
		metrics.LegacyPaymentResolutionBacklog.WithLabelValues(state).Set(float64(backlog))
		metrics.LegacyPaymentResolutionOldestSeconds.WithLabelValues(state).Set(float64(oldest))
	}
	return rows.Err()
}

var errLegacyCompensationBlocked = errors.New("legacy compensation release source unsupported")

func (s *Service) processExpiredLegacyResolution(ctx context.Context, orderNo string) error {
	record, err := findOrder(ctx, s.db, orderNo)
	if err != nil {
		return apperr.Internal("load order for legacy expiry", err)
	}
	if record == nil {
		return nil
	}
	if settled := strings.TrimSpace(record.SettlementPaymentNo); settled != "" {
		// Another command/resolver won; close only the non-terminal queue view
		// without moving money (terminal states are never reopened).
		return s.terminalLegacyResolution(ctx, orderNo, legacyResolutionStateResolved,
			"MANUAL", "NONE", settled)
	}
	if s.payments == nil {
		return apperr.Unavailable("payment client is required for legacy expiry", nil)
	}
	intents, err := s.payments.ListOrderIntents(ctx, &pb.ListOrderIntentsRequest{OrderNo: orderNo})
	if err != nil {
		return apperr.Unavailable("list intents for legacy expiry", err)
	}
	anyCaptured := false
	for _, in := range s.legacyIntentsForOrder(orderNo, intents.GetIntents()) {
		if in.GetCapturedCent() > 0 {
			anyCaptured = true
			break
		}
	}
	if !anyCaptured {
		if record.PayCent == 0 {
			if _, err := s.writeZeroResolutionCAS(ctx, orderNo); err != nil {
				return err
			}
			return s.terminalLegacyResolution(ctx, orderNo, legacyResolutionStateExpiredZero,
				"EXPIRED_ZERO", "NONE", zeroPaymentPrefix+orderNo)
		}
		return s.terminalLegacyResolution(ctx, orderNo, legacyResolutionStateExpiredFinance,
			"EXPIRED_FINANCE", "FINANCE_HOLD", "")
	}
	shipped, err := s.legacyOrderShipped(ctx, orderNo)
	if err != nil {
		return err
	}
	if shipped {
		return s.terminalLegacyResolution(ctx, orderNo, legacyResolutionStateExpiredFinance,
			"EXPIRED_FINANCE", "FINANCE_HOLD", "")
	}
	if err := s.enterLegacyCompensating(ctx, orderNo); err != nil {
		return err
	}
	return s.compensateLegacyResolution(ctx, record, intents.GetIntents())
}

func (s *Service) legacyOrderShipped(ctx context.Context, orderNo string) (bool, error) {
	var shipped int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM order_fulfillment_groups
		WHERE order_no = ? AND status IN ('SHIPPED','RECEIVED')`, orderNo).Scan(&shipped); err != nil {
		return false, apperr.Internal("check shipped groups for legacy expiry", err)
	}
	if shipped > 0 {
		return true, nil
	}
	if s.fulfillment == nil {
		return false, apperr.Unavailable("fulfillment client is required for legacy shipment facts", nil)
	}
	reply, err := s.fulfillment.ListShipments(ctx, &pb.ListShipmentsRequest{OrderNo: orderNo, Page: 1, PageSize: 100})
	if err != nil {
		return false, apperr.Unavailable("load shipment facts for legacy expiry", err)
	}
	if reply == nil || reply.GetTotal() > 100 || int64(len(reply.GetShipments())) != reply.GetTotal() {
		return false, apperr.Failed("shipment facts are incomplete for legacy expiry").
			WithDetails(map[string]any{"order_no": orderNo})
	}
	for _, shipment := range reply.GetShipments() {
		if shipment == nil {
			return false, apperr.Failed("shipment facts contain an empty row")
		}
		switch shipment.GetStatus() {
		case "SHIPPED", "RECEIVED":
			return true, nil
		case "EXCEPTION":
			if shipment.GetShippedAtUnix() > 0 {
				return true, nil
			}
		}
	}
	return false, nil
}

func (s *Service) enterLegacyCompensating(ctx context.Context, orderNo string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE legacy_payment_resolution
		SET state = ?, lease_owner = '', lease_until = NULL, version = version + 1, updated_at = NOW(3)
		WHERE order_no = ? AND state IN (?, ?)`, legacyResolutionStateCompensating,
		orderNo, legacyResolutionStateOpen, legacyResolutionStateResolving)
	if err != nil {
		return apperr.Internal("enter legacy COMPENSATING", err)
	}
	return nil
}

// compensateLegacyResolution performs the deterministic prefix of ADR §4.4.3:
// revoke NONE permits and cancel CREATED shipments before any money moves. The
// remaining INV-44 release step is blocked in T2.4: the existing release
// producer only accepts tcc/system_zero/system_shortage/aftersale and rejects
// legacy_expired, while T3 cannot be changed here. The row therefore stays
// COMPENSATING (never OPEN, never EXPIRED_REFUND) until that contract is ruled.
func (s *Service) compensateLegacyResolution(ctx context.Context, record *orderRecord, intents []*pb.Intent) error {
	if s.fulfillment == nil {
		return apperr.Unavailable("fulfillment client is required for legacy compensation", nil)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT group_no, status FROM order_fulfillment_groups WHERE order_no = ?`, record.OrderNo)
	if err != nil {
		return apperr.Internal("load legacy compensation groups", err)
	}
	defer func() { _ = rows.Close() }()
	var groups []string
	for rows.Next() {
		var groupNo, status string
		if err := rows.Scan(&groupNo, &status); err != nil {
			continue
		}
		if status != "SHIPPED" && status != "RECEIVED" {
			groups = append(groups, groupNo)
		}
	}
	if err := rows.Err(); err != nil {
		return apperr.Internal("iterate legacy compensation groups", err)
	}
	for _, groupNo := range groups {
		var permit string
		err := s.db.QueryRowContext(ctx, `SELECT state FROM order_shipping_permits
			WHERE order_no = ? AND fulfillment_group_no = ?`, record.OrderNo, groupNo).Scan(&permit)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return apperr.Internal("load legacy compensation permit", err)
		}
		if permit == permitNone {
			if _, err := s.db.ExecContext(ctx, `UPDATE order_shipping_permits
				SET state = ?, version = version + 1, updated_at = NOW(3)
				WHERE order_no = ? AND fulfillment_group_no = ? AND state = ?`,
				permitRevoked, record.OrderNo, groupNo, permitNone); err != nil {
				return apperr.Internal("revoke legacy compensation permit", err)
			}
		}
		if permit == permitConsumed {
			reply, err := s.fulfillment.CancelIfCreated(ctx, &pb.CancelIfCreatedRequest{
				OrderNo: record.OrderNo, GroupNo: groupNo,
				RefundId: "pay:" + strings.TrimSpace(record.SettlementPaymentNo) + ":legacy_expired",
			})
			if err != nil {
				return apperr.Unavailable("cancel legacy compensation shipment", err)
			}
			switch reply.GetStatus() {
			case "ALREADY_SHIPPED", "RECEIVED":
				return s.terminalLegacyResolution(ctx, record.OrderNo, legacyResolutionStateExpiredFinance,
					"EXPIRED_FINANCE", "FINANCE_HOLD", "")
			}
		}
	}
	// ADR-0011: after the deterministic prefix, ensure the release request and
	// PENDING receipt exist. Payment waits for the Inventory ack.
	receiptState, err := s.legacyReleaseReceiptState(ctx, record.OrderNo)
	if err != nil {
		return err
	}
	switch receiptState {
	case refundReleaseReceiptFailed:
		return errLegacyCompensationBlocked
	case refundReleaseReceiptPending:
		return errLegacyCompensationBlocked
	case refundReleaseReceiptReleased:
		return s.payLegacyCompensation(ctx, record, intents)
	}
	refunds := legacyCapturedRefunds(record, intents)
	if len(refunds) == 0 {
		return errLegacyCompensationBlocked
	}
	groupNo := ""
	if len(groups) > 0 {
		groupNo = groups[0]
	}
	if groupNo == "" {
		return errLegacyCompensationBlocked
	}
	groupCount, err := orderGroupCount(ctx, s.db, record.OrderNo)
	if err != nil {
		return err
	}
	if groupCount != 1 {
		return errLegacyCompensationBlocked
	}
	first := refunds[0]
	releaseID := events.RefundReleaseID(first.refundID)
	err = db.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		for _, refund := range refunds {
			if err := ensureLegacyRefundApplicationTx(ctx, tx, record, refund); err != nil {
				return err
			}
		}
		if err := s.appendRefundReleaseTx(ctx, tx, first.refundID, record.OrderNo, groupNo,
			events.RefundReleaseSourceLegacy24h); err != nil {
			return err
		}
		return insertRefundReleaseReceiptTx(ctx, tx, releaseID, first.refundID, record.OrderNo)
	})
	if err != nil {
		return err
	}
	return errLegacyCompensationBlocked
}

type legacyCapturedRefund struct {
	paymentNo string
	refundID  string
	amount    int64
}

func legacyCapturedRefunds(record *orderRecord, intents []*pb.Intent) []legacyCapturedRefund {
	out := make([]legacyCapturedRefund, 0, len(intents))
	for _, intent := range intents {
		if intent.GetCapturedCent()-intent.GetRefundedCent() <= 0 {
			continue
		}
		paymentNo := strings.TrimSpace(intent.GetPaymentNo())
		if paymentNo == "" {
			continue
		}
		out = append(out, legacyCapturedRefund{
			paymentNo: paymentNo,
			refundID:  "pay:" + paymentNo + ":legacy_expired",
			amount:    intent.GetCapturedCent() - intent.GetRefundedCent(),
		})
	}
	return out
}

func ensureLegacyRefundApplicationTx(ctx context.Context, tx *sql.Tx, record *orderRecord, refund legacyCapturedRefund) error {
	if _, err := tx.ExecContext(ctx, `INSERT INTO refund_applications
		(refund_id, source, order_no, group_no, non_effective_capture, amount_cent, goods_cent,
		 freight_cent, state, admission_result)
		VALUES (?, 'legacy_expired', ?, NULL, 1, ?, ?, 0, 'PENDING', '')
		ON DUPLICATE KEY UPDATE refund_id = refund_id`,
		refund.refundID, record.OrderNo, refund.amount, refund.amount); err != nil {
		return apperr.Internal("insert legacy refund application", err)
	}
	return nil
}

func (s *Service) legacyReleaseReceiptState(ctx context.Context, orderNo string) (string, error) {
	var state string
	err := s.db.QueryRowContext(ctx, `SELECT state FROM refund_release_receipts
		WHERE order_no = ? ORDER BY created_at LIMIT 1`, orderNo).Scan(&state)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", apperr.Internal("load legacy release receipt", err)
	}
	return state, nil
}

func (s *Service) payLegacyCompensation(ctx context.Context, record *orderRecord, intents []*pb.Intent) error {
	refunds := legacyCapturedRefunds(record, intents)
	if len(refunds) == 0 {
		return errLegacyCompensationBlocked
	}
	if s.refundOrchestratorEnabled {
		return s.payLegacyCompensationCase(ctx, record, refunds)
	}
	for _, refund := range refunds {
		if _, err := s.payments.Refund(ctx, &pb.RefundRequest{
			PaymentNo: refund.paymentNo, AmountCent: refund.amount,
			Reason: "legacy_24h_expiry", IdempotencyKey: refund.refundID,
			NonEffectiveCapture: true,
		}); err != nil {
			return apperr.Unavailable("legacy 24h refund", err)
		}
	}
	err := db.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		for _, refund := range refunds {
			if _, err := tx.ExecContext(ctx, `UPDATE refund_applications SET state = 'DONE'
				WHERE refund_id = ? AND state = 'PENDING'`, refund.refundID); err != nil {
				return apperr.Internal("mark legacy refund application done", err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return s.terminalLegacyResolution(ctx, record.OrderNo, "EXPIRED_REFUND", "EXPIRED_REFUND", "UNSHIPPED_GROUPS_AND_REFUND", "")
}

func (s *Service) payLegacyCompensationCase(ctx context.Context, record *orderRecord, refunds []legacyCapturedRefund) error {
	var total int64
	allocs := make([]RefundAllocation, 0, len(refunds))
	for _, refund := range refunds {
		total += refund.amount
		allocs = append(allocs, RefundAllocation{PaymentNo: refund.paymentNo, AmountCent: refund.amount})
	}
	if total <= 0 {
		return errLegacyCompensationBlocked
	}
	if err := db.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		for _, refund := range refunds {
			if err := ensureLegacyRefundApplicationTx(ctx, tx, record, refund); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	caseID := "legacy:" + record.OrderNo + ":expired"
	existing, err := s.LoadRefundCase(ctx, caseID)
	if err != nil && !apperr.IsCode(err, apperr.CodeNotFound) {
		return err
	}
	if err != nil {
		if _, err := s.CreateLegacyRefundCase(ctx, record.OrderNo, caseID, total); err != nil {
			return err
		}
		if _, err := s.ResolveLegacyRefundPayment(ctx, caseID, refunds[0].paymentNo, allocs); err != nil {
			return err
		}
		return nil
	}
	switch existing.State {
	case refundCaseRequested:
		_, err := s.ResolveLegacyRefundPayment(ctx, caseID, refunds[0].paymentNo, allocs)
		return err
	case refundCaseSucceeded:
		return s.finalizeLegacyCase(ctx, existing)
	case refundCaseFailed, refundCaseFailedParent:
		if _, err := s.db.ExecContext(ctx, `UPDATE refund_applications SET state='FAILED_PERMANENT', last_error='legacy refund case failed'
			WHERE order_no = ? AND source='legacy_expired' AND state IN ('PENDING','PROCESSING')`, record.OrderNo); err != nil {
			return apperr.Internal("fail legacy refund applications", err)
		}
		return s.terminalLegacyResolution(ctx, record.OrderNo, legacyResolutionStateExpiredFinance,
			"EXPIRED_FINANCE", "FINANCE_HOLD", "")
	case refundCaseAdmitted, refundCaseExecuting, refundCaseUnknown:
		return nil
	default:
		return apperr.Conflict("legacy refund case is not resolvable from " + existing.State)
	}
}

func (s *Service) terminalLegacyResolution(ctx context.Context, orderNo, state, kind, scope, paymentNo string) error {
	ledgerState := ""
	switch state {
	case legacyResolutionStateExpiredZero:
		ledgerState = zeroPaymentPrefix + orderNo
	case legacyResolutionStateResolved:
		ledgerState = paymentNo
	}
	return db.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		var version int64
		var current string
		if err := tx.QueryRowContext(ctx, `SELECT state, version FROM legacy_payment_resolution
			WHERE order_no = ? FOR UPDATE`, orderNo).Scan(&current, &version); err != nil {
			return apperr.Internal("load legacy terminal row", err)
		}
		if current != legacyResolutionStateOpen && current != legacyResolutionStateResolving &&
			current != legacyResolutionStateCompensating {
			return nil
		}
		if ledgerState != "" {
			if _, err := tx.ExecContext(ctx, `UPDATE orders
				SET settlement_payment_no = ?, version = version + 1, updated_at = NOW(3)
				WHERE order_no = ? AND status = ? AND settlement_payment_no = ''`,
				ledgerState, orderNo, statusPaid); err != nil {
				return apperr.Internal("write legacy terminal settlement", err)
			}
		}
		_, err := tx.ExecContext(ctx, `UPDATE legacy_payment_resolution
			SET state = ?, resolution_kind = ?, resolution_id = ?, blocked_scope = ?,
			    resolved_payment_no = ?, resolved_at = IF(? IN ('RESOLVED','EXPIRED_ZERO','EXPIRED_REFUND','EXPIRED_FINANCE'), NOW(3), resolved_at),
			    closed_at = IF(? IN ('EXPIRED_FINANCE','REJECTED'), NOW(3), closed_at),
			    lease_owner = '', lease_until = NULL, version = version + 1, updated_at = NOW(3)
			WHERE order_no = ? AND state IN (?, ?, ?) AND version = ?`,
			state, kind, "lpr:"+orderNo, scope, paymentNo,
			state, state, orderNo,
			legacyResolutionStateOpen, legacyResolutionStateResolving, legacyResolutionStateCompensating, version)
		if err != nil {
			return apperr.Internal("write legacy terminal state", err)
		}
		return nil
	})
}

// ---- RPC: Get/Resolve/Resume (existing proto, no new RPC) ----

func (s *Service) GetLegacyResolution(ctx context.Context, req *pb.GetLegacyResolutionRequest) (*pb.LegacyResolution, error) {
	orderNo := strings.TrimSpace(req.GetOrderNo())
	if orderNo == "" {
		return nil, apperr.Invalid("order_no is required")
	}
	return s.loadLegacyResolution(ctx, s.db, orderNo)
}

func (s *Service) ResolveLegacyResolution(ctx context.Context, req *pb.ResolveLegacyResolutionRequest) (*pb.LegacyResolution, error) {
	orderNo := strings.TrimSpace(req.GetOrderNo())
	paymentNo := strings.TrimSpace(req.GetPaymentNo())
	operator := strings.TrimSpace(req.GetOperator())
	authorizedBy := strings.TrimSpace(req.GetAuthorizedBy())
	evidence := strings.TrimSpace(req.GetEvidenceRef())
	resolutionID := strings.TrimSpace(req.GetResolutionId())
	if orderNo == "" || operator == "" || authorizedBy == "" || evidence == "" || resolutionID == "" {
		return nil, apperr.Invalid("order_no, resolution_id, operator, authorized_by and evidence_ref are required")
	}
	if resolutionID != "lpr:"+orderNo {
		return nil, apperr.Failed("resolution_id does not match the order").
			WithDetails(map[string]any{"order_no": orderNo, "resolution_id": resolutionID})
	}
	err := db.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		var state string
		var resolvedAt, closedAt sql.NullTime
		if err := tx.QueryRowContext(ctx, `SELECT state, resolved_at, closed_at
			FROM legacy_payment_resolution WHERE order_no = ? FOR UPDATE`, orderNo).
			Scan(&state, &resolvedAt, &closedAt); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperr.NotFound("legacy resolution not found")
			}
			return apperr.Internal("load legacy resolution for resolve", err)
		}
		switch state {
		case legacyResolutionStateOpen, legacyResolutionStateResolving:
			if paymentNo == "" {
				// REJECTED is the existing Resolve command's terminal for dirty
				// data; it never touches orders/permits/release/Payment.
				_, err := tx.ExecContext(ctx, `UPDATE legacy_payment_resolution
					SET state = 'REJECTED', resolution_kind = 'REJECTED', resolution_id = ?,
					    blocked_scope = 'REJECTED_HOLD', operator = ?, authorized_by = ?, evidence_ref = ?,
					    closed_at = NOW(3), lease_owner = '', lease_until = NULL,
					    version = version + 1, updated_at = NOW(3)
					WHERE order_no = ? AND state IN (?, ?)`,
					resolutionID, operator, authorizedBy, evidence, orderNo,
					legacyResolutionStateOpen, legacyResolutionStateResolving)
				if err != nil {
					return apperr.Internal("write legacy REJECTED", err)
				}
				return nil
			}
			var current string
			if err := tx.QueryRowContext(ctx, `SELECT settlement_payment_no FROM orders
				WHERE order_no = ? FOR UPDATE`, orderNo).Scan(&current); err != nil {
				return apperr.Internal("lock order for legacy resolve", err)
			}
			if strings.TrimSpace(current) != "" {
				return apperr.Conflict("order already has an effective payment")
			}
			if _, err := tx.ExecContext(ctx, `UPDATE orders
				SET settlement_payment_no = ?, version = version + 1, updated_at = NOW(3)
				WHERE order_no = ? AND status = ? AND settlement_payment_no = ''`,
				paymentNo, orderNo, statusPaid); err != nil {
				return apperr.Internal("write resolved legacy payment", err)
			}
			_, err := tx.ExecContext(ctx, `UPDATE legacy_payment_resolution
				SET state = ?, resolution_kind = 'MANUAL', resolution_id = ?, blocked_scope = 'NONE',
				    resolved_payment_no = ?, operator = ?, authorized_by = ?, evidence_ref = ?,
				    resolved_at = NOW(3), lease_owner = '', lease_until = NULL,
				    version = version + 1, updated_at = NOW(3)
				WHERE order_no = ? AND state IN (?, ?)`,
				legacyResolutionStateResolved, resolutionID, paymentNo, operator, authorizedBy, evidence,
				orderNo, legacyResolutionStateOpen, legacyResolutionStateResolving)
			if err != nil {
				return apperr.Internal("write legacy RESOLVED", err)
			}
			return nil
		case legacyResolutionStateExpiredFinance:
			if closedAt.Valid {
				return apperr.Failed("EXPIRED_FINANCE is already closed; terminal rows cannot be reopened").
					WithDetails(map[string]any{"order_no": orderNo, "state": state})
			}
			if resolvedAt.Valid && resolvedAt.Time.Add(7*24*time.Hour).Before(time.Now()) {
				return apperr.Failed("EXPIRED_FINANCE is older than 7 days; escalate to a higher authorization role").
					WithDetails(map[string]any{"order_no": orderNo, "state": state, "reason": "LEGACY_FINANCE_ESCALATION_REQUIRED"})
			}
			_, err := tx.ExecContext(ctx, `UPDATE legacy_payment_resolution
				SET closed_at = NOW(3), operator = ?, authorized_by = ?, evidence_ref = ?,
				    version = version + 1, updated_at = NOW(3)
				WHERE order_no = ? AND state = 'EXPIRED_FINANCE' AND closed_at IS NULL`,
				operator, authorizedBy, evidence, orderNo)
			if err != nil {
				return apperr.Internal("close legacy EXPIRED_FINANCE", err)
			}
			return nil
		default:
			return apperr.Failed("legacy resolution is terminal and cannot be reopened").
				WithDetails(map[string]any{"order_no": orderNo, "state": state})
		}
	})
	if err != nil {
		return nil, err
	}
	return s.loadLegacyResolution(ctx, s.db, orderNo)
}

func (s *Service) ResumeLegacyResolution(ctx context.Context, req *pb.ResumeLegacyResolutionRequest) (*pb.LegacyResolution, error) {
	orderNo := strings.TrimSpace(req.GetOrderNo())
	if orderNo == "" {
		return nil, apperr.Invalid("order_no is required")
	}
	return s.loadLegacyResolution(ctx, s.db, orderNo)
}

func (s *Service) loadLegacyResolution(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, orderNo string) (*pb.LegacyResolution, error) {
	var out pb.LegacyResolution
	var expires time.Time
	err := q.QueryRowContext(ctx, `SELECT order_no, state, candidate_count, pay_cent, blocked_scope,
		resolution_kind, resolution_id, resolved_payment_no, operator, authorized_by, version, expires_at
		FROM legacy_payment_resolution WHERE order_no = ?`, orderNo).
		Scan(&out.OrderNo, &out.State, &out.CandidateCount, &out.PayCent, &out.BlockedScope,
			&out.ResolutionKind, &out.ResolutionId, &out.ResolvedPaymentNo, &out.Operator,
			&out.AuthorizedBy, &out.Version, &expires)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.NotFound("legacy resolution not found")
		}
		return nil, apperr.Internal("load legacy resolution view", err)
	}
	out.ExpiresAtUnix = expires.Unix()
	return &out, nil
}
