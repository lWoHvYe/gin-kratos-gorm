package identity

import (
	"context"
	"net/url"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/auth"
	"gin-kratos-gorm/internal/platform/config"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	kratosmiddleware "github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/transport"
	"google.golang.org/grpc/metadata"
)

type testTransport struct{ operation string }

func (t testTransport) Kind() transport.Kind            { return transport.KindGRPC }
func (t testTransport) Endpoint() string                { return "grpc://test" }
func (t testTransport) Operation() string               { return t.operation }
func (t testTransport) RequestHeader() transport.Header { return testHeader{} }
func (t testTransport) ReplyHeader() transport.Header   { return testHeader{} }

type testHeader struct{}

func (testHeader) Get(string) string      { return "" }
func (testHeader) Set(string, string)     {}
func (testHeader) Add(string, string)     {}
func (testHeader) Keys() []string         { return nil }
func (testHeader) Values(string) []string { return nil }

var _ = url.URL{}

func testMiddlewareContext(method, bearer string) context.Context {
	ctx := transport.NewServerContext(context.Background(), testTransport{operation: "/mall.v1.IdentityService/" + method})
	if bearer != "" {
		ctx = metadata.NewIncomingContext(ctx, metadata.Pairs("authorization", "Bearer "+bearer))
	}
	return ctx
}

func testHandler() kratosmiddleware.Handler {
	return func(context.Context, any) (any, error) { return "ok", nil }
}

func testJWT(t *testing.T) *auth.Manager {
	t.Helper()
	return auth.NewManager(&config.Config{JWTSecret: "identity-test-secret-32-characters", JWTIssuer: "test", AccessTTL: time.Minute, RefreshTTL: time.Hour})
}

func TestAuthMiddlewareRequiresTokenOnProtectedMethod(t *testing.T) {
	mw := AuthMiddleware(testJWT(t), nil, true)
	if _, err := mw(testHandler())(testMiddlewareContext("GetUser", ""), &pb.GetUserRequest{UserId: 7}); !apperr.IsCode(err, apperr.CodeUnauthenticated) {
		t.Fatalf("no token err = %v", err)
	}
	if _, err := mw(testHandler())(testMiddlewareContext("Login", ""), &pb.LoginRequest{}); err != nil {
		t.Fatalf("public Login must not require token: %v", err)
	}
}

func TestAuthMiddlewareAdminAndSelfChecks(t *testing.T) {
	mgr := testJWT(t)
	userToken, _, err := mgr.Generate(7, []string{"user"}, 3)
	if err != nil {
		t.Fatal(err)
	}
	adminToken, _, err := mgr.Generate(9, []string{"admin"}, 3)
	if err != nil {
		t.Fatal(err)
	}
	mw := AuthMiddleware(mgr, nil, true)
	// self
	if _, err := mw(testHandler())(testMiddlewareContext("GetUser", userToken), &pb.GetUserRequest{UserId: 7}); err != nil {
		t.Fatalf("self token: %v", err)
	}
	// mismatch
	if _, err := mw(testHandler())(testMiddlewareContext("GetUser", userToken), &pb.GetUserRequest{UserId: 8}); !apperr.IsCode(err, apperr.CodePermissionDenied) {
		t.Fatalf("mismatch err = %v", err)
	}
	// admin method
	if _, err := mw(testHandler())(testMiddlewareContext("ListUsers", userToken), &pb.ListUsersRequest{}); !apperr.IsCode(err, apperr.CodePermissionDenied) {
		t.Fatalf("user admin method err = %v", err)
	}
	if _, err := mw(testHandler())(testMiddlewareContext("ListUsers", adminToken), &pb.ListUsersRequest{}); err != nil {
		t.Fatalf("admin admin method: %v", err)
	}
}

func TestAuthMiddlewareRequiredFalseAllowsMissingToken(t *testing.T) {
	mw := AuthMiddleware(testJWT(t), nil, false)
	if _, err := mw(testHandler())(testMiddlewareContext("GetUser", ""), &pb.GetUserRequest{UserId: 7}); err != nil {
		t.Fatalf("required=false missing token: %v", err)
	}
}
