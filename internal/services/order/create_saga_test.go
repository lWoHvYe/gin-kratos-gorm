package order

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/config"
	"gin-kratos-gorm/internal/platform/dtm"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"github.com/dtm-labs/client/dtmgrpc/dtmgpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"
)

// fakeDtmSubmit is a gRPC DTM endpoint that records the saga Submit request.
type fakeDtmSubmit struct {
	req  *dtmgpb.DtmRequest
	fail bool
}

func (f *fakeDtmSubmit) start(t *testing.T) string {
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
				f.req = req
				if f.fail {
					return nil, status.Error(codes.Unavailable, "dtm unavailable")
				}
				return &emptypb.Empty{}, nil
			},
		}},
	}, nil)
	go func() { _ = server.Serve(lis) }()
	t.Cleanup(server.Stop)
	return lis.Addr().String()
}

type sagaPricing struct {
	quote    *pb.Quote
	locked   int
	unlocked int
}

func (p *sagaPricing) GetQuote(context.Context, *pb.GetQuoteRequest, ...grpc.CallOption) (*pb.Quote, error) {
	return p.quote, nil
}
func (p *sagaPricing) LockCoupon(context.Context, *pb.LockCouponRequest, ...grpc.CallOption) (*pb.Empty, error) {
	p.locked++
	return &pb.Empty{}, nil
}
func (p *sagaPricing) ConsumeCoupon(context.Context, *pb.LockCouponRequest, ...grpc.CallOption) (*pb.Empty, error) {
	return &pb.Empty{}, nil
}
func (p *sagaPricing) UnlockCoupon(context.Context, *pb.LockCouponRequest, ...grpc.CallOption) (*pb.Empty, error) {
	p.unlocked++
	return &pb.Empty{}, nil
}

type promotionServer struct {
	pb.UnimplementedPromotionServiceServer
	reserved int
	released int
}

func (p *promotionServer) ReservePromotions(context.Context, *pb.PromotionReserveRequest) (*pb.PromotionReserveReply, error) {
	p.reserved++
	return &pb.PromotionReserveReply{}, nil
}
func (p *promotionServer) ReleasePromotions(context.Context, *pb.PromotionOrderRequest) (*pb.Empty, error) {
	p.released++
	return &pb.Empty{}, nil
}

func startPromotionServer(t *testing.T) (*promotionServer, pb.PromotionServiceClient) {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	promo := &promotionServer{}
	pb.RegisterPromotionServiceServer(server, promo)
	go func() { _ = server.Serve(lis) }()
	t.Cleanup(server.Stop)
	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return promo, pb.NewPromotionServiceClient(conn)
}

type sagaInventory struct{}

func (sagaInventory) AllocateOrder(context.Context, *pb.AllocateOrderRequest, ...grpc.CallOption) (*pb.AllocateOrderReply, error) {
	return &pb.AllocateOrderReply{
		Allocations:  []*pb.AllocateOrderAllocation{{SkuId: 1, WarehouseId: 1, Quantity: 1}},
		Availability: []*pb.AllocateOrderAvailability{{SkuId: 1, WarehouseId: 1, Available: 10, Priority: 1, Rank: 1}},
	}, nil
}
func (sagaInventory) Confirm(context.Context, *pb.ReserveRequest, ...grpc.CallOption) (*pb.Empty, error) {
	return &pb.Empty{}, nil
}
func (sagaInventory) Release(context.Context, *pb.ReserveRequest, ...grpc.CallOption) (*pb.Empty, error) {
	return &pb.Empty{}, nil
}
func (sagaInventory) CreateSeckillReservation(context.Context, *pb.CreateSeckillReservationRequest, ...grpc.CallOption) (*pb.ReserveReply, error) {
	return &pb.ReserveReply{}, nil
}
func (sagaInventory) ReleaseSeckillReservation(context.Context, *pb.ReleaseSeckillReservationRequest, ...grpc.CallOption) (*pb.Empty, error) {
	return &pb.Empty{}, nil
}
func (sagaInventory) TccCancelConfirm(context.Context, *pb.TccPaymentRequest, ...grpc.CallOption) (*pb.Empty, error) {
	return &pb.Empty{}, nil
}
func (sagaInventory) CheckOrderReady(context.Context, *pb.CheckOrderReadyRequest, ...grpc.CallOption) (*pb.CheckOrderReadyReply, error) {
	return &pb.CheckOrderReadyReply{}, nil
}

