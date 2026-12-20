package inventory

import (
	"testing"

	"gin-kratos-gorm/internal/platform/apperr"
)

func TestReplayOutcomeSummaryAndErrorClassification(t *testing.T) {
	summary := operationSummary{
		OperationID: "op-outcome", Status: opStatusPartial,
		Total: 3, Succeeded: 2, Failed: 0, Skipped: 1, Retryable: 0,
	}
	response := replaySummaryResponse(summary)
	if response.GetOperationId() != "op-outcome" || response.GetStatus() != opStatusPartial ||
		response.GetTotalItems() != 3 || response.GetSucceededItems() != 2 ||
		response.GetFailedItems() != 0 || response.GetSkippedItems() != 1 || response.GetRetryableItems() != 0 {
		t.Fatalf("summary response = %+v", response)
	}
	if err := replayResultError(summary); err != nil {
		t.Fatalf("skipped-only PARTIAL must be an OK response, got %v", err)
	}
	if got := replaySummaryResponse(operationSummary{OperationID: "op-ok", Status: opStatusSucceeded, Total: 2, Succeeded: 2}); got.GetStatus() != opStatusSucceeded {
		t.Fatalf("SUCCEEDED mapping = %+v", got)
	}
	if err := replayResultError(operationSummary{Retryable: 1}); !apperr.IsCode(err, apperr.CodeUnavailable) {
		t.Fatalf("retryable classification = %v, want UNAVAILABLE", err)
	}
	if err := replayResultError(operationSummary{Failed: 1}); !apperr.IsCode(err, apperr.CodeFailedPrecondition) {
		t.Fatalf("failed classification = %v, want FAILED_PRECONDITION", err)
	}
	if err := replayResultError(operationSummary{Status: opStatusSucceeded, Total: 1, Succeeded: 1}); err != nil {
		t.Fatalf("SUCCEEDED must not be an error, got %v", err)
	}
}
