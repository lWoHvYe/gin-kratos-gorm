package order

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"

	"gin-kratos-gorm/internal/platform/events"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"google.golang.org/grpc"
)

// serialPaymentPort serializes the shared fake for concurrent tests so
// `go test -race` sees no fake-internal data race.
type serialPaymentPort struct {
	*fakePaymentPort
	mu sync.Mutex
}

func (p *serialPaymentPort) GetIntent(ctx context.Context, in *pb.GetIntentRequest, opts ...grpc.CallOption) (*pb.Intent, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.fakePaymentPort.GetIntent(ctx, in, opts...)
}

type releaseTestItem struct {
	lineNo      int
	skuID       int64
	quantity    int64
	warehouseID int64
	paidCent    int64
	groupNo     string
}

// seedReleaseOrder writes the frozen order facts a refund admission needs.
func seedReleaseOrder(t *testing.T, db *sql.DB, orderNo string, totalCent, payCent int64, settlement string, items []releaseTestItem, permitState string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO orders
		(order_no,user_id,status,total_cent,discount_cent,promotion_discount_cent,applied_promotions_json,
		 freight_cent,pay_cent,paid_cent,settlement_payment_no,refunded_cent,refund_status,refund_state,
		 receiver_name,receiver_phone,receiver_address,quote_id,client_request_id,
		 allocation_frozen_at,allocation_hash,package_count,warehouse_count,expire_at,created_at)
		VALUES (?,1,'PAID',?,0,0,'[]',0,?,?,?,0,'','NONE','A','1','R','','',NOW(3),'h',1,1,NOW(3),NOW(3))`,
		orderNo, totalCent, payCent, payCent, settlement); err != nil {
		t.Fatalf("seed order %s: %v", orderNo, err)
	}
	for _, item := range items {
		if _, err := db.Exec(`INSERT INTO order_items
			(order_no,line_no,sku_id,name,quantity,warehouse_id,fulfillment_group_no,line_paid_cent,unit_paid_cent)
			VALUES (?,?,?,'x',?,?,?,?,?)`,
			orderNo, item.lineNo, item.skuID, item.quantity, item.warehouseID, item.groupNo, item.paidCent, item.paidCent); err != nil {
			t.Fatalf("seed order item %s/%d: %v", orderNo, item.lineNo, err)
		}
	}
	if permitState != "" {
		seedReleasePermit(t, db, orderNo, "G1", permitState)
	}
}

func seedReleaseGroup(t *testing.T, db *sql.DB, orderNo, groupNo string, seq int, status, refundState string, warehouseIDs ...int64) {
	t.Helper()
	warehouseID := int64(1)
	if len(warehouseIDs) > 0 {
		warehouseID = warehouseIDs[0]
	}
	if _, err := db.Exec(`INSERT INTO order_fulfillment_groups
		(group_no,order_no,seq,warehouse_id,status,refund_state,reservation_state,
		 freight_cent,freight_share_cent,version,created_at,updated_at)
		VALUES (?,?,?,?,?,?, 'HELD',0,0,1,NOW(3),NOW(3))`,
		groupNo, orderNo, seq, warehouseID, status, refundState); err != nil {
		t.Fatalf("seed group %s/%s: %v", orderNo, groupNo, err)
	}
}

func seedReleasePermit(t *testing.T, db *sql.DB, orderNo, groupNo, state string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO order_shipping_permits (order_no, fulfillment_group_no, state)
		VALUES (?,?,?)`, orderNo, groupNo, state); err != nil {
		t.Fatalf("seed permit %s/%s: %v", orderNo, groupNo, err)
	}
}

func markGroupRefunded(t *testing.T, db *sql.DB, orderNo, groupNo string) {
	t.Helper()
	if _, err := db.Exec(`UPDATE order_fulfillment_groups
		SET refund_state='REFUNDED', version=version+1 WHERE order_no=? AND group_no=?`,
		orderNo, groupNo); err != nil {
		t.Fatal(err)
	}
}

func loadRefundReleaseEvents(t *testing.T, db *sql.DB, orderNo string) []events.RefundReleaseRequested {
	t.Helper()
	rows, err := db.Query(`SELECT payload FROM outbox_events
		WHERE event_type = ? AND aggregate_id = ? ORDER BY id`, events.RefundReleaseEventType, orderNo)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []events.RefundReleaseRequested
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			t.Fatal(err)
		}
		if err := events.ValidateJSON(events.RefundReleaseEventType, raw); err != nil {
			t.Fatalf("stored release event violates the registry: %v", err)
		}
		var ev events.RefundReleaseRequested
		if err := json.Unmarshal(raw, &ev); err != nil {
			t.Fatal(err)
		}
		out = append(out, ev)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func refundAdmittedCount(t *testing.T, db *sql.DB, orderNo string) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM outbox_events
		WHERE event_type = 'order.refund_admitted' AND aggregate_id = ?`, orderNo).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func releaseAdmissionCount(t *testing.T, db *sql.DB, refundID string) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM order_refund_admissions WHERE refund_id=?`, refundID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestRefundReleaseSourceMapping(t *testing.T) {
	cases := []struct {
		in     string
		source string
		reason string
	}{
		{"tcc", events.RefundReleaseSourceTCC, events.RefundReleaseReasonTCCCompensation},
		{"system_zero", events.RefundReleaseSourceSystemZero, events.RefundReleaseReasonZeroAfterSale},
		{"system_shortage", events.RefundReleaseSourceSystemShortage, events.RefundReleaseReasonShortageRefund},
		{"aftersale", events.RefundReleaseSourceAfterSale, events.RefundReleaseReasonAfterSaleRefund},
	}
	for _, tc := range cases {
		source, reason, err := refundReleaseSource(tc.in)
		if err != nil {
			t.Fatalf("source %q rejected: %v", tc.in, err)
		}
		if source != tc.source || reason != tc.reason {
			t.Fatalf("source %q -> %s/%s, want %s/%s", tc.in, source, reason, tc.source, tc.reason)
		}
	}
	for _, raw := range []string{"", "  ", "payment", "legacy_expired", "unknown", "system"} {
		if _, _, err := refundReleaseSource(raw); err == nil {
			t.Fatalf("unsupported source %q was accepted", raw)
		} else if !strings.Contains(err.Error(), "REFUND_RELEASE_SOURCE_UNSUPPORTED") {
			t.Fatalf("source %q error = %v, want REFUND_RELEASE_SOURCE_UNSUPPORTED", raw, err)
		}
	}
}

