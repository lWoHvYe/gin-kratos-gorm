package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/id"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// TestSeckillRecoveryCrossServicePermanentPaymentFailure is SPEC-0033 T031
// scenario 1: the real Worker creates a real Order through the real Order and
// Inventory services, the real Payment gRPC boundary permanently rejects
// CreateIntent, and the qualification must stay ORDERING + DLQ until the
// Order's own expiry/cancelled event converges it. The second half restarts the
// Worker, replays the DLQ, and proves the final release/compensation is
// exactly-once and terminal states are not resurrected.
func TestSeckillRecoveryCrossServicePermanentPaymentFailure(t *testing.T) {
	h := newRecHarness(t)
	h.paymentServer.setFailCreate(true)
	h.startOrderOutboxRelay(t, 25*time.Millisecond)
	h.startInventoryCancelledConsumer(t)
	h.startSeckillOrderConsumers(t)
	h.startSeckillExpiry(t, 25*time.Millisecond)
	h.startOrderExpiry(t, 25*time.Millisecond)

	ctx := context.Background()
	const userID int64 = 7
	activityID, skuID, _ := h.createActiveActivity(t, 5)
	initialStock := h.redisStock(t, activityID)
	reserved, err := h.seckillSvc.Reserve(ctx, &pb.ReserveSeckillRequest{
		ActivityId: activityID, UserId: userID, AddressId: 1,
		ReceiverName: "Rec", ReceiverPhone: "1", ReceiverAddress: "R",
	})
	if err != nil {
		t.Fatalf("real Seckill.Reserve admission: %v", err)
	}
	if reserved.GetStatus() != "ISSUED" {
		t.Fatalf("just-admitted qualification status = %q, want ISSUED", reserved.GetStatus())
	}
	tokenHash := recHashToken(reserved.GetToken())
	orderNo := id.OrderForSeckill(tokenHash)
	monitor := h.monitorQualification(t, tokenHash)

	// The command is already in JetStream from the real admission path; start
	// the real Worker only after the monitor is observing the row.
	worker := h.startWorker(t, 4)

	h.waitQualification(t, tokenHash, "ORDERING with deterministic order_no after permanent CreateIntent failure", 20*time.Second,
		func(q recQualification) bool { return q.Status == "ORDERING" && q.OrderNo == orderNo })
	firstDLQ := h.waitDLQRecord(t, activityID, 0, 20*time.Second)
	if firstDLQ.Command.TokenHash != tokenHash || firstDLQ.Command.ActivityID != activityID {
		t.Fatalf("DLQ command = %+v, want the original qualification command", firstDLQ.Command)
	}
	if !strings.Contains(strings.ToLower(firstDLQ.Error), "injected permanent createintent failure") {
		t.Fatalf("DLQ error = %q, want the injected permanent CreateIntent failure", firstDLQ.Error)
	}
	if got := h.paymentServer.paymentCreateCalls(); got < 1 {
		t.Fatalf("Payment CreateIntent calls = %d, want at least 1", got)
	}

	if got := h.orderStatus(t, orderNo); got != "PENDING_PAYMENT" {
		t.Fatalf("Order status after permanent CreateIntent failure = %q, want PENDING_PAYMENT", got)
	}
	if got := h.orderRowsForToken(t, tokenHash); got != 1 {
		t.Fatalf("Order rows for token = %d, want 1", got)
	}
	if got := h.paymentIntentRows(t, orderNo); got != 0 {
		t.Fatalf("Payment intent rows after injected failure = %d, want 0", got)
	}
	if got := h.reservationStatus(t, orderNo, skuID); got != "HELD" {
		t.Fatalf("Inventory reservation status after CreateIntent failure = %q, want HELD", got)
	}
	if got := h.mappingStatus(t, orderNo, skuID); got != "HELD" {
		t.Fatalf("Inventory seckill mapping status after CreateIntent failure = %q, want HELD", got)
	}
	if got := h.redisStock(t, activityID); got != initialStock-1 {
		t.Fatalf("Redis admission mirror stock after CreateIntent failure = %d, want %d (admission only, no compensation)", got, initialStock-1)
	}
	if mirror := h.mirrorState(activityID, userID, tokenHash); !mirror.UserPresent || !mirror.TokenPresent {
		t.Fatalf("Redis admission mirror lost user/token while qualification is ORDERING: %+v", mirror)
	}
	if got := recCount(t, h.orderDB, `SELECT COUNT(*) FROM order_status_logs WHERE order_no=? AND to_status='CANCELLED'`, orderNo); got != 0 {
		t.Fatalf("Order has %d CANCELLED status log rows before expiry, want 0", got)
	}

	// Expire the qualification while it is ORDERING. ORDERING is owned by the
	// Worker and must never become an expiry candidate (no release, no Redis
	// compensation, no FAILED/EXPIRED).
	beforeExpiry := h.qualification(t, tokenHash)
	if _, err := h.seckillDB.Exec(`UPDATE seckill_qualifications
		SET expires_at = DATE_SUB(NOW(3), INTERVAL 1 MINUTE) WHERE token_hash=?`, tokenHash); err != nil {
		t.Fatalf("set qualification expires_at into the past: %v", err)
	}
	time.Sleep(350 * time.Millisecond)
	afterExpiry := h.qualification(t, tokenHash)
	if afterExpiry.Status != "ORDERING" || afterExpiry.OrderNo != orderNo || afterExpiry.Version != beforeExpiry.Version {
		t.Fatalf("expired ORDERING qualification changed by expiry loop: before=%+v after=%+v", beforeExpiry, afterExpiry)
	}
	if got := h.redisStock(t, activityID); got != initialStock-1 {
		t.Fatalf("Redis stock mirror after expiry loop on ORDERING = %d, want %d", got, initialStock-1)
	}
	if got := h.ledgerCount(t, activityID, "RELEASE_ORDER", orderNo); got != 0 {
		t.Fatalf("RELEASE_ORDER ledger rows after expiry loop on ORDERING = %d, want 0", got)
	}
	if got := h.ledgerCount(t, activityID, "RELEASE_HOLD", tokenHash); got != 0 {
		t.Fatalf("RELEASE_HOLD ledger rows after expiry loop on ORDERING = %d, want 0", got)
	}

	// Worker restart: stop the first real Worker and start a fresh Service /
	// NATS connection on the same durable. Operator ReplayDLQ must accept
	// ORDERING, republish fresh, and the restarted Worker must reuse the same
	// Order and still fail CreateIntent permanently without creating a second
	// Order/payment intent.
	worker.stop()
	callsBeforeReplay := h.paymentServer.paymentCreateCalls()
	replayWorker := h.startWorker(t, 4)
	replay, err := h.seckillSvc.ReplayDLQ(ctx, &pb.ReplaySeckillDLQRequest{ActivityId: activityID, Limit: 100})
	if err != nil {
		t.Fatalf("ReplayDLQ after Worker restart: %v", err)
	}
	if replay.GetReplayed() != 1 || replay.GetErrors() != "" {
		t.Fatalf("ReplayDLQ reply = replayed:%d skipped:%d errors:%q, want 1/0/empty", replay.GetReplayed(), replay.GetSkipped(), replay.GetErrors())
	}
	secondDLQ := h.waitDLQRecord(t, activityID, firstDLQ.Seq, 20*time.Second)
	if secondDLQ.Command.TokenHash != tokenHash {
		t.Fatalf("second DLQ command token = %q, want %q", secondDLQ.Command.TokenHash, tokenHash)
	}
	h.waitPaymentCalls(t, callsBeforeReplay+1, 10*time.Second)
	if got := h.qualification(t, tokenHash); got.Status != "ORDERING" || got.OrderNo != orderNo {
		t.Fatalf("qualification after Worker restart + replay = %+v, want ORDERING with %s", got, orderNo)
	}
	if got := h.orderRowsForToken(t, tokenHash); got != 1 {
		t.Fatalf("Order rows after Worker restart + replay = %d, want 1", got)
	}
	if got := h.paymentIntentRows(t, orderNo); got != 0 {
		t.Fatalf("Payment intent rows after Worker restart + replay = %d, want 0", got)
	}
	if got := recCount(t, h.inventoryDB, `SELECT COUNT(*) FROM stock_reservations WHERE order_no=? AND sku_id=?`, orderNo, skuID); got != 1 {
		t.Fatalf("Inventory reservations after Worker restart + replay = %d, want 1", got)
	}

	// The real Order expiry worker cancels the order; the real outbox relay
	// publishes order.cancelled; the real Inventory and Seckill consumers
	// converge the stock and qualification.
	if _, err := h.orderDB.Exec(`UPDATE orders SET expire_at = DATE_SUB(NOW(3), INTERVAL 1 MINUTE)
		WHERE order_no=?`, orderNo); err != nil {
		t.Fatalf("set order expires_at into the past: %v", err)
	}
	h.waitOrderStatus(t, orderNo, "CANCELLED", 20*time.Second)
	cancelled := h.waitQualificationStatus(t, tokenHash, "CANCELLED", 20*time.Second)
	h.waitReservationStatus(t, orderNo, skuID, "RELEASED", 20*time.Second)
	h.waitMappingStatus(t, orderNo, skuID, "RELEASED", 20*time.Second)
	h.waitRedisStock(t, activityID, initialStock, 20*time.Second)

	if got := h.orderRowsForToken(t, tokenHash); got != 1 {
		t.Fatalf("Order rows after order expiry/event convergence = %d, want 1", got)
	}
	if got := h.paymentIntentRows(t, orderNo); got != 0 {
		t.Fatalf("Payment intent rows after order expiry/event convergence = %d, want 0", got)
	}
	if got := recCount(t, h.orderDB, `SELECT COUNT(*) FROM outbox_events WHERE aggregate_id=? AND event_type='order.created'`, orderNo); got != 1 {
		t.Fatalf("order.created outbox rows after Worker restart = %d, want 1", got)
	}
	if got := recCount(t, h.orderDB, `SELECT COUNT(*) FROM outbox_events WHERE aggregate_id=? AND event_type='order.cancelled'`, orderNo); got != 1 {
		t.Fatalf("order.cancelled outbox rows after Order expiry = %d, want 1", got)
	}
	if got := h.ledgerCount(t, activityID, "RELEASE_ORDER", orderNo); got != 1 {
		t.Fatalf("RELEASE_ORDER ledger rows after order cancellation = %d, want exactly 1", got)
	}
	if got := h.ledgerCount(t, activityID, "RELEASE_HOLD", tokenHash); got != 0 {
		t.Fatalf("RELEASE_HOLD ledger rows after order cancellation = %d, want 0", got)
	}
	if available, held := h.bucketState(t, activityID); available != initialStock || held != 0 {
		t.Fatalf("seckill bucket after order cancellation = available:%d held:%d, want %d/0", available, held, initialStock)
	}
	if got := recCount(t, h.inventoryDB, `SELECT COUNT(*) FROM stock_reservations WHERE order_no=? AND sku_id=?`, orderNo, skuID); got != 1 {
		t.Fatalf("Inventory reservation rows after cancellation = %d, want 1", got)
	}
	if got := recCount(t, h.inventoryDB, `SELECT COUNT(*) FROM seckill_order_stock WHERE order_no=? AND sku_id=?`, orderNo, skuID); got != 1 {
		t.Fatalf("Inventory seckill mapping rows after cancellation = %d, want 1", got)
	}
	finalMirror := h.mirrorState(activityID, userID, tokenHash)
	if finalMirror.Stock != initialStock || finalMirror.UserPresent || finalMirror.TokenPresent {
		t.Fatalf("Redis admission mirror after cancellation = %+v, want stock %d and user/token removed", finalMirror, initialStock)
	}

	// Republish the real order.cancelled payload produced by the real Order
	// outbox. The already-CANCELLED qualification retries idempotent Redis
	// compensation but must not rewrite status/version; Inventory must not
	// release a second time and Redis must not increment a second time.
	cancelPayload := h.outboxPayload(t, "order.cancelled", orderNo)
	invDelivered, err := h.consumerDelivered(t, recMallStream, recInventoryCancelledDurable)
	if err != nil {
		t.Fatalf("read Inventory cancelled consumer delivered sequence: %v", err)
	}
	secDelivered, err := h.consumerDelivered(t, recMallStream, recSeckillCancelledDurable)
	if err != nil {
		t.Fatalf("read Seckill cancelled consumer delivered sequence: %v", err)
	}
	versionBeforeDuplicate := cancelled.Version
	h.publishRaw(t, "shop.order.cancelled.v1", cancelPayload)
	h.waitConsumerDelivered(t, recMallStream, recInventoryCancelledDurable, invDelivered, 15*time.Second)
	h.waitConsumerDelivered(t, recMallStream, recSeckillCancelledDurable, secDelivered, 15*time.Second)
	afterDuplicate := h.qualification(t, tokenHash)
	if afterDuplicate.Status != "CANCELLED" || afterDuplicate.Version != versionBeforeDuplicate || afterDuplicate.OrderNo != orderNo {
		t.Fatalf("qualification after duplicate order.cancelled = %+v, want frozen CANCELLED version %d", afterDuplicate, versionBeforeDuplicate)
	}
	if got := h.ledgerCount(t, activityID, "RELEASE_ORDER", orderNo); got != 1 {
		t.Fatalf("RELEASE_ORDER ledger rows after duplicate event = %d, want 1", got)
	}
	if got := h.redisStock(t, activityID); got != initialStock {
		t.Fatalf("Redis stock mirror after duplicate event = %d, want %d (no second increment)", got, initialStock)
	}
	if got := h.reservationStatus(t, orderNo, skuID); got != "RELEASED" {
		t.Fatalf("Inventory reservation after duplicate event = %q, want RELEASED", got)
	}
	if got := h.mappingStatus(t, orderNo, skuID); got != "RELEASED" {
		t.Fatalf("Inventory mapping after duplicate event = %q, want RELEASED", got)
	}

	monitor.requireNoForbiddenStates(t, "permanent CreateIntent failure + order expiry")
	replayWorker.stop()
}