func sagaQuote() *pb.Quote {
	return &pb.Quote{
		QuoteId: "QTE-SAGA", TotalCent: 1000, DiscountCent: 0, FreightCent: 0, PayCent: 1000,
		PackageCount: 1, WarehouseCount: 1, CouponId: "CPN-1",
		Groups: []*pb.QuoteGroup{{GroupNo: "G1", WarehouseId: 1, GoodsCent: 1000, FreightShareCent: 0}},
		Lines: []*pb.QuoteLine{{
			LineNo: 1, SkuId: 1, Name: "item", PriceCent: 1000, Quantity: 1,
			LinePaidCent: 1000, UnitPaidCent: 1000, WarehouseId: 1, GroupNo: "G1",
		}},
	}
}

func TestCreateOrderSagaSubmitsBranchesAndReleasesOnFailure(t *testing.T) {
	db := orderTestDB(t)
	fake := &fakeDtmSubmit{fail: true}
	addr := fake.start(t)
	pricing := &sagaPricing{quote: sagaQuote()}
	promo, promoClient := startPromotionServer(t)
	svc := &Service{
		db: db, log: slog.New(slog.NewTextHandler(io.Discard, nil)), now: time.Now,
		dtm:          dtm.New(&config.Config{DTMAddress: addr}),
		pricing:      pricing,
		inventory:    sagaInventory{},
		promotion:    promoClient,
		inventoryDTM: "inventory:9003/mall.v1.InventoryService",
		orderDTM:     "order:9006/mall.v1.OrderService",
	}
	_, err := svc.CreateOrder(context.Background(), &pb.CreateOrderRequest{
		UserId: 1, QuoteId: "QTE-SAGA", ClientRequestId: "client-1",
		ReceiverName: "R", ReceiverPhone: "13800000000", ReceiverAddress: "Shanghai",
	})
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("CreateOrder error = %v, want Unavailable", err)
	}
	if pricing.locked != 1 || pricing.unlocked != 1 {
		t.Fatalf("coupon lock/unlock = %d/%d, want 1/1", pricing.locked, pricing.unlocked)
	}
	if promo.reserved != 1 || promo.released != 1 {
		t.Fatalf("promotion reserve/release = %d/%d, want 1/1", promo.reserved, promo.released)
	}
	if fake.req == nil {
		t.Fatal("DTM Submit was not called")
	}
	if got := fake.req.GetTransType(); got != "saga" {
		t.Fatalf("trans_type = %q", got)
	}
	opts := fake.req.GetTransOptions()
	if !opts.GetWaitResult() || opts.GetTimeoutToFail() != 30 || opts.GetRetryLimit() != 3 {
		t.Fatalf("trans options = %+v, want WaitResult/30/3", opts)
	}
	if got := opts.GetBranchHeaders()["x-client-request-id"]; got != "client-1" {
		t.Fatalf("branch header client_request_id = %q", got)
	}
	var steps []map[string]string
	if err := json.Unmarshal([]byte(fake.req.GetSteps()), &steps); err != nil {
		t.Fatal(err)
	}
	if len(steps) != 2 ||
		steps[0]["action"] != "inventory:9003/mall.v1.InventoryService/Reserve" ||
		steps[0]["compensate"] != "inventory:9003/mall.v1.InventoryService/Release" ||
		steps[1]["action"] != "order:9006/mall.v1.OrderService/CreateOrderInner" ||
		steps[1]["compensate"] != "order:9006/mall.v1.OrderService/CancelOrderInner" {
		t.Fatalf("saga steps = %+v", steps)
	}
	if len(fake.req.GetBinPayloads()) != 2 {
		t.Fatalf("bin payloads = %d, want 2", len(fake.req.GetBinPayloads()))
	}
	reserve := &pb.ReserveRequest{}
	if err := proto.Unmarshal(fake.req.GetBinPayloads()[0], reserve); err != nil {
		t.Fatal(err)
	}
	if reserve.GetOrderNo() == "" || reserve.GetTtlSeconds() != 900 || reserve.GetQuantity() != 1 || reserve.GetWarehouseId() != 1 {
		t.Fatalf("reserve payload = %+v", reserve)
	}
	inner := &pb.CreateOrderInnerRequest{}
	if err := proto.Unmarshal(fake.req.GetBinPayloads()[1], inner); err != nil {
		t.Fatal(err)
	}
	if inner.GetOrderNo() != reserve.GetOrderNo() || inner.GetPayCent() != 1000 || len(inner.GetItems()) != 1 {
		t.Fatalf("inner payload = %+v", inner)
	}
	if fake.req.GetGid() != "order-create:"+inner.GetOrderNo() {
		t.Fatalf("saga gid = %q, want deterministic order-create gid", fake.req.GetGid())
	}
}
