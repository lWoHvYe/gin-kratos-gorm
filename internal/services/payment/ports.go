package payment

import (
	"context"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"google.golang.org/grpc"
)

// orderPort is the narrow order dependency of payment. It covers the direct
// fallback and the read-only TCC verification path.
type orderPort interface {
	GetOrder(ctx context.Context, in *pb.GetOrderRequest, opts ...grpc.CallOption) (*pb.Order, error)
	MarkPaid(ctx context.Context, in *pb.MarkPaidRequest, opts ...grpc.CallOption) (*pb.Order, error)
	TccQueryMarkPaid(ctx context.Context, in *pb.TccPaymentRequest, opts ...grpc.CallOption) (*pb.TccQueryReply, error)
	CancelOrder(ctx context.Context, in *pb.CancelOrderRequest, opts ...grpc.CallOption) (*pb.Order, error)
}
