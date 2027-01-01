package order

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"
	"time"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"google.golang.org/grpc/metadata"
)

func ensureBarrierTable(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec(`CREATE DATABASE IF NOT EXISTS dtm_barrier CHARACTER SET utf8mb4`); err != nil {
		if strings.Contains(err.Error(), "Access denied") {
			t.Skipf("dtm_barrier database requires CREATE privilege: %v", err)
		}
		t.Fatalf("create dtm_barrier database: %v", err)
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS dtm_barrier.barrier (
		id BIGINT NOT NULL AUTO_INCREMENT,
		trans_type VARCHAR(45) NOT NULL DEFAULT '',
		gid VARCHAR(128) NOT NULL DEFAULT '',
		branch_id VARCHAR(128) NOT NULL DEFAULT '',
		op VARCHAR(45) NOT NULL DEFAULT '',
		barrier_id VARCHAR(45) NOT NULL DEFAULT '',
		reason VARCHAR(45) NOT NULL DEFAULT '',
		create_time DATETIME(3) NULL,
		update_time DATETIME(3) NULL,
		PRIMARY KEY (id),
		UNIQUE KEY uk_barrier (gid, branch_id, op, barrier_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		t.Fatalf("create dtm_barrier.barrier: %v", err)
	}
	// The barrier table is global; clear only this package's synthetic gids so
	// repeated runs start from a clean slate without touching other suites.
	if _, err := db.Exec(`DELETE FROM dtm_barrier.barrier WHERE gid LIKE 'inner-test-%' OR gid LIKE 'inner-seed-%'`); err != nil {
		t.Fatalf("clean dtm_barrier rows: %v", err)
	}
}

func branchContext(gid, branchID, op, clientRequestID string) context.Context {
	md := metadata.Pairs(
		"dtm-gid", gid,
		"dtm-trans_type", "saga",
		"dtm-branch_id", branchID,
		"dtm-op", op,
		"dtm-dtm", "127.0.0.1:36790",
	)
	if clientRequestID != "" {
		md.Set("x-client-request-id", clientRequestID)
	}
	return metadata.NewIncomingContext(context.Background(), md)
}

func innerRequestForTest(orderNo string) *pb.CreateOrderInnerRequest {
	quote := sagaQuote()
	quote.CouponId = ""
	return buildCreateOrderInner(orderNo, createOrderInput{
		UserID: 7, QuoteID: quote.GetQuoteId(),
		ReceiverName: "R", ReceiverPhone: "13800000000", ReceiverAddress: "Shanghai",
	}, quote, time.Now().Add(15*time.Minute))
}

func TestCreateOrderInnerIsBranchOnlyAndIdempotent(t *testing.T) {
	db := orderTestDB(t)
	ensureBarrierTable(t, db)
	svc := settlementService(db)
	inner := innerRequestForTest("ORD-INNER-1")

	if _, err := svc.CreateOrderInner(context.Background(), inner); err == nil {
		t.Fatal("CreateOrderInner outside a DTM branch must fail")
	}
	var one int
	if err := db.QueryRow(`SELECT 1 FROM orders WHERE order_no = 'ORD-INNER-1'`).Scan(&one); err == nil {
		t.Fatal("rejected branch wrote an order")
	}

	gid := fmt.Sprintf("inner-test-%d", time.Now().UnixNano())
	ctx := branchContext(gid, "01", "action", "client-inner")
	got, err := svc.CreateOrderInner(ctx, inner)
	if err != nil {
		t.Fatal(err)
	}
	if got.GetOrderNo() != "ORD-INNER-1" || got.GetStatus() != statusPendingPayment {
		t.Fatalf("created order = %+v", got)
	}
	var items, groups, outbox int
	if err := db.QueryRow(`SELECT COUNT(*) FROM order_items WHERE order_no = 'ORD-INNER-1'`).Scan(&items); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM order_fulfillment_groups WHERE order_no = 'ORD-INNER-1'`).Scan(&groups); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM outbox_events WHERE aggregate_id = 'ORD-INNER-1' AND event_type = 'order.created'`).Scan(&outbox); err != nil {
		t.Fatal(err)
	}
	var snapshots, statusLogs int
	if err := db.QueryRow(`SELECT COUNT(*) FROM order_allocation_snapshots WHERE order_no = 'ORD-INNER-1'`).Scan(&snapshots); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM order_status_logs WHERE order_no = 'ORD-INNER-1'`).Scan(&statusLogs); err != nil {
		t.Fatal(err)
	}
	if items != 1 || groups != 1 || outbox != 1 || snapshots != 1 || statusLogs != 1 {
		t.Fatalf("inner side effects = items %d / groups %d / outbox %d / snapshots %d / logs %d, want 1/1/1/1/1",
			items, groups, outbox, snapshots, statusLogs)
	}
	var clientRequestID string
	if err := db.QueryRow(`SELECT client_request_id FROM orders WHERE order_no = 'ORD-INNER-1'`).Scan(&clientRequestID); err != nil {
		t.Fatal(err)
	}
	if clientRequestID != "client-inner" {
		t.Fatalf("client_request_id = %q, want the branch header", clientRequestID)
	}

	// A repeated branch call is a barrier no-op and returns the same order.
	again, err := svc.CreateOrderInner(ctx, inner)
	if err != nil {
		t.Fatal(err)
	}
	if again.GetOrderNo() != got.GetOrderNo() {
		t.Fatalf("repeated branch returned %q, want %q", again.GetOrderNo(), got.GetOrderNo())
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM order_items WHERE order_no = 'ORD-INNER-1'`).Scan(&items); err != nil {
		t.Fatal(err)
	}
	if items != 1 {
		t.Fatalf("repeated branch duplicated items: %d", items)
	}
}