// TestSeckillRecoveryCrossServiceConcurrentWorkers is T031 scenario 2. Two
// independent real Worker instances process duplicate deliveries of the same
// valid command; the Payment server holds both CreateIntent calls at the real
// gRPC boundary so the test can prove both handlers are in flight before
// letting them converge. One Order/Payment/reservation and no raced FAILED.
func TestSeckillRecoveryCrossServiceConcurrentWorkers(t *testing.T) {
	h := newRecHarness(t)
	ctx := context.Background()
	const userID int64 = 7
	activityID, skuID, priceCent := h.createActiveActivity(t, 10)

	reserved, err := h.seckillSvc.Reserve(ctx, &pb.ReserveSeckillRequest{
		ActivityId: activityID, UserId: userID, AddressId: 1,
		ReceiverName: "Rec", ReceiverPhone: "1", ReceiverAddress: "R",
	})
	if err != nil {
		t.Fatalf("real Seckill.Reserve admission: %v", err)
	}
	tokenHash := recHashToken(reserved.GetToken())
	orderNo := id.OrderForSeckill(tokenHash)

	// Stable crash window: the Order (and its one Inventory reservation) was
	// already committed before either Worker persisted order_no. Both Workers
	// must reuse this Order and its single Payment intent.
	order := h.createSeckillOrder(t, activityID, userID, skuID, priceCent, tokenHash)
	if order.GetOrderNo() != orderNo {
		t.Fatalf("pre-created Order number = %q, want deterministic %q", order.GetOrderNo(), orderNo)
	}
	monitor := h.monitorQualification(t, tokenHash)
	gate := newRecGate(2)
	h.paymentServer.setGate(gate)
	t.Cleanup(gate.open)

	workerA := h.startWorker(t, 32)
	workerB := h.startWorker(t, 32)
	cmd := recOrderCommand{
		ActivityID: activityID, UserID: userID, SKU: skuID, PriceCent: priceCent, Quantity: 1,
		TokenHash: tokenHash, AddressID: 1, ReceiverName: "Rec", ReceiverPhone: "1", ReceiverAddress: "R",
		ExpiresAtUnix: time.Now().Add(30 * time.Minute).Unix(),
	}
	for i := 0; i < 32; i++ {
		h.publishCommand(t, cmd)
	}

	gate.waitReached(t, 20*time.Second)
	if gate.arrivedCount() < 2 {
		t.Fatalf("Payment gate arrived count = %d, want at least 2", gate.arrivedCount())
	}
	if got := h.paymentServer.paymentCreateCalls(); got < 2 {
		t.Fatalf("Payment CreateIntent calls while gate held = %d, want at least 2", got)
	}
	whileBlocked := h.qualification(t, tokenHash)
	if whileBlocked.Status != "ORDERING" || whileBlocked.OrderNo != orderNo || whileBlocked.PaymentNo != "" {
		t.Fatalf("qualification while both Workers are at CreateIntent = %+v, want ORDERING with order_no and empty payment_no", whileBlocked)
	}
	if got := h.orderRowsForToken(t, tokenHash); got != 1 {
		t.Fatalf("Order rows while both Workers are at CreateIntent = %d, want 1", got)
	}
	if got := h.paymentIntentRows(t, orderNo); got != 0 {
		t.Fatalf("Payment intent rows while both Workers are held BEFORE CreateIntent delegation = %d, want 0", got)
	}
	if got := recCount(t, h.inventoryDB, `SELECT COUNT(*) FROM stock_reservations WHERE order_no=? AND sku_id=?`, orderNo, skuID); got != 1 {
		t.Fatalf("Inventory reservation rows while both Workers are at CreateIntent = %d, want 1", got)
	}
	if got := recCount(t, h.inventoryDB, `SELECT COUNT(*) FROM seckill_order_stock WHERE order_no=? AND sku_id=?`, orderNo, skuID); got != 1 {
		t.Fatalf("Inventory seckill mapping rows while both Workers are at CreateIntent = %d, want 1", got)
	}

	gate.open()
	h.waitQualification(t, tokenHash, "ORDERED after two concurrent Workers", 20*time.Second, func(q recQualification) bool {
		return q.Status == "ORDERED" && q.OrderNo == orderNo && q.PaymentNo != ""
	})
	h.waitPaymentCalls(t, 2, 10*time.Second)
	recWaitFor(t, 10*time.Second, "one real Payment intent for the shared Order", func() (bool, error) {
		return h.paymentIntentRows(t, orderNo) == 1, nil
	})
	if got := h.orderRowsForToken(t, tokenHash); got != 1 {
		t.Fatalf("Order rows after two concurrent Workers = %d, want 1", got)
	}
	if got := recCount(t, h.inventoryDB, `SELECT COUNT(*) FROM stock_reservations WHERE order_no=? AND sku_id=?`, orderNo, skuID); got != 1 {
		t.Fatalf("Inventory reservation rows after two concurrent Workers = %d, want 1", got)
	}
	if got := recCount(t, h.inventoryDB, `SELECT COUNT(*) FROM seckill_order_stock WHERE order_no=? AND sku_id=?`, orderNo, skuID); got != 1 {
		t.Fatalf("Inventory seckill mapping rows after two concurrent Workers = %d, want 1", got)
	}
	holdRows, releaseHoldRows := h.holdLedgerRows(t, activityID, tokenHash)
	if holdRows != 1 || releaseHoldRows != 0 {
		t.Fatalf("seckill hold ledgers after two concurrent Workers = HOLD:%d RELEASE_HOLD:%d, want 1/0", holdRows, releaseHoldRows)
	}
	h.waitWorkerIdle(t, 20*time.Second)
	workerA.stop()
	workerB.stop()
	monitor.requireNoForbiddenStates(t, "two concurrent Workers for one valid command")
}

