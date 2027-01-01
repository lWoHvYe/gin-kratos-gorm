package order

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log/slog"
	"net"
	"sync"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/config"
	"gin-kratos-gorm/internal/platform/dtm"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"github.com/dtm-labs/client/dtmgrpc/dtmgpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"
)

type delayedPricing struct {
	quote *pb.Quote
	delay time.Duration
}

func (p *delayedPricing) GetQuote(context.Context, *pb.GetQuoteRequest, ...grpc.CallOption) (*pb.Quote, error) {
	time.Sleep(p.delay)
	return p.quote, nil
}
func (p *delayedPricing) LockCoupon(context.Context, *pb.LockCouponRequest, ...grpc.CallOption) (*pb.Empty, error) {
	return &pb.Empty{}, nil
}
func (p *delayedPricing) ConsumeCoupon(context.Context, *pb.LockCouponRequest, ...grpc.CallOption) (*pb.Empty, error) {
	return &pb.Empty{}, nil
}
func (p *delayedPricing) UnlockCoupon(context.Context, *pb.LockCouponRequest, ...grpc.CallOption) (*pb.Empty, error) {
	return &pb.Empty{}, nil
}

type fakeDtmCreate struct {
	mu    sync.Mutex
	calls int
	on    func(*dtmgpb.DtmRequest) error
}

func (f *fakeDtmCreate) start(t *testing.T) string {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	server.RegisterService(&grpc.ServiceDesc{
		ServiceName: "dtmgimp.Dtm",
		HandlerType: (*interface{})(nil),
		Methods: []grpc.MethodDesc{{
			MethodName: "Submit",
			Handler: func(_ interface{}, _ context.Context, dec func(interface{}) error, _ grpc.UnaryServerInterceptor) (interface{}, error) {
				req := &dtmgpb.DtmRequest{}
				if err := dec(req); err != nil {
					return nil, err
				}
				f.mu.Lock()
				f.calls++
				f.mu.Unlock()
				if err := f.on(req); err != nil {
					return nil, status.Error(codes.Unavailable, err.Error())
				}
				return &emptypb.Empty{}, nil
			},
		}},
	}, nil)
	go func() { _ = server.Serve(lis) }()
	t.Cleanup(server.Stop)
	return lis.Addr().String()
}

func (f *fakeDtmCreate) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

func insertOrderFromSaga(t *testing.T, db *sql.DB, req *dtmgpb.DtmRequest) error {
	t.Helper()
	if len(req.GetBinPayloads()) != 2 {
		return fmt.Errorf("bin payloads = %d", len(req.GetBinPayloads()))
	}
	inner := &pb.CreateOrderInnerRequest{}
	if err := proto.Unmarshal(req.GetBinPayloads()[1], inner); err != nil {
		return err
	}
	clientRequestID := req.GetTransOptions().GetBranchHeaders()["x-client-request-id"]
	expireAt := time.Unix(inner.GetExpireAtUnix(), 0)
	if inner.GetExpireAtUnix() == 0 {
		expireAt = time.Now().Add(orderExpireWindow)
	}
	tx, err := db.BeginTx(context.Background(), nil)
	if err != nil {
		return err
	}
	record := &orderRecord{
		OrderNo: inner.GetOrderNo(), UserID: inner.GetUserId(), Status: statusPendingPayment,
		TotalCent: inner.GetTotalCent(), DiscountCent: inner.GetDiscountCent(),
		PromotionDiscountCent: inner.GetPromotionDiscountCent(), FreightCent: inner.GetFreightCent(),
		PayCent: inner.GetPayCent(), ReceiverName: inner.GetReceiverName(),
		ReceiverPhone: inner.GetReceiverPhone(), ReceiverAddress: inner.GetReceiverAddress(),
		QuoteID: inner.GetQuoteId(), ClientRequestID: clientRequestID,
		AllocationHash: inner.GetAllocationHash(), PackageCount: inner.GetPackageCount(),
		WarehouseCount: inner.GetWarehouseCount(), ExpireAt: expireAt,
	}
	if err := insertOrder(context.Background(), tx, record, time.Now()); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func TestCreateOrderConcurrentSameClientRequestCreatesOneOrder(t *testing.T) {
	db := orderTestDB(t)
	if _, err := db.Exec(`ALTER TABLE orders ADD UNIQUE KEY uk_orders_user_client_request (user_id, client_request_id)`); err != nil {
		t.Fatal(err)
	}
	quote := sagaQuote()
	quote.CouponId = ""
	fake := &fakeDtmCreate{}
	fake.on = func(req *dtmgpb.DtmRequest) error { return insertOrderFromSaga(t, db, req) }
	addr := fake.start(t)
	svc := &Service{
		db: db, log: slog.New(slog.NewTextHandler(io.Discard, nil)), now: time.Now,
		dtm:       dtm.New(&config.Config{DTMAddress: addr}),
		pricing:   &delayedPricing{quote: quote, delay: 50 * time.Millisecond},
		inventory: sagaInventory{},
	}
	req := &pb.CreateOrderRequest{
		UserId: 1, QuoteId: quote.GetQuoteId(), ClientRequestId: "race-1",
		ReceiverName: "R", ReceiverPhone: "13800000000", ReceiverAddress: "Shanghai",
	}
	start := make(chan struct{})
	var wg sync.WaitGroup
	results := make([]*pb.Order, 2)
	errs := make([]error, 2)
	for i := range results {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			results[i], errs[i] = svc.CreateOrder(context.Background(), req)
		}(i)
	}
	close(start)
	wg.Wait()

	if fake.callCount() != 2 {
		t.Fatalf("DTM Submit calls = %d, want 2 (both requests must reach the saga)", fake.callCount())
	}
	for i, err := range errs {
		if err != nil {
			t.Fatalf("request %d error = %v", i, err)
		}
	}
	if results[0].GetOrderNo() == "" || results[0].GetOrderNo() != results[1].GetOrderNo() {
		t.Fatalf("order nos = %q / %q, want the same winner", results[0].GetOrderNo(), results[1].GetOrderNo())
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM orders WHERE user_id = 1 AND client_request_id = 'race-1'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("orders for the same client request = %d, want 1", count)
	}
}
