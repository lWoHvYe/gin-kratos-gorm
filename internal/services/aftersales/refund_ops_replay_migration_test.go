package aftersales

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	mysqldriver "github.com/go-sql-driver/mysql"
)

func TestRefundOpsReplayRealMigrations(t *testing.T) {
	dsn := os.Getenv("TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("set TEST_MYSQL_DSN to run migration tests")
	}
	cfg, err := mysqldriver.ParseDSN(dsn)
	if err != nil || cfg.DBName == "" {
		t.Fatalf("TEST_MYSQL_DSN must name a database: %v", err)
	}
	cfg.DBName += "_replay_migration"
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
	if _, err := db.Exec(`DROP TABLE IF EXISTS refund_ops_task_commands`); err != nil {
		t.Fatal(err)
	}
	for _, migration := range []string{"0015_refund_ops_commands.sql", "0017_refund_ops_replay.sql"} {
		body, err := os.ReadFile(filepath.Join("..", "..", "..", "migrations", "aftersales", migration))
		if err != nil {
			t.Fatal(err)
		}
		var cleaned strings.Builder
		for _, line := range strings.Split(string(body), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "--") {
				continue
			}
			cleaned.WriteString(line + "\n")
		}
		for _, stmt := range strings.Split(cleaned.String(), ";") {
			stmt = strings.TrimSpace(stmt)
			if stmt == "" {
				continue
			}
			if _, err := db.Exec(stmt); err != nil {
				t.Fatalf("apply %s: %v", migration, err)
			}
		}
	}
	if _, err := db.Exec(`INSERT INTO refund_ops_task_commands (op_id, refund_id, action, branch)
		VALUES ('OP-REPLAY','AS-REPLAY','REPLAY','APPLY')`); err != nil {
		t.Fatalf("REPLAY insert: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO refund_ops_task_commands (op_id, refund_id, action, branch)
		VALUES ('OP-BOGUS','AS-REPLAY','BOGUS','APPLY')`); err == nil {
		t.Fatal("BOGUS action was accepted by chk_task_action")
	}
}
