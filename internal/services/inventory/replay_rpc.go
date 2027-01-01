package inventory

import (
	"context"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// ReplayInventoryOperationForCLI keeps the one-shot CLI entrypoint stable.
func (s *Service) ReplayInventoryOperationForCLI(ctx context.Context, operationID string, skus []int64) error {
	summary, err := s.replayOperation(ctx, operationID, skus, nil, false)
	if err != nil {
		return err
	}
	return replayResultError(summary)
}

// ReplayInventoryOperation is the gRPC/admin recovery surface over the same
// explicit replay. Completed items are never replayed.
func (s *Service) ReplayInventoryOperation(ctx context.Context, req *pb.ReplayInventoryOperationRequest) (*pb.Empty, error) {
	summary, err := s.replayOperation(ctx, req.GetOperationId(), req.GetSkuIds(), nil, false)
	if err != nil {
		return nil, err
	}
	if err := replayResultError(summary); err != nil {
		return nil, err
	}
	return &pb.Empty{}, nil
}

// ReplayInventoryOperationScoped is the warehouse-scoped recovery surface.
// It returns the operation summary rather than Empty so skipped-only PARTIAL
// outcomes are distinguishable from a real SUCCEEDED result.
func (s *Service) ReplayInventoryOperationScoped(ctx context.Context, req *pb.ReplayInventoryOperationScopedRequest) (*pb.ReplayInventoryOperationScopedResponse, error) {
	summary, err := s.replayInventoryOperationScoped(ctx, req.GetOperationId(), req.GetSkuIds(), req.GetWarehouseIds())
	if err != nil {
		return nil, err
	}
	return replaySummaryResponse(summary), nil
}

// ReplayInventoryOperationScopedForCLI keeps the CLI on the same validation,
// selection, and outcome path as the scoped RPC.
func (s *Service) ReplayInventoryOperationScopedForCLI(ctx context.Context, operationID string, skus, warehouseIDs []int64) (operationSummary, error) {
	return s.replayInventoryOperationScoped(ctx, operationID, skus, warehouseIDs)
}

func (s *Service) replayInventoryOperationScoped(ctx context.Context, operationID string, skus, warehouseIDs []int64) (operationSummary, error) {
	if err := validateScopedReplayIDs(skus, warehouseIDs); err != nil {
		return operationSummary{}, err
	}
	summary, err := s.replayOperation(ctx, operationID, skus, warehouseIDs, true)
	if err != nil {
		return summary, err
	}
	if err := replayResultError(summary); err != nil {
		return summary, err
	}
	return summary, nil
}

func replaySummaryResponse(summary operationSummary) *pb.ReplayInventoryOperationScopedResponse {
	return &pb.ReplayInventoryOperationScopedResponse{
		OperationId:    summary.OperationID,
		Status:         summary.Status,
		TotalItems:     int32(summary.Total),
		SucceededItems: int32(summary.Succeeded),
		FailedItems:    int32(summary.Failed),
		SkippedItems:   int32(summary.Skipped),
		RetryableItems: int32(summary.Retryable),
	}
}
