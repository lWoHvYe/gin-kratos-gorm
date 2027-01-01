package identity

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	"gin-kratos-gorm/internal/platform/auth"
	"gin-kratos-gorm/internal/platform/config"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	mysqldriver "github.com/go-sql-driver/mysql"
)

func identityTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("set TEST_MYSQL_DSN to run identity integration tests")
	}
	cfg, err := mysqldriver.ParseDSN(dsn)
	if err != nil {
		t.Fatalf("parse TEST_MYSQL_DSN: %v", err)
	}
	if cfg.DBName == "" {
		t.Fatal("TEST_MYSQL_DSN must name a database")
	}
	cfg.MultiStatements = true
	adminCfg := *cfg
	adminCfg.DBName = ""
	admin, err := sql.Open("mysql", adminCfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec("DROP DATABASE IF EXISTS `" + cfg.DBName + "`"); err != nil {
		t.Fatalf("drop test database: %v", err)
	}
	if _, err := admin.Exec("CREATE DATABASE `" + cfg.DBName + "` CHARACTER SET utf8mb4"); err != nil {
		t.Fatalf("create test database: %v", err)
	}
	_ = admin.Close()
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(8)
	t.Cleanup(func() { _ = db.Close() })
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "migrations", "identity", "*.sql"))
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(files)
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		if _, err := db.Exec(string(raw)); err != nil {
			t.Fatalf("apply %s: %v", file, err)
		}
	}
	return db
}

func identityService(t *testing.T, db *sql.DB) *Service {
	t.Helper()
	mgr := auth.NewManager(&config.Config{JWTSecret: "identity-test-secret-32-characters", JWTIssuer: "test", AccessTTL: time.Minute, RefreshTTL: time.Hour})
	return New(db, mgr, nil, nil)
}

