package payment

import (
	"context"
	"net"
	"sync"
	"testing"
	"time"

	pb "gin-kratos-gorm/api/gen/mall/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type slowOrderServer struct {
	pb.UnimplementedOrderServiceServer
	mu            sync.Mutex
	delay         time.Duration
	markPaidCalls int
}

func (s *slowOrderServer) MarkPaid(_ context.Context, req *pb.MarkPaidRequest) (*pb.Order, error) {
	s.mu.Lock()
	delay := s.delay
	s.markPaidCalls++
	s.mu.Unlock()
	time.Sleep(delay)
	return &pb.Order{OrderNo: req.GetOrderNo(), Status: "PAID", PayCent: 1000}, nil
}

func (s *slowOrderServer) GetOrder(_ context.Context, req *pb.GetOrderRequest) (*pb.Order, error) {
	return &pb.Order{OrderNo: req.GetOrderNo(), Status: "PENDING_PAYMENT", PayCent: 1000}, nil
}

// TestSettlementMarkPaidTimeoutIsRetryable injects a real gRPC latency larger
// than the Payment->Order deadline. The timeout must leave the durable task
// retryable (not DONE), and a recovered run must finish it.
func TestSettlementMarkPaidTimeoutIsRetryable(t *testing.T) {
	db := paymentTestDB(t)
	settlementTaskTable(t, db)
	ctx := context.Background()

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	orderSrv := &slowOrderServer{delay: 5 * time.Second}
	pb.RegisterOrderServiceServer(server, orderSrv)
	go func() { _ = server.Serve(lis) }()
	defer server.Stop()
	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	svc := New(db, pb.NewOrderServiceClient(conn), "", nil)

	seedPaymentIntent(t, db, "PAY-SLOW", "ORD-SLOW", statusSucceeded, 1000, 1000, 0)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := newRepo(db).ensureSettlementTask(ctx, tx, "PAY-SLOW", "ORD-SLOW", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	start := time.Now()
	if err := runSettlementOnce(ctx, db, svc, nil); err == nil {
		t.Fatal("slow MarkPaid must fail the settlement run")
	}
	if elapsed := time.Since(start); elapsed < 2*time.Second {
		t.Fatalf("timeout returned after %v; the 3s Payment->Order deadline was not exercised", elapsed)
	}
	var state, lastError string
	var attempts int
	if err := db.QueryRow(`SELECT state, attempts, last_error FROM payment_settlement_tasks WHERE payment_no = 'PAY-SLOW'`).
		Scan(&state, &attempts, &lastError); err != nil {
		t.Fatal(err)
	}
	if state != settlementPending || attempts != 1 || lastError == "" {
		t.Fatalf("task after timeout = (%s,%d,%q), want PENDING/1/non-empty", state, attempts, lastError)
	}

	orderSrv.mu.Lock()
	orderSrv.delay = 0
	orderSrv.mu.Unlock()
	if err := runSettlementOnce(ctx, db, svc, nil); err != nil {
		t.Fatalf("recovered run: %v", err)
	}
	if err := db.QueryRow(`SELECT state FROM payment_settlement_tasks WHERE payment_no = 'PAY-SLOW'`).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != settlementDone {
		t.Fatalf("task after recovery = %s, want DONE", state)
	}
	orderSrv.mu.Lock()
	calls := orderSrv.markPaidCalls
	orderSrv.mu.Unlock()
	if calls < 2 {
		t.Fatalf("MarkPaid calls = %d, want at least 2 (timeout + retry)", calls)
	}
}
