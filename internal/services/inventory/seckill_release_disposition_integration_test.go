package inventory

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	mysqldriver "github.com/go-sql-driver/mysql"
	"google.golang.org/grpc/codes"
	grpcstatus "google.golang.org/grpc/status"
)

// seckillReleaseTestDB builds the Inventory schema from the real migration
// chain in its own database. When skipRefUnique is true it omits the
// conditional uk_seckill_order_ref migration, reproducing a database where
// historical duplicate refs made the migration skip the index.
func seckillReleaseTestDB(t *testing.T, skipRefUnique bool) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_MYSQL_DSN")
	if dsn == "" {
		if os.Getenv("TEST_REQUIRE_INTEGRATION") == "1" {
			t.Fatal("TEST_MYSQL_DSN is required when TEST_REQUIRE_INTEGRATION=1")
		}
		t.Skip("set TEST_MYSQL_DSN to run seckill release disposition integration tests")
	}
	cfg, err := mysqldriver.ParseDSN(dsn)
	if err != nil || cfg.DBName == "" {
		t.Fatalf("TEST_MYSQL_DSN must name a database: %v", err)
	}
	name := cfg.DBName + "_rel_disp"
	if skipRefUnique {
		name += "_noref"
	}
	if !strings.Contains(name, "test") && !strings.Contains(name, "integration") {
		t.Fatalf("refusing to drop non-test database %q", name)
	}
	dbCfg := *cfg
	dbCfg.DBName = name
	dbCfg.MultiStatements = true
	adminCfg := *cfg
	adminCfg.DBName = ""
	admin, err := sql.Open("mysql", adminCfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec("DROP DATABASE IF EXISTS `" + name + "`"); err != nil {
		t.Fatalf("drop release disposition test db: %v", err)
	}
	if _, err := admin.Exec("CREATE DATABASE `" + name + "` CHARACTER SET utf8mb4"); err != nil {
		t.Fatalf("create release disposition test db: %v", err)
	}
	_ = admin.Close()

	db, err := sql.Open("mysql", dbCfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "migrations", "inventory", "*.sql"))
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(files)
	applied := 0
	for _, file := range files {
		base := filepath.Base(file)
		if skipRefUnique && base == "0008_seckill_order_ref_unique.sql" {
			continue
		}
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", base, err)
		}
		if _, err := db.Exec(string(raw)); err != nil {
			t.Fatalf("apply %s: %v", base, err)
		}
		applied++
	}
	if applied == 0 {
		t.Fatal("no inventory migrations found")
	}
	var indexes int
	if err := db.QueryRow(`SELECT COUNT(DISTINCT INDEX_NAME) FROM information_schema.STATISTICS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'seckill_order_stock'
			AND INDEX_NAME = 'uk_seckill_order_ref'`).Scan(&indexes); err != nil {
		t.Fatalf("check uk_seckill_order_ref: %v", err)
	}
	want := 1
	if skipRefUnique {
		want = 0
	}
	if indexes != want {
		t.Fatalf("uk_seckill_order_ref indexes = %d, want %d", indexes, want)
	}
	return db
}

func seedReleaseInventory(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO inventory_stocks
		(sku_id, warehouse_id, on_hand, reserved, version) VALUES (1, 1, 10, 1, 1)`); err != nil {
		t.Fatalf("seed inventory stock: %v", err)
	}
}

func seedReleaseMapping(t *testing.T, db *sql.DB, activity int64, orderNo, refNo, status string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO seckill_order_stock
		(activity_id, order_no, sku_id, quantity, ref_no, status) VALUES (?, ?, 1, 1, ?, ?)`,
		activity, orderNo, refNo, status); err != nil {
		t.Fatalf("seed seckill order mapping %s/%s: %v", orderNo, status, err)
	}
}