// TestSeckillRecoveryCrossServiceExpiryInventoryDisposition is T031 scenario 3
// with real migrations and the revised Inventory all-mapping ReleaseSeckillHold
// behavior. An orphan HELD mapping+reservation with no Order and a hold-only
// qualification are cleaned and reach EXPIRED. A mapping-without-reservation,
// an unknown mapping status, and duplicate ref mappings (on a separate
// historical no-index fixture created after the real migrations) all stay
// EXPIRING with zero stock/ledger/Redis movement.
func TestSeckillRecoveryCrossServiceExpiryInventoryDisposition(t *testing.T) {
	h := newRecHarness(t)
	const userID int64 = 7
	expired := time.Now().Add(-time.Minute)

	type scenario struct {
		name       string
		activityID int64
		skuID      int64
		tokenHash  string
		orderNo    string
		qualID     int64
		wantStatus string
		wantMap    int64
		wantRes    int64
		wantStates []string
	}
	var scenarios []scenario
	setup := func(label string) (activityID, skuID int64, tokenHash, orderNo string) {
		activityID, skuID, _ = h.createActiveActivity(t, 5)
		tokenHash = h.newTokenHash(label)
		h.holdQualification(t, activityID, tokenHash)
		h.seedMirror(t, activityID, userID, tokenHash, 4)
		return activityID, skuID, tokenHash, id.OrderForSeckill(tokenHash)
	}

	// Positive non-first batch candidates first (lower qualification ids).
	orphanAct, orphanSKU, orphanToken, orphanOrder := setup("orphan-held-mapping-reservation")
	ctx := context.Background()
	if _, err := h.inventoryClient.CreateSeckillReservation(ctx, &pb.CreateSeckillReservationRequest{
		ActivityId: orphanAct, OrderNo: orphanOrder, SkuId: orphanSKU, Quantity: 1,
		RefNo: orphanToken, TtlSeconds: 900,
	}); err != nil {
		t.Fatalf("create orphan seckill reservation/mapping: %v", err)
	}
	orphanID := h.seedQualification(t, orphanAct, userID, orphanToken, "ISSUED", "", "", expired, 1)
	scenarios = append(scenarios, scenario{
		name: "orphan held mapping+reservation", activityID: orphanAct, skuID: orphanSKU,
		tokenHash: orphanToken, orderNo: orphanOrder, qualID: orphanID, wantStatus: "EXPIRED", wantMap: 1, wantRes: 1,
		wantStates: []string{"RELEASED"},
	})

	holdAct, holdSKU, holdToken, holdOrder := setup("hold-only")
	holdID := h.seedQualification(t, holdAct, userID, holdToken, "ISSUED", "", "", expired, 1)
	scenarios = append(scenarios, scenario{
		name: "hold-only no mapping", activityID: holdAct, skuID: holdSKU,
		tokenHash: holdToken, orderNo: holdOrder, qualID: holdID, wantStatus: "EXPIRED", wantMap: 0, wantRes: 0,
	})

	mappingOnlyAct, mappingOnlySKU, mappingOnlyToken, mappingOnlyOrder := setup("mapping-without-reservation")
	if _, err := h.inventoryDB.Exec(`INSERT INTO seckill_order_stock
		(activity_id, order_no, sku_id, quantity, ref_no, status) VALUES (?, ?, ?, 1, ?, 'HELD')`,
		mappingOnlyAct, mappingOnlyOrder, mappingOnlySKU, mappingOnlyToken); err != nil {
		t.Fatalf("seed mapping without reservation: %v", err)
	}
	mappingOnlyID := h.seedQualification(t, mappingOnlyAct, userID, mappingOnlyToken, "ISSUED", "", "", expired, 1)
	scenarios = append(scenarios, scenario{
		name: "mapping without reservation", activityID: mappingOnlyAct, skuID: mappingOnlySKU,
		tokenHash: mappingOnlyToken, orderNo: mappingOnlyOrder, qualID: mappingOnlyID, wantStatus: "EXPIRING", wantMap: 1, wantRes: 0,
		wantStates: []string{"HELD"},
	})

	unknownAct, unknownSKU, unknownToken, unknownOrder := setup("unknown-mapping-status")
	if _, err := h.inventoryDB.Exec(`INSERT INTO seckill_order_stock
		(activity_id, order_no, sku_id, quantity, ref_no, status) VALUES (?, ?, ?, 1, ?, 'BROKEN')`,
		unknownAct, unknownOrder, unknownSKU, unknownToken); err != nil {
		t.Fatalf("seed unknown-status mapping: %v", err)
	}
	unknownID := h.seedQualification(t, unknownAct, userID, unknownToken, "ISSUED", "", "", expired, 1)
	scenarios = append(scenarios, scenario{
		name: "unknown mapping status", activityID: unknownAct, skuID: unknownSKU,
		tokenHash: unknownToken, orderNo: unknownOrder, qualID: unknownID, wantStatus: "EXPIRING", wantMap: 1, wantRes: 0,
		wantStates: []string{"BROKEN"},
	})

	dupAct, dupSKU, dupToken, dupOrder := setup("duplicate-mapping")
	h.dropSeckillRefUniqueIndex(t)
	for i, orderNo := range []string{dupOrder, dupOrder + "-EXTRA"} {
		if _, err := h.inventoryDB.Exec(`INSERT INTO seckill_order_stock
			(activity_id, order_no, sku_id, quantity, ref_no, status) VALUES (?, ?, ?, 1, ?, 'HELD')`,
			dupAct, orderNo, dupSKU, dupToken); err != nil {
			t.Fatalf("seed duplicate mapping %d: %v", i, err)
		}
	}
	dupID := h.seedQualification(t, dupAct, userID, dupToken, "ISSUED", "", "", expired, 1)
	scenarios = append(scenarios, scenario{
		name: "duplicate ref mapping", activityID: dupAct, skuID: dupSKU,
		tokenHash: dupToken, orderNo: dupOrder, qualID: dupID, wantStatus: "EXPIRING", wantMap: 2, wantRes: 0,
		wantStates: []string{"HELD", "HELD"},
	})

	if got := recCount(t, h.orderDB, `SELECT COUNT(*) FROM orders`); got != 0 {
		t.Fatalf("order rows before expiry = %d, want 0 (no Order exists for these qualifications)", got)
	}
	// All candidates are expired in the same batch; the positive rows have
	// lower qualification ids than the later negative rows, proving a non-first
	// guard is exercised rather than masked by the first successful item.
	for i := 1; i < len(scenarios); i++ {
		if scenarios[i].qualID <= scenarios[0].qualID {
			t.Fatalf("qualification id order does not put the positive first: %+v", scenarios)
		}
	}

	h.startSeckillExpiry(t, 25*time.Millisecond)
	for _, s := range scenarios {
		s := s
		h.waitQualificationStatus(t, s.tokenHash, s.wantStatus, 20*time.Second)
		qual := h.qualification(t, s.tokenHash)
		if qual.Status != s.wantStatus {
			t.Fatalf("%s: qualification status = %q, want %q", s.name, qual.Status, s.wantStatus)
		}
		if got := recCount(t, h.inventoryDB, `SELECT COUNT(*) FROM seckill_order_stock WHERE activity_id=? AND ref_no=?`, s.activityID, s.tokenHash); got != s.wantMap {
			t.Fatalf("%s: mapping rows = %d, want %d", s.name, got, s.wantMap)
		}
		if got := recCount(t, h.inventoryDB, `SELECT COUNT(*) FROM stock_reservations WHERE order_no=? AND sku_id=?`, s.orderNo, s.skuID); got != s.wantRes {
			t.Fatalf("%s: reservation rows = %d, want %d", s.name, got, s.wantRes)
		}
		states := h.mappingStatusesByRef(t, s.activityID, s.tokenHash)
		if strings.Join(states, ",") != strings.Join(s.wantStates, ",") {
			t.Fatalf("%s: mapping statuses = %v, want %v", s.name, states, s.wantStates)
		}
		holdLedger := h.ledgerCount(t, s.activityID, "HOLD", s.tokenHash)
		releaseHoldLedger := h.ledgerCount(t, s.activityID, "RELEASE_HOLD", s.tokenHash)
		releaseOrderLedger := h.ledgerCount(t, s.activityID, "RELEASE_ORDER", s.orderNo)
		if holdLedger != 1 {
			t.Fatalf("%s: HOLD ledger rows = %d, want 1", s.name, holdLedger)
		}
		available, held := h.bucketState(t, s.activityID)
		mirror := h.mirrorState(s.activityID, userID, s.tokenHash)
		switch s.wantStatus {
		case "EXPIRED":
			if s.wantMap == 1 && s.wantRes == 1 {
				// Orphan reservation path: ReleaseSeckillReservation releases the
				// only mapping; ReleaseSeckillHold then proves exactly one
				// RELEASED mapping and is a success no-op.
				if got := h.reservationStatus(t, s.orderNo, s.skuID); got != "RELEASED" {
					t.Fatalf("%s: reservation status after EXPIRED = %q, want RELEASED", s.name, got)
				}
				if releaseHoldLedger != 0 || releaseOrderLedger != 1 {
					t.Fatalf("%s: release ledgers after EXPIRED = RELEASE_HOLD:%d RELEASE_ORDER:%d, want 0/1",
						s.name, releaseHoldLedger, releaseOrderLedger)
				}
			} else {
				// Hold-only zero-mapping path: ReleaseSeckillHold releases the
				// ledger-held unit exactly once.
				if releaseHoldLedger != 1 || releaseOrderLedger != 0 {
					t.Fatalf("%s: release ledgers after EXPIRED = RELEASE_HOLD:%d RELEASE_ORDER:%d, want 1/0",
						s.name, releaseHoldLedger, releaseOrderLedger)
				}
			}
			if available != 5 || held != 0 {
				t.Fatalf("%s: bucket after EXPIRED = available:%d held:%d, want 5/0", s.name, available, held)
			}
			if mirror.Stock != 5 || mirror.UserPresent || mirror.TokenPresent {
				t.Fatalf("%s: Redis mirror after EXPIRED = %+v, want stock 5 with user/token removed", s.name, mirror)
			}
		case "EXPIRING":
			if releaseHoldLedger != 0 || releaseOrderLedger != 0 {
				t.Fatalf("%s: release ledgers while EXPIRING = RELEASE_HOLD:%d RELEASE_ORDER:%d, want 0/0",
					s.name, releaseHoldLedger, releaseOrderLedger)
			}
			if available != 4 || held != 1 {
				t.Fatalf("%s: bucket while EXPIRING = available:%d held:%d, want 4/1", s.name, available, held)
			}
			if mirror.Stock != 4 || !mirror.UserPresent || !mirror.TokenPresent {
				t.Fatalf("%s: Redis mirror while EXPIRING = %+v, want stock 4 with user/token retained", s.name, mirror)
			}
		}
	}
	if got := recCount(t, h.orderDB, `SELECT COUNT(*) FROM orders`); got != 0 {
		t.Fatalf("order rows after expiry = %d, want 0", got)
	}
}

