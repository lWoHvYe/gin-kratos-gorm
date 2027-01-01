// Package integration holds the minimal cross-service tests that the per-service
// packages cannot express (two real databases, two real services). These tests
// are opt-in through TEST_MYSQL_DSN like the other integration suites. Real
// migrations are executed, never inline DDL, so the schema under test is the
// production schema.
package integration

import (
	"context"
	"database/sql"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"gin-kratos-gorm/internal/services/fulfillment"
	"gin-kratos-gorm/internal/services/order"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	mysqldriver "github.com/go-sql-driver/mysql"
	"google.golang.org/grpc"
)

// chainPayment and chainFulfillment satisfy the order service's narrow outbound
// ports. The POST admission path only needs the payment facts, but both ports
// are provided so the service is configured like production.
type chainPayment struct{}

func (chainPayment) GetIntent(context.Context, *pb.GetIntentRequest, ...grpc.CallOption) (*pb.Intent, error) {
	return &pb.Intent{PaymentNo: "PAY-CHAIN", OrderNo: "ORD-CHAIN", Status: "SUCCEEDED", AmountCent: 1000, CapturedCent: 1000}, nil
}

func (chainPayment) ListOrderIntents(context.Context, *pb.ListOrderIntentsRequest, ...grpc.CallOption) (*pb.IntentList, error) {
	return &pb.IntentList{Intents: []*pb.Intent{{PaymentNo: "PAY-CHAIN", OrderNo: "ORD-CHAIN", Status: "SUCCEEDED", AmountCent: 1000, CapturedCent: 1000}}}, nil
}

func (chainPayment) GetRefundByKey(context.Context, *pb.GetRefundByKeyRequest, ...grpc.CallOption) (*pb.Refund, error) {
	return nil, nil
}

func (chainPayment) RefundBatch(context.Context, *pb.RefundBatchRequest, ...grpc.CallOption) (*pb.RefundBatchReply, error) {
	return &pb.RefundBatchReply{}, nil
}

func (chainPayment) Refund(context.Context, *pb.RefundRequest, ...grpc.CallOption) (*pb.Empty, error) {
	return &pb.Empty{}, nil
}

type chainFulfillment struct{}

func (chainFulfillment) CancelIfCreated(context.Context, *pb.CancelIfCreatedRequest, ...grpc.CallOption) (*pb.CancelIfCreatedReply, error) {
	return &pb.CancelIfCreatedReply{Status: "CANCELLED"}, nil
}

func (chainFulfillment) ListShipments(context.Context, *pb.ListShipmentsRequest, ...grpc.CallOption) (*pb.ShipmentList, error) {
	return &pb.ShipmentList{}, nil
}

type chainOrderClient struct {
	pb.OrderServiceClient
	order *pb.Order
}

func (f *chainOrderClient) GetOrder(context.Context, *pb.GetOrderRequest, ...grpc.CallOption) (*pb.Order, error) {
	return f.order, nil
}

// chainDB creates a disposable database from the TEST_MYSQL_DSN server and
// applies the real migrations of one service.
func chainDB(t *testing.T, baseDSN, dbName, migrationsDir string) *sql.DB {
	t.Helper()
	cfg, err := mysqldriver.ParseDSN(baseDSN)
	if err != nil || cfg.DBName == "" {
		t.Fatalf("TEST_MYSQL_DSN must name a database: %v", err)
	}
	adminCfg := *cfg
	adminCfg.DBName = ""
	admin, err := sql.Open("mysql", adminCfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec("DROP DATABASE IF EXISTS `" + dbName + "`"); err != nil {
		t.Fatalf("drop %s: %v", dbName, err)
	}
	if _, err := admin.Exec("CREATE DATABASE `" + dbName + "` CHARACTER SET utf8mb4"); err != nil {
		t.Fatalf("create %s: %v", dbName, err)
	}
	_ = admin.Close()

	svcCfg := *cfg
	svcCfg.DBName = dbName
	// The migration runner executes whole scripts; multi-statement support is
	// needed for conditional DDL blocks (e.g. 0002_refund_projection.sql).
	migCfg := *cfg
	migCfg.DBName = dbName
	if migCfg.Params == nil {
		migCfg.Params = map[string]string{}
	}
	migCfg.Params["multiStatements"] = "true"
	migDB, err := sql.Open("mysql", migCfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	runMigrations(t, migDB, migrationsDir)
	_ = migDB.Close()

	db, err := sql.Open("mysql", svcCfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = db.Close()
		cleanupCfg := *cfg
		cleanupCfg.DBName = ""
		if a, aerr := sql.Open("mysql", cleanupCfg.FormatDSN()); aerr == nil {
			_, _ = a.Exec("DROP DATABASE IF EXISTS `" + dbName + "`")
			_ = a.Close()
		}
	})
	return db
}

func runMigrations(t *testing.T, db *sql.DB, dir string) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no migrations in %s: %v", dir, err)
	}
	sort.Strings(files)
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		runSQLScript(t, db, file, string(raw))
	}
}