// A multi-group PRE refund emits exactly one group-scoped request for the
// triggering group and must not include the sibling group's items.
func TestMultiGroupRefundWritesGroupScopedRelease(t *testing.T) {
	db := orderTestDB(t)
	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	svc.EnableSettlementClients(&fakePaymentPort{captured: 10000}, &fakeFulfillmentPort{status: "CANCELLED"})
	ctx := context.Background()
	seedReleaseOrder(t, db, "ORD-MULTI", 10000, 10000, "PAY-1", []releaseTestItem{
		{lineNo: 1, skuID: 1, quantity: 2, warehouseID: 1, paidCent: 6000, groupNo: "G1"},
		{lineNo: 2, skuID: 1, quantity: 1, warehouseID: 2, paidCent: 4000, groupNo: "G2"},
	}, "")
	seedReleaseGroup(t, db, "ORD-MULTI", "G1", 1, "ALLOCATED", refundStateNone, 1)
	seedReleaseGroup(t, db, "ORD-MULTI", "G2", 2, "ALLOCATED", refundStateNone, 2)
	reply, err := svc.AdmitRefund(ctx, &pb.AdmitRefundRequest{
		RefundId: "R-MULTI-G1", OrderNo: "ORD-MULTI", GroupNo: "G1", AmountCent: 6000, Source: "aftersale",
	})
	if err != nil {
		t.Fatal(err)
	}
	if reply.GetResult() != refundResultPre {
		t.Fatalf("result=%q, want PRE", reply.GetResult())
	}
	reply2, err := svc.AdmitRefund(ctx, &pb.AdmitRefundRequest{
		RefundId: "R-MULTI-G2", OrderNo: "ORD-MULTI", GroupNo: "G2", AmountCent: 4000, Source: "aftersale",
	})
	if err != nil {
		t.Fatal(err)
	}
	if reply2.GetResult() != refundResultPre {
		t.Fatalf("G2 result=%q, want PRE", reply2.GetResult())
	}
	releases := loadRefundReleaseEvents(t, db, "ORD-MULTI")
	if len(releases) != 2 {
		t.Fatalf("multi-group refund wrote %d release event(s), want 2", len(releases))
	}
	byGroup := make(map[string]events.RefundReleaseRequested, len(releases))
	for _, release := range releases {
		if release.ReleaseScope != events.RefundReleaseScopeGroupReservationFull ||
			release.GroupCount != 1 || len(release.CoveredGroupNos) != 1 ||
			release.CoveredGroupNos[0] != release.GroupNo {
			t.Fatalf("release = %+v, want group_reservation_full covering only GroupNo", release)
		}
		byGroup[release.GroupNo] = release
	}
	g1, ok := byGroup["G1"]
	if !ok || len(g1.Items) != 1 || g1.Items[0] != (events.RefundReleaseItem{SkuID: 1, Quantity: 2, WarehouseID: 1}) {
		t.Fatalf("G1 release = %+v", g1)
	}
	g2, ok := byGroup["G2"]
	if !ok || len(g2.Items) != 1 || g2.Items[0] != (events.RefundReleaseItem{SkuID: 1, Quantity: 1, WarehouseID: 2}) {
		t.Fatalf("G2 release = %+v", g2)
	}
	if refundAdmittedCount(t, db, "ORD-MULTI") != 2 {
		t.Fatalf("refund_admitted=%d, want 2", refundAdmittedCount(t, db, "ORD-MULTI"))
	}
}

