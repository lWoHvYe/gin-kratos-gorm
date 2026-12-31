package ai

import (
	"context"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/gen/mall/v1"
)

func TestSearchKnowledgeValidatesAndCapsLimit(t *testing.T) {
	svc := &Service{}
	if _, err := svc.SearchKnowledge(context.Background(), &pb.KnowledgeSearchRequest{Query: "x"}); err == nil {
		t.Fatal("nil rag must fail")
	}
	svc.rag = fakeRAG{}
	if _, err := svc.SearchKnowledge(context.Background(), &pb.KnowledgeSearchRequest{}); err == nil {
		t.Fatal("empty query must fail")
	}
	if _, err := svc.SearchKnowledge(context.Background(), &pb.KnowledgeSearchRequest{Query: "手机", Limit: 99}); err != nil {
		t.Fatal(err)
	}
}
