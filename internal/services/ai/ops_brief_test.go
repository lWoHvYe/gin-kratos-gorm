package ai

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/gen/mall/v1"

	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
)

type opsBriefOrders struct {
	*fakeOrders
	stats *pb.OrderStats
	err   error
}

func (f *opsBriefOrders) GetOrderStats(ctx context.Context, in *pb.StatsRequest, _ ...grpc.CallOption) (*pb.OrderStats, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.stats == nil {
		return f.fakeOrders.GetOrderStats(ctx, in)
	}
	return f.stats, nil
}

type opsBriefAfterSales struct {
	*fakeAfterSales
	stats *pb.AfterSaleStats
	err   error
}

func (f *opsBriefAfterSales) GetAfterSaleStats(ctx context.Context, in *pb.StatsRequest, _ ...grpc.CallOption) (*pb.AfterSaleStats, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.stats == nil {
		return f.fakeAfterSales.GetAfterSaleStats(ctx, in)
	}
	return f.stats, nil
}

type opsBriefInventory struct {
	fakeInventory
	err error
}

func (f opsBriefInventory) ListLowStock(ctx context.Context, in *pb.ListLowStockRequest, opts ...grpc.CallOption) (*pb.StockList, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.fakeInventory.ListLowStock(ctx, in, opts...)
}

type opsBriefCache struct {
	redis.UniversalClient
	raw []byte
	err error
}

func (c *opsBriefCache) Get(context.Context, string) *redis.StringCmd {
	if c.err != nil {
		return redis.NewStringResult("", c.err)
	}
	return redis.NewStringResult(string(c.raw), nil)
}

func newOpsBriefTestService(cancelled int64, after *pb.AfterSaleStats) *Service {
	return &Service{
		orders: &opsBriefOrders{
			fakeOrders: &fakeOrders{},
			stats: &pb.OrderStats{
				TotalOrders: 4, PaidOrders: 3, CompletedOrders: 2,
				CancelledOrders: cancelled, PaidCent: 12345,
			},
		},
		afterSales: &opsBriefAfterSales{fakeAfterSales: &fakeAfterSales{}, stats: after},
		inventory:  opsBriefInventory{},
	}
}

