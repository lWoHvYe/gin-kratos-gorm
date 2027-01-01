package identity

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/auth"
	"gin-kratos-gorm/internal/platform/db"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"github.com/go-sql-driver/mysql"
)

type Service struct {
	pb.UnimplementedIdentityServiceServer
	db      *sql.DB
	jwt     *auth.Manager
	log     *slog.Logger
	limiter loginLimiter
}

func New(db *sql.DB, jwt *auth.Manager, logger *slog.Logger, limiter loginLimiter) *Service {
	if limiter == nil {
		limiter = noopLimiter{}
	}
	return &Service{db: db, jwt: jwt, log: logger, limiter: limiter}
}

func (s *Service) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.LoginReply, error) {
	username := strings.TrimSpace(req.GetUsername())
	if len(username) < 3 || len(username) > 64 {
		return nil, apperr.Invalid("username must be 3-64 characters")
	}
	hash, err := auth.HashPassword(req.GetPassword())
	if err != nil {
		return nil, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, apperr.Internal("begin register", err)
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.ExecContext(ctx, `INSERT INTO users (username, password_hash, nickname) VALUES (?, ?, ?)`, username, hash, req.GetNickname())
	if err != nil {
		var me *mysql.MySQLError
		if errors.As(err, &me) && me.Number == 1062 {
			return nil, apperr.Conflict("username already exists")
		}
		return nil, apperr.Internal("create user", err)
	}
	id, _ := res.LastInsertId()
	if _, err := tx.ExecContext(ctx, `INSERT INTO user_roles (user_id, role_id) VALUES (?, 2)`, id); err != nil {
		return nil, apperr.Internal("assign role", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, apperr.Internal("commit register", err)
	}
	return s.loginReply(ctx, id, username, req.GetNickname(), []string{"user"})
}

func (s *Service) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginReply, error) {
	username := strings.TrimSpace(req.GetUsername())
	allowed, err := s.limiter.Allow(ctx, username)
	if err != nil {
		// Fail open, but leave a trail: Redis being down must not block login.
		s.log.Warn("login rate limiter unavailable", "error", err)
	}
	if !allowed {
		return nil, apperr.RateLimited("too many login attempts; try again later")
	}
	var (
		id                             int64
		dbUser, nickname, hash, status string
	)
	err = s.db.QueryRowContext(ctx, `SELECT id, username, nickname, password_hash, status FROM users WHERE username = ?`, username).
		Scan(&id, &dbUser, &nickname, &hash, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.Unauthenticated("invalid username or password")
	}
	if err != nil {
		return nil, apperr.Internal("query user", err)
	}
	if status != "ACTIVE" {
		return nil, apperr.Forbidden("account disabled")
	}
	if !auth.CheckPassword(hash, req.GetPassword()) {
		return nil, apperr.Unauthenticated("invalid username or password")
	}
	roles, err := s.roles(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.loginReply(ctx, id, username, nickname, roles)
}

func (s *Service) Refresh(ctx context.Context, req *pb.RefreshRequest) (*pb.LoginReply, error) {
	raw := strings.TrimSpace(req.GetRefreshToken())
	if raw == "" {
		return nil, apperr.Unauthenticated("refresh token is required")
	}
	hash := auth.HashRefresh(raw)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, apperr.Internal("begin refresh", err)
	}
	defer func() { _ = tx.Rollback() }()
	var userID int64
	if err := tx.QueryRowContext(ctx, `SELECT user_id FROM refresh_tokens
		WHERE token_hash = ? AND revoked_at IS NULL AND expires_at > NOW(3)`, hash).Scan(&userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.Unauthenticated("invalid or expired refresh token")
		}
		return nil, apperr.Internal("query refresh token", err)
	}
	// Serialize with Logout and SetUserStatus; lock order is users -> refresh.
	var locked int64
	if err := tx.QueryRowContext(ctx, `SELECT id FROM users WHERE id = ? FOR UPDATE`, userID).Scan(&locked); err != nil {
		return nil, apperr.Unauthenticated("account is not active")
	}
	var still int64
	if err := tx.QueryRowContext(ctx, `SELECT user_id FROM refresh_tokens
		WHERE token_hash = ? AND revoked_at IS NULL AND expires_at > NOW(3)`, hash).Scan(&still); err != nil {
		return nil, apperr.Unauthenticated("invalid or expired refresh token")
	}
	res, err := tx.ExecContext(ctx, `UPDATE refresh_tokens SET revoked_at = NOW(3)
		WHERE token_hash = ? AND revoked_at IS NULL`, hash)
	if err != nil {
		return nil, apperr.Internal("rotate refresh token", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, apperr.Unauthenticated("refresh token already used")
	}
	var username, nickname string
	if err := tx.QueryRowContext(ctx, `SELECT username, nickname FROM users WHERE id = ? AND status = 'ACTIVE'`, userID).Scan(&username, &nickname); err != nil {
		return nil, apperr.Unauthenticated("account is not active")
	}
	roles, err := rolesTx(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	reply, err := s.loginReplyTx(ctx, tx, userID, username, nickname, roles)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, apperr.Internal("commit refresh", err)
	}
	return reply, nil
}

func (s *Service) Logout(ctx context.Context, req *pb.LogoutRequest) (*pb.Empty, error) {
	raw := strings.TrimSpace(req.GetRefreshToken())
	if raw == "" {
		return &pb.Empty{}, nil
	}
	hash := auth.HashRefresh(raw)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, apperr.Internal("begin logout", err)
	}
	defer func() { _ = tx.Rollback() }()
	var userID int64
	// Only a currently valid refresh token may terminate sessions; old,
	// revoked or expired tokens are a no-op (prevents logout bombs).
	if err := tx.QueryRowContext(ctx, `SELECT user_id FROM refresh_tokens
		WHERE token_hash = ? AND revoked_at IS NULL AND expires_at > NOW(3)`, hash).Scan(&userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return &pb.Empty{}, nil
		}
		return nil, apperr.Internal("load refresh token", err)
	}
	var locked int64
	if err := tx.QueryRowContext(ctx, `SELECT id FROM users WHERE id = ? FOR UPDATE`, userID).Scan(&locked); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return &pb.Empty{}, nil
		}
		return nil, apperr.Internal("lock logout user", err)
	}
	// Re-check after the user lock so a concurrent Refresh cannot insert a
	// token after we revoke. Logout wins: any post-lock live session is revoked.
	var still int64
	if err := tx.QueryRowContext(ctx, `SELECT user_id FROM refresh_tokens
		WHERE token_hash = ? AND revoked_at IS NULL AND expires_at > NOW(3)`, hash).Scan(&still); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return &pb.Empty{}, nil
		}
		return nil, apperr.Internal("recheck logout token", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE refresh_tokens SET revoked_at = NOW(3)
		WHERE user_id = ? AND revoked_at IS NULL`, userID); err != nil {
		return nil, apperr.Internal("revoke refresh tokens", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE users SET token_version = token_version + 1, updated_at = NOW(3) WHERE id = ?`, userID); err != nil {
		return nil, apperr.Internal("bump logout token version", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, apperr.Internal("commit logout", err)
	}
	return &pb.Empty{}, nil
}

