package cart

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	mysqldriver "github.com/go-sql-driver/mysql"
	"google.golang.org/grpc"
)

type fakeCatalog struct {
	pb.CatalogServiceClient
	fail bool
	skus map[int64]*pb.Sku
}

func (f *fakeCatalog) GetSku(_ context.Context, in *pb.GetSkuRequest, _ ...grpc.CallOption) (*pb.Sku, error) {
	if f.fail {
		return nil, fmt.Errorf("catalog unavailable")
	}
	sku, ok := f.skus[in.GetSkuId()]
	if !ok {
		return nil, fmt.Errorf("sku not found")
	}
	return sku, nil
}

func (f *fakeCatalog) GetProduct(_ context.Context, in *pb.GetProductRequest, _ ...grpc.CallOption) (*pb.Product, error) {
	return &pb.Product{Id: in.GetId(), Name: "product"}, nil
}

func cartTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("set TEST_MYSQL_DSN to run cart integration tests")
	}
	cfg, err := mysqldriver.ParseDSN(dsn)
	if err != nil || cfg.DBName == "" {
		t.Fatalf("parse TEST_MYSQL_DSN: %v", err)
	}
	if !strings.Contains(cfg.DBName, "test") && !strings.Contains(cfg.DBName, "integration") {
		t.Fatalf("refusing to drop non-test database %q", cfg.DBName)
	}
	cfg.MultiStatements = true
	adminCfg := *cfg
	adminCfg.DBName = ""
	admin, err := sql.Open("mysql", adminCfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec("DROP DATABASE IF EXISTS `" + cfg.DBName + "`"); err != nil {
		t.Fatalf("drop test db: %v", err)
	}
	if _, err := admin.Exec("CREATE DATABASE `" + cfg.DBName + "` CHARACTER SET utf8mb4"); err != nil {
		t.Fatalf("create test db: %v", err)
	}
	_ = admin.Close()
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(8)
	t.Cleanup(func() { _ = db.Close() })
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "migrations", "cart", "*.sql"))
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(files)
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		if _, err := db.Exec(string(raw)); err != nil {
			t.Fatalf("apply %s: %v", file, err)
		}
	}
	return db
}

func testCart(t *testing.T, db *sql.DB) (*Service, *fakeCatalog) {
	t.Helper()
	fake := &fakeCatalog{skus: map[int64]*pb.Sku{
		1: {Id: 1, SpuId: 10, PriceCent: 100, SkuCode: "S1"},
		2: {Id: 2, SpuId: 10, PriceCent: 250, SkuCode: "S2"},
	}}
	return New(db, fake, nil), fake
}

