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

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/auth"
	"gin-kratos-gorm/internal/services/payment"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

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
	server := grpc.NewServer(grpc.UnaryInterceptor(func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		reply, err := handler(ctx, req)
		if err != nil {
			return reply, apperr.GRPC(err)
		}
		return reply, nil
	}))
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

	// GET through the same Admin->Payment seam.
	getReq := httptest.NewRequest(http.MethodGet, "/api/admin/v1/payments/settlement-tasks/PAY-E2E", nil)
	getReq = getReq.WithContext(auth.WithClaims(getReq.Context(), &auth.Claims{UserID: 7, Roles: []string{"admin"}}))
	getW := httptest.NewRecorder()
	getC, _ := gin.CreateTestContext(getW)
	getC.Request = getReq
	getC.Params = gin.Params{{Key: "paymentNo", Value: "PAY-E2E"}}
	h.getSettlementTask(getC)
	if getW.Code != http.StatusOK || !strings.Contains(getW.Body.String(), `"PENDING"`) {
		t.Fatalf("get status=%d body=%s", getW.Code, getW.Body.String())
	}

	// Missing task -> 404; repeat replay after success -> 409.
	missing := httptest.NewRequest(http.MethodPost, "/api/admin/v1/payments/settlement-tasks/PAY-MISSING/replay",
		strings.NewReader(`{"expected_version":1,"reason":"x","ticket":"T"}`))
	missing.Header.Set("Content-Type", "application/json")
	missing = missing.WithContext(auth.WithClaims(missing.Context(), &auth.Claims{UserID: 7, Roles: []string{"admin"}}))
	missingW := httptest.NewRecorder()
	missingC, _ := gin.CreateTestContext(missingW)
	missingC.Request = missing
	missingC.Params = gin.Params{{Key: "paymentNo", Value: "PAY-MISSING"}}
	h.replaySettlementTask(missingC)
	if missingW.Code != http.StatusNotFound {
		t.Fatalf("missing status=%d body=%s", missingW.Code, missingW.Body.String())
	}
	repeat := httptest.NewRequest(http.MethodPost, "/api/admin/v1/payments/settlement-tasks/PAY-E2E/replay",
		strings.NewReader(`{"expected_version":4,"reason":"x","ticket":"T"}`))
	repeat.Header.Set("Content-Type", "application/json")
	repeat = repeat.WithContext(auth.WithClaims(repeat.Context(), &auth.Claims{UserID: 7, Roles: []string{"admin"}}))
	repeatW := httptest.NewRecorder()
	repeatC, _ := gin.CreateTestContext(repeatW)
	repeatC.Request = repeat
	repeatC.Params = gin.Params{{Key: "paymentNo", Value: "PAY-E2E"}}
	h.replaySettlementTask(repeatC)
	if repeatW.Code != http.StatusConflict {
		t.Fatalf("repeat status=%d body=%s", repeatW.Code, repeatW.Body.String())
	}
}
