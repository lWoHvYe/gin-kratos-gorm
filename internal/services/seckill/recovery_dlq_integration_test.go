package seckill

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/mq"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"github.com/nats-io/nats.go"
)

// ---------------------------------------------------------------------------
// Recovery test harness: real MySQL + Redis + JetStream. The recovery slice
// only needs MySQL/Redis/JetStream; Order/Payment/Inventory clients stay nil so
// any unexpected downstream write would panic the handler.
// ---------------------------------------------------------------------------

type recoveryLogBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (b *recoveryLogBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.Write(p)
}

func (b *recoveryLogBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.String()
}

type recoveryTestHarness struct {
	env    *reconcileTestEnv
	svc    *Service
	client *mq.Client
	logs   *recoveryLogBuffer
	logger *slog.Logger
}

func newRecoveryTestHarness(t *testing.T) *recoveryTestHarness {
	t.Helper()
	for _, name := range []string{"TEST_MYSQL_DSN", "TEST_REDIS_ADDR", "TEST_NATS_URL"} {
		if os.Getenv(name) != "" {
			continue
		}
		if os.Getenv("TEST_REQUIRE_INTEGRATION") == "1" {
			t.Fatalf("%s is required when TEST_REQUIRE_INTEGRATION=1", name)
		}
		t.Skip("set TEST_MYSQL_DSN, TEST_REDIS_ADDR and TEST_NATS_URL to run seckill recovery integration tests")
	}
	env := newReconcileEnv(t)
	client, err := mq.Connect(os.Getenv("TEST_NATS_URL"))
	if err != nil {
		t.Fatalf("connect nats: %v", err)
	}
	t.Cleanup(client.Close)
	if err := EnsureStream(client); err != nil {
		t.Fatalf("ensure seckill stream: %v", err)
	}
	logs := &recoveryLogBuffer{}
	logger := slog.New(slog.NewTextHandler(logs, nil))
	svc := New(env.db, nil, nil, nil, client, env.redis, logger, "seckill-recovery-test-secret")
	return &recoveryTestHarness{env: env, svc: svc, client: client, logs: logs, logger: logger}
}

func recoveryTokenHash(label string) string {
	sum := sha256.Sum256([]byte(label))
	return hex.EncodeToString(sum[:])
}

type recoveryQualificationState struct {
	Status      string
	OrderNo     string
	PaymentNo   string
	Version     int64
	PublishedAt sql.NullTime
	UpdatedAt   time.Time
}

func readRecoveryQualification(t *testing.T, env *reconcileTestEnv, tokenHash string) recoveryQualificationState {
	t.Helper()
	var s recoveryQualificationState
	if err := env.db.QueryRow(`SELECT status, order_no, payment_no, version, published_at, updated_at
		FROM seckill_qualifications WHERE token_hash=?`, tokenHash).
		Scan(&s.Status, &s.OrderNo, &s.PaymentNo, &s.Version, &s.PublishedAt, &s.UpdatedAt); err != nil {
		t.Fatalf("read qualification %s: %v", tokenHash, err)
	}
	return s
}

func seedRecoveryQualification(t *testing.T, env *reconcileTestEnv, activityID, userID int64, tokenHash, status, orderNo, paymentNo string, version int64) {
	t.Helper()
	// updated_at is deliberately old so no-op assertions can prove it was not touched.
	updatedAt := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := env.db.Exec(`INSERT INTO seckill_qualifications
		(activity_id, user_id, token_hash, status, order_no, payment_no, expires_at, published_at, version, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, DATE_ADD(NOW(3), INTERVAL 1 HOUR), NULL, ?, ?)`,
		activityID, userID, tokenHash, status, orderNo, paymentNo, version, updatedAt); err != nil {
		t.Fatalf("seed qualification %s (%s): %v", tokenHash, status, err)
	}
}

func assertRecoveryQualificationUnchanged(t *testing.T, before, after recoveryQualificationState) {
	t.Helper()
	if after.Status != before.Status || after.OrderNo != before.OrderNo || after.PaymentNo != before.PaymentNo ||
		after.Version != before.Version || after.PublishedAt.Valid != before.PublishedAt.Valid ||
		!after.UpdatedAt.Equal(before.UpdatedAt) {
		t.Fatalf("qualification changed: before=%+v after=%+v", before, after)
	}
}

