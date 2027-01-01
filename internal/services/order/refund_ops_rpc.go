package order

import (
	"context"
	"strings"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

const refundOpsTokenHashPrefix = "tok:"

// authenticateRefundOps verifies the token and returns the actor. It is
// fail-closed when no parser is wired.
func (s *Service) authenticateRefundOps(raw string, allowed ...string) (RefundOpsClaims, error) {
	if s.refundOpsTokens == nil {
		return RefundOpsClaims{}, apperr.Unauthenticated("refund-ops admin surface is closed")
	}
	claims, err := s.refundOpsTokens.ParseRefundOpsToken(raw)
	if err != nil {
		return RefundOpsClaims{}, err
	}
	if claims.UserID <= 0 {
		return RefundOpsClaims{}, apperr.Unauthenticated("invalid refund-ops actor")
	}
	for _, want := range allowed {
		for _, got := range claims.Roles {
			if got == want {
				return claims, nil
			}
		}
	}
	return RefundOpsClaims{}, apperr.Forbidden("REFUND_OPS_FORBIDDEN: role not allowed")
}

func (s *Service) Queue(ctx context.Context, req *pb.RefundOpsQueueRequest) (*pb.RefundOpsQueueReply, error) {
	if _, err := s.authenticateRefundOps(req.GetToken(), "ops", "admin", "finance"); err != nil {
		return nil, err
	}
	items, err := s.refundOpsQueue(ctx, int(req.GetLimit()))
	if err != nil {
		return nil, err
	}
	out := &pb.RefundOpsQueueReply{Items: make([]*pb.RefundOpsQueueItem, 0, len(items))}
	for _, it := range items {
		out.Items = append(out.Items, &pb.RefundOpsQueueItem{
			RefundId: it.RefundID, OrderNo: it.OrderNo, GroupNo: it.GroupNo,
			AmountCent: it.AmountCent, Result: it.Result, State: it.State, Version: it.Version,
			OwnerId: it.OwnerID, Ticket: it.Ticket, ClaimedAtUnix: it.ClaimedAt.Time.Unix(),
		})
	}
	return out, nil
}

func (s *Service) Request(ctx context.Context, req *pb.RefundOpsRequestAction) (*pb.RefundOpsActionReply, error) {
	actor, err := s.authenticateRefundOps(req.GetToken(), "ops", "admin")
	if err != nil {
		return nil, err
	}
	expires, err := time.Parse(time.RFC3339, strings.TrimSpace(req.GetExpiresAt()))
	if err != nil {
		return nil, apperr.Invalid("expires_at must be RFC3339")
	}
	a := &RefundOpsAuthorization{
		AuthorizationID: req.GetAuthorizationId(), OpID: req.GetOpId(), Action: req.GetAction(),
		RefundID: req.GetRefundId(), OrderNo: req.GetOrderNo(), GroupNo: req.GetGroupNo(),
		AfterSaleNo: req.GetAfterSaleNo(), BatchID: req.GetBatchId(), AmountCent: req.GetAmountCent(),
		OperatorID: actor.UserID, ReasonCode: req.GetReasonCode(), EvidenceRef: req.GetEvidenceRef(),
		Ticket: req.GetTicket(), OwnerApprovalRef: req.GetOwnerApprovalRef(), ExpiresAt: expires,
	}
	if err := s.createRefundOpsAuthorization(ctx, a); err != nil {
		return nil, err
	}
	return s.refundOpsActionReply(ctx, a.AuthorizationID)
}

func (s *Service) Approve(ctx context.Context, req *pb.RefundOpsApproveRequest) (*pb.RefundOpsActionReply, error) {
	actor, err := s.authenticateRefundOps(req.GetToken(), "admin", "finance")
	if err != nil {
		return nil, err
	}
	if err := s.approveRefundOpsAuthorization(ctx, req.GetAuthorizationId(), "authorizer", actor.UserID, actor.TokenID); err != nil {
		return nil, err
	}
	return s.refundOpsActionReply(ctx, req.GetAuthorizationId())
}

func (s *Service) Review(ctx context.Context, req *pb.RefundOpsReviewRequest) (*pb.RefundOpsActionReply, error) {
	actor, err := s.authenticateRefundOps(req.GetToken(), "finance", "admin")
	if err != nil {
		return nil, err
	}
	if err := s.approveRefundOpsAuthorization(ctx, req.GetAuthorizationId(), "reviewer", actor.UserID, actor.TokenID); err != nil {
		return nil, err
	}
	return s.refundOpsActionReply(ctx, req.GetAuthorizationId())
}

func (s *Service) Claim(ctx context.Context, req *pb.RefundOpsClaimRequest) (*pb.RefundOpsActionReply, error) {
	actor, err := s.authenticateRefundOps(req.GetToken(), "ops", "admin")
	if err != nil {
		return nil, err
	}
	if err := s.claimRefundReview(ctx, req.GetRefundId(), actor.UserID, req.GetTicket()); err != nil {
		return nil, err
	}
	return &pb.RefundOpsActionReply{State: "CLAIMED"}, nil
}

func (s *Service) Execute(ctx context.Context, req *pb.RefundOpsExecuteRequest) (*pb.RefundOpsActionReply, error) {
	actor, err := s.authenticateRefundOps(req.GetToken(), "ops", "admin")
	if err != nil {
		return nil, err
	}
	state, version, err := s.executeRefundOpsAction(ctx, req.GetAuthorizationId(), actor)
	if err != nil {
		return nil, err
	}
	return &pb.RefundOpsActionReply{
		AuthorizationId: req.GetAuthorizationId(), State: state, Version: version,
	}, nil
}

func (s *Service) Retry(ctx context.Context, req *pb.RefundOpsRetryRequest) (*pb.RefundOpsActionReply, error) {
	actor, err := s.authenticateRefundOps(req.GetToken(), "ops", "admin")
	if err != nil {
		return nil, err
	}
	state, version, err := s.retryRefundOpsAction(ctx, req.GetAuthorizationId(), actor)
	if err != nil {
		return nil, err
	}
	return &pb.RefundOpsActionReply{
		AuthorizationId: req.GetAuthorizationId(), State: state, Version: version,
	}, nil
}

func (s *Service) refundOpsActionReply(ctx context.Context, authorizationID string) (*pb.RefundOpsActionReply, error) {
	var state string
	var version int64
	if err := s.db.QueryRowContext(ctx, `SELECT state, version FROM refund_ops_authorizations
		WHERE authorization_id = ?`, authorizationID).Scan(&state, &version); err != nil {
		return nil, apperr.Internal("load refund ops authorization state", err)
	}
	return &pb.RefundOpsActionReply{AuthorizationId: authorizationID, State: state, Version: version}, nil
}