// Concurrent refunds of two groups emit two independent scoped requests.
func TestMultiGroupConcurrentRefundsWriteGroupScopedReleases(t *testing.T) {
	db := orderTestDB(t)
	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	svc.EnableSettlementClients(&serialPaymentPort{fakePaymentPort: &fakePaymentPort{captured: 10000}}, &fakeFulfillmentPort{status: "CANCELLED"})
	ctx := context.Background()
	seedReleaseOrder(t, db, "ORD-MULTI-CONC", 10000, 10000, "PAY-1", []releaseTestItem{
		{lineNo: 1, skuID: 1, quantity: 1, warehouseID: 1, paidCent: 5000, groupNo: "G1"},
		{lineNo: 2, skuID: 2, quantity: 1, warehouseID: 2, paidCent: 5000, groupNo: "G2"},
	}, "")
	seedReleaseGroup(t, db, "ORD-MULTI-CONC", "G1", 1, "ALLOCATED", refundStateNone, 1)
	seedReleaseGroup(t, db, "ORD-MULTI-CONC", "G2", 2, "ALLOCATED", refundStateNone, 2)
	reqs := []*pb.AdmitRefundRequest{
		{RefundId: "R-MC-G1", OrderNo: "ORD-MULTI-CONC", GroupNo: "G1", AmountCent: 5000, Source: "aftersale"},
		{RefundId: "R-MC-G2", OrderNo: "ORD-MULTI-CONC", GroupNo: "G2", AmountCent: 5000, Source: "aftersale"},
	}
	var wg sync.WaitGroup
	errs := make([]error, len(reqs))
	for i, req := range reqs {
		wg.Add(1)
		go func(i int, req *pb.AdmitRefundRequest) {
			defer wg.Done()
			_, errs[i] = svc.AdmitRefund(ctx, req)
		}(i, req)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("admission %d: %v", i, err)
		}
	}
	releases := loadRefundReleaseEvents(t, db, "ORD-MULTI-CONC")
	if len(releases) != 2 {
		t.Fatalf("concurrent multi-group refund wrote %d release event(s), want 2", len(releases))
	}
	seen := map[string]bool{}
	for _, release := range releases {
		if release.ReleaseScope != events.RefundReleaseScopeGroupReservationFull ||
			release.GroupCount != 1 || len(release.CoveredGroupNos) != 1 {
			t.Fatalf("concurrent release = %+v", release)
		}
		if seen[release.GroupNo] {
			t.Fatalf("duplicate concurrent release for %s", release.GroupNo)
		}
		seen[release.GroupNo] = true
	}
	if !seen["G1"] || !seen["G2"] {
		t.Fatalf("concurrent releases = %+v", seen)
	}
}

func TestAdmitRefundSingleGroupEmitsImmediately(t *testing.T) {
	db := orderTestDB(t)
	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	svc.EnableSettlementClients(&fakePaymentPort{captured: 10000}, &fakeFulfillmentPort{status: "CANCELLED"})
	ctx := context.Background()
	seedReleaseOrder(t, db, "ORD-SINGLE", 10000, 10000, "PAY-1", []releaseTestItem{
		{lineNo: 1, skuID: 1, quantity: 1, warehouseID: 1, paidCent: 4000, groupNo: "G1"},
		{lineNo: 2, skuID: 2, quantity: 2, warehouseID: 3, paidCent: 6000, groupNo: "G1"},
	}, "")
	reply, err := svc.AdmitRefund(ctx, &pb.AdmitRefundRequest{
		RefundId: "R-SINGLE", OrderNo: "ORD-SINGLE", GroupNo: "G1", AmountCent: 10000, Source: "aftersale",
	})
	if err != nil {
		t.Fatal(err)
	}
	if reply.GetResult() != refundResultPre {
		t.Fatalf("result=%q", reply.GetResult())
	}
	releases := loadRefundReleaseEvents(t, db, "ORD-SINGLE")
	if len(releases) != 1 {
		t.Fatalf("release events=%d, want 1", len(releases))
	}
	if releases[0].GroupCount != 1 {
		t.Fatalf("group_count=%d, want 1", releases[0].GroupCount)
	}
	if len(releases[0].Items) != 2 ||
		releases[0].Items[0] != (events.RefundReleaseItem{SkuID: 1, Quantity: 1, WarehouseID: 1}) ||
		releases[0].Items[1] != (events.RefundReleaseItem{SkuID: 2, Quantity: 2, WarehouseID: 3}) {
		t.Fatalf("items=%+v", releases[0].Items)
	}
}

// Two active groups: both admissions defer, and the scan emits exactly one
// order-level release after both groups are refunded. Concurrent scans must not
// double append.
func TestAdmitRefundPostDoesNotWriteReleaseOutbox(t *testing.T) {
	db := orderTestDB(t)
	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	svc.EnableSettlementClients(&fakePaymentPort{captured: 10000}, &fakeFulfillmentPort{status: "ALREADY_SHIPPED"})
	ctx := context.Background()
	seedReleaseOrder(t, db, "ORD-POST", 10000, 10000, "PAY-1", []releaseTestItem{
		{lineNo: 1, skuID: 1, quantity: 1, warehouseID: 1, paidCent: 10000, groupNo: "G1"},
	}, permitConsumed)
	reply, err := svc.AdmitRefund(ctx, &pb.AdmitRefundRequest{
		RefundId: "R-POST", OrderNo: "ORD-POST", GroupNo: "G1", AmountCent: 10000, Source: "aftersale",
	})
	if err != nil {
		t.Fatal(err)
	}
	if reply.GetResult() != refundResultPost {
		t.Fatalf("result=%q, want POST", reply.GetResult())
	}
	if got := len(loadRefundReleaseEvents(t, db, "ORD-POST")); got != 0 {
		t.Fatalf("POST admission wrote %d release event(s)", got)
	}
}

