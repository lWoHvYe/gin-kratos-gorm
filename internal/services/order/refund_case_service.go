package order

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

func refundCaseReply(c *RefundCase) *pb.RefundCaseReply {
	if c == nil {
		return nil
	}
	return &pb.RefundCaseReply{CaseId: c.CaseID, RefundId: c.RefundID, State: c.State,
		Version: c.Version, AmountCent: c.AmountCent, PaymentNo: c.PaymentNo, AdmissionResult: c.AdmissionResult}
}

func (s *Service) SubmitCase(ctx context.Context, req *pb.RefundCaseSubmitRequest) (*pb.RefundCaseReply, error) {
	c := &RefundCase{CaseID: req.GetCaseId(), ParentCaseID: req.GetParentCaseId(), RefundID: req.GetRefundId(),
		Kind: req.GetKind(), OrderNo: req.GetOrderNo(), Source: req.GetSource(), AmountCent: req.GetAmountCent(),
		PaymentNo: req.GetPaymentNo()}
	items := make([]RefundItem, 0, len(req.GetItems()))
	for _, it := range req.GetItems() {
		items = append(items, RefundItem{ItemID: it.GetItemId(), RefundID: it.GetRefundId(),
			GroupNo: it.GetGroupNo(), AmountCent: it.GetAmountCent()})
	}
	got, err := s.SubmitRefundCase(ctx, c, items, nil)
	if err != nil {
		return nil, err
	}
	return refundCaseReply(got), nil
}

func (s *Service) GetCase(ctx context.Context, req *pb.RefundCaseGetRequest) (*pb.RefundCaseReply, error) {
	c, err := s.LoadRefundCase(ctx, req.GetCaseId())
	if err != nil {
		return nil, err
	}
	return refundCaseReply(c), nil
}

func (s *Service) CancelCase(ctx context.Context, req *pb.RefundCaseGetRequest) (*pb.RefundCaseReply, error) {
	c, err := s.CancelRefundCase(ctx, req.GetCaseId())
	if err != nil {
		return nil, err
	}
	return refundCaseReply(c), nil
}

func (s *Service) ClaimCase(ctx context.Context, req *pb.RefundCaseClaimRequest) (*pb.RefundCaseReply, error) {
	if err := s.ClaimRefundCase(ctx, req.GetCaseId(), req.GetOwnerId(), req.GetTicket()); err != nil {
		return nil, err
	}
	return s.GetCase(ctx, &pb.RefundCaseGetRequest{CaseId: req.GetCaseId()})
}

func (s *Service) CreateReviewCommand(ctx context.Context, req *pb.RefundReviewCreateRequest) (*pb.RefundReviewReply, error) {
	expires, err := time.Parse(time.RFC3339, strings.TrimSpace(req.GetExpiresAt()))
	if err != nil {
		return nil, apperr.Invalid("expires_at must be RFC3339")
	}
	cmd := &RefundReviewCommand{CommandID: req.GetCommandId(), CaseID: req.GetCaseId(), Action: req.GetAction(),
		AmountCent: req.GetAmountCent(), OperatorID: req.GetOperatorId(), Ticket: req.GetTicket(),
		OwnerApprovalRef: req.GetOwnerApprovalRef(), EvidenceRef: req.GetEvidenceRef(), ReasonCode: req.GetReasonCode(),
		ExpiresAt: expires}
	if err := s.CreateRefundReviewCommand(ctx, cmd); err != nil {
		return nil, err
	}
	return s.reviewReply(ctx, cmd.CommandID)
}

func (s *Service) ApproveReviewCommand(ctx context.Context, req *pb.RefundReviewDecisionRequest) (*pb.RefundReviewReply, error) {
	if err := s.ApproveRefundReviewCommand(ctx, req.GetCommandId(), req.GetUserId()); err != nil {
		return nil, err
	}
	return s.reviewReply(ctx, req.GetCommandId())
}

func (s *Service) SecondApproveReviewCommand(ctx context.Context, req *pb.RefundReviewDecisionRequest) (*pb.RefundReviewReply, error) {
	if err := s.SecondApproveRefundReviewCommand(ctx, req.GetCommandId(), req.GetUserId()); err != nil {
		return nil, err
	}
	return s.reviewReply(ctx, req.GetCommandId())
}

