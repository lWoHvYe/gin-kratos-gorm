package order

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"google.golang.org/grpc"
)

func startRefundOpsRPCServer(t *testing.T, svc *Service) string {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	pb.RegisterRefundOpsServiceServer(server, svc)
	go func() { _ = server.Serve(lis) }()
	t.Cleanup(server.Stop)
	return lis.Addr().String()
}

func buildRefundOpsCLI(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), "refund-ops")
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/refund-ops")
	cmd.Dir = root
	cmd.Env = os.Environ()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build refund-ops: %v\n%s", err, out)
	}
	return bin
}

func TestRefundOpsCLIE2EQueueAndRelease(t *testing.T) {
	db := orderTestDB(t)
	svc := settlementService(db)
	svc.refundOpsTokens = &fakeRefundOpsTokenParser{claims: RefundOpsClaims{
		UserID: 77, Roles: []string{"ops"}, TokenID: "tok:e2e",
	}}
	svc.EnableRefundOpsCommand(&fakeRefundTaskClient{precheckStatus: "FAILED_PERMANENT"}, "secret", "")

	// Queue: a REVIEW_REQUIRED admission must be visible to the CLI.
	if _, err := db.Exec(`INSERT INTO order_refund_admissions
		(refund_id, order_no, group_no, amount_cent, result, state)
		VALUES ('R-QUEUE','ORD-QUEUE','G1',1000,'REVIEW_REQUIRED','PENDING_REMOTE')`); err != nil {
		t.Fatal(err)
	}

	// Release: ordinary after-sale (no app), task terminal, approved authorization.
	now := time.Now().UTC()
	authID := "AUTH-CLI-RELEASE"
	seedReleaseCommitment(t, db, "ORD-CLI", "G1", "R-CLI", 1000, commitmentReserved)
	seedRefundOpsReleaseAuthorization(t, db, authID, "OP-CLI-RELEASE", "R-CLI", "ORD-CLI", "", "MANUAL_ABANDON", refundOpsApproved, 1000, now.Add(-time.Hour), time.Time{})
	seedRefundOpsReleaseApproval(t, db, authID, "authorizer", 11, now.Add(-time.Hour))

	addr := startRefundOpsRPCServer(t, svc)
	bin := buildRefundOpsCLI(t)

	queue := exec.Command(bin, "-addr", addr, "-token", "ops-token", "-timeout", "10s", "queue", "-limit", "10")
	queueOut, err := queue.CombinedOutput()
	if err != nil {
		t.Fatalf("cli queue: %v\n%s", err, queueOut)
	}
	if !strings.Contains(string(queueOut), `"refund_id": "R-QUEUE"`) {
		t.Fatalf("cli queue output = %s", queueOut)
	}

	release := exec.Command(bin, "-addr", addr, "-token", "ops-token", "-timeout", "10s",
		"release", "-authorization-id", authID)
	releaseOut, err := release.CombinedOutput()
	if err != nil {
		t.Fatalf("cli release: %v\n%s", err, releaseOut)
	}
	if !strings.Contains(string(releaseOut), `"state": "EXECUTED"`) {
		t.Fatalf("cli release output = %s", releaseOut)
	}
	if state, used, version := refundOpsReleaseAuthState(t, db, authID); state != refundOpsExecuted || !used || version != 3 {
		t.Fatalf("authorization = %s used=%v v%d, want EXECUTED/used/v3", state, used, version)
	}
	if state, version := loadReleaseCommitment(t, db, "R-CLI"); state != commitmentReleased || version != 2 {
		t.Fatalf("commitment = %s v%d, want RELEASED v2", state, version)
	}
	if got := countRows(t, db, `SELECT COUNT(*) FROM refund_commitment_releases WHERE refund_id = 'R-CLI'`); got != 1 {
		t.Fatalf("release rows = %d, want 1", got)
	}
}
