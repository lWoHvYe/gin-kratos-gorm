package aftersales

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"strings"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/consumer"
	"gin-kratos-gorm/internal/platform/mq"

	"github.com/nats-io/nats.go"
)

type refundCaseUpdated struct {
	CaseID    string   `json:"case_id"`
	OrderNo   string   `json:"order_no"`
	State     string   `json:"state"`
	RefundNos []string `json:"refund_nos"`
	Kind      string   `json:"kind"`
}

// RunRefundCaseConsumer applies the Order refund case result to the after-sale
// aggregate. It is the async completion path; the worker no longer marks
// REFUNDED before the case is SUCCEEDED.
func RunRefundCaseConsumer(ctx context.Context, client *mq.Client, svc *Service, logger *slog.Logger) {
	err := consumer.Subscribe(ctx, client, logger, consumer.Config{
		Subject:    "shop.refund.case_updated.v1",
		Durable:    "aftersales-refund-case",
		Queue:      "aftersales-refund-case",
		MaxDeliver: 10,
	}, func(hctx context.Context, msg *nats.Msg) error {
		return handleRefundCaseUpdated(hctx, svc, msg.Data)
	})
	if err != nil {
		logger.Error("subscribe refund.case_updated", "error", err)
	}
}

func handleRefundCaseUpdated(ctx context.Context, svc *Service, data []byte) error {
	var ev refundCaseUpdated
	if err := json.Unmarshal(data, &ev); err != nil {
		return consumer.Permanent(err)
	}
	if ev.Kind != "" && ev.Kind != "AFTERSALE" {
		return nil // TCC/legacy cases have no after-sale mirror
	}
	return svc.applyRefundCaseResult(ctx, ev.CaseID, ev.State, ev.RefundNos)
}

// applyRefundCaseResult is the only async writer of after-sale completion.
func (s *Service) applyRefundCaseResult(ctx context.Context, afterSaleNo, state string, refundNos []string) error {
	if strings.TrimSpace(afterSaleNo) == "" {
		return apperr.Invalid("case_id is required")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return apperr.Internal("begin refund case result", err)
	}
	defer func() { _ = tx.Rollback() }()
	var status string
	var effective int64
	if err := tx.QueryRowContext(ctx, `SELECT status, effective_amount_cent FROM after_sales
		WHERE after_sale_no = ? FOR UPDATE`, afterSaleNo).Scan(&status, &effective); err != nil {
		if err == sql.ErrNoRows {
			return apperr.NotFound("after sale not found")
		}
		return apperr.Internal("load after sale for case result", err)
	}
	if status == statusRefunded {
		return tx.Commit()
	}
	switch strings.ToUpper(strings.TrimSpace(state)) {
	case "SUCCEEDED":
		refundNo := ""
		if len(refundNos) > 0 {
			refundNo = refundNos[0]
		}
		if _, err := tx.ExecContext(ctx, `UPDATE after_sales
			SET status = ?, refund_no = ?, refunded_cent = ?, amount_state = ?, version = version + 1
			WHERE after_sale_no = ?`, statusRefunded, refundNo, effective, amountConsumed, afterSaleNo); err != nil {
			return apperr.Internal("mark after sale refunded from case", err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE after_sale_refund_tasks
			SET status = ?, last_error = '', lease_owner = '', lease_until = NULL, updated_at = NOW(3)
			WHERE after_sale_no = ?`, taskDone, afterSaleNo); err != nil {
			return apperr.Internal("complete refund task from case", err)
		}
	case "FAILED_PERMANENT", "FAILED":
		if _, err := tx.ExecContext(ctx, `UPDATE after_sale_refund_tasks
			SET status = ?, last_error = ?, lease_owner = '', lease_until = NULL, updated_at = NOW(3)
			WHERE after_sale_no = ?`, taskFailed, "refund case failed permanently", afterSaleNo); err != nil {
			return apperr.Internal("fail refund task from case", err)
		}
	default: // UNKNOWN/EXECUTING: keep task pending for reconcile
		if _, err := tx.ExecContext(ctx, `UPDATE after_sale_refund_tasks
			SET last_error = ?, updated_at = NOW(3) WHERE after_sale_no = ?`, "refund case "+state, afterSaleNo); err != nil {
			return apperr.Internal("pending refund task from case", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return apperr.Internal("commit refund case result", err)
	}
	return nil
}
