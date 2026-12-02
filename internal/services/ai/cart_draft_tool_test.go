package ai

import (
	"context"
	"strings"
	"testing"

	pb "gin-kratos-gorm/api/gen/mall/v1"
	"google.golang.org/grpc"
)

type stubCatalog struct {
	sku *pb.Sku
}

func (s *stubCatalog) ListProducts(context.Context, *pb.ListProductsRequest, ...grpc.CallOption) (*pb.ProductList, error) {
	return &pb.ProductList{}, nil
}
func (s *stubCatalog) GetProduct(context.Context, *pb.GetProductRequest, ...grpc.CallOption) (*pb.Product, error) {
	return &pb.Product{Id: 7, Name: "测试商品"}, nil
}
func (s *stubCatalog) GetSku(context.Context, *pb.GetSkuRequest, ...grpc.CallOption) (*pb.Sku, error) {
	return s.sku, nil
}

type stubInventory struct{ available int64 }

func (s stubInventory) ListLowStock(context.Context, *pb.ListLowStockRequest, ...grpc.CallOption) (*pb.StockList, error) {
	return &pb.StockList{}, nil
}
func (s stubInventory) GetStock(context.Context, *pb.GetStockRequest, ...grpc.CallOption) (*pb.Stock, error) {
	return &pb.Stock{Available: s.available}, nil
}

type fakeDraftWriter struct {
	uid   int64
	draft any
	saved bool
}

func (f *fakeDraftWriter) Save(_ context.Context, _ string, uid int64, draft any) error {
	f.uid, f.draft, f.saved = uid, draft, true
	return nil
}
func (f *fakeDraftWriter) PopRecent(context.Context, int64) ([]byte, bool) { return nil, false }

func TestDraftCartValidatesAndSavesDraft(t *testing.T) {
	writer := &fakeDraftWriter{}
	catalog := &stubCatalog{sku: &pb.Sku{Id: 9, SpuId: 7, PriceCent: 29900, Status: "ENABLED"}}
	tl, err := newDraftCartTool(catalog, stubInventory{available: 6}, writer)
	if err != nil {
		t.Fatal(err)
	}
	out, err := runTool(t, tl, withUserID(context.Background(), 7), `{"items":[{"sku_id":9,"quantity":2}]}`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"read_only":true`) || !strings.Contains(out, `"next_action":"confirm_in_ui"`) {
		t.Fatalf("draft = %s", out)
	}
	if !strings.Contains(out, `"total_cent":59800`) {
		t.Fatalf("total = %s", out)
	}
	if !writer.saved || writer.uid != 7 || writer.draft == nil {
		t.Fatalf("draft not saved with user scope: %+v", writer)
	}
}

func TestDraftCartRejectsInvalidInputs(t *testing.T) {
	cases := []string{
		`{"items":[]}`,
		`{"items":[{"sku_id":9,"quantity":0}]}`,
		`{"items":[{"sku_id":9,"quantity":100}]}`,
	}
	for _, args := range cases {
		writer := &fakeDraftWriter{}
		catalog := &stubCatalog{sku: &pb.Sku{Id: 9, SpuId: 7, PriceCent: 29900, Status: "ENABLED"}}
		tl, _ := newDraftCartTool(catalog, stubInventory{available: 6}, writer)
		if _, err := runTool(t, tl, withUserID(context.Background(), 7), args); err == nil {
			t.Fatalf("args %s: expected error", args)
		}
		if writer.saved {
			t.Fatalf("args %s: must not save", args)
		}
	}
}

func TestDraftCartRejectsDisabledSkuAndInsufficientStock(t *testing.T) {
	writer := &fakeDraftWriter{}
	disabled := &stubCatalog{sku: &pb.Sku{Id: 9, SpuId: 7, PriceCent: 29900, Status: "DISABLED"}}
	tl, _ := newDraftCartTool(disabled, stubInventory{available: 6}, writer)
	if _, err := runTool(t, tl, withUserID(context.Background(), 7), `{"items":[{"sku_id":9,"quantity":1}]}`); err == nil {
		t.Fatal("disabled sku accepted")
	}

	enabled := &stubCatalog{sku: &pb.Sku{Id: 9, SpuId: 7, PriceCent: 29900, Status: "ENABLED"}}
	tl, _ = newDraftCartTool(enabled, stubInventory{available: 1}, writer)
	if _, err := runTool(t, tl, withUserID(context.Background(), 7), `{"items":[{"sku_id":9,"quantity":2}]}`); err == nil {
		t.Fatal("insufficient stock accepted")
	}
}

func TestDraftCartRequiresIdentity(t *testing.T) {
	writer := &fakeDraftWriter{}
	catalog := &stubCatalog{sku: &pb.Sku{Id: 9, SpuId: 7, PriceCent: 29900, Status: "ENABLED"}}
	tl, _ := newDraftCartTool(catalog, stubInventory{available: 6}, writer)
	if _, err := runTool(t, tl, context.Background(), `{"items":[{"sku_id":9,"quantity":1}]}`); err == nil {
		t.Fatal("missing identity accepted")
	}
	if writer.saved {
		t.Fatal("draft saved without identity")
	}
}

func TestSearchProductsClampsPageSize(t *testing.T) {
	catalog := &fakeCatalog{}
	tl, err := newSearchProductsTool(catalog)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := runTool(t, tl, context.Background(), `{"query":"键盘"}`); err != nil {
		t.Fatal(err)
	}
	if catalog.pageSize != 5 {
		t.Fatalf("default page size = %d, want 5", catalog.pageSize)
	}
	if _, err := runTool(t, tl, context.Background(), `{"query":"键盘","page_size":99}`); err != nil {
		t.Fatal(err)
	}
	if catalog.pageSize != maxToolResult {
		t.Fatalf("clamped page size = %d, want %d", catalog.pageSize, maxToolResult)
	}
}
