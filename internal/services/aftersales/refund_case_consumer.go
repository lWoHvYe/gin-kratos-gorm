package aftersales

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/consumer"
	"gin-kratos-gorm/internal/platform/mq"
	"gin-kratos-gorm/internal/platform/outbox"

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
	var status, orderNo, amountState string
	var effective int64
	if err := tx.QueryRowContext(ctx, `SELECT status, effective_amount_cent, amount_state, order_no FROM after_sales
		WHERE after_sale_no = ? FOR UPDATE`, afterSaleNo).Scan(&status, &effective, &amountState, &orderNo); err != nil {
		if err == sql.ErrNoRows {
			return apperr.NotFound("after sale not found")
		}
		return apperr.Internal("load after sale for case result", err)
	}
	if status == statusRefunded {
		return tx.Commit()
	}
	if status != statusRefunding {
		return apperr.Conflict("after sale is not REFUNDING: " + status)
	}
	switch strings.ToUpper(strings.TrimSpace(state)) {
	case "SUCCEEDED":
		refundNo := ""
		if len(refundNos) > 0 {
			refundNo = refundNos[0]
		}
		refundCent := effective
		var pendingState string
		var pendingRefund, goods, freight int64
		var ruleID string
		var refundsJSON []byte
		err := tx.QueryRowContext(ctx, `SELECT state, refund_cent, goods_cent, freight_cent, rule_id, refunds_json
			FROM after_sale_refund_cases WHERE after_sale_no = ? FOR UPDATE`, afterSaleNo).
			Scan(&pendingState, &pendingRefund, &goods, &freight, &ruleID, &refundsJSON)
		if errors.Is(err, sql.ErrNoRows) {
			return apperr.Conflict("refund case result has no pending breakdown")
		}
		if err != nil {
			return apperr.Internal("load pending refund breakdown", err)
		}
		if pendingState != "PENDING" {
			return apperr.Conflict("refund case breakdown is not PENDING: " + pendingState)
		}
		if err == nil && pendingState == "PENDING" {
			refundCent = pendingRefund
			var refunds []lineRefund
			if uerr := json.Unmarshal(refundsJSON, &refunds); uerr != nil {
				return apperr.Internal("decode pending refund breakdown", uerr)
			}
			for _, refund := range refunds {
				if refund.LineNo <= 0 {
					continue
				}
				if err := s.recordLineRefundTx(ctx, tx, orderNo, refund); err != nil {
					return err
				}
				if err := s.clearPendingLineTx(ctx, tx, orderNo, refund.LineNo, refund.Quantity); err != nil {
					return err
				}
				payload, _ := json.Marshal(map[string]any{
					"after_sale_no": afterSaleNo, "order_no": orderNo, "line_no": refund.LineNo,
					"quantity": refund.Quantity, "refunded_amount_cent": refund.AmountCent,
				})
				if err := outbox.Append(ctx, tx, outbox.Event{
					Topic: "shop.aftersale.line_refunded.v1", AggregateType: "after_sale",
					AggregateID: afterSaleNo, EventType: "aftersale.line_refunded", Payload: payload,
				}); err != nil {
					return apperr.Internal("append line refunded from case", err)
				}
			}
			if err := s.recordRefundBreakdownTx(ctx, tx, afterSaleNo, goods, freight, ruleID); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `UPDATE after_sale_refund_cases SET state='APPLIED' WHERE after_sale_no=?`, afterSaleNo); err != nil {
				return apperr.Internal("apply pending refund breakdown", err)
			}
		}
		if effective > refundCent {
			var ledger amountLedger
			if err := tx.QueryRowContext(ctx, `SELECT order_no, captured_cent, consumed_cent, source, version
				FROM after_sale_amount_ledger WHERE order_no = ? FOR UPDATE`, orderNo).
				Scan(&ledger.orderNo, &ledger.captured, &ledger.consumed, &ledger.source, &ledger.version); err != nil {
				return apperr.Internal("load ledger for refund case", err)
			}
			if err := releaseAmountTx(ctx, tx, &ledger, effective-refundCent); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE after_sales
			SET status = ?, effective_amount_cent = ?, refund_no = ?, refunded_cent = ?, amount_state = ?, version = version + 1
			WHERE after_sale_no = ?`, statusRefunded, refundCent, refundNo, refundCent, amountConsumed, afterSaleNo); err != nil {
			return apperr.Internal("mark after sale refunded from case", err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE after_sale_refund_tasks
			SET status = ?, last_error = '', lease_owner = '', lease_until = NULL, updated_at = NOW(3)
			WHERE after_sale_no = ?`, taskDone, afterSaleNo); err != nil {
			return apperr.Internal("complete refund task from case", err)
		}
	case "FAILED_PERMANENT", "FAILED":
		if amountState == amountReleased {
			// Duplicate at-least-once delivery: release already happened.
			if _, err := tx.ExecContext(ctx, `UPDATE after_sale_refund_cases SET state='FAILED' WHERE after_sale_no=?`, afterSaleNo); err != nil {
				return apperr.Internal("fail pending refund breakdown", err)
			}
			if _, err := tx.ExecContext(ctx, `UPDATE after_sale_refund_tasks
				SET status = ?, last_error = ?, lease_owner = '', lease_until = NULL, updated_at = NOW(3)
				WHERE after_sale_no = ?`, taskFailed, "refund case failed permanently", afterSaleNo); err != nil {
				return apperr.Internal("fail refund task from case", err)
			}
			return tx.Commit()
		}
		if err := s.releasePendingForAfterSaleTx(ctx, tx, afterSaleNo); err != nil {
			return err
		}
		var ledger amountLedger
		if effective > 0 {
			if err := tx.QueryRowContext(ctx, `SELECT order_no, captured_cent, consumed_cent, source, version
				FROM after_sale_amount_ledger WHERE order_no = ? FOR UPDATE`, orderNo).
				Scan(&ledger.orderNo, &ledger.captured, &ledger.consumed, &ledger.source, &ledger.version); err != nil {
				return apperr.Internal("load ledger for failed refund case", err)
			}
			if err := releaseAmountTx(ctx, tx, &ledger, effective); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE after_sale_refund_cases SET state='FAILED' WHERE after_sale_no=?`, afterSaleNo); err != nil {
			return apperr.Internal("fail pending refund breakdown", err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE after_sales SET amount_state = ?, version = version + 1 WHERE after_sale_no = ?`, amountReleased, afterSaleNo); err != nil {
			return apperr.Internal("release failed after sale amount", err)
		}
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