func TestOpsBriefAddsCancellationAndAfterSaleExplanations(t *testing.T) {
	noRefund := &pb.AfterSaleStats{Total: 3, Requested: 2, Approved: 1}
	withRefund := &pb.AfterSaleStats{Total: 3, Requested: 1, Approved: 1, Refunded: 1, RefundedCent: 500}
	otherOnly := &pb.AfterSaleStats{Total: 1}

	cases := []struct {
		name      string
		cancelled int64
		after     *pb.AfterSaleStats
		want      []string
		absent    []string
		wantLinks []string
	}{
		{
			name:      "no activity keeps baseline",
			after:     &pb.AfterSaleStats{},
			want:      []string{"过去 1 天", "订单 4（已支付 3，GMV 123.45 元）", "售后 0（退款 0.00 元）"},
			absent:    []string{"取消", "已退款"},
			wantLinks: []string{"/inventory?sku_id=9"},
		},
		{
			name:      "cancellation only",
			cancelled: 2,
			after:     &pb.AfterSaleStats{},
			want:      []string{"订单 4（已支付 3，取消 2，GMV 123.45 元）"},
			absent:    []string{"已退款"},
			wantLinks: []string{"/inventory?sku_id=9", "/admin/orders?status=CANCELLED"},
		},
		{
			name:      "cancellation boundary one",
			cancelled: 1,
			after:     &pb.AfterSaleStats{},
			want:      []string{"订单 4（已支付 3，取消 1，GMV 123.45 元）"},
			absent:    []string{"已退款"},
			wantLinks: []string{"/inventory?sku_id=9", "/admin/orders?status=CANCELLED"},
		},
		{
			name:   "after-sale without refunds",
			after:  noRefund,
			want:   []string{"售后 3（已退款 0 笔，退款 0.00 元）"},
			absent: []string{"取消"},
			wantLinks: []string{
				"/inventory?sku_id=9", "/admin/aftersales",
				"/admin/aftersales?status=REQUESTED", "/admin/aftersales?status=APPROVED",
			},
		},
		{
			name:   "after-sale with refund",
			after:  withRefund,
			want:   []string{"售后 3（已退款 1 笔，退款 5.00 元）"},
			absent: []string{"取消"},
			wantLinks: []string{
				"/inventory?sku_id=9", "/admin/aftersales",
				"/admin/aftersales?status=REQUESTED", "/admin/aftersales?status=APPROVED",
				"/admin/aftersales?status=REFUNDED",
			},
		},
		{
			name:      "after-sale in other status",
			after:     otherOnly,
			want:      []string{"售后 1（已退款 0 笔，退款 0.00 元）"},
			absent:    []string{"取消"},
			wantLinks: []string{"/inventory?sku_id=9", "/admin/aftersales"},
		},
		{
			name:      "cancellation and after-sale",
			cancelled: 2,
			after:     withRefund,
			want:      []string{"取消 2", "已退款 1 笔", "退款 5.00 元"},
			wantLinks: []string{
				"/inventory?sku_id=9", "/admin/orders?status=CANCELLED",
				"/admin/aftersales", "/admin/aftersales?status=REQUESTED",
				"/admin/aftersales?status=APPROVED", "/admin/aftersales?status=REFUNDED",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := newOpsBriefTestService(tc.cancelled, tc.after)
			reply, err := svc.OpsBrief(context.Background(), &pb.OpsBriefRequest{Days: 1})
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range tc.want {
				if !strings.Contains(reply.GetSummary(), want) {
					t.Fatalf("summary = %q, want substring %q", reply.GetSummary(), want)
				}
			}
			for _, absent := range tc.absent {
				if strings.Contains(reply.GetSummary(), absent) {
					t.Fatalf("summary = %q, want no substring %q", reply.GetSummary(), absent)
				}
			}
			if got := reply.GetExceptionLinks(); !slices.Equal(got, tc.wantLinks) {
				t.Fatalf("exception_links = %v, want %v", got, tc.wantLinks)
			}
		})
	}
}

func TestOpsBriefAggregatesAndClampsDays(t *testing.T) {
	svc := &Service{orders: &fakeOrders{}, afterSales: &fakeAfterSales{}, inventory: fakeInventory{}}
	reply, err := svc.OpsBrief(context.Background(), &pb.OpsBriefRequest{Days: 0})
	if err != nil {
		t.Fatal(err)
	}
	if reply.GetTotalOrders() != 4 || reply.GetPaidOrders() != 3 || reply.GetPaidCent() != 12345 {
		t.Fatalf("orders = %+v", reply)
	}
	if reply.GetAfterSales() != 3 || reply.GetRefundedCent() != 500 {
		t.Fatalf("after-sales = %+v", reply)
	}
	if reply.GetLowStock() != 1 || len(reply.GetExceptionLinks()) != 5 || reply.GetExceptionLinks()[0] != "/inventory?sku_id=9" {
		t.Fatalf("low stock / links = %+v", reply.GetExceptionLinks())
	}
	if !strings.Contains(reply.GetSummary(), "过去 1 天") {
		t.Fatalf("summary = %s", reply.GetSummary())
	}
	reply, err = svc.OpsBrief(context.Background(), &pb.OpsBriefRequest{Days: 99})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reply.GetSummary(), "过去 30 天") {
		t.Fatalf("summary = %s", reply.GetSummary())
	}
}