// TestSeckillRecoveryCrossServiceRecoveryAndPaidPaths is T031 scenario 4/5:
// an ORDERING row with an empty order_no is recovered through the real
// operator ReplayDLQ + real Worker + real Payment; a legacy FAILED row with an
// existing Order is defensively repaired; a legacy EXPIRED+Order row is not
// resurrected by Worker, ReplayDLQ, order.cancelled, or order.paid; and a real
// order.paid produced by real Payment -> real Order projects ORDERING to
// ORDERED with the event payment_no and a duplicate is a true no-op.
func TestSeckillRecoveryCrossServiceRecoveryAndPaidPaths(t *testing.T) {
	h := newRecHarness(t)
	h.startOrderOutboxRelay(t, 25*time.Millisecond)
	h.startInventoryCancelledConsumer(t)
	h.startSeckillOrderConsumers(t)
	h.startSeckillExpiry(t, 25*time.Millisecond)

	ctx := context.Background()
	const userID int64 = 7
	future := time.Now().Add(10 * time.Minute)

	setup := func(label string) (activityID, skuID, priceCent int64, tokenHash, orderNo string) {
		activityID, skuID, priceCent = h.createActiveActivity(t, 5)
		tokenHash = h.newTokenHash(label)
		h.holdQualification(t, activityID, tokenHash)
		h.seedMirror(t, activityID, userID, tokenHash, 4)
		orderNo = id.OrderForSeckill(tokenHash)
		order := h.createSeckillOrder(t, activityID, userID, skuID, priceCent, tokenHash)
		if order.GetOrderNo() != orderNo {
			t.Fatalf("%s: pre-created Order = %q, want deterministic %q", label, order.GetOrderNo(), orderNo)
		}
		return
	}
	command := func(activityID, skuID, priceCent int64, tokenHash string) recOrderCommand {
		return recOrderCommand{
			ActivityID: activityID, UserID: userID, SKU: skuID, PriceCent: priceCent, Quantity: 1,
			TokenHash: tokenHash, AddressID: 1, ReceiverName: "Rec", ReceiverPhone: "1", ReceiverAddress: "R",
			ExpiresAtUnix: future.Unix(),
		}
	}
	requireUnchanged := func(context string, before, after recQualification) {
		t.Helper()
		if before != after {
			t.Fatalf("%s: qualification changed: before=%+v after=%+v", context, before, after)
		}
	}

	worker := h.startWorker(t, 4)

	// --- Empty-order_no ORDERING recovery via operator DLQ replay + Worker ---
	actA, skuA, priceA, tokenA, orderA := setup("empty-ordering")
	cmdA := command(actA, skuA, priceA, tokenA)
	h.seedQualification(t, actA, userID, tokenA, "ORDERING", "", "", future, 1)
	h.seedDLQ(t, cmdA, "seeded operator DLQ record for ORDERING with empty order_no")
	monitorA := h.monitorQualification(t, tokenA)
	replayA, err := h.seckillSvc.ReplayDLQ(ctx, &pb.ReplaySeckillDLQRequest{ActivityId: actA, Limit: 100})
	if err != nil {
		t.Fatalf("ReplayDLQ for empty-order_no ORDERING: %v", err)
	}
	if replayA.GetReplayed() != 1 || replayA.GetErrors() != "" {
		t.Fatalf("ReplayDLQ empty-order_no reply = replayed:%d skipped:%d errors:%q, want 1/0/empty",
			replayA.GetReplayed(), replayA.GetSkipped(), replayA.GetErrors())
	}
	h.waitQualification(t, tokenA, "ORDERED recovered from empty-order_no ORDERING", 20*time.Second, func(q recQualification) bool {
		return q.Status == "ORDERED" && q.OrderNo == orderA && q.PaymentNo != ""
	})
	h.waitDLQGone(t, actA, 10*time.Second)
	if got := h.orderRowsForToken(t, tokenA); got != 1 {
		t.Fatalf("empty-order_no recovery Order rows = %d, want 1", got)
	}
	if got := h.paymentIntentRows(t, orderA); got != 1 {
		t.Fatalf("empty-order_no recovery Payment intent rows = %d, want 1", got)
	}
	if got := recCount(t, h.inventoryDB, `SELECT COUNT(*) FROM stock_reservations WHERE order_no=? AND sku_id=?`, orderA, skuA); got != 1 {
		t.Fatalf("empty-order_no recovery reservation rows = %d, want 1", got)
	}
	if got := h.mappingStatus(t, orderA, skuA); got != "HELD" {
		t.Fatalf("empty-order_no recovery mapping status = %q, want HELD", got)
	}
	monitorA.requireNoForbiddenStates(t, "empty-order_no ORDERING recovery")

	// --- Legacy/external FAILED + existing Order defensive repair ---
	actB, skuB, priceB, tokenB, orderB := setup("legacy-failed-with-order")
	cmdB := command(actB, skuB, priceB, tokenB)
	h.seedQualification(t, actB, userID, tokenB, "FAILED", "", "", future, 1)
	h.publishCommand(t, cmdB)
	h.waitQualification(t, tokenB, "ORDERED after defensive repair of legacy FAILED+Order", 20*time.Second, func(q recQualification) bool {
		return q.Status == "ORDERED" && q.OrderNo == orderB && q.PaymentNo != ""
	})
	if got := h.orderRowsForToken(t, tokenB); got != 1 {
		t.Fatalf("legacy FAILED+Order repair Order rows = %d, want 1", got)
	}
	if got := h.paymentIntentRows(t, orderB); got != 1 {
		t.Fatalf("legacy FAILED+Order repair Payment intent rows = %d, want 1", got)
	}
	if got := recCount(t, h.inventoryDB, `SELECT COUNT(*) FROM stock_reservations WHERE order_no=? AND sku_id=?`, orderB, skuB); got != 1 {
		t.Fatalf("legacy FAILED+Order repair reservation rows = %d, want 1", got)
	}
	if got := recCount(t, h.inventoryDB, `SELECT COUNT(*) FROM seckill_order_stock WHERE order_no=? AND sku_id=?`, orderB, skuB); got != 1 {
		t.Fatalf("legacy FAILED+Order repair mapping rows = %d, want 1", got)
	}

	// --- Legacy EXPIRED + existing Order must remain unchanged ---
	actC, skuC, priceC, tokenC, orderC := setup("legacy-expired-with-order")
	cmdC := command(actC, skuC, priceC, tokenC)
	h.seedQualification(t, actC, userID, tokenC, "EXPIRED", orderC, "", time.Now().Add(-time.Minute), 5)
	beforeC := h.qualification(t, tokenC)
	h.seedDLQ(t, cmdC, "seeded legacy EXPIRED+Order DLQ record")
	dlqC := h.waitDLQRecord(t, actC, 0, 10*time.Second)
	replayC, err := h.seckillSvc.ReplayDLQ(ctx, &pb.ReplaySeckillDLQRequest{ActivityId: actC, Limit: 100})
	if err != nil {
		t.Fatalf("ReplayDLQ for legacy EXPIRED+Order: %v", err)
	}
	if replayC.GetReplayed() != 0 || replayC.GetSkipped() != 1 || replayC.GetErrors() != "" {
		t.Fatalf("ReplayDLQ legacy EXPIRED reply = replayed:%d skipped:%d errors:%q, want 0/1/empty",
			replayC.GetReplayed(), replayC.GetSkipped(), replayC.GetErrors())
	}
	retained, found, err := h.dlqRecord(actC, 0)
	if err != nil || !found || retained.Seq != dlqC.Seq {
		t.Fatalf("legacy EXPIRED DLQ record after skipped replay = found:%v seq:%d want seq:%d err:%v", found, retained.Seq, dlqC.Seq, err)
	}
	// A real Worker delivery for the legacy EXPIRED row records conflict/DLQ
	// but must not change the terminal qualification or create an Order/payment.
	h.publishCommand(t, cmdC)
	h.waitDLQRecord(t, actC, dlqC.Seq, 15*time.Second)
	requireUnchanged("after Worker conflict on legacy EXPIRED+Order", beforeC, h.qualification(t, tokenC))
	if got := h.orderRowsForToken(t, tokenC); got != 1 {
		t.Fatalf("legacy EXPIRED+Order Order rows = %d, want 1", got)
	}
	if got := h.paymentIntentRows(t, orderC); got != 0 {
		t.Fatalf("legacy EXPIRED+Order Payment intent rows = %d, want 0", got)
	}

	invDelivered, err := h.consumerDelivered(t, recMallStream, recInventoryCancelledDurable)
	if err != nil {
		t.Fatalf("read Inventory cancelled consumer delivered sequence before legacy cancel: %v", err)
	}
	secDelivered, err := h.consumerDelivered(t, recMallStream, recSeckillCancelledDurable)
	if err != nil {
		t.Fatalf("read Seckill cancelled consumer delivered sequence before legacy cancel: %v", err)
	}
	if _, err := h.orderClient.CancelOrder(ctx, &pb.CancelOrderRequest{
		OrderNo: orderC, Admin: true, Reason: "legacy EXPIRED audit-only scenario",
	}); err != nil {
		t.Fatalf("cancel Order for legacy EXPIRED scenario: %v", err)
	}
	h.waitOrderStatus(t, orderC, "CANCELLED", 15*time.Second)
	h.waitReservationStatus(t, orderC, skuC, "RELEASED", 15*time.Second)
	h.waitMappingStatus(t, orderC, skuC, "RELEASED", 15*time.Second)
	h.waitConsumerDelivered(t, recMallStream, recInventoryCancelledDurable, invDelivered, 15*time.Second)
	h.waitConsumerDelivered(t, recMallStream, recSeckillCancelledDurable, secDelivered, 15*time.Second)
	requireUnchanged("after real order.cancelled on legacy EXPIRED+Order", beforeC, h.qualification(t, tokenC))
	mirrorC := h.mirrorState(actC, userID, tokenC)
	if mirrorC.Stock != 4 || !mirrorC.UserPresent || !mirrorC.TokenPresent {
		t.Fatalf("legacy EXPIRED Redis mirror after order.cancelled = %+v, want stock 4 with user/token retained", mirrorC)
	}

	paidDelivered, err := h.consumerDelivered(t, recMallStream, recSeckillPaidDurable)
	if err != nil {
		t.Fatalf("read Seckill paid consumer delivered sequence before legacy order.paid: %v", err)
	}
	paidPayload, err := json.Marshal(map[string]any{
		"order_no": orderC, "user_id": userID, "payment_no": "PAY-LEGACY-EXPIRED",
	})
	if err != nil {
		t.Fatal(err)
	}
	h.publishRaw(t, "shop.order.paid.v1", paidPayload)
	h.waitConsumerDelivered(t, recMallStream, recSeckillPaidDurable, paidDelivered, 15*time.Second)
	requireUnchanged("after order.paid on legacy EXPIRED+Order", beforeC, h.qualification(t, tokenC))

	// --- Real order.paid projection produced by real Payment -> real Order ---
	actD, skuD, priceD, tokenD, orderD := setup("paid-projection")
	h.seedQualification(t, actD, userID, tokenD, "ORDERING", orderD, "", future, 1)
	monitorD := h.monitorQualification(t, tokenD)
	intent, err := h.paymentClient.CreateIntent(ctx, &pb.CreateIntentRequest{
		OrderNo: orderD, UserId: userID, AmountCent: priceD, Channel: "MOCK",
	})
	if err != nil {
		t.Fatalf("real Payment.CreateIntent for paid projection: %v", err)
	}
	if _, err := h.paymentClient.Callback(ctx, &pb.CallbackRequest{
		PaymentNo: intent.GetPaymentNo(), Channel: "MOCK", EventId: fmt.Sprintf("EV-%s", tokenD),
		AmountCent: priceD, Status: "SUCCEEDED",
	}); err != nil {
		t.Fatalf("real Payment.Callback for paid projection: %v", err)
	}
	h.waitOrderStatus(t, orderD, "PAID", 15*time.Second)
	paidQual := h.waitQualification(t, tokenD, "ORDERED from real order.paid", 20*time.Second, func(q recQualification) bool {
		return q.Status == "ORDERED" && q.OrderNo == orderD && q.PaymentNo == intent.GetPaymentNo()
	})
	if paidQual.Version < 2 {
		t.Fatalf("paid projection qualification version = %d, want >= 2 after event write", paidQual.Version)
	}
	if got := h.orderRowsForToken(t, tokenD); got != 1 {
		t.Fatalf("paid projection Order rows = %d, want 1", got)
	}
	if got := h.paymentIntentRows(t, orderD); got != 1 {
		t.Fatalf("paid projection Payment intent rows = %d, want 1", got)
	}
	if got := recCount(t, h.orderDB, `SELECT COUNT(*) FROM outbox_events WHERE aggregate_id=? AND event_type='order.paid'`, orderD); got != 1 {
		t.Fatalf("paid projection order.paid outbox rows = %d, want 1", got)
	}
	if got := h.reservationStatus(t, orderD, skuD); got != "CONFIRMED" {
		t.Fatalf("paid projection Inventory reservation status = %q, want CONFIRMED", got)
	}
	if got := h.mappingStatus(t, orderD, skuD); got != "CONFIRMED" {
		t.Fatalf("paid projection Inventory mapping status = %q, want CONFIRMED", got)
	}

	// Duplicate real order.paid: an already-ORDERED row is a true no-op (status,
	// payment_no, version and updated_at all stay frozen).
	orderPaidPayload := h.outboxPayload(t, "order.paid", orderD)
	beforeDup := h.qualification(t, tokenD)
	paidDelivered, err = h.consumerDelivered(t, recMallStream, recSeckillPaidDurable)
	if err != nil {
		t.Fatalf("read Seckill paid consumer delivered sequence before duplicate order.paid: %v", err)
	}
	h.publishRaw(t, "shop.order.paid.v1", orderPaidPayload)
	h.waitConsumerDelivered(t, recMallStream, recSeckillPaidDurable, paidDelivered, 15*time.Second)
	requireUnchanged("after duplicate real order.paid on ORDERED qualification", beforeDup, h.qualification(t, tokenD))
	monitorD.requireNoForbiddenStates(t, "real order.paid projection")

	h.waitWorkerIdle(t, 20*time.Second)
	worker.stop()
}