func TestCartAddUpdateRemoveClear(t *testing.T) {
	db := cartTestDB(t)
	svc, _ := testCart(t, db)
	ctx := context.Background()
	if cart, err := svc.GetCart(ctx, &pb.GetCartRequest{UserId: 1}); err != nil || len(cart.GetItems()) != 0 {
		t.Fatalf("empty cart = %+v/%v", cart, err)
	}
	var carts int
	if err := db.QueryRow(`SELECT COUNT(*) FROM carts`).Scan(&carts); err != nil || carts != 0 {
		t.Fatalf("read created cart: %d/%v", carts, err)
	}
	cart, err := svc.AddItem(ctx, &pb.AddItemRequest{UserId: 1, SkuId: 1, Quantity: 2})
	if err != nil || cart.GetTotalCent() != 200 || cart.GetItems()[0].GetQuantity() != 2 {
		t.Fatalf("add = %+v/%v", cart, err)
	}
	cart, err = svc.AddItem(ctx, &pb.AddItemRequest{UserId: 1, SkuId: 1, Quantity: 3})
	if err != nil || cart.GetItems()[0].GetQuantity() != 5 || cart.GetTotalCent() != 500 {
		t.Fatalf("accumulate = %+v/%v", cart, err)
	}
	cart, err = svc.UpdateItem(ctx, &pb.UpdateItemRequest{UserId: 1, SkuId: 1, Quantity: 1, Selected: false})
	if err != nil || cart.GetTotalCent() != 0 || cart.GetItems()[0].GetSelected() {
		t.Fatalf("unselect = %+v/%v", cart, err)
	}
	if _, err := svc.AddItem(ctx, &pb.AddItemRequest{UserId: 1, SkuId: 2, Quantity: 2}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpdateItem(ctx, &pb.UpdateItemRequest{UserId: 1, SkuId: 1, Quantity: 0}); err != nil {
		t.Fatal(err)
	}
	cart, err = svc.GetCart(ctx, &pb.GetCartRequest{UserId: 1})
	if err != nil || len(cart.GetItems()) != 1 || cart.GetItems()[0].GetSkuId() != 2 {
		t.Fatalf("remove by zero = %+v/%v", cart, err)
	}
	if _, err := svc.RemoveItem(ctx, &pb.RemoveItemRequest{UserId: 1, SkuId: 99}); err != nil {
		t.Fatalf("idempotent remove: %v", err)
	}
	if _, err := svc.ClearSelected(ctx, &pb.ClearCartRequest{UserId: 1}); err != nil {
		t.Fatal(err)
	}
	cart, err = svc.GetCart(ctx, &pb.GetCartRequest{UserId: 1})
	if err != nil || len(cart.GetItems()) != 0 {
		t.Fatalf("clear selected = %+v/%v", cart, err)
	}
}

func TestConfirmCartDraftIdempotentAndRetry(t *testing.T) {
	db := cartTestDB(t)
	svc, fake := testCart(t, db)
	ctx := context.Background()
	req := &pb.ConfirmCartDraftRequest{UserId: 1, DraftId: "d1", Items: []*pb.CartItem{
		{SkuId: 1, Quantity: 2}, {SkuId: 2, Quantity: 1},
	}}
	first, err := svc.ConfirmCartDraft(ctx, req)
	if err != nil || first.GetTotalCent() != 450 {
		t.Fatalf("first draft = %+v/%v", first, err)
	}
	// Retry after catalog failure must return the confirmed cart without
	// re-adding or calling catalog.
	fake.fail = true
	retry, err := svc.ConfirmCartDraft(ctx, req)
	if err != nil || retry.GetTotalCent() != 450 || len(retry.GetItems()) != 2 {
		t.Fatalf("draft retry = %+v/%v", retry, err)
	}
	var confirmations, events int
	if err := db.QueryRow(`SELECT COUNT(*) FROM cart_draft_confirmations`).Scan(&confirmations); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM outbox_events WHERE event_type='cart.item_added'`).Scan(&events); err != nil {
		t.Fatal(err)
	}
	if confirmations != 1 || events != 2 {
		t.Fatalf("confirmations=%d events=%d, want 1/2", confirmations, events)
	}
}

func TestConfirmCartDraftConcurrentOnce(t *testing.T) {
	db := cartTestDB(t)
	svc, _ := testCart(t, db)
	ctx := context.Background()
	req := &pb.ConfirmCartDraftRequest{UserId: 1, DraftId: "d-concurrent", Items: []*pb.CartItem{{SkuId: 1, Quantity: 2}}}
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := svc.ConfirmCartDraft(ctx, req)
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent draft: %v", err)
		}
	}
	cart, err := svc.GetCart(ctx, &pb.GetCartRequest{UserId: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(cart.GetItems()) != 1 || cart.GetItems()[0].GetQuantity() != 2 {
		t.Fatalf("concurrent draft doubled items: %+v", cart)
	}
}

func TestAddQuantityCapIsPerCall(t *testing.T) {
	db := cartTestDB(t)
	svc, _ := testCart(t, db)
	ctx := context.Background()
	cart, err := svc.AddItem(ctx, &pb.AddItemRequest{UserId: 1, SkuId: 1, Quantity: 9999})
	if err != nil || cart.GetItems()[0].GetQuantity() != 9999 {
		t.Fatalf("add max = %+v/%v", cart, err)
	}
	cart, err = svc.AddItem(ctx, &pb.AddItemRequest{UserId: 1, SkuId: 1, Quantity: 1})
	if err != nil || cart.GetItems()[0].GetQuantity() != 10000 {
		t.Fatalf("line total must be uncapped as-is: %+v/%v", cart, err)
	}
	if _, err := svc.AddItem(ctx, &pb.AddItemRequest{UserId: 1, SkuId: 1, Quantity: 10000}); err == nil {
		t.Fatal("single Add > 9999 must be rejected")
	}
}

func TestAddRepricesWholeLine(t *testing.T) {
	db := cartTestDB(t)
	svc, fake := testCart(t, db)
	ctx := context.Background()
	if _, err := svc.AddItem(ctx, &pb.AddItemRequest{UserId: 1, SkuId: 1, Quantity: 2}); err != nil {
		t.Fatal(err)
	}
	fake.skus[1].PriceCent = 120
	cart, err := svc.AddItem(ctx, &pb.AddItemRequest{UserId: 1, SkuId: 1, Quantity: 1})
	if err != nil {
		t.Fatal(err)
	}
	item := cart.GetItems()[0]
	if item.GetQuantity() != 3 || item.GetPriceCent() != 120 || cart.GetTotalCent() != 360 {
		t.Fatalf("whole line reprice = %+v total=%d", item, cart.GetTotalCent())
	}
}

func TestClearSelectedOnlySelected(t *testing.T) {
	db := cartTestDB(t)
	svc, _ := testCart(t, db)
	ctx := context.Background()
	if _, err := svc.AddItem(ctx, &pb.AddItemRequest{UserId: 1, SkuId: 1, Quantity: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddItem(ctx, &pb.AddItemRequest{UserId: 1, SkuId: 2, Quantity: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpdateItem(ctx, &pb.UpdateItemRequest{UserId: 1, SkuId: 1, Quantity: 1, Selected: false}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ClearSelected(ctx, &pb.ClearCartRequest{UserId: 1}); err != nil {
		t.Fatal(err)
	}
	cart, err := svc.GetCart(ctx, &pb.GetCartRequest{UserId: 1})
	if err != nil || len(cart.GetItems()) != 1 || cart.GetItems()[0].GetSkuId() != 1 || cart.GetItems()[0].GetSelected() {
		t.Fatalf("clear selected = %+v/%v", cart, err)
	}
	var selectedCleared int
	if err := db.QueryRow(`SELECT COUNT(*) FROM outbox_events WHERE event_type='cart.selected_cleared'`).Scan(&selectedCleared); err != nil || selectedCleared != 1 {
		t.Fatalf("selected_cleared events = %d/%v", selectedCleared, err)
	}
}

func TestClearSelectedNoSelectedNoEvent(t *testing.T) {
	db := cartTestDB(t)
	svc, _ := testCart(t, db)
	ctx := context.Background()
	if _, err := svc.AddItem(ctx, &pb.AddItemRequest{UserId: 1, SkuId: 1, Quantity: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpdateItem(ctx, &pb.UpdateItemRequest{UserId: 1, SkuId: 1, Quantity: 1, Selected: false}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ClearSelected(ctx, &pb.ClearCartRequest{UserId: 1}); err != nil {
		t.Fatal(err)
	}
	var events int
	if err := db.QueryRow(`SELECT COUNT(*) FROM outbox_events WHERE event_type='cart.selected_cleared'`).Scan(&events); err != nil || events != 0 {
		t.Fatalf("no-selected clear events = %d/%v", events, err)
	}
}

func TestDraftRepricesWholeLine(t *testing.T) {
	db := cartTestDB(t)
	svc, fake := testCart(t, db)
	ctx := context.Background()
	if _, err := svc.AddItem(ctx, &pb.AddItemRequest{UserId: 1, SkuId: 1, Quantity: 2}); err != nil {
		t.Fatal(err)
	}
	fake.skus[1].PriceCent = 120
	cart, err := svc.ConfirmCartDraft(ctx, &pb.ConfirmCartDraftRequest{UserId: 1, DraftId: "d-reprice", Items: []*pb.CartItem{{SkuId: 1, Quantity: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	item := cart.GetItems()[0]
	if item.GetQuantity() != 3 || item.GetPriceCent() != 120 || cart.GetTotalCent() != 360 {
		t.Fatalf("draft whole-line reprice = %+v total=%d", item, cart.GetTotalCent())
	}
}