// The release append runs inside the admission transaction: a failure rolls
// the whole admission back.
func TestAdmitRefundReleaseOutboxFailureRollsBackAdmission(t *testing.T) {
	db := orderTestDB(t)
	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	svc.EnableSettlementClients(&fakePaymentPort{captured: 10000}, &fakeFulfillmentPort{status: "CANCELLED"})
	ctx := context.Background()
	seedReleaseOrder(t, db, "ORD-ROLLBACK", 10000, 10000, "PAY-1", []releaseTestItem{
		{lineNo: 1, skuID: 1, quantity: 1, warehouseID: 1, paidCent: 10000, groupNo: "G1"},
	}, "")
	if _, err := db.Exec(`CREATE TRIGGER trg_block_refund_release BEFORE INSERT ON outbox_events
		FOR EACH ROW BEGIN
			IF NEW.event_type = 'inventory.refund_release_requested' THEN
				SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'injected release append failure';
			END IF;
		END`); err != nil {
		t.Fatalf("create failure trigger: %v", err)
	}
	t.Cleanup(func() { _, _ = db.Exec(`DROP TRIGGER IF EXISTS trg_block_refund_release`) })
	_, err := svc.AdmitRefund(ctx, &pb.AdmitRefundRequest{
		RefundId: "R-ROLLBACK", OrderNo: "ORD-ROLLBACK", GroupNo: "G1", AmountCent: 10000, Source: "aftersale",
	})
	if err == nil {
		t.Fatal("admission succeeded although the release append failed")
	}
	if n := releaseAdmissionCount(t, db, "R-ROLLBACK"); n != 0 {
		t.Fatalf("admission rows=%d, want 0", n)
	}
	if refundAdmittedCount(t, db, "ORD-ROLLBACK") != 0 {
		t.Fatal("refund_admitted leaked after rollback")
	}
	var permits int
	if err := db.QueryRow(`SELECT COUNT(*) FROM order_shipping_permits WHERE order_no='ORD-ROLLBACK'`).Scan(&permits); err != nil {
		t.Fatal(err)
	}
	if permits != 0 || len(loadRefundReleaseEvents(t, db, "ORD-ROLLBACK")) != 0 {
		t.Fatalf("rollback leaked permits=%d release=%d", permits, len(loadRefundReleaseEvents(t, db, "ORD-ROLLBACK")))
	}
}

func TestAdmitRefundSystemZeroWritesOrderLevelRelease(t *testing.T) {
	db := orderTestDB(t)
	payments := &fakePaymentPort{captured: 0}
	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	svc.EnableSettlementClients(payments, &fakeFulfillmentPort{status: "CANCELLED"})
	ctx := context.Background()
	seedZeroRefundOrder(t, db, "ORD-ZREL")
	req := &pb.AdmitRefundRequest{
		RefundId: "AS-ZREL", OrderNo: "ORD-ZREL", GroupNo: "G1", AmountCent: 0, Source: refundSourceSystemZero,
	}
	if _, err := svc.AdmitRefund(ctx, req); err != nil {
		t.Fatal(err)
	}
	releases := loadRefundReleaseEvents(t, db, "ORD-ZREL")
	if len(releases) != 1 {
		t.Fatalf("release events=%d, want 1", len(releases))
	}
	if releases[0].ReleaseScope != events.RefundReleaseScopeOrderReservationFull ||
		releases[0].GroupCount != 1 ||
		releases[0].Source != events.RefundReleaseSourceSystemZero {
		t.Fatalf("zero release = %+v", releases[0])
	}
	if payments.getCalls != 0 || payments.listCalls != 0 {
		t.Fatalf("zero release consulted Payment (get=%d list=%d)", payments.getCalls, payments.listCalls)
	}
	if _, err := svc.AdmitRefund(ctx, req); err != nil {
		t.Fatal(err)
	}
	if got := len(loadRefundReleaseEvents(t, db, "ORD-ZREL")); got != 1 {
		t.Fatalf("replay appended release events=%d, want 1", got)
	}
}

func TestAdmitRefundSystemZeroPostWritesNoReleaseOutbox(t *testing.T) {
	db := orderTestDB(t)
	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	svc.EnableSettlementClients(&fakePaymentPort{captured: 0}, &fakeFulfillmentPort{status: "ALREADY_SHIPPED"})
	ctx := context.Background()
	seedZeroRefundOrder(t, db, "ORD-ZPOST")
	seedReleasePermit(t, db, "ORD-ZPOST", "G1", permitConsumed)
	reply, err := svc.AdmitRefund(ctx, &pb.AdmitRefundRequest{
		RefundId: "AS-ZPOST", OrderNo: "ORD-ZPOST", GroupNo: "G1", AmountCent: 0, Source: refundSourceSystemZero,
	})
	if err != nil {
		t.Fatal(err)
	}
	if reply.GetResult() != refundResultPost {
		t.Fatalf("result=%q, want POST", reply.GetResult())
	}
	if got := len(loadRefundReleaseEvents(t, db, "ORD-ZPOST")); got != 0 {
		t.Fatalf("zero POST wrote %d release event(s)", got)
	}
}

func TestAdmitRefundRemoteAdmissionPreWritesOrderLevelRelease(t *testing.T) {
	db := orderTestDB(t)
	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	svc.EnableSettlementClients(&fakePaymentPort{captured: 10000}, &fakeFulfillmentPort{status: "CANCELLED"})
	ctx := context.Background()
	seedReleaseOrder(t, db, "ORD-REMOTE", 10000, 10000, "PAY-1", []releaseTestItem{
		{lineNo: 1, skuID: 1, quantity: 1, warehouseID: 1, paidCent: 10000, groupNo: "G1"},
	}, permitConsumed)
	reply, err := svc.AdmitRefund(ctx, &pb.AdmitRefundRequest{
		RefundId: "R-REMOTE", OrderNo: "ORD-REMOTE", GroupNo: "G1", AmountCent: 10000, Source: "aftersale",
	})
	if err != nil {
		t.Fatal(err)
	}
	if reply.GetResult() != refundResultPre {
		t.Fatalf("result=%q, want PRE", reply.GetResult())
	}
	releases := loadRefundReleaseEvents(t, db, "ORD-REMOTE")
	if len(releases) != 1 || releases[0].ReleaseScope != events.RefundReleaseScopeOrderReservationFull {
		t.Fatalf("remote PRE release=%+v", releases)
	}
}