// runSQLScript executes one migration; it honours the `DELIMITER` directive used
// by procedure/trigger migrations, exactly like the MySQL client.
func runSQLScript(t *testing.T, db *sql.DB, file, script string) {
	t.Helper()
	delimiter := ";"
	var buffer strings.Builder
	flush := func() {
		stmt := strings.TrimSpace(buffer.String())
		buffer.Reset()
		if stmt == "" {
			return
		}
		// A custom DELIMITER (e.g. $$) is client-side syntax; strip it before
		// sending the statement to MySQL.
		stmt = strings.TrimSpace(strings.TrimSuffix(stmt, delimiter))
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("migration %s: %v\n%s", filepath.Base(file), err, stmt)
		}
	}
	for _, line := range strings.Split(script, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(strings.ToUpper(trimmed), "DELIMITER ") {
			flush()
			delimiter = strings.TrimSpace(trimmed[len("DELIMITER "):])
			continue
		}
		buffer.WriteString(line)
		buffer.WriteString("\n")
		if strings.HasSuffix(strings.TrimSpace(buffer.String()), delimiter) {
			flush()
		}
	}
	flush()
}

// AC-58: a post-receipt dispute resolved in the customer's favour keeps the
// receipt fact, and the after-sale refund it triggers is admitted POST
// (refund-only): the order stays PAID, the permit stays CONSUMED and nothing in
// Fulfillment is rolled back.
func TestAC58DisputeUpheldThenRefundKeepsReceipt(t *testing.T) {
	baseDSN := os.Getenv("TEST_MYSQL_DSN")
	if baseDSN == "" {
		t.Skip("set TEST_MYSQL_DSN to run the cross-service AC-58 chain")
	}
	orderDB := chainDB(t, baseDSN, "mall_chain_order_t", filepath.Join("..", "..", "migrations", "order"))
	fulfillmentDB := chainDB(t, baseDSN, "mall_chain_fulfillment_t", filepath.Join("..", "..", "migrations", "fulfillment"))
	ctx := context.Background()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	// Order facts: PAID order, one group already authorized for shipping.
	if _, err := orderDB.Exec(`INSERT INTO orders
		(order_no, user_id, status, total_cent, discount_cent, promotion_discount_cent,
		 applied_promotions_json, freight_cent, pay_cent, paid_cent, settlement_payment_no,
		 refunded_cent, refund_status, refund_state, receiver_name, receiver_phone,
		 receiver_address, quote_id, client_request_id, expire_at, version)
		VALUES ('ORD-CHAIN', 9, 'PAID', 1000, 0, 0, '[]', 0, 1000, 1000, 'PAY-CHAIN',
		 0, '', 'NONE', 'A', '1', 'R', '', '', DATE_ADD(NOW(3), INTERVAL 1 HOUR), 1)`); err != nil {
		t.Fatalf("seed order: %v", err)
	}
	if _, err := orderDB.Exec(`INSERT INTO order_items
		(order_no, line_no, sku_id, name, quantity, warehouse_id, fulfillment_group_no,
		 line_paid_cent, unit_paid_cent)
		VALUES ('ORD-CHAIN', 1, 1, 'x', 1, 1, 'G1', 1000, 1000)`); err != nil {
		t.Fatalf("seed item: %v", err)
	}
	if _, err := orderDB.Exec(`INSERT INTO order_fulfillment_groups
		(group_no, order_no, seq, warehouse_id, status, refund_state, reservation_state,
		 freight_cent, freight_share_cent, version)
		VALUES ('G1', 'ORD-CHAIN', 1, 1, 'SHIPPED', 'NONE', 'HELD', 0, 0, 1)`); err != nil {
		t.Fatalf("seed group: %v", err)
	}
	if _, err := orderDB.Exec(`INSERT INTO order_shipping_permits
		(order_no, fulfillment_group_no, state) VALUES ('ORD-CHAIN', 'G1', 'CONSUMED')`); err != nil {
		t.Fatalf("seed permit: %v", err)
	}

	// Fulfillment facts: the parcel was shipped, the user confirmed receipt.
	shipmentSvc := fulfillment.New(fulfillmentDB, nil, logger, &chainOrderClient{
		order: &pb.Order{OrderNo: "ORD-CHAIN", UserId: 9, Status: "PAID"},
	})
	if _, err := fulfillmentDB.Exec(`INSERT INTO shipments (shipment_no, order_no, status, track_status)
		VALUES ('SHIP-CHAIN', 'ORD-CHAIN', 'SHIPPED', 'SHIPPED')`); err != nil {
		t.Fatalf("seed shipment: %v", err)
	}
	if _, err := shipmentSvc.ConfirmReceipt(ctx, &pb.ConfirmReceiptRequest{ShipmentNo: "SHIP-CHAIN", UserId: 9}); err != nil {
		t.Fatalf("confirm receipt: %v", err)
	}
	dispute, err := shipmentSvc.OpenReceiptDispute(ctx, &pb.OpenReceiptDisputeRequest{
		ShipmentNo: "SHIP-CHAIN", UserId: 9, Reason: "goods damaged",
	})
	if err != nil {
		t.Fatalf("open dispute: %v", err)
	}
	if _, err := shipmentSvc.ResolveReceiptDispute(ctx, &pb.ResolveReceiptDisputeRequest{
		DisputeId: dispute.GetId(), Resolution: "RESOLVED_UPHELD", Reason: "photos accepted", Operator: "cs-1",
	}); err != nil {
		t.Fatalf("resolve dispute: %v", err)
	}

	// The after-sale refund triggered by the upheld dispute is admitted POST:
	// the group already shipped, so it is refund-only.
	orderSvc := order.New(orderDB, nil, logger, nil, nil, nil, nil)
	orderSvc.EnableSettlementClients(chainPayment{}, chainFulfillment{})
	reply, err := orderSvc.AdmitRefund(ctx, &pb.AdmitRefundRequest{
		RefundId: "AS-CHAIN", OrderNo: "ORD-CHAIN", GroupNo: "G1", AmountCent: 1000, Source: "aftersale",
	})
	if err != nil {
		t.Fatalf("admit refund: %v", err)
	}
	if reply.GetResult() != "POST_SHIP_ALLOWED" {
		t.Fatalf("admission = %q, want POST_SHIP_ALLOWED", reply.GetResult())
	}

	// Order side: refund admitted, order still PAID, permit still CONSUMED.
	var admissionResult string
	if err := orderDB.QueryRow(`SELECT result FROM order_refund_admissions WHERE refund_id = 'AS-CHAIN'`).
		Scan(&admissionResult); err != nil {
		t.Fatalf("admission row: %v", err)
	}
	if admissionResult != "POST_SHIP_ALLOWED" {
		t.Fatalf("admission row = %q", admissionResult)
	}
	var commitmentState string
	if err := orderDB.QueryRow(`SELECT state FROM order_refund_commitments WHERE refund_id = 'AS-CHAIN'`).
		Scan(&commitmentState); err != nil {
		t.Fatalf("commitment: %v", err)
	}
	if commitmentState != "RESERVED" {
		t.Fatalf("commitment = %q, want RESERVED", commitmentState)
	}
	var orderStatus, permitState string
	if err := orderDB.QueryRow(`SELECT status FROM orders WHERE order_no = 'ORD-CHAIN'`).Scan(&orderStatus); err != nil {
		t.Fatal(err)
	}
	if err := orderDB.QueryRow(`SELECT state FROM order_shipping_permits WHERE order_no = 'ORD-CHAIN'`).Scan(&permitState); err != nil {
		t.Fatal(err)
	}
	if orderStatus != "PAID" || permitState != "CONSUMED" {
		t.Fatalf("order/permit after refund = %s/%s, want PAID/CONSUMED", orderStatus, permitState)
	}

	// Idempotent replay: the same refund_id must not create a second
	// admission/commitment.
	replay, err := orderSvc.AdmitRefund(ctx, &pb.AdmitRefundRequest{
		RefundId: "AS-CHAIN", OrderNo: "ORD-CHAIN", GroupNo: "G1", AmountCent: 1000, Source: "aftersale",
	})
	if err != nil || replay.GetResult() != "POST_SHIP_ALLOWED" {
		t.Fatalf("idempotent replay = (%v, %v), want POST_SHIP_ALLOWED", replay.GetResult(), err)
	}
	// Concurrent duplicate: the ledger must stay single.
	var wg sync.WaitGroup
	concurrentErrs := make([]error, 2)
	for i := range concurrentErrs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, concurrentErrs[i] = orderSvc.AdmitRefund(ctx, &pb.AdmitRefundRequest{
				RefundId: "AS-CHAIN", OrderNo: "ORD-CHAIN", GroupNo: "G1", AmountCent: 1000, Source: "aftersale",
			})
		}(i)
	}
	wg.Wait()
	succeeded := 0
	for _, err := range concurrentErrs {
		if err == nil {
			succeeded++
		}
	}
	if succeeded == 0 {
		t.Fatalf("concurrent replay all failed: %v", concurrentErrs)
	}
	var admissions, commitments int
	if err := orderDB.QueryRow(`SELECT COUNT(*) FROM order_refund_admissions WHERE order_no = 'ORD-CHAIN'`).Scan(&admissions); err != nil {
		t.Fatal(err)
	}
	if err := orderDB.QueryRow(`SELECT COUNT(*) FROM order_refund_commitments WHERE order_no = 'ORD-CHAIN'`).Scan(&commitments); err != nil {
		t.Fatal(err)
	}
	if admissions != 1 || commitments != 1 {
		t.Fatalf("ledger after replay/concurrency = %d admissions / %d commitments, want 1/1", admissions, commitments)
	}
	// Negative: a refund beyond the committed amount is rejected and writes
	// nothing for that refund_id.
	if _, err := orderSvc.AdmitRefund(ctx, &pb.AdmitRefundRequest{
		RefundId: "AS-CHAIN-OVER", OrderNo: "ORD-CHAIN", GroupNo: "G1", AmountCent: 5000, Source: "aftersale",
	}); err == nil {
		t.Fatal("over-amount refund was accepted")
	}
	var overRows int
	if err := orderDB.QueryRow(`SELECT COUNT(*) FROM order_refund_admissions WHERE refund_id = 'AS-CHAIN-OVER'`).Scan(&overRows); err != nil {
		t.Fatal(err)
	}
	if overRows != 0 {
		t.Fatalf("rejected over-amount refund wrote %d admission rows", overRows)
	}
	var cancelledLogs int
	if err := orderDB.QueryRow(`SELECT COUNT(*) FROM order_status_logs WHERE order_no = 'ORD-CHAIN' AND to_status = 'CANCELLED'`).Scan(&cancelledLogs); err != nil {
		t.Fatal(err)
	}
	if cancelledLogs != 0 {
		t.Fatalf("refund wrote %d CANCELLED status rows", cancelledLogs)
	}

	// Fulfillment side: the receipt fact survives the upheld dispute and the
	// refund; the shipment stays RECEIVED.
	var receipts int
	if err := fulfillmentDB.QueryRow(`SELECT COUNT(*) FROM shipment_receipts WHERE shipment_no = 'SHIP-CHAIN'`).Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if receipts != 1 {
		t.Fatalf("receipt rows after upheld dispute + refund = %d, want 1", receipts)
	}
	var shipmentStatus, disputeStatus string
	if err := fulfillmentDB.QueryRow(`SELECT status FROM shipments WHERE shipment_no = 'SHIP-CHAIN'`).Scan(&shipmentStatus); err != nil {
		t.Fatal(err)
	}
	if err := fulfillmentDB.QueryRow(`SELECT status FROM delivery_disputes WHERE id = ?`, dispute.GetId()).Scan(&disputeStatus); err != nil {
		t.Fatal(err)
	}
	if shipmentStatus != "RECEIVED" || disputeStatus != "RESOLVED_UPHELD" {
		t.Fatalf("shipment/dispute = %s/%s, want RECEIVED/RESOLVED_UPHELD", shipmentStatus, disputeStatus)
	}
}