func seedReleaseHoldLedger(t *testing.T, db *sql.DB, activity int64, refNo string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO seckill_stock_ledger
		(activity_id, delta, balance_after, reason, ref_no) VALUES (?, 1, 0, ?, ?)`,
		activity, seckillLedgerReleaseHold, refNo); err != nil {
		t.Fatalf("seed RELEASE_HOLD ledger: %v", err)
	}
}

type releaseDispositionState struct {
	available        int64
	held             int64
	sold             int64
	version          int64
	ledgerRows       int64
	releaseHoldRows  int64
	inventoryOnHand  int64
	inventoryReserve int64
	inventoryVersion int64
	mappings         []string
}

func readReleaseDispositionState(t *testing.T, db *sql.DB, activity int64) releaseDispositionState {
	t.Helper()
	var state releaseDispositionState
	if err := db.QueryRow(`SELECT available, held, sold, version
		FROM seckill_stocks WHERE activity_id = ?`, activity).Scan(
		&state.available, &state.held, &state.sold, &state.version); err != nil {
		t.Fatalf("read seckill stock: %v", err)
	}
	if err := db.QueryRow(`SELECT on_hand, reserved, version
		FROM inventory_stocks WHERE sku_id = 1 AND warehouse_id = 1`).Scan(
		&state.inventoryOnHand, &state.inventoryReserve, &state.inventoryVersion); err != nil {
		t.Fatalf("read inventory stock: %v", err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM seckill_stock_ledger WHERE activity_id = ?`,
		activity).Scan(&state.ledgerRows); err != nil {
		t.Fatalf("count seckill ledger: %v", err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM seckill_stock_ledger
		WHERE activity_id = ? AND reason = ?`, activity, seckillLedgerReleaseHold).Scan(
		&state.releaseHoldRows); err != nil {
		t.Fatalf("count RELEASE_HOLD ledger: %v", err)
	}
	rows, err := db.Query(`SELECT order_no, status FROM seckill_order_stock
		WHERE activity_id = ? ORDER BY id`, activity)
	if err != nil {
		t.Fatalf("read seckill order mappings: %v", err)
	}
	defer rows.Close()
	state.mappings = make([]string, 0)
	for rows.Next() {
		var orderNo, status string
		if err := rows.Scan(&orderNo, &status); err != nil {
			t.Fatalf("scan seckill order mapping: %v", err)
		}
		state.mappings = append(state.mappings, orderNo+":"+status)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate seckill order mappings: %v", err)
	}
	return state
}

func requireReleaseDispositionUnchanged(t *testing.T, before, after releaseDispositionState) {
	t.Helper()
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("release disposition moved state:\nbefore = %+v\nafter  = %+v", before, after)
	}
}

func requireReleaseConflict(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("ReleaseSeckillHold succeeded, want Conflict")
	}
	if !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("ReleaseSeckillHold error = %v, want apperr Conflict", err)
	}
	if code := grpcstatus.Code(apperr.GRPC(err)); code != codes.AlreadyExists {
		t.Fatalf("ReleaseSeckillHold gRPC code = %s, want AlreadyExists", code)
	}
}

func newReleaseDispositionFixture(t *testing.T, db *sql.DB, activity int64) *Service {
	t.Helper()
	seedReleaseInventory(t, db)
	seedBucket(t, db, activity, 0, 1, 0, seckillStatusAllocated)
	return &Service{db: db}
}

func TestQualificationReleaseSingleReleasedMappingIsNoOp(t *testing.T) {
	for _, tc := range []struct {
		name        string
		priorLedger bool
	}{
		{name: "without release ledger"},
		{name: "with release ledger", priorLedger: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := seckillReleaseTestDB(t, false)
			const activity int64 = 1301
			const refNo = "REL-ONLY-REF"
			svc := newReleaseDispositionFixture(t, db, activity)
			seedReleaseMapping(t, db, activity, "ORD-REL-ONLY", refNo, statusReleased)
			if tc.priorLedger {
				seedReleaseHoldLedger(t, db, activity, refNo)
			}
			before := readReleaseDispositionState(t, db, activity)
			if _, err := svc.ReleaseSeckillHold(context.Background(), &pb.ReleaseSeckillHoldRequest{
				ActivityId: activity, Quantity: 1, RefNo: refNo,
			}); err != nil {
				t.Fatalf("ReleaseSeckillHold = %v, want success no-op", err)
			}
			after := readReleaseDispositionState(t, db, activity)
			requireReleaseDispositionUnchanged(t, before, after)
		})
	}
}

func TestQualificationReleaseZeroMappingReleaseIsIdempotent(t *testing.T) {
	db := seckillReleaseTestDB(t, false)
	const activity int64 = 1302
	const refNo = "NO-MAPPING-REF"
	svc := newReleaseDispositionFixture(t, db, activity)
	before := readReleaseDispositionState(t, db, activity)
	first, err := svc.ReleaseSeckillHold(context.Background(), &pb.ReleaseSeckillHoldRequest{
		ActivityId: activity, Quantity: 1, RefNo: refNo,
	})
	if err != nil {
		t.Fatalf("first ReleaseSeckillHold = %v, want success", err)
	}
	if first.GetAvailable() != 1 || first.GetHeld() != 0 {
		t.Fatalf("first ReleaseSeckillHold stock available=%d held=%d, want 1/0",
			first.GetAvailable(), first.GetHeld())
	}
	afterFirst := readReleaseDispositionState(t, db, activity)
	if afterFirst.available != 1 || afterFirst.held != 0 {
		t.Fatalf("stock after first release available=%d held=%d, want 1/0",
			afterFirst.available, afterFirst.held)
	}
	if afterFirst.releaseHoldRows != 1 || afterFirst.ledgerRows != 1 {
		t.Fatalf("ledger after first release rows=%d releaseHold=%d, want 1/1",
			afterFirst.ledgerRows, afterFirst.releaseHoldRows)
	}
	if afterFirst.version != before.version+1 {
		t.Fatalf("stock version after first release = %d, want %d", afterFirst.version, before.version+1)
	}
	second, err := svc.ReleaseSeckillHold(context.Background(), &pb.ReleaseSeckillHoldRequest{
		ActivityId: activity, Quantity: 1, RefNo: refNo,
	})
	if err != nil {
		t.Fatalf("second ReleaseSeckillHold = %v, want idempotent success", err)
	}
	if second.GetAvailable() != 1 || second.GetHeld() != 0 {
		t.Fatalf("second ReleaseSeckillHold stock available=%d held=%d, want 1/0",
			second.GetAvailable(), second.GetHeld())
	}
	afterSecond := readReleaseDispositionState(t, db, activity)
	requireReleaseDispositionUnchanged(t, afterFirst, afterSecond)
}

func TestQualificationReleaseActiveOrUnknownMappingConflicts(t *testing.T) {
	for _, tc := range []struct {
		name          string
		mappingStatus string
		priorLedger   bool
	}{
		{name: "held without ledger", mappingStatus: statusHeld},
		{name: "held with release ledger", mappingStatus: statusHeld, priorLedger: true},
		{name: "confirmed without ledger", mappingStatus: statusConfirmed},
		{name: "confirmed with release ledger", mappingStatus: statusConfirmed, priorLedger: true},
		{name: "unknown without ledger", mappingStatus: "MYSTERY"},
		{name: "unknown with release ledger", mappingStatus: "MYSTERY", priorLedger: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := seckillReleaseTestDB(t, false)
			const activity int64 = 1303
			const refNo = "ACTIVE-REF"
			svc := newReleaseDispositionFixture(t, db, activity)
			seedReleaseMapping(t, db, activity, "ORD-ACTIVE", refNo, tc.mappingStatus)
			if tc.priorLedger {
				seedReleaseHoldLedger(t, db, activity, refNo)
			}
			before := readReleaseDispositionState(t, db, activity)
			_, err := svc.ReleaseSeckillHold(context.Background(), &pb.ReleaseSeckillHoldRequest{
				ActivityId: activity, Quantity: 1, RefNo: refNo,
			})
			requireReleaseConflict(t, err)
			after := readReleaseDispositionState(t, db, activity)
			requireReleaseDispositionUnchanged(t, before, after)
		})
	}
}

func TestQualificationReleaseDuplicateMappingsConflictWithoutRefIndex(t *testing.T) {
	for _, tc := range []struct {
		name     string
		statuses []string
	}{
		{name: "released and held", statuses: []string{statusReleased, statusHeld}},
		{name: "both released", statuses: []string{statusReleased, statusReleased}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := seckillReleaseTestDB(t, true)
			const activity int64 = 1304
			const refNo = "DUPLICATE-REF"
			svc := newReleaseDispositionFixture(t, db, activity)
			for i, mappingStatus := range tc.statuses {
				seedReleaseMapping(t, db, activity, fmt.Sprintf("ORD-DUP-%d", i), refNo, mappingStatus)
			}
			seedReleaseHoldLedger(t, db, activity, refNo)
			before := readReleaseDispositionState(t, db, activity)
			_, err := svc.ReleaseSeckillHold(context.Background(), &pb.ReleaseSeckillHoldRequest{
				ActivityId: activity, Quantity: 1, RefNo: refNo,
			})
			requireReleaseConflict(t, err)
			after := readReleaseDispositionState(t, db, activity)
			requireReleaseDispositionUnchanged(t, before, after)
		})
	}
}
