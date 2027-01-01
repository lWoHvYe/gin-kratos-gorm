package identity

import (
	"context"
	"database/sql"
	"strings"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/auth"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	kratosmiddleware "github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/transport"
	"google.golang.org/grpc/metadata"
)

// AuthMiddleware validates the caller JWT for identity methods. Public
// register/login/refresh/logout remain unauthenticated by design; every other
// method requires a live ACTIVE user and token_version match.
func AuthMiddleware(jwt *auth.Manager, database *sql.DB, required bool) kratosmiddleware.Middleware {
	return func(handler kratosmiddleware.Handler) kratosmiddleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			method := operationMethod(ctx)
			if publicIdentityMethod(method) {
				return handler(ctx, req)
			}
			raw := incomingBearer(ctx)
			if raw == "" {
				if required {
					return nil, apperr.Unauthenticated("authentication is required")
				}
				return handler(ctx, req)
			}
			if jwt == nil {
				return nil, apperr.Unauthenticated("identity auth is not configured")
			}
			claims, err := jwt.ParseBearer(raw)
			if err != nil {
				return nil, err
			}
			if database != nil {
				var status string
				var version int64
				if err := database.QueryRowContext(ctx, `SELECT status, token_version FROM users WHERE id = ?`, claims.UserID).
					Scan(&status, &version); err != nil {
					if err == sql.ErrNoRows {
						return nil, apperr.Unauthenticated("account is not active")
					}
					return nil, apperr.Internal("load identity auth state", err)
				}
				if status != "ACTIVE" || version != claims.TokenVersion {
					return nil, apperr.Unauthenticated("account is not active")
				}
			}
			ctx = auth.WithClaims(ctx, claims)
			if adminIdentityMethod(method) && !auth.HasRole(ctx, "admin") {
				return nil, apperr.Forbidden("insufficient role")
			}
			if uid, ok := requestUserID(req); ok && claims.UserID != uint64(uid) && !auth.HasRole(ctx, "admin") {
				return nil, apperr.Forbidden("identity does not match")
			}
			return handler(ctx, req)
		}
	}
}

func operationMethod(ctx context.Context) string {
	if tr, ok := transport.FromServerContext(ctx); ok {
		op := tr.Operation()
		if i := strings.LastIndex(op, "/"); i >= 0 {
			return op[i+1:]
		}
		return op
	}
	return ""
}

func incomingBearer(ctx context.Context) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ""
	}
	for _, key := range []string{"authorization", "Authorization"} {
		if vals := md.Get(key); len(vals) > 0 {
			return strings.TrimSpace(vals[0])
		}
	}
	return ""
}

func publicIdentityMethod(method string) bool {
	switch method {
	case "Register", "Login", "Refresh", "Logout":
		return true
	default:
		return false
	}
}

func adminIdentityMethod(method string) bool {
	switch method {
	case "ListUsers", "SetUserStatus":
		return true
	default:
		return false
	}
}

func requestUserID(req any) (int64, bool) {
	switch v := req.(type) {
	case *pb.GetUserRequest:
		return v.GetUserId(), true
	case *pb.CreateAddressRequest:
		if v.GetAddress() != nil {
			return v.GetAddress().GetUserId(), true
		}
	case *pb.UpdateAddressRequest:
		if v.GetAddress() != nil {
			return v.GetAddress().GetUserId(), true
		}
	case *pb.DeleteAddressRequest:
		return v.GetUserId(), true
	case *pb.SetDefaultAddressRequest:
		return v.GetUserId(), true
	}
	return 0, false
}