func TestRefreshRotationAndLogoutAll(t *testing.T) {
	db := identityTestDB(t)
	svc := identityService(t, db)
	ctx := context.Background()
	first, err := svc.Register(ctx, &pb.RegisterRequest{Username: "logout-user", Password: "password123", Nickname: "u"})
	if err != nil {
		t.Fatal(err)
	}
	rotated, err := svc.Refresh(ctx, &pb.RefreshRequest{RefreshToken: first.GetRefreshToken()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Refresh(ctx, &pb.RefreshRequest{RefreshToken: first.GetRefreshToken()}); err == nil {
		t.Fatal("old refresh token must not be reusable")
	}
	if _, err := svc.Logout(ctx, &pb.LogoutRequest{RefreshToken: rotated.GetRefreshToken()}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Refresh(ctx, &pb.RefreshRequest{RefreshToken: rotated.GetRefreshToken()}); err == nil {
		t.Fatal("refresh after logout must fail")
	}
}

func TestOldRefreshLogoutDoesNotKillNewSession(t *testing.T) {
	db := identityTestDB(t)
	svc := identityService(t, db)
	ctx := context.Background()
	first, err := svc.Register(ctx, &pb.RegisterRequest{Username: "logout-bomb", Password: "password123", Nickname: "u"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Logout(ctx, &pb.LogoutRequest{RefreshToken: first.GetRefreshToken()}); err != nil {
		t.Fatal(err)
	}
	second, err := svc.Login(ctx, &pb.LoginRequest{Username: "logout-bomb", Password: "password123"})
	if err != nil {
		t.Fatal(err)
	}
	// Replaying the already-revoked old token must be a no-op, not kill the
	// newly issued session.
	if _, err := svc.Logout(ctx, &pb.LogoutRequest{RefreshToken: first.GetRefreshToken()}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Refresh(ctx, &pb.RefreshRequest{RefreshToken: second.GetRefreshToken()}); err != nil {
		t.Fatalf("old revoked token killed new session: %v", err)
	}
}

func TestLastAdminConcurrentDisableKeepsOne(t *testing.T) {
	db := identityTestDB(t)
	svc := identityService(t, db)
	ctx := context.Background()
	hash, err := auth.HashPassword("password123")
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]int64, 0, 2)
	for i, name := range []string{"admin-a", "admin-b"} {
		res, err := db.Exec(`INSERT INTO users (username,password_hash,nickname,status) VALUES (?,?,?, 'ACTIVE')`, name, hash, name)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := res.LastInsertId()
		if _, err := db.Exec(`INSERT INTO user_roles (user_id, role_id) VALUES (?, 1)`, id); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
		_ = i
	}
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, id := range ids {
		wg.Add(1)
		go func(id int64) {
			defer wg.Done()
			_, err := svc.SetUserStatus(ctx, &pb.SetUserStatusRequest{UserId: id, Status: "DISABLED"})
			errs <- err
		}(id)
	}
	wg.Wait()
	close(errs)
	var ok, conflicts int
	for err := range errs {
		if err == nil {
			ok++
		} else {
			conflicts++
		}
	}
	var active int
	if err := db.QueryRow(`SELECT COUNT(*) FROM users u JOIN user_roles ur ON ur.user_id=u.id WHERE ur.role_id=1 AND u.status='ACTIVE'`).Scan(&active); err != nil {
		t.Fatal(err)
	}
	if active != 1 || ok != 1 || conflicts != 1 {
		t.Fatalf("active=%d ok=%d conflicts=%d, want 1/1/1 (errs=%v)", active, ok, conflicts, fmt.Sprint(errs))
	}
}

func TestLogoutOneSessionRevokesAllAndBumpsVersion(t *testing.T) {
	db := identityTestDB(t)
	svc := identityService(t, db)
	ctx := context.Background()
	first, err := svc.Register(ctx, &pb.RegisterRequest{Username: "logout-two", Password: "password123", Nickname: "u"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.Login(ctx, &pb.LoginRequest{Username: "logout-two", Password: "password123"})
	if err != nil {
		t.Fatal(err)
	}
	var before int64
	if err := db.QueryRow(`SELECT token_version FROM users WHERE username='logout-two'`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Logout(ctx, &pb.LogoutRequest{RefreshToken: first.GetRefreshToken()}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Refresh(ctx, &pb.RefreshRequest{RefreshToken: second.GetRefreshToken()}); err == nil {
		t.Fatal("logout must revoke the other session")
	}
	var after int64
	if err := db.QueryRow(`SELECT token_version FROM users WHERE username='logout-two'`).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if after != before+1 {
		t.Fatalf("token_version = %d, want %d", after, before+1)
	}
}

func TestExpiredRefreshLogoutIsNoop(t *testing.T) {
	db := identityTestDB(t)
	svc := identityService(t, db)
	ctx := context.Background()
	reply, err := svc.Register(ctx, &pb.RegisterRequest{Username: "expired-logout", Password: "password123", Nickname: "u"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE refresh_tokens SET expires_at = DATE_SUB(NOW(3), INTERVAL 1 MINUTE) WHERE user_id=(SELECT id FROM users WHERE username='expired-logout')`); err != nil {
		t.Fatal(err)
	}
	var before int64
	if err := db.QueryRow(`SELECT token_version FROM users WHERE username='expired-logout'`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Logout(ctx, &pb.LogoutRequest{RefreshToken: reply.GetRefreshToken()}); err != nil {
		t.Fatal(err)
	}
	var after int64
	if err := db.QueryRow(`SELECT token_version FROM users WHERE username='expired-logout'`).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Fatalf("expired token bumped version: %d -> %d", before, after)
	}
}

func TestRefreshLogoutConcurrentNoSessionSurvives(t *testing.T) {
	db := identityTestDB(t)
	svc := identityService(t, db)
	ctx := context.Background()
	first, err := svc.Register(ctx, &pb.RegisterRequest{Username: "race-session", Password: "password123", Nickname: "u"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.Login(ctx, &pb.LoginRequest{Username: "race-session", Password: "password123"})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	wg.Add(2)
	rotatedCh := make(chan *pb.LoginReply, 1)
	go func() {
		defer wg.Done()
		rotated, err := svc.Refresh(ctx, &pb.RefreshRequest{RefreshToken: second.GetRefreshToken()})
		if err == nil {
			rotatedCh <- rotated
		}
		close(rotatedCh)
	}()
	go func() {
		defer wg.Done()
		if _, err := svc.Logout(ctx, &pb.LogoutRequest{RefreshToken: first.GetRefreshToken()}); err != nil {
			t.Errorf("logout: %v", err)
		}
	}()
	wg.Wait()
	for name, token := range map[string]string{"first": first.GetRefreshToken(), "second": second.GetRefreshToken()} {
		if _, err := svc.Refresh(ctx, &pb.RefreshRequest{RefreshToken: token}); err == nil {
			t.Fatalf("%s refresh survived concurrent logout", name)
		}
	}
	if rotated, ok := <-rotatedCh; ok && rotated.GetRefreshToken() != "" {
		if _, err := svc.Refresh(ctx, &pb.RefreshRequest{RefreshToken: rotated.GetRefreshToken()}); err == nil {
			t.Fatal("rotated refresh token survived concurrent logout")
		}
	}
}

func TestAuthMiddlewareRejectsStaleTokenVersion(t *testing.T) {
	db := identityTestDB(t)
	svc := identityService(t, db)
	ctx := context.Background()
	reply, err := svc.Register(ctx, &pb.RegisterRequest{Username: "stale-token", Password: "password123", Nickname: "u"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE users SET token_version = token_version + 1 WHERE id = ?`, reply.GetUser().GetId()); err != nil {
		t.Fatal(err)
	}
	mw := AuthMiddleware(svc.jwt, db, true)
	call := testMiddlewareContext("GetUser", reply.GetAccessToken())
	if _, err := mw(testHandler())(call, &pb.GetUserRequest{UserId: reply.GetUser().GetId()}); !apperr.IsCode(err, apperr.CodeUnauthenticated) {
		t.Fatalf("stale token err = %v, want UNAUTHENTICATED", err)
	}
}
