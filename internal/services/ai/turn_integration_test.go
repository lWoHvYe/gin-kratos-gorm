package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/gen/mall/v1"

	"github.com/cloudwego/eino/schema"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func newRedisTurnTestService(t *testing.T) (*Service, *redis.Client) {
	t.Helper()
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("set TEST_REDIS_ADDR to run the turn integration test")
	}
	client := redis.NewClient(&redis.Options{Addr: addr})
	t.Cleanup(func() { _ = client.Close() })
	return &Service{
		cfg:   Config{Enabled: true, Timeout: 2 * time.Second},
		cache: client, turns: newRedisTurnStore(client), actions: newRedisTurnActionStore(client),
		sessions: &fakeSessions{}, limiter: fakeLimiter{allowed: true},
		breaker: newCircuitBreaker(5, time.Minute), log: testLogger(),
	}, client
}

type blockingTurnAgent struct {
	started chan struct{}
	release chan struct{}
	once    sync.Once
	calls   atomic.Int32
}

func newBlockingTurnAgent() *blockingTurnAgent {
	return &blockingTurnAgent{started: make(chan struct{}), release: make(chan struct{})}
}

func (a *blockingTurnAgent) Stream(ctx context.Context, _ []*schema.Message) (*schema.StreamReader[*schema.Message], error) {
	a.calls.Add(1)
	a.once.Do(func() { close(a.started) })
	select {
	case <-a.release:
		return schema.StreamReaderFromArray([]*schema.Message{{Role: schema.Assistant, Content: "ok"}}), nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

type actionSinkTestAgent struct{ n int }

func (a actionSinkTestAgent) Stream(ctx context.Context, _ []*schema.Message) (*schema.StreamReader[*schema.Message], error) {
	for i := 0; i < a.n; i++ {
		publishActionDraft(ctx, fmt.Sprintf("action-%d", i), turnActionCartDraft, map[string]string{"n": fmt.Sprintf("%d", i)})
	}
	return schema.StreamReaderFromArray([]*schema.Message{{Role: schema.Assistant, Content: "draft"}}), nil
}

type commitFailTurnStore struct{ turnStore }

func (commitFailTurnStore) Commit(context.Context, int64, string, bool, string, time.Duration) (bool, error) {
	return false, errors.New("redis is unavailable")
}

type doneFailTurnStore struct{ turnStore }

func (doneFailTurnStore) Done(context.Context, int64, string) (turnDoneMarker, bool, error) {
	return turnDoneMarker{}, false, errors.New("redis is unavailable")
}

func TestTurnIdentityAndSingleFlight(t *testing.T) {
	svc, cache := newRedisTurnTestService(t)
	ctx := context.Background()
	uid := int64(921001)
	session := fmt.Sprintf("turn-identity-%d", time.Now().UnixNano())
	blocker := newBlockingTurnAgent()
	svc.agent = blocker
	sessions := svc.sessions.(*fakeSessions)

	stream := &fakeChatStream{ctx: ctx}
	done := make(chan error, 1)
	go func() { done <- svc.Chat(&pb.AIChatRequest{UserId: uid, SessionId: session, Message: "hi"}, stream) }()
	select {
	case <-blocker.started:
	case <-time.After(2 * time.Second):
		t.Fatal("first Chat did not reach the agent")
	}
	leaseBefore, _ := cache.Get(ctx, turnActiveKey(uid, session)).Result()

	second := &fakeChatStream{ctx: ctx}
	if err := svc.Chat(&pb.AIChatRequest{UserId: uid, SessionId: session, Message: "second"}, second); status.Code(err) != codes.Aborted {
		t.Fatalf("same-session concurrent Chat code = %v, want Aborted", status.Code(err))
	}
	if blocker.calls.Load() != 1 {
		t.Fatalf("agent called %d times while active, want 1", blocker.calls.Load())
	}
	if len(sessions.appended) != 0 {
		t.Fatalf("rejected concurrent turn appended history: %+v", sessions.appended)
	}
	if leaseAfter, _ := cache.Get(ctx, turnActiveKey(uid, session)).Result(); leaseAfter != leaseBefore {
		t.Fatalf("rejected concurrent turn changed lease: %q -> %q", leaseBefore, leaseAfter)
	}
	otherTurn := "other-session-turn"
	ok, err := svc.turns.Acquire(ctx, uid, session+"-other", otherTurn, time.Minute)
	if err != nil || !ok {
		t.Fatalf("other session acquire: ok=%v err=%v", ok, err)
	}
	_ = svc.turns.Release(ctx, uid, session+"-other", otherTurn)
	// A different user with the same session id may run concurrently.
	svcOther, _ := newRedisTurnTestService(t)
	svcOther.agent = fakeAgent{chunks: []*schema.Message{{Role: schema.Assistant, Content: "other-user"}}}
	if err := svcOther.Chat(&pb.AIChatRequest{UserId: uid + 1, SessionId: session, Message: "other-user"}, &fakeChatStream{ctx: ctx}); err != nil {
		t.Fatalf("different user with same session was blocked: %v", err)
	}

	close(blocker.release)
	if err := <-done; err != nil {
		t.Fatalf("first Chat: %v", err)
	}
	turnID := ""
	for _, ev := range stream.events {
		if ev.GetTurnId() == "" {
			t.Fatalf("event missing turn_id: %+v", ev)
		}
		if turnID == "" {
			turnID = ev.GetTurnId()
		}
		if ev.GetTurnId() != turnID {
			t.Fatalf("inconsistent turn_id: got %q want %q", ev.GetTurnId(), turnID)
		}
	}
	if turnID == "" || len(stream.events) == 0 || stream.events[len(stream.events)-1].GetType() != "done" {
		t.Fatalf("terminal stream = %+v", stream.events)
	}
	if exists, _ := cache.Exists(ctx, turnActiveKey(uid, session)).Result(); exists != 0 {
		t.Fatal("active lease was not released after successful turn")
	}

	svc.agent = fakeAgent{chunks: []*schema.Message{{Role: schema.Assistant, Content: "again"}}}
	next := &fakeChatStream{ctx: ctx}
	if err := svc.Chat(&pb.AIChatRequest{UserId: uid, SessionId: session, Message: "again"}, next); err != nil {
		t.Fatalf("next Chat: %v", err)
	}
	if len(next.events) == 0 || next.events[0].GetTurnId() == "" || next.events[0].GetTurnId() == turnID {
		t.Fatalf("next turn id = %q, previous = %q", next.events[0].GetTurnId(), turnID)
	}
}

func TestTurnTerminalCommitFencesLostLease(t *testing.T) {
	svc, cache := newRedisTurnTestService(t)
	ctx := context.Background()
	uid := int64(921002)
	session := fmt.Sprintf("turn-fence-%d", time.Now().UnixNano())
	sessions := svc.sessions.(*fakeSessions)
	blocker := newBlockingTurnAgent()
	svc.agent = blocker

	stream := &fakeChatStream{ctx: ctx}
	done := make(chan error, 1)
	go func() { done <- svc.Chat(&pb.AIChatRequest{UserId: uid, SessionId: session, Message: "hi"}, stream) }()
	<-blocker.started
	turnID, err := cache.Get(ctx, turnActiveKey(uid, session)).Result()
	if err != nil || turnID == "" {
		t.Fatalf("read active lease: %q err=%v", turnID, err)
	}
	if err := cache.Set(ctx, turnActiveKey(uid, session), "new-turn", time.Minute).Err(); err != nil {
		t.Fatal(err)
	}
	close(blocker.release)
	if err := <-done; err != nil {
		t.Fatalf("old Chat: %v", err)
	}
	for _, ev := range stream.events {
		if ev.GetType() == "done" {
			t.Fatalf("lost-lease turn emitted done: %+v", stream.events)
		}
	}
	if len(sessions.appended) != 0 {
		t.Fatalf("lost-lease turn appended history: %+v", sessions.appended)
	}
	if exists, _ := cache.Exists(ctx, turnDoneKey(uid, turnID)).Result(); exists != 0 {
		t.Fatal("lost-lease turn set a done marker")
	}
	if value, _ := cache.Get(ctx, turnActiveKey(uid, session)).Result(); value != "new-turn" {
		t.Fatalf("old turn release removed new lease: %q", value)
	}
	_ = cache.Del(ctx, turnActiveKey(uid, session)).Err()
}

func TestTurnCancelReleasesAndNextTurnWorks(t *testing.T) {
	svc, cache := newRedisTurnTestService(t)
	uid := int64(921003)
	session := fmt.Sprintf("turn-cancel-%d", time.Now().UnixNano())
	sessions := svc.sessions.(*fakeSessions)
	blocker := newBlockingTurnAgent()
	svc.agent = blocker
	ctx, cancel := context.WithCancel(context.Background())
	stream := &fakeChatStream{ctx: ctx}
	done := make(chan error, 1)
	go func() { done <- svc.Chat(&pb.AIChatRequest{UserId: uid, SessionId: session, Message: "hi"}, stream) }()
	<-blocker.started
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("cancelled Chat returned: %v", err)
	}
	if len(sessions.appended) != 0 {
		t.Fatalf("cancelled turn appended history: %+v", sessions.appended)
	}
	if exists, _ := cache.Exists(context.Background(), turnActiveKey(uid, session)).Result(); exists != 0 {
		t.Fatal("cancelled turn left active lease in Redis")
	}
	svc.agent = fakeAgent{chunks: []*schema.Message{{Role: schema.Assistant, Content: "ok"}}}
	next := &fakeChatStream{ctx: context.Background()}
	if err := svc.Chat(&pb.AIChatRequest{UserId: uid, SessionId: session, Message: "again"}, next); err != nil {
		t.Fatalf("Chat after cancel: %v", err)
	}
}

func TestTurnMultipleActionProposalsFailWholeTurn(t *testing.T) {
	sessions := &fakeSessions{}
	svc := newTestService(t, actionSinkTestAgent{n: 2}, sessions, fakeLimiter{allowed: true})
	stream := &fakeChatStream{ctx: context.Background()}
	if err := svc.Chat(&pb.AIChatRequest{UserId: 921004, SessionId: "multi-action", Message: "draft"}, stream); err != nil {
		t.Fatal(err)
	}
	var turnID string
	for _, ev := range stream.events {
		if ev.GetTurnId() != "" {
			turnID = ev.GetTurnId()
		}
		if ev.GetType() == "done" {
			t.Fatalf("multiple-action turn emitted done: %+v", stream.events)
		}
	}
	if turnID == "" || len(sessions.appended) != 0 {
		t.Fatalf("multi-action turn turnID=%q history=%+v", turnID, sessions.appended)
	}
	marker, ok, err := svc.turns.Done(context.Background(), 921004, turnID)
	if err != nil || ok || marker.UserID != 0 {
		t.Fatalf("multiple-action turn got done marker: %+v ok=%v err=%v", marker, ok, err)
	}
}

func TestTurnCommitFailureFailsClosedWithoutHistory(t *testing.T) {
	sessions := &fakeSessions{}
	svc := newTestService(t, fakeAgent{chunks: []*schema.Message{{Role: schema.Assistant, Content: "ok"}}}, sessions, fakeLimiter{allowed: true})
	svc.turns = commitFailTurnStore{svc.turns}
	stream := &fakeChatStream{ctx: context.Background()}
	err := svc.Chat(&pb.AIChatRequest{UserId: 921005, SessionId: "commit-fail", Message: "hi"}, stream)
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("commit failure code = %v, want Unavailable", status.Code(err))
	}
	if len(sessions.appended) != 0 {
		t.Fatalf("commit-failure turn appended history: %+v", sessions.appended)
	}
	for _, ev := range stream.events {
		if ev.GetType() == "done" {
			t.Fatalf("commit-failure turn emitted done: %+v", stream.events)
		}
	}
}