func TestAdmitRefundUnsupportedReleaseSourceRejects(t *testing.T) {
	db := orderTestDB(t)
	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	svc.EnableSettlementClients(&fakePaymentPort{captured: 10000}, &fakeFulfillmentPort{status: "CANCELLED"})
	ctx := context.Background()
	seedReleaseOrder(t, db, "ORD-SRC", 10000, 10000, "PAY-1", []releaseTestItem{
		{lineNo: 1, skuID: 1, quantity: 1, warehouseID: 1, paidCent: 10000, groupNo: "G1"},
	}, "")
	for _, source := range []string{"payment", "legacy_expired", "unknown", "system"} {
		refundID := "R-SRC-" + source
		_, err := svc.AdmitRefund(ctx, &pb.AdmitRefundRequest{
			RefundId: refundID, OrderNo: "ORD-SRC", GroupNo: "G1", AmountCent: 10000, Source: source,
		})
		if err == nil || !strings.Contains(err.Error(), "REFUND_RELEASE_SOURCE_UNSUPPORTED") {
			t.Fatalf("source %q error = %v", source, err)
		}
		if n := releaseAdmissionCount(t, db, refundID); n != 0 {
			t.Fatalf("source %q leaked admissions=%d", source, n)
		}
	}
	if refundAdmittedCount(t, db, "ORD-SRC") != 0 || len(loadRefundReleaseEvents(t, db, "ORD-SRC")) != 0 {
		t.Fatal("unsupported source wrote release/refund_admitted rows")
	}
}

func TestAdmitRefundEmptySourceDefaultsToAfterSale(t *testing.T) {
	db := orderTestDB(t)
	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	svc.EnableSettlementClients(&fakePaymentPort{captured: 10000}, &fakeFulfillmentPort{status: "CANCELLED"})
	ctx := context.Background()
	seedReleaseOrder(t, db, "ORD-EMPTY-SRC", 10000, 10000, "PAY-1", []releaseTestItem{
		{lineNo: 1, skuID: 1, quantity: 1, warehouseID: 1, paidCent: 10000, groupNo: "G1"},
	}, "")
	reply, err := svc.AdmitRefund(ctx, &pb.AdmitRefundRequest{
		RefundId: "R-EMPTY-SRC", OrderNo: "ORD-EMPTY-SRC", GroupNo: "G1", AmountCent: 10000, Source: "",
	})
	if err != nil {
		t.Fatal(err)
	}
	if reply.GetResult() != refundResultPre {
		t.Fatalf("empty source result=%q, want PRE", reply.GetResult())
	}
	releases := loadRefundReleaseEvents(t, db, "ORD-EMPTY-SRC")
	if len(releases) != 1 || releases[0].Source != events.RefundReleaseSourceAfterSale {
		t.Fatalf("empty source release=%+v", releases)
	}
	var source string
	if err := db.QueryRow(`SELECT source FROM refund_applications WHERE refund_id = 'R-EMPTY-SRC'`).Scan(&source); err != nil {
		t.Fatal(err)
	}
	if source != "aftersale" {
		t.Fatalf("empty source application source=%q, want aftersale", source)
	}
}

func TestAdmitRefundSystemShortageSource(t *testing.T) {
	db := orderTestDB(t)
	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	svc.EnableSettlementClients(&fakePaymentPort{captured: 10000}, &fakeFulfillmentPort{status: "CANCELLED"})
	ctx := context.Background()
	seedReleaseOrder(t, db, "ORD-SHORT", 10000, 10000, "PAY-1", []releaseTestItem{
		{lineNo: 1, skuID: 1, quantity: 1, warehouseID: 1, paidCent: 10000, groupNo: "G1"},
	}, "")
	if _, err := svc.AdmitRefund(ctx, &pb.AdmitRefundRequest{
		RefundId: "R-SHORT", OrderNo: "ORD-SHORT", GroupNo: "G1", AmountCent: 10000, Source: "system_shortage",
	}); err != nil {
		t.Fatal(err)
	}
	releases := loadRefundReleaseEvents(t, db, "ORD-SHORT")
	if len(releases) != 1 || releases[0].Source != events.RefundReleaseSourceSystemShortage ||
		releases[0].Reason != events.RefundReleaseReasonShortageRefund {
		t.Fatalf("shortage release=%+v", releases)
	}
}

// The deferred scan reconstructs system_shortage from the resolved shortage
// case when there is no refund_applications row.
func TestAdmitRefundMissingWarehouseRejectsRelease(t *testing.T) {
	db := orderTestDB(t)
	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	svc.EnableSettlementClients(&fakePaymentPort{captured: 10000}, &fakeFulfillmentPort{status: "CANCELLED"})
	ctx := context.Background()
	seedReleaseOrder(t, db, "ORD-NOWH", 10000, 10000, "PAY-1", []releaseTestItem{
		{lineNo: 1, skuID: 1, quantity: 1, warehouseID: 0, paidCent: 10000, groupNo: "G1"},
	}, "")
	if _, err := svc.AdmitRefund(ctx, &pb.AdmitRefundRequest{
		RefundId: "R-NOWH", OrderNo: "ORD-NOWH", GroupNo: "G1", AmountCent: 10000, Source: "aftersale",
	}); err == nil {
		t.Fatal("admission succeeded without warehouse_id")
	}
	if releaseAdmissionCount(t, db, "R-NOWH") != 0 || len(loadRefundReleaseEvents(t, db, "ORD-NOWH")) != 0 {
		t.Fatal("missing warehouse leaked admission/release")
	}
}