func (s *Service) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
	var user pb.User
	var created sql.NullTime
	err := s.db.QueryRowContext(ctx, `SELECT id, username, nickname, phone, status, created_at, token_version FROM users WHERE id = ?`, req.GetUserId()).
		Scan(&user.Id, &user.Username, &user.Nickname, &user.Phone, &user.Status, &created, &user.TokenVersion)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.NotFound("user not found")
	}
	if err != nil {
		return nil, apperr.Internal("query user", err)
	}
	if created.Valid {
		user.CreatedAtUnix = created.Time.Unix()
	}
	roles, err := s.roles(ctx, user.Id)
	if err != nil {
		return nil, err
	}
	user.Roles = roles
	return &user, nil
}

func lockUserAddresses(ctx context.Context, tx *sql.Tx, userID int64) error {
	var id int64
	if err := tx.QueryRowContext(ctx, `SELECT id FROM users WHERE id = ? FOR UPDATE`, userID).Scan(&id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperr.NotFound("user not found")
		}
		return apperr.Internal("lock user", err)
	}
	return nil
}

func (s *Service) CreateAddress(ctx context.Context, req *pb.CreateAddressRequest) (*pb.Address, error) {
	a := req.GetAddress()
	if a == nil || a.GetUserId() <= 0 {
		return nil, apperr.Invalid("address and user_id are required")
	}
	if strings.TrimSpace(a.GetReceiver()) == "" || strings.TrimSpace(a.GetDetail()) == "" {
		return nil, apperr.Invalid("receiver and detail are required")
	}
	err := db.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		if err := lockUserAddresses(ctx, tx, a.GetUserId()); err != nil {
			return err
		}
		if a.GetIsDefault() {
			if _, err := tx.ExecContext(ctx, `UPDATE user_addresses SET is_default = 0, version = version + 1 WHERE user_id = ?`, a.GetUserId()); err != nil {
				return apperr.Internal("clear default address", err)
			}
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO user_addresses (user_id, receiver, phone, province, city, district, detail, is_default)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, a.GetUserId(), a.GetReceiver(), a.GetPhone(), a.GetProvince(), a.GetCity(), a.GetDistrict(), a.GetDetail(), a.GetIsDefault())
		if err != nil {
			return apperr.Internal("create address", err)
		}
		a.Id, _ = res.LastInsertId()
		return nil
	})
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) UpdateAddress(ctx context.Context, req *pb.UpdateAddressRequest) (*pb.Address, error) {
	a := req.GetAddress()
	if a == nil || a.GetId() <= 0 || a.GetUserId() <= 0 {
		return nil, apperr.Invalid("address id and user_id are required")
	}
	if strings.TrimSpace(a.GetReceiver()) == "" || strings.TrimSpace(a.GetDetail()) == "" {
		return nil, apperr.Invalid("receiver and detail are required")
	}
	err := db.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		if err := lockUserAddresses(ctx, tx, a.GetUserId()); err != nil {
			return err
		}
		var exists int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM user_addresses WHERE id = ? AND user_id = ?`,
			a.GetId(), a.GetUserId()).Scan(&exists); err != nil {
			return apperr.Internal("lock address", err)
		}
		if exists == 0 {
			return apperr.NotFound("address not found")
		}
		if a.GetIsDefault() {
			if _, err := tx.ExecContext(ctx, `UPDATE user_addresses SET is_default = 0, version = version + 1 WHERE user_id = ?`, a.GetUserId()); err != nil {
				return apperr.Internal("clear default address", err)
			}
		}
		_, err := tx.ExecContext(ctx, `UPDATE user_addresses
			SET receiver = ?, phone = ?, province = ?, city = ?, district = ?, detail = ?, is_default = ?, version = version + 1
			WHERE id = ? AND user_id = ?`,
			a.GetReceiver(), a.GetPhone(), a.GetProvince(), a.GetCity(), a.GetDistrict(), a.GetDetail(), a.GetIsDefault(), a.GetId(), a.GetUserId())
		if err != nil {
			return apperr.Internal("update address", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) DeleteAddress(ctx context.Context, req *pb.DeleteAddressRequest) (*pb.Empty, error) {
	if req.GetUserId() <= 0 || req.GetAddressId() <= 0 {
		return nil, apperr.Invalid("user_id and address_id are required")
	}
	err := db.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		if err := lockUserAddresses(ctx, tx, req.GetUserId()); err != nil {
			return err
		}
		var wasDefault int
		if err := tx.QueryRowContext(ctx, `SELECT is_default FROM user_addresses WHERE id = ? AND user_id = ?`, req.GetAddressId(), req.GetUserId()).Scan(&wasDefault); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperr.NotFound("address not found")
			}
			return apperr.Internal("load address", err)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM user_addresses WHERE id = ? AND user_id = ?`, req.GetAddressId(), req.GetUserId()); err != nil {
			return apperr.Internal("delete address", err)
		}
		if wasDefault == 1 {
			if _, err := tx.ExecContext(ctx, `UPDATE user_addresses SET is_default = 1, version = version + 1
				WHERE user_id = ? ORDER BY id LIMIT 1`, req.GetUserId()); err != nil {
				return apperr.Internal("promote default address", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &pb.Empty{}, nil
}

func (s *Service) SetDefaultAddress(ctx context.Context, req *pb.SetDefaultAddressRequest) (*pb.Empty, error) {
	if req.GetUserId() <= 0 || req.GetAddressId() <= 0 {
		return nil, apperr.Invalid("user_id and address_id are required")
	}
	err := db.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		if err := lockUserAddresses(ctx, tx, req.GetUserId()); err != nil {
			return err
		}
		var exists int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM user_addresses WHERE id = ? AND user_id = ?`, req.GetAddressId(), req.GetUserId()).Scan(&exists); err != nil {
			return apperr.Internal("query address", err)
		}
		if exists == 0 {
			return apperr.NotFound("address not found")
		}
		if _, err := tx.ExecContext(ctx, `UPDATE user_addresses SET is_default = 0, version = version + 1 WHERE user_id = ?`, req.GetUserId()); err != nil {
			return apperr.Internal("clear default address", err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE user_addresses SET is_default = 1, version = version + 1 WHERE id = ? AND user_id = ?`, req.GetAddressId(), req.GetUserId()); err != nil {
			return apperr.Internal("set default address", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &pb.Empty{}, nil
}

func (s *Service) ListAddresses(ctx context.Context, req *pb.GetUserRequest) (*pb.AddressList, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, user_id, receiver, phone, province, city, district, detail, is_default
		FROM user_addresses WHERE user_id = ? ORDER BY is_default DESC, id DESC`, req.GetUserId())
	if err != nil {
		return nil, apperr.Internal("list addresses", err)
	}
	defer func() { _ = rows.Close() }()
	reply := &pb.AddressList{}
	for rows.Next() {
		var a pb.Address
		if err := rows.Scan(&a.Id, &a.UserId, &a.Receiver, &a.Phone, &a.Province, &a.City, &a.District, &a.Detail, &a.IsDefault); err != nil {
			return nil, apperr.Internal("scan address", err)
		}
		reply.Addresses = append(reply.Addresses, &a)
	}
	return reply, rows.Err()
}

func (s *Service) roles(ctx context.Context, userID int64) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT r.code FROM roles r JOIN user_roles ur ON ur.role_id = r.id WHERE ur.user_id = ?`, userID)
	if err != nil {
		return nil, apperr.Internal("query roles", err)
	}
	defer func() { _ = rows.Close() }()
	var roles []string
	for rows.Next() {
		var r string
		if err := rows.Scan(&r); err != nil {
			return nil, apperr.Internal("scan role", err)
		}
		roles = append(roles, r)
	}
	return roles, rows.Err()
}

func (s *Service) loginReply(ctx context.Context, id int64, username, nickname string, roles []string) (*pb.LoginReply, error) {
	s.limiter.Reset(ctx, username)
	var tokenVersion int64
	_ = s.db.QueryRowContext(ctx, `SELECT token_version FROM users WHERE id = ?`, id).Scan(&tokenVersion)
	access, refresh, err := s.jwt.Generate(uint64(id), roles, tokenVersion)
	if err != nil {
		return nil, err
	}
	hash := auth.HashRefresh(refresh)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES (?, ?, ?)`, id, hash, time.Now().Add(s.jwt.RefreshTTL())); err != nil {
		return nil, apperr.Internal("store refresh token", err)
	}
	return &pb.LoginReply{
		AccessToken: access, RefreshToken: refresh,
		User: &pb.User{Id: id, Username: username, Nickname: nickname, Roles: roles},
	}, nil
}

var _ = fmt.Sprintf

func (s *Service) loginReplyTx(ctx context.Context, tx *sql.Tx, id int64, username, nickname string, roles []string) (*pb.LoginReply, error) {
	s.limiter.Reset(ctx, username)
	var tokenVersion int64
	if err := tx.QueryRowContext(ctx, `SELECT token_version FROM users WHERE id = ?`, id).Scan(&tokenVersion); err != nil {
		return nil, apperr.Internal("load token version", err)
	}
	access, refresh, err := s.jwt.Generate(uint64(id), roles, tokenVersion)
	if err != nil {
		return nil, err
	}
	hash := auth.HashRefresh(refresh)
	if _, err := tx.ExecContext(ctx, `INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES (?, ?, ?)`, id, hash, time.Now().Add(s.jwt.RefreshTTL())); err != nil {
		return nil, apperr.Internal("store refresh token", err)
	}
	return &pb.LoginReply{AccessToken: access, RefreshToken: refresh,
		User: &pb.User{Id: id, Username: username, Nickname: nickname, Roles: roles}}, nil
}

func rolesTx(ctx context.Context, tx *sql.Tx, userID int64) ([]string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT r.code FROM roles r JOIN user_roles ur ON ur.role_id = r.id WHERE ur.user_id = ?`, userID)
	if err != nil {
		return nil, apperr.Internal("query roles", err)
	}
	defer func() { _ = rows.Close() }()
	var roles []string
	for rows.Next() {
		var r string
		if err := rows.Scan(&r); err != nil {
			return nil, apperr.Internal("scan role", err)
		}
		roles = append(roles, r)
	}
	return roles, rows.Err()
}