func TestCancelOrderInnerCompensatesOnlyPendingPayment(t *testing.T) {
	db := orderTestDB(t)
	ensureBarrierTable(t, db)
	svc := settlementService(db)

	nonPending := map[string]string{
		"ORD-COMP-PAID":      statusPaid,
		"ORD-COMP-ALLOCATED": statusAllocated,
		"ORD-COMP-SHIPPED":   statusShipped,
		"ORD-COMP-COMPLETED": statusCompleted,
	}
	gids := map[string]string{}
	orderNos := []string{"ORD-COMP-1"}
	for orderNo := range nonPending {
		orderNos = append(orderNos, orderNo)
	}
	for _, orderNo := range orderNos {
		gid := fmt.Sprintf("inner-seed-%d-%s", time.Now().UnixNano(), orderNo)
		gids[orderNo] = gid
		if _, err := svc.CreateOrderInner(branchContext(gid, "01", "action", "client-"+orderNo), innerRequestForTest(orderNo)); err != nil {
			t.Fatal(err)
		}
	}
	for orderNo, state := range nonPending {
		if _, err := db.Exec(`UPDATE orders SET status = ? WHERE order_no = ?`, state, orderNo); err != nil {
			t.Fatal(err)
		}
	}

	// Compensation uses the same gid/branch as the original action, as DTM
	// does; a different gid would look like a null compensation and be skipped.
	ctx := branchContext(gids["ORD-COMP-1"], "01", "compensate", "")
	if _, err := svc.CancelOrderInner(ctx, &pb.CancelOrderInnerRequest{OrderNo: "ORD-COMP-1", Reason: "create order rolled back"}); err != nil {
		t.Fatal(err)
	}
	if got := orderStatusOf(t, db, "ORD-COMP-1"); got != statusCancelled {
		t.Fatalf("compensated order = %s, want CANCELLED", got)
	}
	var groups int
	if err := db.QueryRow(`SELECT COUNT(*) FROM order_fulfillment_groups WHERE order_no = 'ORD-COMP-1' AND status = ?`, statusCancelled).Scan(&groups); err != nil {
		t.Fatal(err)
	}
	if groups != 1 {
		t.Fatalf("cancelled groups = %d, want 1", groups)
	}
	var outbox int
	if err := db.QueryRow(`SELECT COUNT(*) FROM outbox_events WHERE aggregate_id = 'ORD-COMP-1' AND event_type = 'order.cancelled'`).Scan(&outbox); err != nil {
		t.Fatal(err)
	}
	if outbox != 1 {
		t.Fatalf("cancelled outbox = %d, want 1", outbox)
	}
	// Replaying the same compensation is a barrier no-op.
	if _, err := svc.CancelOrderInner(ctx, &pb.CancelOrderInnerRequest{OrderNo: "ORD-COMP-1", Reason: "create order rolled back"}); err != nil {
		t.Fatal(err)
	}
	if got := orderStatusOf(t, db, "ORD-COMP-1"); got != statusCancelled {
		t.Fatalf("replayed compensation changed status to %s", got)
	}

	for orderNo, state := range nonPending {
		ctx := branchContext(gids[orderNo], "01", "compensate", "")
		if _, err := svc.CancelOrderInner(ctx, &pb.CancelOrderInnerRequest{OrderNo: orderNo, Reason: "create order rolled back"}); err == nil {
			t.Fatalf("compensation must refuse %s order %s", state, orderNo)
		}
		if got := orderStatusOf(t, db, orderNo); got != state {
			t.Fatalf("%s order %s was reversed to %s", state, orderNo, got)
		}
	}
}
