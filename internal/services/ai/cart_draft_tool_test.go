package ai

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/gen/mall/v1"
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

type draftTestCatalog struct {
	sku                *pb.Sku
	productErr         error
	blockSkuOnCall     int
	blockProductOnCall int
	skuCalls           int
	productCalls       int
	skuDeadline        time.Time
	productDeadline    time.Time
}

func (c *draftTestCatalog) ListProducts(context.Context, *pb.ListProductsRequest, ...grpc.CallOption) (*pb.ProductList, error) {
	return &pb.ProductList{}, nil
}

func (c *draftTestCatalog) GetProduct(ctx context.Context, _ *pb.GetProductRequest, _ ...grpc.CallOption) (*pb.Product, error) {
	c.productCalls++
	c.productDeadline, _ = ctx.Deadline()
	if c.blockProductOnCall == c.productCalls {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if c.productErr != nil {
		return nil, c.productErr
	}
	return &pb.Product{Id: 7, Name: "测试商品"}, nil
}

func (c *draftTestCatalog) GetSku(ctx context.Context, _ *pb.GetSkuRequest, _ ...grpc.CallOption) (*pb.Sku, error) {
	c.skuCalls++
	c.skuDeadline, _ = ctx.Deadline()
	if c.blockSkuOnCall == c.skuCalls {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return c.sku, nil
}

type draftTestInventory struct {
	available        int64
	blockStockOnCall int
	stockCalls       int
	stockDeadline    time.Time
}

func (i *draftTestInventory) ListLowStock(context.Context, *pb.ListLowStockRequest, ...grpc.CallOption) (*pb.StockList, error) {
	return &pb.StockList{}, nil
}

func (i *draftTestInventory) GetStock(ctx context.Context, _ *pb.GetStockRequest, _ ...grpc.CallOption) (*pb.Stock, error) {
	i.stockCalls++
	i.stockDeadline, _ = ctx.Deadline()
	if i.blockStockOnCall == i.stockCalls {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return &pb.Stock{Available: i.available}, nil
}

type draftTestWriter struct {
	blockSave       bool
	waitForDeadline bool
	ignoreContext   bool
	calls           int
	saved           bool
	deadline        time.Time
	ids             []string
}

func (w *draftTestWriter) Save(ctx context.Context, draftID string, _ int64, _ any) error {
	w.calls++
	w.deadline, _ = ctx.Deadline()
	if w.ignoreContext {
		w.saved = true
		w.ids = append(w.ids, draftID)
		return nil
	}
	if w.blockSave || w.waitForDeadline {
		<-ctx.Done()
	}
	if w.blockSave {
		return ctx.Err()
	}
	if w.waitForDeadline {
		return nil
	}
	w.saved = true
	w.ids = append(w.ids, draftID)
	return nil
}

func (w *draftTestWriter) PopRecent(context.Context, int64) ([]byte, bool) { return nil, false }

func draftArgs() string {
	return `{"items":[{"sku_id":9,"quantity":2}]}`
}

func TestDraftCartAddsToolDeadlineAndPreservesSuccess(t *testing.T) {
	writer := &draftTestWriter{}
	catalog := &draftTestCatalog{sku: &pb.Sku{Id: 9, SpuId: 7, PriceCent: 29900, Status: "ENABLED"}}
	inventory := &draftTestInventory{available: 6}
	tl, err := newDraftCartTool(catalog, inventory, writer)
	if err != nil {
		t.Fatal(err)
	}
	ctx, _ := withDraftSink(withUserID(context.Background(), 7))
	out, err := runTool(t, tl, ctx, draftArgs())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"read_only":true`) || !strings.Contains(out, `"next_action":"confirm_in_ui"`) {
		t.Fatalf("draft = %s", out)
	}
	if !writer.saved {
		t.Fatal("successful draft was not saved")
	}
	if actionDraftCount(ctx) != 1 {
		t.Fatalf("draft publication count = %d, want 1", actionDraftCount(ctx))
	}
	for name, deadline := range map[string]time.Time{
		"catalog sku":     catalog.skuDeadline,
		"catalog product": catalog.productDeadline,
		"inventory stock": inventory.stockDeadline,
		"draft writer":    writer.deadline,
	} {
		if deadline.IsZero() {
			t.Fatalf("%s did not receive a child deadline", name)
		}
		remaining := time.Until(deadline)
		if remaining > toolTimeout || remaining < toolTimeout-2*time.Second {
			t.Fatalf("%s deadline remaining = %v, want about %v", name, remaining, toolTimeout)
		}
	}
}

func TestDraftCartOptionalNameFailureKeepsSuccess(t *testing.T) {
	writer := &draftTestWriter{}
	catalog := &draftTestCatalog{
		sku:        &pb.Sku{Id: 9, SpuId: 7, PriceCent: 29900, Status: "ENABLED"},
		productErr: errors.New("name lookup unavailable"),
	}
	tl, _ := newDraftCartTool(catalog, &draftTestInventory{available: 6}, writer)
	ctx := withUserID(context.Background(), 7)
	out, err := runTool(t, tl, ctx, draftArgs())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"name":""`) || !writer.saved {
		t.Fatalf("optional name failure must not break draft: out=%s saved=%v", out, writer.saved)
	}
}

func TestDraftCartRequiredLookupTimeoutFailsWithoutPublish(t *testing.T) {
	cases := []struct {
		name    string
		catalog *draftTestCatalog
		stock   *draftTestInventory
		args    string
	}{
		{
			name:    "sku",
			catalog: &draftTestCatalog{sku: &pb.Sku{Id: 9, SpuId: 7, PriceCent: 29900, Status: "ENABLED"}, blockSkuOnCall: 1},
			stock:   &draftTestInventory{available: 6},
		},
		{
			name:    "stock",
			catalog: &draftTestCatalog{sku: &pb.Sku{Id: 9, SpuId: 7, PriceCent: 29900, Status: "ENABLED"}},
			stock:   &draftTestInventory{available: 6, blockStockOnCall: 1},
		},
		{
			name:    "second line sku",
			catalog: &draftTestCatalog{sku: &pb.Sku{Id: 9, SpuId: 7, PriceCent: 29900, Status: "ENABLED"}, blockSkuOnCall: 2},
			stock:   &draftTestInventory{available: 6},
			args:    `{"items":[{"sku_id":9,"quantity":1},{"sku_id":9,"quantity":2}]}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			writer := &draftTestWriter{}
			tl, _ := newDraftCartTool(tc.catalog, tc.stock, writer)
			base, _ := withDraftSink(withUserID(context.Background(), 7))
			ctx, cancel := context.WithTimeout(base, 25*time.Millisecond)
			defer cancel()
			args := tc.args
			if args == "" {
				args = draftArgs()
			}
			if _, err := runTool(t, tl, ctx, args); err == nil {
				t.Fatal("expected timeout failure")
			} else if !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("error = %v, want deadline exceeded", err)
			}
			if writer.calls != 0 || actionDraftCount(ctx) != 0 {
				t.Fatalf("timeout side effect: save calls=%d publish count=%d", writer.calls, actionDraftCount(ctx))
			}
		})
	}
}

func TestDraftCartOptionalLookupAndSaveTimeoutsFailClosed(t *testing.T) {
	t.Run("optional product name", func(t *testing.T) {
		writer := &draftTestWriter{ignoreContext: true}
		catalog := &draftTestCatalog{
			sku:                &pb.Sku{Id: 9, SpuId: 7, PriceCent: 29900, Status: "ENABLED"},
			blockProductOnCall: 1,
		}
		tl, _ := newDraftCartTool(catalog, &draftTestInventory{available: 6}, writer)
		base, _ := withDraftSink(withUserID(context.Background(), 7))
		ctx, cancel := context.WithTimeout(base, 25*time.Millisecond)
		defer cancel()
		if _, err := runTool(t, tl, ctx, draftArgs()); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("error = %v, want deadline exceeded", err)
		}
		if writer.calls != 0 || actionDraftCount(ctx) != 0 {
			t.Fatalf("optional lookup timeout must not save/publish: calls=%d publish=%d", writer.calls, actionDraftCount(ctx))
		}
	})

	t.Run("optional product name without writer", func(t *testing.T) {
		catalog := &draftTestCatalog{
			sku:                &pb.Sku{Id: 9, SpuId: 7, PriceCent: 29900, Status: "ENABLED"},
			blockProductOnCall: 1,
		}
		tl, _ := newDraftCartTool(catalog, &draftTestInventory{available: 6}, nil)
		base, _ := withDraftSink(withUserID(context.Background(), 7))
		ctx, cancel := context.WithTimeout(base, 25*time.Millisecond)
		defer cancel()
		if _, err := runTool(t, tl, ctx, draftArgs()); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("error = %v, want deadline exceeded", err)
		}
		if actionDraftCount(ctx) != 0 {
			t.Fatalf("optional lookup timeout without writer published draft: count=%d", actionDraftCount(ctx))
		}
	})

	t.Run("draft save", func(t *testing.T) {
		writer := &draftTestWriter{blockSave: true}
		catalog := &draftTestCatalog{sku: &pb.Sku{Id: 9, SpuId: 7, PriceCent: 29900, Status: "ENABLED"}}
		tl, _ := newDraftCartTool(catalog, &draftTestInventory{available: 6}, writer)
		base, _ := withDraftSink(withUserID(context.Background(), 7))
		ctx, cancel := context.WithTimeout(base, 25*time.Millisecond)
		defer cancel()
		if _, err := runTool(t, tl, ctx, draftArgs()); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("error = %v, want deadline exceeded", err)
		}
		if actionDraftCount(ctx) != 0 {
			t.Fatalf("save timeout published draft: count=%d", actionDraftCount(ctx))
		}
	})
}

func TestDraftCartExpiredContextNeverPublishes(t *testing.T) {
	t.Run("canceled before save", func(t *testing.T) {
		writer := &draftTestWriter{ignoreContext: true}
		catalog := &draftTestCatalog{sku: &pb.Sku{Id: 9, SpuId: 7, PriceCent: 29900, Status: "ENABLED"}}
		tl, _ := newDraftCartTool(catalog, &draftTestInventory{available: 6}, writer)
		base, _ := withDraftSink(withUserID(context.Background(), 7))
		ctx, cancel := context.WithCancel(base)
		cancel()
		if _, err := runTool(t, tl, ctx, draftArgs()); !errors.Is(err, context.Canceled) {
			t.Fatalf("error = %v, want canceled", err)
		}
		if writer.calls != 0 || actionDraftCount(ctx) != 0 {
			t.Fatalf("expired context stored/published draft: calls=%d publish=%d", writer.calls, actionDraftCount(ctx))
		}
	})

	t.Run("deadline expires during save", func(t *testing.T) {
		writer := &draftTestWriter{waitForDeadline: true}
		catalog := &draftTestCatalog{sku: &pb.Sku{Id: 9, SpuId: 7, PriceCent: 29900, Status: "ENABLED"}}
		tl, _ := newDraftCartTool(catalog, &draftTestInventory{available: 6}, writer)
		base, _ := withDraftSink(withUserID(context.Background(), 7))
		ctx, cancel := context.WithTimeout(base, 80*time.Millisecond)
		defer cancel()
		if _, err := runTool(t, tl, ctx, draftArgs()); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("error = %v, want deadline exceeded", err)
		}
		if writer.calls != 1 || actionDraftCount(ctx) != 0 {
			t.Fatalf("save-after-deadline side effect: calls=%d publish=%d", writer.calls, actionDraftCount(ctx))
		}
	})
}

func TestDraftCartRetryUsesFreshAttemptAndHonorsParentDeadline(t *testing.T) {
	t.Run("retry after timeout", func(t *testing.T) {
		writer := &draftTestWriter{}
		catalog := &draftTestCatalog{
			sku:            &pb.Sku{Id: 9, SpuId: 7, PriceCent: 29900, Status: "ENABLED"},
			blockSkuOnCall: 1,
		}
		tl, _ := newDraftCartTool(catalog, &draftTestInventory{available: 6}, writer)

		base, _ := withDraftSink(withUserID(context.Background(), 7))
		firstCtx, cancel := context.WithTimeout(base, 25*time.Millisecond)
		if _, err := runTool(t, tl, firstCtx, draftArgs()); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("first attempt error = %v, want deadline exceeded", err)
		}
		cancel()
		if writer.calls != 0 || actionDraftCount(base) != 0 {
			t.Fatalf("failed attempt leaked data: save calls=%d publish=%d", writer.calls, actionDraftCount(base))
		}

		catalog.blockSkuOnCall = 0
		secondCtx, _ := withDraftSink(withUserID(context.Background(), 7))
		if _, err := runTool(t, tl, secondCtx, draftArgs()); err != nil {
			t.Fatalf("retry failed: %v", err)
		}
		if writer.calls != 1 || !writer.saved || actionDraftCount(secondCtx) != 1 {
			t.Fatalf("retry did not start a fresh successful attempt: calls=%d saved=%v publish=%d", writer.calls, writer.saved, actionDraftCount(secondCtx))
		}
		thirdCtx, _ := withDraftSink(withUserID(context.Background(), 7))
		if _, err := runTool(t, tl, thirdCtx, draftArgs()); err != nil {
			t.Fatalf("second successful attempt failed: %v", err)
		}
		if len(writer.ids) != 2 || writer.ids[0] == writer.ids[1] {
			t.Fatalf("successful attempts did not produce distinct draft IDs: %v", writer.ids)
		}
	})

	t.Run("shorter parent deadline is not extended", func(t *testing.T) {
		writer := &draftTestWriter{}
		catalog := &draftTestCatalog{sku: &pb.Sku{Id: 9, SpuId: 7, PriceCent: 29900, Status: "ENABLED"}}
		inventory := &draftTestInventory{available: 6}
		tl, _ := newDraftCartTool(catalog, inventory, writer)
		parentDeadline := time.Now().Add(200 * time.Millisecond)
		ctx, cancel := context.WithDeadline(withUserID(context.Background(), 7), parentDeadline)
		defer cancel()
		if _, err := runTool(t, tl, ctx, draftArgs()); err != nil {
			t.Fatalf("fast request should succeed before the parent deadline: %v", err)
		}
		if catalog.skuDeadline.After(parentDeadline.Add(time.Millisecond)) || !catalog.skuDeadline.Equal(parentDeadline) {
			t.Fatalf("sku deadline = %v, want parent deadline %v", catalog.skuDeadline, parentDeadline)
		}
		if !writer.deadline.Equal(parentDeadline) {
			t.Fatalf("writer deadline = %v, want parent deadline %v", writer.deadline, parentDeadline)
		}
	})
}
