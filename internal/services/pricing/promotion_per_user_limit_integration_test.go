package pricing

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	mysqldriver "github.com/go-sql-driver/mysql"
)

func requirePromotionPerUserLimitIntegrationDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_MYSQL_DSN")
	if dsn == "" {
		if os.Getenv("TEST_REQUIRE_INTEGRATION") == "1" {
			t.Fatal("TEST_MYSQL_DSN is required when TEST_REQUIRE_INTEGRATION=1")
		}
		t.Skip("set TEST_MYSQL_DSN to run the promotion per_user_limit integration test")
	}
	cfg, err := mysqldriver.ParseDSN(dsn)
	if err != nil || cfg.DBName == "" {
		t.Fatalf("TEST_MYSQL_DSN must name a database: %v", err)
	}
	cfg.MultiStatements = true
	adminCfg := *cfg
	adminCfg.DBName = ""
	admin, err := sql.Open("mysql", adminCfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec("DROP DATABASE IF EXISTS `" + cfg.DBName + "`"); err != nil {
		_ = admin.Close()
		t.Fatalf("drop pricing test database: %v", err)
	}
	if _, err := admin.Exec("CREATE DATABASE `" + cfg.DBName + "` CHARACTER SET utf8mb4"); err != nil {
		_ = admin.Close()
		t.Fatalf("create pricing test database: %v", err)
	}
	// Keep the admin connection until cleanup. This test creates the full
	// migration schema, while the pre-existing quote cleanup test intentionally
	// uses a minimal schema in the same package test database. Dropping our
	// database after this test lets that test create its expected fixture when
	// the full package is run with one TEST_MYSQL_DSN.
	t.Cleanup(func() {
		_, _ = admin.Exec("DROP DATABASE IF EXISTS `" + cfg.DBName + "`")
		_ = admin.Close()
	})
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(5)
	t.Cleanup(func() { _ = db.Close() })

	files, err := filepath.Glob(filepath.Join("..", "..", "..", "migrations", "pricing", "*.sql"))
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(files)
	if len(files) == 0 {
		t.Fatal("no pricing migrations found")
	}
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

func TestPromotionPerUserLimitRemainsAccepted(t *testing.T) {
	db := requirePromotionPerUserLimitIntegrationDB(t)
	ctx := context.Background()
	now := time.Now()
	svc := NewPromotionService(db, nil)

	campaign, err := svc.CreateCampaign(ctx, &pb.Campaign{
		Code: "promotion-limit-independent", Name: "promotion limit independent",
		StartAtUnix: now.Add(time.Hour).Unix(), EndAtUnix: now.Add(2 * time.Hour).Unix(),
		BudgetCent: 1000, PerUserLimit: 2, StackMode: "PRIORITY",
	})
	if err != nil {
		t.Fatalf("CreateCampaign with promotion per_user_limit=2: %v", err)
	}
	var storedCampaign int32
	if err := db.QueryRowContext(ctx, `SELECT per_user_limit FROM promotion_campaigns WHERE id=?`, campaign.GetId()).
		Scan(&storedCampaign); err != nil {
		t.Fatalf("read promotion campaign per_user_limit: %v", err)
	}
	if storedCampaign != 2 {
		t.Fatalf("stored promotion campaign per_user_limit = %d, want 2", storedCampaign)
	}

	rule, err := svc.CreatePromotion(ctx, &pb.PromotionRule{
		CampaignId: campaign.GetId(), Code: "promotion-limit-independent-rule",
		Name: "promotion limit independent rule", Type: "FIXED_AMOUNT",
		EffectJson: `{"type":"FIXED_AMOUNT","amount_cent":100}`, ScopeJson: `{"all":true}`,
		MaxDiscountCent: 100, BudgetCent: 1000, PerUserLimit: 3, AllowWithCoupon: true,
		StartAtUnix: now.Add(time.Hour).Unix(), EndAtUnix: now.Add(2 * time.Hour).Unix(),
	})
	if err != nil {
		t.Fatalf("CreatePromotion with promotion per_user_limit=3: %v", err)
	}
	var storedRule int32
	if err := db.QueryRowContext(ctx, `SELECT per_user_limit FROM promotion_rules WHERE id=?`, rule.GetId()).
		Scan(&storedRule); err != nil {
		t.Fatalf("read promotion rule per_user_limit: %v", err)
	}
	if storedRule != 3 {
		t.Fatalf("stored promotion rule per_user_limit = %d, want 3", storedRule)
	}
}