func TestAdmitRefundMissingGroupRejectsRelease(t *testing.T) {
	db := orderTestDB(t)
	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	svc.EnableSettlementClients(&fakePaymentPort{captured: 10000}, &fakeFulfillmentPort{status: "CANCELLED"})
	ctx := context.Background()
	seedReleaseOrder(t, db, "ORD-NOGROUP", 10000, 10000, "PAY-1", []releaseTestItem{
		{lineNo: 1, skuID: 1, quantity: 1, warehouseID: 1, paidCent: 10000, groupNo: ""},
	}, "")
	if _, err := svc.AdmitRefund(ctx, &pb.AdmitRefundRequest{
		RefundId: "R-NOGROUP", OrderNo: "ORD-NOGROUP", GroupNo: "G1", AmountCent: 10000, Source: "aftersale",
	}); err == nil {
		t.Fatal("admission succeeded without fulfillment_group_no")
	}
	if releaseAdmissionCount(t, db, "R-NOGROUP") != 0 || len(loadRefundReleaseEvents(t, db, "ORD-NOGROUP")) != 0 {
		t.Fatal("missing group leaked admission/release")
	}
}

func TestAdmitRefundNoOrderItemsFailsClosed(t *testing.T) {
	db := orderTestDB(t)
	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	svc.EnableSettlementClients(&fakePaymentPort{captured: 10000}, &fakeFulfillmentPort{status: "CANCELLED"})
	ctx := context.Background()
	seedReleaseOrder(t, db, "ORD-NOITEM", 10000, 10000, "PAY-1", nil, "")
	if _, err := db.Exec(`INSERT INTO order_fulfillment_groups
		(group_no,order_no,seq,warehouse_id,status,reservation_state,freight_cent,freight_share_cent,version,created_at,updated_at)
		VALUES ('G1','ORD-NOITEM',1,1,'ALLOCATED','HELD',500,500,1,NOW(3),NOW(3))`); err != nil {
		t.Fatal(err)
	}
	_, err := svc.AdmitRefund(ctx, &pb.AdmitRefundRequest{
		RefundId: "R-NOITEM", OrderNo: "ORD-NOITEM", GroupNo: "G1", AmountCent: 500, Source: "aftersale",
	})
	if err == nil || !strings.Contains(err.Error(), "no order items") {
		t.Fatalf("error=%v, want no-order-items fail-closed", err)
	}
	if releaseAdmissionCount(t, db, "R-NOITEM") != 0 || len(loadRefundReleaseEvents(t, db, "ORD-NOITEM")) != 0 {
		t.Fatal("no-items admission leaked rows")
	}
}

// Zero-amount multi-group refunds use the same group-scoped physical-release
// path (only the triggering group; zero only skips Payment).
func TestMultiGroupZeroRefundWritesGroupScopedRelease(t *testing.T) {
	db := orderTestDB(t)
	payments := &fakePaymentPort{captured: 0}
	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	svc.EnableSettlementClients(payments, &fakeFulfillmentPort{status: "CANCELLED"})
	ctx := context.Background()
	seedZeroRefundOrder(t, db, "ORD-ZMULTI")
	if _, err := db.Exec(`INSERT INTO order_items
		(order_no,line_no,sku_id,name,quantity,warehouse_id,fulfillment_group_no,line_paid_cent,unit_paid_cent)
		VALUES ('ORD-ZMULTI',2,2,'x',1,2,'G2',0,0)`); err != nil {
		t.Fatal(err)
	}
	seedReleaseGroup(t, db, "ORD-ZMULTI", "G1", 1, "ALLOCATED", refundStateNone, 1)
	seedReleaseGroup(t, db, "ORD-ZMULTI", "G2", 2, "ALLOCATED", refundStateNone, 2)
	reply, err := svc.AdmitRefund(ctx, &pb.AdmitRefundRequest{
		RefundId: "AS-ZMULTI", OrderNo: "ORD-ZMULTI", GroupNo: "G1", AmountCent: 0, Source: refundSourceSystemZero,
	})
	if err != nil {
		t.Fatal(err)
	}
	if reply.GetState() != refundApplicationDone || reply.GetResult() != refundResultPre {
		t.Fatalf("zero multi admission=%s/%s, want DONE/PRE", reply.GetState(), reply.GetResult())
	}
	releases := loadRefundReleaseEvents(t, db, "ORD-ZMULTI")
	if len(releases) != 1 {
		t.Fatalf("multi-group zero refund wrote %d release event(s), want 1", len(releases))
	}
	release := releases[0]
	if release.ReleaseScope != events.RefundReleaseScopeGroupReservationFull ||
		release.GroupNo != "G1" || release.Source != events.RefundReleaseSourceSystemZero ||
		len(release.CoveredGroupNos) != 1 || release.CoveredGroupNos[0] != "G1" ||
		len(release.Items) != 1 || release.Items[0] != (events.RefundReleaseItem{SkuID: 1, Quantity: 1, WarehouseID: 1}) {
		t.Fatalf("multi-group zero release = %+v", release)
	}
	if payments.getCalls != 0 || payments.listCalls != 0 {
		t.Fatalf("zero refund consulted Payment (get=%d list=%d)", payments.getCalls, payments.listCalls)
	}
}

