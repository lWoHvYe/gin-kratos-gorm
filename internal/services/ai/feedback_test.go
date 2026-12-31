package ai

import (
	"context"
	"strings"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/gen/mall/v1"
)

func TestFeedbackValidatesWithoutStorage(t *testing.T) {
	svc := &Service{}
	if _, err := svc.SubmitFeedback(context.Background(), &pb.AIFeedbackRequest{}); err == nil {
		t.Fatal("missing user accepted")
	}
	if _, err := svc.SubmitFeedback(context.Background(), &pb.AIFeedbackRequest{UserId: 1, Rating: 2}); err == nil {
		t.Fatal("invalid rating accepted")
	}
	if _, err := svc.SubmitFeedback(context.Background(), &pb.AIFeedbackRequest{UserId: 1, Rating: 1, Comment: strings.Repeat("x", 501)}); err == nil {
		t.Fatal("overlong comment accepted")
	}
	if _, err := svc.SubmitFeedback(context.Background(), &pb.AIFeedbackRequest{UserId: 1, Rating: 1}); err == nil {
		t.Fatal("missing storage accepted")
	}
	if _, err := svc.FeedbackSummary(context.Background(), &pb.FeedbackSummaryRequest{}); err == nil {
		t.Fatal("missing storage summary accepted")
	}
}
