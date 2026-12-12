package admin

import (
	"context"
	"database/sql"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	pb "gin-kratos-gorm/api/gen/mall/v1"
	"gin-kratos-gorm/internal/platform/auth"
	"gin-kratos-gorm/internal/services/payment"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func TestSettlementReplayAdminToPaymentToMySQL(t *testing.T) {
	dsn := os.Getenv("TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("set TEST_MYSQL_DSN to run Admin->Payment replay integration")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS payment_settlement_tasks (
		payment_no VARCHAR(64) NOT NULL PRIMARY KEY, order_no VARCHAR(64) NOT NULL,
		state VARCHAR(16) NOT NULL DEFAULT 'PENDING', attempts INT NOT NULL DEFAULT 0,
		lease_owner VARCHAR(64) NOT NULL DEFAULT '', lease_until DATETIME(3) NULL,
		dtm_gid VARCHAR(128) NOT NULL DEFAULT '', dtm_status VARCHAR(32) NOT NULL DEFAULT '',
		last_error VARCHAR(1024) NOT NULL DEFAULT '', version BIGINT NOT NULL DEFAULT 1,
		created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3))`); err != nil {
		t.Fatal(err)
	}
	_, _ = db.Exec(`DELETE FROM payment_settlement_tasks`)
	if _, err := db.Exec(`INSERT INTO payment_settlement_tasks
		(payment_no, order_no, state, attempts, version, created_at)
		VALUES ('PAY-E2E', 'ORD-E2E', 'FAILED_PERMANENT', 5, 3, NOW(3) - INTERVAL 10 MINUTE)`); err != nil {
		t.Fatal(err)
	}

	svc := payment.New(db, nil, "", slog.New(slog.NewTextHandler(io.Discard, nil)))
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	pb.RegisterPaymentServiceServer(server, svc)
	go func() { _ = server.Serve(lis) }()
	t.Cleanup(server.Stop)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, err := grpc.DialContext(ctx, lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	client := pb.NewPaymentServiceClient(conn)

	gin.SetMode(gin.TestMode)
	h := &handlers{clients: &Clients{Payment: client}}
	req := httptest.NewRequest(http.MethodPost, "/api/admin/v1/payments/settlement-tasks/PAY-E2E/replay",
		strings.NewReader(`{"expected_version":3,"reason":"carrier retry","ticket":"OPS-E2E"}`))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(auth.WithClaims(req.Context(), &auth.Claims{UserID: 7, Roles: []string{"admin"}}))
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Params = gin.Params{{Key: "paymentNo", Value: "PAY-E2E"}}
	h.replaySettlementTask(c)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", w.Code, w.Body.String())
	}
	var state, lastError string
	var version int64
	if err := db.QueryRow(`SELECT state, version, last_error FROM payment_settlement_tasks WHERE payment_no='PAY-E2E'`).
		Scan(&state, &version, &lastError); err != nil {
		t.Fatal(err)
	}
	if state != "PENDING" || version != 4 || !strings.Contains(lastError, "manual_replay operator=admin:7") {
		t.Fatalf("task = %s/%d/%q", state, version, lastError)
	}
}