func TestOpsBriefKeepsAggregateFailuresUnavailable(t *testing.T) {
	boom := errors.New("boom")
	normalOrders := func() *opsBriefOrders {
		return &opsBriefOrders{fakeOrders: &fakeOrders{}, stats: &pb.OrderStats{}}
	}
	normalAfterSales := func() *opsBriefAfterSales {
		return &opsBriefAfterSales{fakeAfterSales: &fakeAfterSales{}, stats: &pb.AfterSaleStats{}}
	}

	cases := []struct {
		name string
		svc  *Service
	}{
		{
			name: "order stats",
			svc: &Service{
				orders:     &opsBriefOrders{fakeOrders: &fakeOrders{}, err: boom},
				afterSales: normalAfterSales(), inventory: opsBriefInventory{},
			},
		},
		{
			name: "after-sale stats",
			svc: &Service{
				orders:     normalOrders(),
				afterSales: &opsBriefAfterSales{fakeAfterSales: &fakeAfterSales{}, err: boom},
				inventory:  opsBriefInventory{},
			},
		},
		{
			name: "low stock",
			svc: &Service{
				orders: normalOrders(), afterSales: normalAfterSales(),
				inventory: opsBriefInventory{err: boom},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reply, err := tc.svc.OpsBrief(context.Background(), &pb.OpsBriefRequest{Days: 1})
			if reply != nil {
				t.Fatalf("reply = %+v, want nil", reply)
			}
			if !apperr.IsCode(err, apperr.CodeUnavailable) {
				t.Fatalf("err = %v, want Unavailable", err)
			}
		})
	}
}

func TestLatestOpsBriefReadsStoredExplanation(t *testing.T) {
	stored := &pb.OpsBriefReply{
		Summary:        "过去 1 天：订单 4（已支付 3，取消 2，GMV 123.45 元），售后 3（已退款 1 笔，退款 5.00 元）。所有数字来自订单/售后/库存聚合接口。",
		ExceptionLinks: []string{"/inventory?sku_id=9", "/admin/orders?status=CANCELLED"},
	}
	raw, err := json.Marshal(stored)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name        string
		raw         []byte
		wantSummary string
		wantLinks   []string
	}{
		{name: "new explanation", raw: raw, wantSummary: stored.GetSummary(), wantLinks: stored.GetExceptionLinks()},
		{
			name:        "legacy stored shape",
			raw:         []byte(`{"summary":"过去 1 天旧版摘要","exception_links":["/inventory?sku_id=9"]}`),
			wantSummary: "过去 1 天旧版摘要",
			wantLinks:   []string{"/inventory?sku_id=9"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := &Service{cache: &opsBriefCache{raw: tc.raw}}
			got, err := svc.LatestOpsBrief(context.Background(), &pb.Empty{})
			if err != nil {
				t.Fatal(err)
			}
			if got.GetSummary() != tc.wantSummary {
				t.Fatalf("summary = %q, want stored %q", got.GetSummary(), tc.wantSummary)
			}
			if !slices.Equal(got.GetExceptionLinks(), tc.wantLinks) {
				t.Fatalf("exception_links = %v, want %v", got.GetExceptionLinks(), tc.wantLinks)
			}
		})
	}
}

func TestLatestOpsBriefPreservesReadErrors(t *testing.T) {
	cases := []struct {
		name      string
		cache     *opsBriefCache
		wantError apperr.Code
	}{
		{name: "missing", cache: &opsBriefCache{err: redis.Nil}, wantError: apperr.CodeNotFound},
		{name: "cache read", cache: &opsBriefCache{err: errors.New("redis unavailable")}, wantError: apperr.CodeInternal},
		{name: "corrupt", cache: &opsBriefCache{raw: []byte("{")}, wantError: apperr.CodeInternal},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := &Service{cache: tc.cache}
			if _, err := svc.LatestOpsBrief(context.Background(), &pb.Empty{}); !apperr.IsCode(err, tc.wantError) {
				t.Fatalf("err = %v, want %s", err, tc.wantError)
			}
		})
	}
}

func TestOpsFeedbackValidatesBeforeStorage(t *testing.T) {
	svc := &Service{}
	if _, err := svc.OpsFeedback(context.Background(), &pb.OpsFeedbackRequest{Rating: 2}); err == nil {
		t.Fatal("invalid rating accepted")
	}
	if _, err := svc.OpsFeedback(context.Background(), &pb.OpsFeedbackRequest{Rating: 1, Comment: strings.Repeat("x", 501)}); err == nil {
		t.Fatal("overlong comment accepted")
	}
}