func seedRecoveryDLQRecord(t *testing.T, client *mq.Client, activityID int64, cmd orderCommand) {
	t.Helper()
	payload, err := json.Marshal(map[string]any{
		"command": cmd, "error": "seeded recovery DLQ record", "failed_at": time.Now().Unix(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Publish(context.Background(), fmt.Sprintf("seckill.order.dlq.%d", activityID), payload); err != nil {
		t.Fatalf("seed DLQ record: %v", err)
	}
}

type recoveryPublishedCommand struct {
	Command   orderCommand
	MessageID string
	Seq       uint64
}

func recoveryPublishedCommands(t *testing.T, client *mq.Client, activityID int64) []recoveryPublishedCommand {
	t.Helper()
	info, err := client.JS.StreamInfo(seckillStream)
	if err != nil {
		t.Fatalf("stream info: %v", err)
	}
	subject := fmt.Sprintf("seckill.order.requested.%d", activityID)
	var out []recoveryPublishedCommand
	for seq := info.State.FirstSeq; seq <= info.State.LastSeq; seq++ {
		msg, err := client.JS.GetMsg(seckillStream, seq)
		if err != nil || msg == nil || msg.Subject != subject {
			continue
		}
		var cmd orderCommand
		if err := json.Unmarshal(msg.Data, &cmd); err != nil {
			t.Fatalf("decode published command seq %d: %v", seq, err)
		}
		out = append(out, recoveryPublishedCommand{
			Command: cmd, MessageID: msg.Header.Get("Nats-Msg-Id"), Seq: seq,
		})
	}
	return out
}

func recoveryDLQCommands(t *testing.T, client *mq.Client, activityID int64) []orderCommand {
	t.Helper()
	info, err := client.JS.StreamInfo(seckillStream)
	if err != nil {
		t.Fatalf("stream info: %v", err)
	}
	subject := fmt.Sprintf("seckill.order.dlq.%d", activityID)
	var out []orderCommand
	for seq := info.State.FirstSeq; seq <= info.State.LastSeq; seq++ {
		msg, err := client.JS.GetMsg(seckillStream, seq)
		if err != nil || msg == nil || msg.Subject != subject {
			continue
		}
		var envelope struct {
			Command orderCommand `json:"command"`
		}
		if err := json.Unmarshal(msg.Data, &envelope); err != nil {
			t.Fatalf("decode DLQ record seq %d: %v", seq, err)
		}
		out = append(out, envelope.Command)
	}
	return out
}

func recoveryTestCommand(activityID, userID int64, tokenHash string) orderCommand {
	return orderCommand{
		ActivityID: activityID, UserID: userID, SKU: 1, PriceCent: 100, Quantity: 1,
		TokenHash: tokenHash, ExpiresAtUnix: time.Now().Add(time.Hour).Unix(),
	}
}

// ---------------------------------------------------------------------------
// T026: DLQ replay against real JetStream + MySQL.
// ---------------------------------------------------------------------------

// FAILED must move to ORDERING (never ISSUED) before the fresh command is
// published, and the DLQ record is deleted only after the publish succeeds.
func TestRecoveryDLQFailedMovesToOrderingAndPublishesFresh(t *testing.T) {
	h := newRecoveryTestHarness(t)
	activityID := h.env.newID()
	tokenHash := recoveryTokenHash(fmt.Sprintf("recovery-dlq-failed-%d", activityID))
	seedRecoveryQualification(t, h.env, activityID, 7, tokenHash, "FAILED", "", "", 3)
	before := readRecoveryQualification(t, h.env, tokenHash)
	cmd := recoveryTestCommand(activityID, 7, tokenHash)
	seedRecoveryDLQRecord(t, h.client, activityID, cmd)

	reply, err := h.svc.ReplayDLQ(context.Background(), &pb.ReplaySeckillDLQRequest{ActivityId: activityID, Limit: 100})
	if err != nil {
		t.Fatalf("ReplayDLQ: %v", err)
	}
	if reply.GetReplayed() != 1 || reply.GetSkipped() != 0 || reply.GetErrors() != "" {
		t.Fatalf("reply = replayed:%d skipped:%d errors:%q, want replayed:1 skipped:0 errors:\"\"",
			reply.GetReplayed(), reply.GetSkipped(), reply.GetErrors())
	}
	after := readRecoveryQualification(t, h.env, tokenHash)
	if after.Status != "ORDERING" {
		t.Fatalf("qualification status = %q, want ORDERING (never ISSUED)", after.Status)
	}
	if after.Version != before.Version+1 {
		t.Fatalf("qualification version = %d, want %d", after.Version, before.Version+1)
	}
	if after.OrderNo != "" {
		t.Fatalf("qualification order_no = %q, want empty", after.OrderNo)
	}
	published := recoveryPublishedCommands(t, h.client, activityID)
	if len(published) != 1 {
		t.Fatalf("published %d commands, want 1", len(published))
	}
	if published[0].Command.TokenHash != tokenHash || published[0].Command.ActivityID != activityID || published[0].Command.UserID != 7 {
		t.Fatalf("published command = %+v, want original token/activity/user", published[0].Command)
	}
	if published[0].MessageID != "" {
		t.Fatalf("replayed publish Nats-Msg-Id = %q, want empty", published[0].MessageID)
	}
	if dlq := recoveryDLQCommands(t, h.client, activityID); len(dlq) != 0 {
		t.Fatalf("DLQ records after successful replay = %d, want 0", len(dlq))
	}
}

// ORDERING must stay ORDERING; the replay publishes a fresh request even when
// an admission message with Nats-Msg-Id=tokenHash is in the dedupe window.
func TestRecoveryDLQOrderingStaysAndIsNotDedupedByAdmissionID(t *testing.T) {
	h := newRecoveryTestHarness(t)
	activityID := h.env.newID()
	tokenHash := recoveryTokenHash(fmt.Sprintf("recovery-dlq-ordering-%d", activityID))
	seedRecoveryQualification(t, h.env, activityID, 7, tokenHash, "ORDERING", "ORD-EXISTING", "", 5)
	before := readRecoveryQualification(t, h.env, tokenHash)
	cmd := recoveryTestCommand(activityID, 7, tokenHash)
	seedRecoveryDLQRecord(t, h.client, activityID, cmd)

	payload, err := json.Marshal(cmd)
	if err != nil {
		t.Fatal(err)
	}
	original := nats.NewMsg(fmt.Sprintf("seckill.order.requested.%d", activityID))
	original.Data = payload
	original.Header.Set("Nats-Msg-Id", tokenHash)
	if _, err := h.client.JS.PublishMsg(original); err != nil {
		t.Fatalf("publish original admission command: %v", err)
	}

	reply, err := h.svc.ReplayDLQ(context.Background(), &pb.ReplaySeckillDLQRequest{ActivityId: activityID, Limit: 100})
	if err != nil {
		t.Fatalf("ReplayDLQ: %v", err)
	}
	if reply.GetReplayed() != 1 || reply.GetSkipped() != 0 || reply.GetErrors() != "" {
		t.Fatalf("reply = replayed:%d skipped:%d errors:%q, want replayed:1 skipped:0 errors:\"\"",
			reply.GetReplayed(), reply.GetSkipped(), reply.GetErrors())
	}
	after := readRecoveryQualification(t, h.env, tokenHash)
	if after.Status != "ORDERING" {
		t.Fatalf("qualification status = %q, want ORDERING", after.Status)
	}
	if after.Version != before.Version || after.OrderNo != before.OrderNo || after.PaymentNo != before.PaymentNo ||
		after.PublishedAt.Valid != before.PublishedAt.Valid || !after.UpdatedAt.Equal(before.UpdatedAt) {
		t.Fatalf("ORDERING replay rewrote the qualification: before=%+v after=%+v", before, after)
	}
	published := recoveryPublishedCommands(t, h.client, activityID)
	if len(published) != 2 {
		t.Fatalf("published %d requested commands after replay, want 2 (original + fresh replay)", len(published))
	}
	var originalSeen, replaySeen bool
	for _, p := range published {
		if p.MessageID == tokenHash {
			originalSeen = true
			continue
		}
		if p.MessageID != "" {
			t.Fatalf("replayed publish Nats-Msg-Id = %q, want empty", p.MessageID)
		}
		if p.Command.TokenHash != tokenHash {
			t.Fatalf("replayed command token_hash = %q, want %q", p.Command.TokenHash, tokenHash)
		}
		replaySeen = true
	}
	if !originalSeen || !replaySeen {
		t.Fatalf("published = %+v, want both the original admission message and a fresh replayed request", published)
	}
	if dlq := recoveryDLQCommands(t, h.client, activityID); len(dlq) != 0 {
		t.Fatalf("DLQ records after successful replay = %d, want 0", len(dlq))
	}
}

// A legacy ISSUED row plus a DLQ record is audit-only: skip with zero publish,
// zero state/version change and the DLQ record retained.
func TestRecoveryDLQLegacyIssuedIsSkipped(t *testing.T) {
	h := newRecoveryTestHarness(t)
	activityID := h.env.newID()
	tokenHash := recoveryTokenHash(fmt.Sprintf("recovery-dlq-issued-%d", activityID))
	seedRecoveryQualification(t, h.env, activityID, 7, tokenHash, "ISSUED", "", "", 9)
	before := readRecoveryQualification(t, h.env, tokenHash)
	cmd := recoveryTestCommand(activityID, 7, tokenHash)
	seedRecoveryDLQRecord(t, h.client, activityID, cmd)

	reply, err := h.svc.ReplayDLQ(context.Background(), &pb.ReplaySeckillDLQRequest{ActivityId: activityID, Limit: 100})
	if err != nil {
		t.Fatalf("ReplayDLQ: %v", err)
	}
	if reply.GetReplayed() != 0 || reply.GetSkipped() != 1 || reply.GetErrors() != "" {
		t.Fatalf("reply = replayed:%d skipped:%d errors:%q, want replayed:0 skipped:1 errors:\"\"",
			reply.GetReplayed(), reply.GetSkipped(), reply.GetErrors())
	}
	after := readRecoveryQualification(t, h.env, tokenHash)
	assertRecoveryQualificationUnchanged(t, before, after)
	if published := recoveryPublishedCommands(t, h.client, activityID); len(published) != 0 {
		t.Fatalf("published %d commands for a legacy ISSUED qualification, want 0", len(published))
	}
	if dlq := recoveryDLQCommands(t, h.client, activityID); len(dlq) != 1 || dlq[0].TokenHash != tokenHash {
		t.Fatalf("DLQ records = %+v, want the original record retained", dlq)
	}
}

// Every other non-replayable status (terminal, EXPIRING and unknown) is skipped
// with zero publish and zero state/version change, retaining the DLQ record.
func TestRecoveryDLQSkipsOtherStatuses(t *testing.T) {
	h := newRecoveryTestHarness(t)
	for i, status := range []string{"ORDERED", "CANCELLED", "EXPIRED", "EXPIRING", "ARCHIVED"} {
		activityID := h.env.newID()
		userID := int64(7 + i)
		tokenHash := recoveryTokenHash(fmt.Sprintf("recovery-dlq-skip-%s-%d", status, activityID))
		orderNo := fmt.Sprintf("ORD-DLQ-SKIP-%d", activityID)
		seedRecoveryQualification(t, h.env, activityID, userID, tokenHash, status, orderNo, "PAY-OLD", 6)
		before := readRecoveryQualification(t, h.env, tokenHash)
		cmd := recoveryTestCommand(activityID, userID, tokenHash)
		seedRecoveryDLQRecord(t, h.client, activityID, cmd)

		reply, err := h.svc.ReplayDLQ(context.Background(), &pb.ReplaySeckillDLQRequest{ActivityId: activityID, Limit: 100})
		if err != nil {
			t.Fatalf("ReplayDLQ(%s): %v", status, err)
		}
		if reply.GetReplayed() != 0 || reply.GetSkipped() != 1 || reply.GetErrors() != "" {
			t.Fatalf("status %s reply = replayed:%d skipped:%d errors:%q, want replayed:0 skipped:1 errors:\"\"",
				status, reply.GetReplayed(), reply.GetSkipped(), reply.GetErrors())
		}
		after := readRecoveryQualification(t, h.env, tokenHash)
		assertRecoveryQualificationUnchanged(t, before, after)
		if published := recoveryPublishedCommands(t, h.client, activityID); len(published) != 0 {
			t.Fatalf("status %s published %d commands, want 0", status, len(published))
		}
		if dlq := recoveryDLQCommands(t, h.client, activityID); len(dlq) != 1 || dlq[0].TokenHash != tokenHash {
			t.Fatalf("status %s DLQ records = %+v, want the original record retained", status, dlq)
		}
	}
}

type recoveryFailingRequestJetStream struct {
	nats.JetStreamContext
	mu       sync.Mutex
	failures int
}

func (f *recoveryFailingRequestJetStream) PublishMsg(m *nats.Msg, opts ...nats.PubOpt) (*nats.PubAck, error) {
	if strings.HasPrefix(m.Subject, "seckill.order.requested.") {
		f.mu.Lock()
		f.failures++
		f.mu.Unlock()
		return nil, errors.New("injected recovery replay publish failure")
	}
	return f.JetStreamContext.PublishMsg(m, opts...)
}

func (f *recoveryFailingRequestJetStream) failureCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.failures
}

// A publish failure leaves the row ORDERING (not FAILED, not ISSUED) and the
// DLQ record retained; a later replay must accept the ORDERING row and finish.
func TestRecoveryDLQPublishFailureLeavesOrderingAndRetainsDLQ(t *testing.T) {
	h := newRecoveryTestHarness(t)
	activityID := h.env.newID()
	tokenHash := recoveryTokenHash(fmt.Sprintf("recovery-dlq-publish-fail-%d", activityID))
	seedRecoveryQualification(t, h.env, activityID, 7, tokenHash, "FAILED", "", "", 3)
	before := readRecoveryQualification(t, h.env, tokenHash)
	cmd := recoveryTestCommand(activityID, 7, tokenHash)
	seedRecoveryDLQRecord(t, h.client, activityID, cmd)

	original := h.svc.mq
	failing := &recoveryFailingRequestJetStream{JetStreamContext: h.client.JS}
	h.svc.mq = &mq.Client{Conn: original.Conn, JS: failing}
	t.Cleanup(func() { h.svc.mq = original })

	reply, err := h.svc.ReplayDLQ(context.Background(), &pb.ReplaySeckillDLQRequest{ActivityId: activityID, Limit: 100})
	if err != nil {
		t.Fatalf("ReplayDLQ with failing publish: %v", err)
	}
	if failing.failureCount() == 0 {
		t.Fatal("test did not reach the failing replay publish")
	}
	if reply.GetReplayed() != 0 || reply.GetSkipped() != 1 || reply.GetErrors() == "" {
		t.Fatalf("reply = replayed:%d skipped:%d errors:%q, want replayed:0 skipped:1 errors populated",
			reply.GetReplayed(), reply.GetSkipped(), reply.GetErrors())
	}
	afterFailure := readRecoveryQualification(t, h.env, tokenHash)
	if afterFailure.Status != "ORDERING" {
		t.Fatalf("qualification status after failed publish = %q, want ORDERING", afterFailure.Status)
	}
	if afterFailure.Version != before.Version+1 {
		t.Fatalf("qualification version after failed publish = %d, want %d", afterFailure.Version, before.Version+1)
	}
	if published := recoveryPublishedCommands(t, h.client, activityID); len(published) != 0 {
		t.Fatalf("published %d commands despite failing publish, want 0", len(published))
	}
	if dlq := recoveryDLQCommands(t, h.client, activityID); len(dlq) != 1 || dlq[0].TokenHash != tokenHash {
		t.Fatalf("DLQ records after failed publish = %+v, want original record retained", dlq)
	}

	h.svc.mq = original
	retry, err := h.svc.ReplayDLQ(context.Background(), &pb.ReplaySeckillDLQRequest{ActivityId: activityID, Limit: 100})
	if err != nil {
		t.Fatalf("second ReplayDLQ: %v", err)
	}
	if retry.GetReplayed() != 1 || retry.GetSkipped() != 0 || retry.GetErrors() != "" {
		t.Fatalf("retry reply = replayed:%d skipped:%d errors:%q, want replayed:1 skipped:0 errors:\"\"",
			retry.GetReplayed(), retry.GetSkipped(), retry.GetErrors())
	}
	afterRetry := readRecoveryQualification(t, h.env, tokenHash)
	if afterRetry.Status != "ORDERING" || afterRetry.Version != afterFailure.Version {
		t.Fatalf("qualification after retry = %+v, want ORDERING version unchanged %d", afterRetry, afterFailure.Version)
	}
	if published := recoveryPublishedCommands(t, h.client, activityID); len(published) != 1 {
		t.Fatalf("published %d commands after successful retry, want 1", len(published))
	}
	if dlq := recoveryDLQCommands(t, h.client, activityID); len(dlq) != 0 {
		t.Fatalf("DLQ records after successful retry = %d, want 0", len(dlq))
	}
}

// Batch replay: the first item is processed and the later (non-first) legacy
// ISSUED item must be rejected by the status guard with zero unintended side
// effects.
func TestRecoveryDLQBatchNonFirstLegacyIssuedIsSkipped(t *testing.T) {
	h := newRecoveryTestHarness(t)
	activityID := h.env.newID()
	firstToken := recoveryTokenHash(fmt.Sprintf("recovery-dlq-batch-first-%d", activityID))
	secondToken := recoveryTokenHash(fmt.Sprintf("recovery-dlq-batch-second-%d", activityID))
	seedRecoveryQualification(t, h.env, activityID, 7, firstToken, "FAILED", "", "", 3)
	seedRecoveryQualification(t, h.env, activityID, 8, secondToken, "ISSUED", "", "", 9)
	secondBefore := readRecoveryQualification(t, h.env, secondToken)
	firstCmd := recoveryTestCommand(activityID, 7, firstToken)
	secondCmd := recoveryTestCommand(activityID, 8, secondToken)
	seedRecoveryDLQRecord(t, h.client, activityID, firstCmd)
	seedRecoveryDLQRecord(t, h.client, activityID, secondCmd)

	reply, err := h.svc.ReplayDLQ(context.Background(), &pb.ReplaySeckillDLQRequest{ActivityId: activityID, Limit: 100})
	if err != nil {
		t.Fatalf("ReplayDLQ: %v", err)
	}
	if reply.GetReplayed() != 1 || reply.GetSkipped() != 1 || reply.GetErrors() != "" {
		t.Fatalf("batch reply = replayed:%d skipped:%d errors:%q, want replayed:1 skipped:1 errors:\"\"",
			reply.GetReplayed(), reply.GetSkipped(), reply.GetErrors())
	}
	firstAfter := readRecoveryQualification(t, h.env, firstToken)
	if firstAfter.Status != "ORDERING" || firstAfter.Version != 4 {
		t.Fatalf("first qualification = %+v, want ORDERING version 4", firstAfter)
	}
	secondAfter := readRecoveryQualification(t, h.env, secondToken)
	assertRecoveryQualificationUnchanged(t, secondBefore, secondAfter)
	published := recoveryPublishedCommands(t, h.client, activityID)
	if len(published) != 1 || published[0].Command.TokenHash != firstToken {
		t.Fatalf("published commands = %+v, want only the first token", published)
	}
	dlq := recoveryDLQCommands(t, h.client, activityID)
	if len(dlq) != 1 || dlq[0].TokenHash != secondToken {
		t.Fatalf("DLQ records = %+v, want only the non-first legacy record retained", dlq)
	}
}