func TestCartDraftTurnStateErrorMapsToUnavailable(t *testing.T) {
	svc, cache := newRedisTurnTestService(t)
	ctx := context.Background()
	uid := int64(921006)
	id := fmt.Sprintf("state-fail-%d", time.Now().UnixNano())
	raw, _ := json.Marshal(storedCartDraft{UserID: uid, TurnID: "some-turn", Draft: json.RawMessage(`{"type":"cart_draft"}`)})
	if err := cache.Set(ctx, "ai:cart:draft:"+id, raw, cartDraftTTL).Err(); err != nil {
		t.Fatal(err)
	}
	svc.turns = doneFailTurnStore{svc.turns}
	if _, err := svc.GetCartDraft(ctx, &pb.GetCartDraftRequest{UserId: uid, DraftId: id}); !apperr.IsCode(err, apperr.CodeUnavailable) {
		t.Fatalf("turn state Get failure err = %v, want Unavailable", err)
	}
	if _, err := svc.CompleteCartDraft(ctx, &pb.CompleteCartDraftRequest{UserId: uid, DraftId: id}); !apperr.IsCode(err, apperr.CodeUnavailable) {
		t.Fatalf("turn state Complete failure err = %v, want Unavailable", err)
	}
	if exists, _ := cache.Exists(ctx, "ai:cart:done:"+id).Result(); exists != 0 {
		t.Fatal("turn state failure wrote cart done key")
	}
}

func redisTestClusterSlot(key string) int {
	tag := key
	if i := strings.IndexByte(key, '{'); i >= 0 {
		if j := strings.IndexByte(key[i+1:], '}'); j > 0 {
			tag = key[i+1 : i+1+j]
		}
	}
	crc := uint16(0)
	for i := 0; i < len(tag); i++ {
		crc ^= uint16(tag[i]) << 8
		for b := 0; b < 8; b++ {
			if crc&0x8000 != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return int(crc % 16384)
}

func TestTurnCommitKeysShareRedisClusterSlot(t *testing.T) {
	const uid, session, turn = int64(921007), "cluster-slot-session", "cluster-slot-turn"
	active, done := turnActiveKey(uid, session), turnDoneKey(uid, turn)
	if redisTestClusterSlot(active) != redisTestClusterSlot(done) {
		t.Fatalf("turn commit keys are in different cluster slots: %q / %q", active, done)
	}
	if got := redisTestClusterSlot(active); got != redisTestClusterSlot(turnDoneKey(uid, "another-turn")) {
		t.Fatalf("done key slot changed unexpectedly: %d", got)
	}
}
