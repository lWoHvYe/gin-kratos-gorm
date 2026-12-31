package ai

import (
	"context"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/gen/mall/v1"
)

type fakeRAGIndex struct {
	searched, upserted, deleted, reconciled bool
}

func (f *fakeRAGIndex) Search(context.Context, string, int) ([]ragDoc, error) {
	f.searched = true
	return []ragDoc{{ID: "doc1"}}, nil
}
func (f *fakeRAGIndex) UpsertProduct(context.Context, *pb.Product) error {
	f.upserted = true
	return nil
}
func (f *fakeRAGIndex) DeleteProduct(context.Context, int64) error {
	f.deleted = true
	return nil
}
func (f *fakeRAGIndex) ReconcileProducts(context.Context, catalogClient) error {
	f.reconciled = true
	return nil
}

func TestLazyRAGFailsClosedUntilSet(t *testing.T) {
	l := NewLazyRAG()
	if _, err := l.Search(context.Background(), "q", 1); err == nil {
		t.Fatal("search before set must fail")
	}
	if err := l.UpsertProduct(context.Background(), &pb.Product{}); err == nil {
		t.Fatal("upsert before set must fail")
	}
	if err := l.DeleteProduct(context.Background(), 1); err == nil {
		t.Fatal("delete before set must fail")
	}
	if err := l.ReconcileProducts(context.Background(), nil); err == nil {
		t.Fatal("reconcile before set must fail")
	}
}

func TestLazyRAGDelegatesAfterSet(t *testing.T) {
	l := NewLazyRAG()
	fake := &fakeRAGIndex{}
	l.Set(fake)
	if docs, err := l.Search(context.Background(), "q", 1); err != nil || len(docs) != 1 {
		t.Fatalf("search = %v, %v", docs, err)
	}
	if err := l.UpsertProduct(context.Background(), &pb.Product{}); err != nil {
		t.Fatal(err)
	}
	if err := l.DeleteProduct(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if err := l.ReconcileProducts(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if !fake.searched || !fake.upserted || !fake.deleted || !fake.reconciled {
		t.Fatalf("not delegated: %+v", fake)
	}
}
