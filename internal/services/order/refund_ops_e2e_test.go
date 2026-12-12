package order

import (
	"database/sql"
	"io"
	"log/slog"
	"net"
	"os"
	"testing"
	"time"

	pb "gin-kratos-gorm/api/gen/mall/v1"
	"gin-kratos-gorm/internal/services/aftersales"

	mysqldriver "github.com/go-sql-driver/mysql"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// refundOpsE2EAfterSalesDB creates a real after-sales schema in a separate
// database on the same test MySQL. Only the tables used by Precheck/
// ApplyCommand are created, so the test exercises the real gRPC + HMAC path
// without starting the full AfterSales service.
func refundOpsE2EAfterSalesDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("set TEST_MYSQL_DSN to run refund-ops E2E")
	}
	cfg, err := mysqldriver.ParseDSN(dsn)
	if err != nil || cfg.DBName == "" {
		t.Fatalf("TEST_MYSQL_DSN must name a database: %v", err)
	}
	cfg.DBName += "_refundops_e2e"
	adminCfg := *cfg
	adminCfg.DBName = ""
	admin, err := sql.Open("mysql", adminCfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec("CREATE DATABASE IF NOT EXISTS `" + cfg.DBName + "` CHARACTER SET utf8mb4"); err != nil {
		t.Fatalf("create after-sales test database: %v", err)
	}
	_ = admin.Close()
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	for _, stmt := range []string{
		`DROP TABLE IF EXISTS refund_ops_task_commands`,
		`DROP TABLE IF EXISTS after_sale_refund_tasks`,
		`DROP TABLE IF EXISTS after_sales`,
		`CREATE TABLE after_sales (
			after_sale_no VARCHAR(64) NOT NULL PRIMARY KEY, order_no VARCHAR(64) NOT NULL DEFAULT '',
			status VARCHAR(24) NOT NULL DEFAULT 'REFUNDING', effective_amount_cent BIGINT NOT NULL DEFAULT 0,
			amount_state VARCHAR(16) NOT NULL DEFAULT 'RELEASED') ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE after_sale_refund_tasks (
			after_sale_no VARCHAR(64) NOT NULL, status VARCHAR(24) NOT NULL DEFAULT 'PENDING',
			attempts INT NOT NULL DEFAULT 0, last_error VARCHAR(512) NOT NULL DEFAULT '',
			lease_owner VARCHAR(128) NOT NULL DEFAULT '', lease_until DATETIME(3) NULL,
			created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
			updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
			PRIMARY KEY (after_sale_no)) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE refund_ops_task_commands (
			op_id VARCHAR(64) NOT NULL, refund_id VARCHAR(128) NOT NULL,
			action VARCHAR(16) NOT NULL, branch VARCHAR(16) NOT NULL,
			applied_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
			PRIMARY KEY (op_id, branch),
			CONSTRAINT chk_task_action CHECK (action IN ('REARM','ABANDON','REPLAY')),
			CONSTRAINT chk_task_branch CHECK (branch IN ('APPLY'))) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("prepare after-sales schema: %v", err)
		}
	}
	return db
}

func startAfterSalesTaskServer(t *testing.T, db *sql.DB) pb.RefundTaskCommandServiceClient {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	svc := aftersales.NewWithOptions(db, nil, nil, nil, nil,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		aftersales.Options{RefundOpsSecret: "secret"})
	pb.RegisterRefundTaskCommandServiceServer(server, svc)
	go func() { _ = server.Serve(lis) }()
	t.Cleanup(server.Stop)
	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return pb.NewRefundTaskCommandServiceClient(conn)
}

func seedAfterSalesTask(t *testing.T, db *sql.DB, refundID, status, leaseOwner string, leaseUntil time.Time, attempts int) {
	t.Helper()
	var lease any
	if !leaseUntil.IsZero() {
		lease = leaseUntil.UTC()
	}
	if _, err := db.Exec(`INSERT INTO after_sale_refund_tasks
		(after_sale_no, status, attempts, last_error, lease_owner, lease_until)
		VALUES (?,?,?,?,?,?)`, refundID, status, attempts, "previous failure", leaseOwner, lease); err != nil {
		t.Fatal(err)
	}
}

func TestRefundOpsE2ERealAfterSalesApplyCommand(t *testing.T) {
	afterDB := refundOpsE2EAfterSalesDB(t)
	tasks := startAfterSalesTaskServer(t, afterDB)

	cases := []struct {
		name         string
		action       string
		wantStatus   string
		wantAttempts int
	}{
		{"rearm", refundOpsActionRearm, taskPendingStatus, 0},
		{"abandon", refundOpsActionAbandon, "FAILED_PERMANENT", 3},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sc := newRefundOpsScenario(t, "ORD-E2E-"+string(rune('A'+i)), "PAY-E2E-"+string(rune('A'+i)), tc.action, refundOpsApproved)
			sc.svc.EnableRefundOpsCommand(tasks, "secret", "")
			// A real stuck worker: PROCESSING with an expired lease. REARM must
			// take over to PENDING/attempts=0; ABANDON must move it to
			// FAILED_PERMANENT; both must clear the lease.
			seedAfterSalesTask(t, afterDB, sc.refundID, "PROCESSING", "old-worker", time.Now().Add(-time.Minute), 3)

			sc.execute(t)
			sc.runWorker(t)
			if status, lastError, _ := sc.commandStatus(t); status != refundOpsCommandDone {
				t.Fatalf("command = %s last_error=%q, want DONE", status, lastError)
			}
			if state, _, _ := sc.authState(t); state != refundOpsExecuted {
				t.Fatalf("authorization = %s, want EXECUTED", state)
			}
			var status, owner, lastError string
			var attempts int
			var leaseUntil sql.NullTime
			if err := afterDB.QueryRow(`SELECT status, attempts, lease_owner, lease_until, last_error
				FROM after_sale_refund_tasks WHERE after_sale_no = ?`, sc.refundID).
				Scan(&status, &attempts, &owner, &leaseUntil, &lastError); err != nil {
				t.Fatal(err)
			}
			if status != tc.wantStatus {
				t.Fatalf("task status = %s, want %s", status, tc.wantStatus)
			}
			if attempts != tc.wantAttempts || owner != "" || leaseUntil.Valid {
				t.Fatalf("task attempts/lease = %d/%q/%v, want %d/empty/NULL", attempts, owner, leaseUntil, tc.wantAttempts)
			}
			if lastError != "previous failure" {
				t.Fatalf("task last_error = %q, want preserved", lastError)
			}
			var commands int
			if err := afterDB.QueryRow(`SELECT COUNT(*) FROM refund_ops_task_commands
				WHERE op_id = ? AND branch = 'APPLY'`, sc.opID).Scan(&commands); err != nil {
				t.Fatal(err)
			}
			if commands != 1 {
				t.Fatalf("ApplyCommand ledger rows = %d, want 1", commands)
			}
		})
	}
}
