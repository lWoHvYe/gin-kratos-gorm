package dtm

import (
	"context"
	"net"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/config"

	"github.com/dtm-labs/client/dtmgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

// slowDtmSubmitService is a real gRPC DTM endpoint whose Submit handler stays
// slow. The client must return as soon as its context deadline expires instead
// of waiting on context.Background().
func slowDtmHandler(_ interface{}, _ context.Context, dec func(interface{}) error, _ grpc.UnaryServerInterceptor) (interface{}, error) {
	if err := dec(&emptypb.Empty{}); err != nil {
		return nil, err
	}
	time.Sleep(2 * time.Second)
	return &emptypb.Empty{}, nil
}

var slowDtmService = grpc.ServiceDesc{
	ServiceName: "dtmgimp.Dtm",
	HandlerType: (*interface{})(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "Submit", Handler: slowDtmHandler},
		{MethodName: "Prepare", Handler: slowDtmHandler},
	},
}

func TestSagaSubmitHonoursCallerDeadline(t *testing.T) {
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	server.RegisterService(&slowDtmService, nil)
	go func() { _ = server.Serve(lis) }()
	defer server.Stop()

	c := New(&config.Config{DTMAddress: lis.Addr().String()})
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	start := time.Now()
	err = c.Saga(ctx, "dtm-timeout-test").Submit()
	elapsed := time.Since(start)
	if status.Code(err) != codes.DeadlineExceeded {
		t.Fatalf("Submit error = %v, want DeadlineExceeded", err)
	}
	if elapsed > time.Second {
		t.Fatalf("Submit returned after %v; caller deadline was not propagated", elapsed)
	}
}

// TestTCCHonoursCallerDeadline covers the production Payment default path: TCC
// Prepare must return at the caller deadline, not wait for a slow DTM.
func TestTCCHonoursCallerDeadline(t *testing.T) {
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	server.RegisterService(&slowDtmService, nil)
	go func() { _ = server.Serve(lis) }()
	defer server.Stop()

	c := New(&config.Config{DTMAddress: lis.Addr().String()})
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	start := time.Now()
	err = c.TCC(ctx, "tcc-timeout-test", func(*dtmgrpc.TccGrpc) error { return nil })
	elapsed := time.Since(start)
	if status.Code(err) != codes.DeadlineExceeded {
		t.Fatalf("TCC error = %v, want DeadlineExceeded", err)
	}
	if elapsed > time.Second {
		t.Fatalf("TCC returned after %v; caller deadline was not propagated", elapsed)
	}
}
