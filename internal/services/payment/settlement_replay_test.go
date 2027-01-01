package payment

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"github.com/dtm-labs/client/dtmgrpc"
)

func settlementReplayService(t *testing.T) (*Service, func(string, int64)) {
	t.Helper()
	db := paymentTestDB(t)
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS payment_settlement_tasks (
		payment_no VARCHAR(64) NOT NULL PRIMARY KEY, order_no VARCHAR(64) NOT NULL,
		state VARCHAR(16) NOT NULL DEFAULT 'PENDING', attempts INT NOT NULL DEFAULT 0,
		lease_owner VARCHAR(64) NOT NULL DEFAULT '', lease_until DATETIME(3) NULL,
		dtm_gid VARCHAR(128) NOT NULL DEFAULT '', dtm_status VARCHAR(32) NOT NULL DEFAULT '',
		last_error VARCHAR(1024) NOT NULL DEFAULT '', version BIGINT NOT NULL DEFAULT 1,
		created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
		updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3))`); err != nil {
		t.Fatal(err)
	}
	_, _ = db.Exec(`DELETE FROM payment_settlement_tasks`)
	insert := func(state string, version int64) {
		if _, err := db.Exec(`INSERT INTO payment_settlement_tasks
			(payment_no, order_no, state, attempts, version, created_at)
			VALUES ('PAY-REPLAY', 'ORD-REPLAY', ?, 5, ?, NOW(3) - INTERVAL 10 MINUTE)`, state, version); err != nil {
			t.Fatal(err)
		}
	}
	svc := &Service{db: db, log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	return svc, insert
}

func TestReplaySettlementTaskCAS(t *testing.T) {
	svc, insert := settlementReplayService(t)
	ctx := context.Background()
	insert(settlementFailed, 3)

	got, err := svc.GetSettlementTask(ctx, &pb.GetSettlementTaskRequest{PaymentNo: "PAY-REPLAY"})
	if err != nil || got.GetState() != settlementFailed || got.GetVersion() != 3 {
		t.Fatalf("get = %+v / %v", got, err)
	}
	replayed, err := svc.ReplaySettlementTask(ctx, &pb.ReplaySettlementTaskRequest{
		PaymentNo: "PAY-REPLAY", ExpectedVersion: 3, Operator: "admin:7",
		Reason: "carrier retry", Ticket: "OPS-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if replayed.GetState() != settlementPending || replayed.GetVersion() != 4 || replayed.GetAttempts() != 0 {
		t.Fatalf("replayed = %+v", replayed)
	}
	if !strings.Contains(replayed.GetLastError(), "manual_replay operator=admin:7 ticket=OPS-1") {
		t.Fatalf("last_error = %q", replayed.GetLastError())
	}
	if _, err := svc.ReplaySettlementTask(ctx, &pb.ReplaySettlementTaskRequest{
		PaymentNo: "PAY-REPLAY", ExpectedVersion: 3, Operator: "admin:7", Reason: "again", Ticket: "OPS-1",
	}); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("stale replay err = %v, want CONFLICT", err)
	}
	if _, err := svc.ReplaySettlementTask(ctx, &pb.ReplaySettlementTaskRequest{
		PaymentNo: "PAY-REPLAY", ExpectedVersion: 4, Operator: "admin:7", Reason: "again", Ticket: "OPS-1",
	}); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("non-failed replay err = %v, want CONFLICT", err)
	}
	if _, err := svc.ReplaySettlementTask(ctx, &pb.ReplaySettlementTaskRequest{
		PaymentNo: "PAY-MISSING", ExpectedVersion: 1, Operator: "admin:7", Reason: "x", Ticket: "T",
	}); !apperr.IsCode(err, apperr.CodeNotFound) {
		t.Fatalf("missing replay err = %v, want NOT_FOUND", err)
	}
	if _, err := svc.ReplaySettlementTask(ctx, &pb.ReplaySettlementTaskRequest{
		PaymentNo: "PAY-REPLAY", ExpectedVersion: 0, Operator: "admin:7", Reason: "x", Ticket: "T",
	}); !apperr.IsCode(err, apperr.CodeInvalidArgument) {
		t.Fatalf("bad version err = %v", err)
	}
}

func TestCallbackAndWorkerCannotOverrideReplay(t *testing.T) {
	svc, insert := settlementReplayService(t)
	ctx := context.Background()
	insert(settlementFailed, 3)

	// Callback finish must not turn FAILED_PERMANENT into DONE.
	if err := finishSettlementTask(ctx, svc.db, "PAY-REPLAY", settlementDone, ""); err != nil {
		t.Fatal(err)
	}
	if got, _ := svc.GetSettlementTask(ctx, &pb.GetSettlementTaskRequest{PaymentNo: "PAY-REPLAY"}); got.GetState() != settlementFailed {
		t.Fatalf("callback overrode FAILED_PERMANENT: %+v", got)
	}

	// A stale worker finish/release must not overwrite a replay.
	if _, err := svc.db.Exec(`UPDATE payment_settlement_tasks SET state=?, lease_owner='worker', lease_until=NULL, version=version+1 WHERE payment_no='PAY-REPLAY'`, settlementProcessing); err != nil {
		t.Fatal(err)
	}
	task, err := claimSettlementTask(ctx, svc.db, "worker", time.Minute)
	if err != nil || task == nil {
		t.Fatalf("claim = %+v / %v", task, err)
	}
	// Another actor replays the task behind the worker's back (simulating a
	// completed replay with a different version).
	if _, err := svc.db.Exec(`UPDATE payment_settlement_tasks SET state=?, version=version+1 WHERE payment_no='PAY-REPLAY'`, settlementFailed); err != nil {
		t.Fatal(err)
	}
	if err := finishSettlementTaskForWorker(ctx, svc.db, task, settlementDone, ""); err != nil {
		t.Fatal(err)
	}
	if got, _ := svc.GetSettlementTask(ctx, &pb.GetSettlementTaskRequest{PaymentNo: "PAY-REPLAY"}); got.GetState() != settlementFailed {
		t.Fatalf("stale worker overrode task: %+v", got)
	}
}

func TestReplaySettlementTaskStateAndTCCGuards(t *testing.T) {
	svc, insert := settlementReplayService(t)
	ctx := context.Background()
	insert(settlementDone, 2)
	if _, err := svc.ReplaySettlementTask(ctx, &pb.ReplaySettlementTaskRequest{
		PaymentNo: "PAY-REPLAY", ExpectedVersion: 2, Operator: "admin:7", Reason: "x", Ticket: "T",
	}); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("done replay err = %v", err)
	}
	if _, err := svc.db.Exec(`UPDATE payment_settlement_tasks SET state=?, dtm_gid='', version=3 WHERE payment_no='PAY-REPLAY'`, settlementProcessing); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ReplaySettlementTask(ctx, &pb.ReplaySettlementTaskRequest{
		PaymentNo: "PAY-REPLAY", ExpectedVersion: 3, Operator: "admin:7", Reason: "x", Ticket: "T",
	}); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("processing replay err = %v, want CONFLICT", err)
	}
	if _, err := svc.db.Exec(`UPDATE payment_settlement_tasks SET state=?, dtm_gid='payment-confirm:PAY-REPLAY', version=4 WHERE payment_no='PAY-REPLAY'`, settlementFailed); err != nil {
		t.Fatal(err)
	}
	tcc, err := svc.ReplaySettlementTask(ctx, &pb.ReplaySettlementTaskRequest{
		PaymentNo: "PAY-REPLAY", ExpectedVersion: 4, Operator: "admin:7", Reason: "x", Ticket: "T",
	})
	if err != nil {
		t.Fatalf("tcc replay: %v", err)
	}
	if tcc.GetState() != settlementPending || tcc.GetDtmGid() != "payment-confirm:PAY-REPLAY:r5" {
		t.Fatalf("tcc replay = %+v", tcc)
	}
	if _, err := svc.db.Exec(`UPDATE payment_settlement_tasks SET state=?, dtm_gid='legacy-unknown', version=6 WHERE payment_no='PAY-REPLAY'`, settlementFailed); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ReplaySettlementTask(ctx, &pb.ReplaySettlementTaskRequest{
		PaymentNo: "PAY-REPLAY", ExpectedVersion: 6, Operator: "admin:7", Reason: "x", Ticket: "T",
	}); !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("legacy replay err = %v, want CONFLICT", err)
	}
}

func TestReplaySettlementTaskConcurrent(t *testing.T) {
	svc, insert := settlementReplayService(t)
	ctx := context.Background()
	insert(settlementFailed, 3)
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() {
			_, err := svc.ReplaySettlementTask(ctx, &pb.ReplaySettlementTaskRequest{
				PaymentNo: "PAY-REPLAY", ExpectedVersion: 3, Operator: "admin:7", Reason: "x", Ticket: "T",
			})
			results <- err
		}()
	}
	var ok, conflict int
	for i := 0; i < 2; i++ {
		switch err := <-results; {
		case err == nil:
			ok++
		case apperr.IsCode(err, apperr.CodeConflict):
			conflict++
		default:
			t.Fatalf("unexpected err = %v", err)
		}
	}
	if ok != 1 || conflict != 1 {
		t.Fatalf("ok=%d conflict=%d, want 1/1", ok, conflict)
	}
}

type fakeTCCRunner struct {
	gids []string
}

func (f *fakeTCCRunner) TCC(_ context.Context, gid string, _ func(*dtmgrpc.TccGrpc) error) error {
	f.gids = append(f.gids, gid)
	return nil
}

func TestSettlementWorkerUsesReplayGID(t *testing.T) {
	db := paymentTestDB(t)
	settlementTaskTable(t, db)
	seedPaymentIntent(t, db, "PAY-TCC-WORKER", "ORD-TCC-WORKER", statusSucceeded, 700, 700, 0)
	if _, err := db.Exec(`INSERT INTO payment_settlement_tasks
		(payment_no, order_no, state, attempts, dtm_gid, version)
		VALUES ('PAY-TCC-WORKER','ORD-TCC-WORKER',?,10,'payment-confirm:PAY-TCC-WORKER',1)`, settlementFailed); err != nil {
		t.Fatal(err)
	}
	fake := &fakeTCCRunner{}
	svc := New(db, &fakeOrderPort{order: &pb.Order{OrderNo: "ORD-TCC-WORKER", PayCent: 700, Status: "PENDING_PAYMENT"}}, "", nil)
	svc.tcc = &tccConfig{client: fake, enabled: true}
	replayed, err := svc.ReplaySettlementTask(context.Background(), &pb.ReplaySettlementTaskRequest{
		PaymentNo: "PAY-TCC-WORKER", ExpectedVersion: 1, Operator: "admin:7", Reason: "retry", Ticket: "OPS-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	wantGID := "payment-confirm:PAY-TCC-WORKER:r2"
	if replayed.GetDtmGid() != wantGID {
		t.Fatalf("replay gid = %q, want %q", replayed.GetDtmGid(), wantGID)
	}
	if err := runSettlementOnce(context.Background(), db, svc, nil); err != nil {
		t.Fatal(err)
	}
	if len(fake.gids) != 1 || fake.gids[0] != wantGID {
		t.Fatalf("worker gids = %v, want [%s]", fake.gids, wantGID)
	}
	got, err := svc.GetSettlementTask(context.Background(), &pb.GetSettlementTaskRequest{PaymentNo: "PAY-TCC-WORKER"})
	if err != nil || got.GetState() != settlementDone {
		t.Fatalf("task = %+v / %v", got, err)
	}
}
