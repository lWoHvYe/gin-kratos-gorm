package pricing

import (
	"context"
	"database/sql"
	"io"
	"log/slog"
	"os"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	mysqldriver "github.com/go-sql-driver/mysql"
)

func tccIdempotencyDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("set TEST_MYSQL_DSN to run pricing TCC tests")
	}
	cfg, err := mysqldriver.ParseDSN(dsn)
	if err != nil || cfg.DBName == "" {
		t.Fatalf("TEST_MYSQL_DSN must name a database: %v", err)
	}
	cfg.DBName += "_tcc_coupon"
	adminCfg := *cfg
	adminCfg.DBName = ""
	admin, err := sql.Open("mysql", adminCfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec("CREATE DATABASE IF NOT EXISTS `" + cfg.DBName + "` CHARACTER SET utf8mb4"); err != nil {
		t.Fatal(err)
	}
	_ = admin.Close()
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	for _, stmt := range []string{
		`DROP TABLE IF EXISTS coupons`,
		`DROP TABLE IF EXISTS quotes`,
		`DROP TABLE IF EXISTS outbox_events`,
		`CREATE TABLE coupons (
			id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY, code VARCHAR(64) NOT NULL,
			user_id BIGINT NOT NULL DEFAULT 0, amount_cent BIGINT NOT NULL,
			min_amount_cent BIGINT NOT NULL DEFAULT 0, status VARCHAR(16) NOT NULL DEFAULT 'AVAILABLE',
			expire_at DATETIME(3) NOT NULL, order_no VARCHAR(64) NOT NULL DEFAULT '',
			locked_at DATETIME(3) NULL, version BIGINT NOT NULL DEFAULT 1,
			created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
			updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
			UNIQUE KEY uk_coupons_code_user (code, user_id))`,
		`CREATE TABLE quotes (
			quote_id VARCHAR(64) NOT NULL PRIMARY KEY, user_id BIGINT NOT NULL,
			total_cent BIGINT NOT NULL, discount_cent BIGINT NOT NULL DEFAULT 0,
			promotion_discount_cent BIGINT NOT NULL DEFAULT 0, coupon_discount_cent BIGINT NOT NULL DEFAULT 0,
			freight_cent BIGINT NOT NULL DEFAULT 0, pay_cent BIGINT NOT NULL,
			coupon_id VARCHAR(64) NOT NULL DEFAULT '', applied_promotions_json TEXT NULL,
			promotion_version BIGINT NOT NULL DEFAULT 0, expires_at DATETIME(3) NOT NULL)`,
		`CREATE TABLE outbox_events (
			id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY, event_id VARCHAR(64) NOT NULL,
			topic VARCHAR(128) NOT NULL, aggregate_type VARCHAR(64) NOT NULL,
			aggregate_id VARCHAR(64) NOT NULL, event_type VARCHAR(64) NOT NULL,
			payload JSON NOT NULL, traceparent VARCHAR(256) NULL,
			created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3))`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("prepare pricing schema: %v", err)
		}
	}
	return db
}

func TestTccCouponIdempotentOnAlreadyUsed(t *testing.T) {
	db := tccIdempotencyDB(t)
	ctx := context.Background()
	if _, err := db.Exec(`INSERT INTO coupons
		(code, user_id, amount_cent, status, expire_at, order_no)
		VALUES ('CPN','1',100,'LOCKED',DATE_ADD(NOW(3), INTERVAL 1 HOUR),'Q1')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO quotes
		(quote_id, user_id, total_cent, pay_cent, coupon_id, expires_at)
		VALUES ('Q1',1,1000,900,'CPN',DATE_ADD(NOW(3), INTERVAL 1 HOUR))`); err != nil {
		t.Fatal(err)
	}
	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	req := &pb.TccPaymentRequest{QuoteId: "Q1", UserId: 1}
	if _, err := svc.TccTryConsume(ctx, req); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.TccConfirmConsume(ctx, req); err != nil {
		t.Fatal(err)
	}
	var status string
	var version int64
	if err := db.QueryRow(`SELECT status, version FROM coupons WHERE code='CPN'`).Scan(&status, &version); err != nil {
		t.Fatal(err)
	}
	var events int
	if err := db.QueryRow(`SELECT COUNT(*) FROM outbox_events WHERE event_type='coupon.used'`).Scan(&events); err != nil {
		t.Fatal(err)
	}
	if status != couponUsed || events != 1 {
		t.Fatalf("after first = %s/%d events=%d", status, version, events)
	}
	if _, err := svc.TccTryConsume(ctx, req); err != nil {
		t.Fatalf("second try: %v", err)
	}
	if _, err := svc.TccConfirmConsume(ctx, req); err != nil {
		t.Fatalf("second confirm: %v", err)
	}
	var status2 string
	var version2 int64
	if err := db.QueryRow(`SELECT status, version FROM coupons WHERE code='CPN'`).Scan(&status2, &version2); err != nil {
		t.Fatal(err)
	}
	var events2 int
	if err := db.QueryRow(`SELECT COUNT(*) FROM outbox_events WHERE event_type='coupon.used'`).Scan(&events2); err != nil {
		t.Fatal(err)
	}
	if status2 != couponUsed || version2 != version || events2 != events {
		t.Fatalf("second = %s/%d events=%d, first %s/%d events=%d", status2, version2, events2, status, version, events)
	}
}