func TestMultiGroupOtherPRESourcesEmitGroupScope(t *testing.T) {
	cases := []struct {
		source string
		reason string
	}{
		{source: refundApplicationSourceTCC, reason: events.RefundReleaseReasonTCCCompensation},
		{source: "system_shortage", reason: events.RefundReleaseReasonShortageRefund},
	}
	for _, tc := range cases {
		t.Run(tc.source, func(t *testing.T) {
			db := orderTestDB(t)
			svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
			svc.EnableSettlementClients(&fakePaymentPort{captured: 10000}, &fakeFulfillmentPort{status: "CANCELLED"})
			ctx := context.Background()
			orderNo := "ORD-MULTI-SRC-" + strings.ToUpper(tc.source)
			seedReleaseOrder(t, db, orderNo, 10000, 10000, "PAY-1", []releaseTestItem{
				{lineNo: 1, skuID: 1, quantity: 1, warehouseID: 1, paidCent: 6000, groupNo: "G1"},
				{lineNo: 2, skuID: 2, quantity: 1, warehouseID: 2, paidCent: 4000, groupNo: "G2"},
			}, "")
			seedReleaseGroup(t, db, orderNo, "G1", 1, "ALLOCATED", refundStateNone, 1)
			seedReleaseGroup(t, db, orderNo, "G2", 2, "ALLOCATED", refundStateNone, 2)
			req := &pb.AdmitRefundRequest{
				RefundId: "R-" + tc.source, OrderNo: orderNo, GroupNo: "G1", AmountCent: 6000, Source: tc.source,
			}
			if tc.source == refundApplicationSourceTCC {
				req.BatchId = "B-" + tc.source
			}
			reply, err := svc.AdmitRefund(ctx, req)
			if err != nil {
				t.Fatal(err)
			}
			if reply.GetResult() != refundResultPre {
				t.Fatalf("result=%q, want PRE", reply.GetResult())
			}
			releases := loadRefundReleaseEvents(t, db, orderNo)
			if len(releases) != 1 {
				t.Fatalf("release events=%d, want 1", len(releases))
			}
			release := releases[0]
			if release.ReleaseScope != events.RefundReleaseScopeGroupReservationFull ||
				release.GroupNo != "G1" || release.Source != tc.source || release.Reason != tc.reason ||
				len(release.CoveredGroupNos) != 1 || release.CoveredGroupNos[0] != "G1" {
				t.Fatalf("source release = %+v", release)
			}
		})
	}
}