func (s *Service) ExecuteReviewCommand(ctx context.Context, req *pb.RefundReviewDecisionRequest) (*pb.RefundCaseReply, error) {
	c, err := s.ExecuteRefundReviewCommand(ctx, req.GetCommandId(), req.GetUserId())
	if err != nil {
		return nil, err
	}
	return refundCaseReply(c), nil
}

func (s *Service) ConfirmZeroCase(ctx context.Context, req *pb.RefundCaseGetRequest) (*pb.RefundCaseReply, error) {
	c, err := s.ConfirmZeroRefundCase(ctx, req.GetCaseId())
	if err != nil {
		return nil, err
	}
	return refundCaseReply(c), nil
}

func (s *Service) ResolveLegacyPayment(ctx context.Context, req *pb.LegacyResolveRequest) (*pb.RefundCaseReply, error) {
	c, err := s.LoadRefundCase(ctx, req.GetCaseId())
	if err != nil {
		return nil, err
	}
	got, err := s.ResolveLegacyRefundPayment(ctx, req.GetCaseId(), req.GetPaymentNo(),
		[]RefundAllocation{{PaymentNo: req.GetPaymentNo(), AmountCent: c.AmountCent}})
	if err != nil {
		return nil, err
	}
	return refundCaseReply(got), nil
}

func (s *Service) CreateTCCBatch(ctx context.Context, req *pb.TCCBatchCreateRequest) (*pb.RefundCaseReply, error) {
	if strings.TrimSpace(req.GetBatchId()) == "" || strings.TrimSpace(req.GetOrderNo()) == "" || len(req.GetGroups()) == 0 {
		return nil, apperr.Invalid("batch_id, order_no and groups are required")
	}
	var total int64
	for _, g := range req.GetGroups() {
		if g.GetAmountCent() <= 0 || strings.TrimSpace(g.GetGroupNo()) == "" || strings.TrimSpace(g.GetPaymentNo()) == "" {
			return nil, apperr.Invalid("each group needs group_no, payment_no and positive amount")
		}
		total += g.GetAmountCent()
	}
	parent := &RefundCase{CaseID: req.GetBatchId(), Kind: refundKindTCCBatch, OrderNo: req.GetOrderNo(),
		Source: req.GetSource(), AmountCent: total}
	existingParent, perr := s.LoadRefundCase(ctx, req.GetBatchId())
	switch {
	case apperr.IsCode(perr, apperr.CodeNotFound):
		if _, err := s.SubmitRefundCase(ctx, parent, nil, nil); err != nil {
			return nil, err
		}
		if _, err := s.OpenTCCBatchCase(ctx, req.GetBatchId()); err != nil {
			return nil, err
		}
	case perr != nil:
		return nil, perr
	case existingParent.State == refundCaseRequested:
		if _, err := s.OpenTCCBatchCase(ctx, req.GetBatchId()); err != nil {
			return nil, err
		}
	case existingParent.Kind != refundKindTCCBatch:
		return nil, apperr.Conflict("TCC_BATCH_ID_COLLISION: existing case is not a TCC batch")
	}
	for _, g := range req.GetGroups() {
		childID := req.GetBatchId() + ":" + g.GetGroupNo()
		child := &RefundCase{CaseID: childID, ParentCaseID: req.GetBatchId(), RefundID: g.GetRefundId(),
			Kind: refundKindTCCGroup, OrderNo: req.GetOrderNo(), Source: req.GetSource(),
			AmountCent: g.GetAmountCent(), PaymentNo: g.GetPaymentNo()}
		items := []RefundItem{{ItemID: childID + ":item", RefundID: g.GetRefundId(), GroupNo: g.GetGroupNo(), AmountCent: g.GetAmountCent()}}
		allocs := []RefundAllocation{{PaymentNo: g.GetPaymentNo(), AmountCent: g.GetAmountCent()}}
		if _, err := s.SubmitRefundCase(ctx, child, items, allocs); err != nil {
			return nil, err
		}
	}
	return refundCaseReply(parent), nil
}

func (s *Service) reviewReply(ctx context.Context, commandID string) (*pb.RefundReviewReply, error) {
	var state string
	var version int64
	if err := s.db.QueryRowContext(ctx, `SELECT state, version FROM refund_review_commands WHERE command_id = ?`,
		commandID).Scan(&state, &version); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.NotFound("review command not found")
		}
		return nil, apperr.Internal("load review command state", err)
	}
	return &pb.RefundReviewReply{CommandId: commandID, State: state, Version: version}, nil
}