func TestMultiGroupRefundReplayAfterOutboxCleanupDoesNotAppend(t *testing.T) {
	db := orderTestDB(t)
	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	svc.EnableSettlementClients(&fakePaymentPort{captured: 10000}, &fakeFulfillmentPort{status: "CANCELLED"})
	ctx := context.Background()
	seedReleaseOrder(t, db, "ORD-MULTI-REPLAY", 10000, 10000, "PAY-1", []releaseTestItem{
		{lineNo: 1, skuID: 1, quantity: 1, warehouseID: 1, paidCent: 6000, groupNo: "G1"},
		{lineNo: 2, skuID: 2, quantity: 1, warehouseID: 2, paidCent: 4000, groupNo: "G2"},
	}, "")
	seedReleaseGroup(t, db, "ORD-MULTI-REPLAY", "G1", 1, "ALLOCATED", refundStateNone, 1)
	seedReleaseGroup(t, db, "ORD-MULTI-REPLAY", "G2", 2, "ALLOCATED", refundStateNone, 2)
	req := &pb.AdmitRefundRequest{
		RefundId: "R-MULTI-REPLAY", OrderNo: "ORD-MULTI-REPLAY", GroupNo: "G1", AmountCent: 6000, Source: "aftersale",
	}
	first, err := svc.AdmitRefund(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	if first.GetResult() != refundResultPre || len(loadRefundReleaseEvents(t, db, "ORD-MULTI-REPLAY")) != 1 {
		t.Fatalf("first admission/release = %+v / %d", first.GetResult(), len(loadRefundReleaseEvents(t, db, "ORD-MULTI-REPLAY")))
	}
	// Simulate the outbox cleanup: the outbox is delivery state, not the
	// idempotency ledger. A terminal admission replay must still not append.
	if _, err := db.Exec(`DELETE FROM outbox_events WHERE event_type = ? AND aggregate_id = ?`,
		events.RefundReleaseEventType, "ORD-MULTI-REPLAY"); err != nil {
		t.Fatal(err)
	}
	if got := len(loadRefundReleaseEvents(t, db, "ORD-MULTI-REPLAY")); got != 0 {
		t.Fatalf("release rows after cleanup=%d, want 0", got)
	}
	replay, err := svc.AdmitRefund(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	if replay.GetResult() != refundResultPre {
		t.Fatalf("replay result=%q, want PRE terminal", replay.GetResult())
	}
	if got := len(loadRefundReleaseEvents(t, db, "ORD-MULTI-REPLAY")); got != 0 {
		t.Fatalf("terminal replay appended %d release event(s) after outbox cleanup", got)
	}
}

func TestMultiGroupReleaseFailsClosedOnInvalidGroupShape(t *testing.T) {
	cases := []struct {
		name  string
		setup func(*testing.T, *sql.DB, string)
	}{
		{
			name: "missing group row",
			setup: func(t *testing.T, db *sql.DB, orderNo string) {
				seedReleaseGroup(t, db, orderNo, "G2", 2, "ALLOCATED", refundStateNone, 2)
			},
		},
		{
			name: "group warehouse mismatches item",
			setup: func(t *testing.T, db *sql.DB, orderNo string) {
				seedReleaseGroup(t, db, orderNo, "G1", 1, "ALLOCATED", refundStateNone, 2)
				seedReleaseGroup(t, db, orderNo, "G2", 2, "ALLOCATED", refundStateNone, 2)
			},
		},
		{
			name: "group warehouse missing",
			setup: func(t *testing.T, db *sql.DB, orderNo string) {
				seedReleaseGroup(t, db, orderNo, "G1", 1, "ALLOCATED", refundStateNone, 0)
				seedReleaseGroup(t, db, orderNo, "G2", 2, "ALLOCATED", refundStateNone, 2)
			},
		},
		{
			name: "group has no items",
			setup: func(t *testing.T, db *sql.DB, orderNo string) {
				seedReleaseGroup(t, db, orderNo, "G1", 1, "ALLOCATED", refundStateNone, 1)
				seedReleaseGroup(t, db, orderNo, "G2", 2, "ALLOCATED", refundStateNone, 2)
				if _, err := db.Exec(`DELETE FROM order_items WHERE order_no = ? AND fulfillment_group_no = 'G1'`, orderNo); err != nil {
					t.Fatal(err)
				}
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db := orderTestDB(t)
			svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
			svc.EnableSettlementClients(&fakePaymentPort{captured: 10000}, &fakeFulfillmentPort{status: "CANCELLED"})
			ctx := context.Background()
			orderNo := "ORD-MULTI-BAD"
			refundID := "R-MULTI-BAD"
			seedReleaseOrder(t, db, orderNo, 10000, 10000, "PAY-BAD", []releaseTestItem{
				{lineNo: 1, skuID: 1, quantity: 1, warehouseID: 1, paidCent: 6000, groupNo: "G1"},
				{lineNo: 2, skuID: 2, quantity: 1, warehouseID: 2, paidCent: 4000, groupNo: "G2"},
			}, "")
			tc.setup(t, db, orderNo)
			if _, err := svc.AdmitRefund(ctx, &pb.AdmitRefundRequest{
				RefundId: refundID, OrderNo: orderNo, GroupNo: "G1", AmountCent: 6000, Source: "aftersale",
			}); err == nil {
				t.Fatal("admission succeeded on invalid group shape")
			}
			if got := releaseAdmissionCount(t, db, refundID); got != 0 {
				t.Fatalf("invalid group shape leaked %d admission row(s)", got)
			}
			if got := len(loadRefundReleaseEvents(t, db, orderNo)); got != 0 {
				t.Fatalf("invalid group shape wrote %d release event(s)", got)
			}
		})
	}
}

func TestMultiGroupPostDoesNotWriteReleaseOutbox(t *testing.T) {
	db := orderTestDB(t)
	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	svc.EnableSettlementClients(&fakePaymentPort{captured: 10000}, &fakeFulfillmentPort{status: "ALREADY_SHIPPED"})
	ctx := context.Background()
	seedReleaseOrder(t, db, "ORD-MULTI-POST", 10000, 10000, "PAY-MULTI-POST", []releaseTestItem{
		{lineNo: 1, skuID: 1, quantity: 1, warehouseID: 1, paidCent: 6000, groupNo: "G1"},
		{lineNo: 2, skuID: 2, quantity: 1, warehouseID: 2, paidCent: 4000, groupNo: "G2"},
	}, permitConsumed)
	reply, err := svc.AdmitRefund(ctx, &pb.AdmitRefundRequest{
		RefundId: "R-MULTI-POST", OrderNo: "ORD-MULTI-POST", GroupNo: "G1", AmountCent: 6000, Source: "aftersale",
	})
	if err != nil {
		t.Fatal(err)
	}
	if reply.GetResult() != refundResultPost {
		t.Fatalf("result=%q, want POST", reply.GetResult())
	}
	if got := len(loadRefundReleaseEvents(t, db, "ORD-MULTI-POST")); got != 0 {
		t.Fatalf("multi-group POST wrote %d release event(s)", got)
	}
}

func TestMultiGroupReviewRequiredDoesNotWriteReleaseOutbox(t *testing.T) {
	db := orderTestDB(t)
	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	svc.EnableSettlementClients(&fakePaymentPort{captured: 10000}, &fakeFulfillmentPort{status: probeStatusNoWaybill})
	ctx := context.Background()
	seedReleaseOrder(t, db, "ORD-MULTI-REVIEW", 10000, 10000, "PAY-MULTI-REVIEW", []releaseTestItem{
		{lineNo: 1, skuID: 1, quantity: 1, warehouseID: 1, paidCent: 6000, groupNo: "G1"},
		{lineNo: 2, skuID: 2, quantity: 1, warehouseID: 2, paidCent: 4000, groupNo: "G2"},
	}, permitConsumed)
	_, err := svc.AdmitRefund(ctx, &pb.AdmitRefundRequest{
		RefundId: "R-MULTI-REVIEW", OrderNo: "ORD-MULTI-REVIEW", GroupNo: "G1", AmountCent: 6000, Source: "aftersale",
	})
	if err == nil || !strings.Contains(err.Error(), "REFUND_ADMISSION_CONFLICT") {
		t.Fatalf("review admission error=%v, want REFUND_ADMISSION_CONFLICT", err)
	}
	if got := len(loadRefundReleaseEvents(t, db, "ORD-MULTI-REVIEW")); got != 0 {
		t.Fatalf("multi-group REVIEW wrote %d release event(s)", got)
	}
}
