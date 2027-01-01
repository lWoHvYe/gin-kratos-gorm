package integration

import (
	"context"
	"database/sql"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gin-kratos-gorm/internal/services/aftersales"
	"gin-kratos-gorm/internal/services/fulfillment"
	"gin-kratos-gorm/internal/services/order"
	"gin-kratos-gorm/internal/services/payment"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"google.golang.org/grpc"
)

// AC-58 end-to-end: a post-receipt dispute resolved UPHELD enters AfterSales,
// is approved, and the refund is admitted POST by Order and executed by
// Payment, while Fulfillment keeps the receipt fact.
func TestAC58FourServiceDisputeToRefund(t *testing.T) {
	if testing.Short() {
		t.Skip("cross-service chain")
	}
	baseDSN := os.Getenv("TEST_MYSQL_DSN")
	if baseDSN == "" {
		t.Skip("set TEST_MYSQL_DSN to run the cross-service AC-58 chain")
	}
	ctx := context.Background()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	orderDB := chainDB(t, baseDSN, "mall_chain3_order_t", filepath.Join("..", "..", "migrations", "order"))
	fulfillmentDB := chainDB(t, baseDSN, "mall_chain3_fulfillment_t", filepath.Join("..", "..", "migrations", "fulfillment"))
	aftersalesDB := chainDB(t, baseDSN, "mall_chain3_aftersales_t", filepath.Join("..", "..", "migrations", "aftersales"))
	paymentDB := chainDB(t, baseDSN, "mall_chain3_payment_t", filepath.Join("..", "..", "migrations", "payment"))
	if _, err := paymentDB.Exec(`INSERT INTO payment_intents
		(payment_no, order_no, user_id, amount_cent, captured_cent, refunded_cent, channel, status, expires_at, version)
		VALUES ('PAY-CHAIN3', 'ORD-CHAIN3', 9, 1000, 1000, 0, 'mock', 'SUCCEEDED', DATE_ADD(NOW(3), INTERVAL 1 HOUR), 1)`); err != nil {
		t.Fatalf("seed payment intent: %v", err)
	}

	// Order facts: PAID, group shipped, permit consumed.
	seedPaidOrderForChain3(t, orderDB)

	paymentSvc := payment.New(paymentDB, orderClientAdapter{}, "", logger)
	orderSvc := order.New(orderDB, nil, logger, nil, nil, nil, nil)
	orderSvc.EnableSettlementClients(paymentPortAdapter{svc: paymentSvc}, chainFulfillment{})
	fulfillmentSvc := fulfillment.New(fulfillmentDB, nil, logger, orderClientAdapter{svc: orderSvc})
	aftersalesSvc := aftersales.New(aftersalesDB, nil, paymentClientAdapter{svc: paymentSvc}, nil, orderClientAdapter{svc: orderSvc}, logger)

	// Fulfillment: receipt + upheld dispute.
	if _, err := fulfillmentDB.Exec(`INSERT INTO shipments (shipment_no, order_no, fulfillment_group_no, status, track_status)
		VALUES ('SHIP-CHAIN3', 'ORD-CHAIN3', 'G1', 'SHIPPED', 'SHIPPED')`); err != nil {
		t.Fatal(err)
	}
	if _, err := fulfillmentSvc.ConfirmReceipt(ctx, &pb.ConfirmReceiptRequest{ShipmentNo: "SHIP-CHAIN3", UserId: 9}); err != nil {
		t.Fatalf("confirm receipt: %v", err)
	}
	dispute, err := fulfillmentSvc.OpenReceiptDispute(ctx, &pb.OpenReceiptDisputeRequest{
		ShipmentNo: "SHIP-CHAIN3", UserId: 9, Reason: "damaged",
	})
	if err != nil {
		t.Fatalf("open dispute: %v", err)
	}
	if _, err := fulfillmentSvc.ResolveReceiptDispute(ctx, &pb.ResolveReceiptDisputeRequest{
		DisputeId: dispute.GetId(), Resolution: "RESOLVED_UPHELD", Reason: "photos", Operator: "cs-1",
	}); err != nil {
		t.Fatalf("resolve dispute: %v", err)
	}

	// The consumer seam: feed the emitted fact into AfterSales.
	var payload []byte
	if err := fulfillmentDB.QueryRow(`SELECT payload FROM outbox_events
		WHERE aggregate_id = 'SHIP-CHAIN3' AND event_type = 'shipment.dispute_resolved'
		ORDER BY id DESC LIMIT 1`).Scan(&payload); err != nil {
		t.Fatalf("dispute event: %v", err)
	}
	if err := aftersales.HandleDisputeResolvedJSON(ctx, aftersalesSvc, payload); err != nil {
		t.Fatalf("after-sales consumer: %v", err)
	}
	var afterSaleNo string
	if err := aftersalesDB.QueryRow(`SELECT after_sale_no FROM after_sales WHERE order_no = 'ORD-CHAIN3'`).Scan(&afterSaleNo); err != nil {
		t.Fatalf("after-sale not created: %v", err)
	}
	if _, err := aftersalesSvc.Approve(ctx, &pb.ApproveRequest{AfterSaleNo: afterSaleNo, Approved: true}); err != nil {
		t.Fatalf("approve: %v", err)
	}
	if _, err := aftersalesSvc.Refund(ctx, &pb.RefundAfterSaleRequest{AfterSaleNo: afterSaleNo}); err != nil {
		t.Fatalf("refund: %v", err)
	}
	runRefundWorkerUntil(t, ctx, aftersalesDB, aftersalesSvc, logger, afterSaleNo, 15*time.Second)

	// AfterSales: refunded.
	var status string
	var refundedCent int64
	if err := aftersalesDB.QueryRow(`SELECT status, refunded_cent FROM after_sales WHERE after_sale_no = ?`, afterSaleNo).
		Scan(&status, &refundedCent); err != nil {
		t.Fatal(err)
	}
	if status != "REFUNDED" || refundedCent != 1000 {
		t.Fatalf("after-sale = %s/%d, want REFUNDED/1000", status, refundedCent)
	}

	// Project the Payment refund fact onto Order (the consumer seam).
	var refundPayload []byte
	if err := paymentDB.QueryRow(`SELECT payload FROM outbox_events
		WHERE event_type = 'payment.refunded' ORDER BY id DESC LIMIT 1`).Scan(&refundPayload); err != nil {
		t.Fatalf("payment.refunded event: %v", err)
	}
	if err := order.HandlePaymentRefundedJSON(ctx, orderSvc, refundPayload); err != nil {
		t.Fatalf("order refund projection: %v", err)
	}
	var applicationState string
	if err := orderDB.QueryRow(`SELECT state FROM refund_applications WHERE refund_id = ?`, afterSaleNo).
		Scan(&applicationState); err != nil {
		t.Fatalf("refund application: %v", err)
	}
	if applicationState != "DONE" {
		t.Fatalf("refund application state = %q, want DONE", applicationState)
	}
	var orderRefunded int64
	var orderRefundStatus, orderRefundState string
	if err := orderDB.QueryRow(`SELECT refunded_cent, refund_status, refund_state FROM orders WHERE order_no = 'ORD-CHAIN3'`).
		Scan(&orderRefunded, &orderRefundStatus, &orderRefundState); err != nil {
		t.Fatal(err)
	}
	if orderRefunded != 1000 || orderRefundStatus != "REFUNDED" || orderRefundState != "FULL" {
		t.Fatalf("order projection = %d/%s/%s, want 1000/REFUNDED/FULL", orderRefunded, orderRefundStatus, orderRefundState)
	}
	var afterSaleType, afterSaleKey string
	var afterSaleAmount int64
	if err := aftersalesDB.QueryRow(`SELECT `+"`type`"+`, amount_cent, COALESCE(client_request_id,'')
		FROM after_sales WHERE after_sale_no = ?`, afterSaleNo).
		Scan(&afterSaleType, &afterSaleAmount, &afterSaleKey); err != nil {
		t.Fatal(err)
	}
	if afterSaleType != "REFUND_ONLY" || afterSaleAmount != 1000 || !strings.HasPrefix(afterSaleKey, "DISPUTE:") {
		t.Fatalf("after-sale = %s/%d/%q, want REFUND_ONLY/1000/DISPUTE:*", afterSaleType, afterSaleAmount, afterSaleKey)
	}
	var itemGroups int
	if err := aftersalesDB.QueryRow(`SELECT COUNT(*) FROM after_sale_items i
		JOIN after_sales a ON a.id = i.after_sale_id
		WHERE a.after_sale_no = ? AND i.group_no = 'G1'`, afterSaleNo).Scan(&itemGroups); err != nil {
		t.Fatal(err)
	}
	if itemGroups != 1 {
		t.Fatalf("after-sale group items = %d, want 1 (G1)", itemGroups)
	}

	// Order: admission POST.
	var admission string
	if err := orderDB.QueryRow(`SELECT result FROM order_refund_admissions WHERE refund_id = ?`, afterSaleNo).Scan(&admission); err != nil {
		t.Fatalf("admission: %v", err)
	}
	if admission != "POST_SHIP_ALLOWED" {
		t.Fatalf("admission = %q, want POST_SHIP_ALLOWED", admission)
	}

	// Payment: refund fact, amount and terminal status.
	var refunds int
	var refundAmount int64
	var refundStatus string
	if err := paymentDB.QueryRow(`SELECT COUNT(*), COALESCE(SUM(amount_cent),0)
		FROM refunds WHERE payment_no = 'PAY-CHAIN3'`).Scan(&refunds, &refundAmount); err != nil {
		t.Fatal(err)
	}
	if refunds != 1 {
		t.Fatalf("payment refund rows = %d, want exactly 1", refunds)
	}
	if refundAmount != 1000 {
		t.Fatalf("payment refund total = %d, want 1000", refundAmount)
	}
	if err := paymentDB.QueryRow(`SELECT status FROM refunds
		WHERE payment_no = 'PAY-CHAIN3' ORDER BY id DESC LIMIT 1`).Scan(&refundStatus); err != nil {
		t.Fatal(err)
	}
	// Payment's refund row terminal status is SUCCEEDED; the intent aggregate
	// is the place that becomes REFUNDED/PARTIALLY_REFUNDED.
	if refundStatus != "SUCCEEDED" {
		t.Fatalf("payment refund status = %q, want SUCCEEDED", refundStatus)
	}
	var intentStatus string
	var intentRefunded int64
	if err := paymentDB.QueryRow(`SELECT status, refunded_cent FROM payment_intents
		WHERE payment_no = 'PAY-CHAIN3'`).Scan(&intentStatus, &intentRefunded); err != nil {
		t.Fatal(err)
	}
	if intentStatus != "REFUNDED" || intentRefunded != 1000 {
		t.Fatalf("payment intent = %s/%d, want REFUNDED/1000", intentStatus, intentRefunded)
	}

	// Fulfillment: dispute terminal status and receipt fact kept.
	var disputeStatus string
	if err := fulfillmentDB.QueryRow(`SELECT status FROM delivery_disputes
		WHERE shipment_no = 'SHIP-CHAIN3' ORDER BY id DESC LIMIT 1`).Scan(&disputeStatus); err != nil {
		t.Fatal(err)
	}
	if disputeStatus != "RESOLVED_UPHELD" {
		t.Fatalf("dispute status = %q, want RESOLVED_UPHELD", disputeStatus)
	}
	var receipts int
	var shipmentStatus string
	if err := fulfillmentDB.QueryRow(`SELECT COUNT(*) FROM shipment_receipts WHERE shipment_no = 'SHIP-CHAIN3'`).Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if err := fulfillmentDB.QueryRow(`SELECT status FROM shipments WHERE shipment_no = 'SHIP-CHAIN3'`).Scan(&shipmentStatus); err != nil {
		t.Fatal(err)
	}
	if receipts != 1 || shipmentStatus != "RECEIVED" {
		t.Fatalf("receipt/shipment after refund = %d/%s, want 1/RECEIVED", receipts, shipmentStatus)
	}
}

func runRefundWorkerUntil(t *testing.T, ctx context.Context, db *sql.DB, svc *aftersales.Service, logger *slog.Logger, afterSaleNo string, timeout time.Duration) {
	t.Helper()
	wctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go aftersales.RunRefundWorker(wctx, db, svc, logger, 50*time.Millisecond)
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		var status string
		if err := db.QueryRow(`SELECT status FROM after_sales WHERE after_sale_no = ?`, afterSaleNo).Scan(&status); err == nil && status == "REFUNDED" {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("after-sale %s did not reach REFUNDED within %s", afterSaleNo, timeout)
}

func seedPaidOrderForChain3(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO orders
		(order_no, user_id, status, total_cent, discount_cent, promotion_discount_cent,
		 applied_promotions_json, freight_cent, pay_cent, paid_cent, settlement_payment_no,
		 refunded_cent, refund_status, refund_state, receiver_name, receiver_phone,
		 receiver_address, quote_id, client_request_id, expire_at, version)
		VALUES ('ORD-CHAIN3', 9, 'PAID', 1000, 0, 0, '[]', 0, 1000, 1000, 'PAY-CHAIN3',
		 0, '', 'NONE', 'A', '1', 'R', '', '', DATE_ADD(NOW(3), INTERVAL 1 HOUR), 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO order_items
		(order_no, line_no, sku_id, name, quantity, warehouse_id, fulfillment_group_no,
		 line_paid_cent, unit_paid_cent)
		VALUES ('ORD-CHAIN3', 1, 1, 'x', 1, 1, 'G1', 1000, 1000)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO order_fulfillment_groups
		(group_no, order_no, seq, warehouse_id, status, refund_state, reservation_state,
		 freight_cent, freight_share_cent, version)
		VALUES ('G1', 'ORD-CHAIN3', 1, 1, 'SHIPPED', 'NONE', 'HELD', 0, 0, 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO order_shipping_permits
		(order_no, fulfillment_group_no, state) VALUES ('ORD-CHAIN3', 'G1', 'CONSUMED')`); err != nil {
		t.Fatal(err)
	}
}

// Adapters expose the real services as the client interfaces the other
// services expect, without copying business logic.
type orderClientAdapter struct {
	pb.OrderServiceClient
	svc *order.Service
}

func (a orderClientAdapter) GetOrder(ctx context.Context, req *pb.GetOrderRequest, _ ...grpc.CallOption) (*pb.Order, error) {
	return a.svc.GetOrder(ctx, req)
}

func (a orderClientAdapter) AdmitRefund(ctx context.Context, req *pb.AdmitRefundRequest, _ ...grpc.CallOption) (*pb.AdmitRefundReply, error) {
	return a.svc.AdmitRefund(ctx, req)
}

func (a orderClientAdapter) MarkPaid(ctx context.Context, req *pb.MarkPaidRequest, _ ...grpc.CallOption) (*pb.Order, error) {
	return a.svc.MarkPaid(ctx, req)
}

func (a orderClientAdapter) TccQueryMarkPaid(ctx context.Context, req *pb.TccPaymentRequest, _ ...grpc.CallOption) (*pb.TccQueryReply, error) {
	return a.svc.TccQueryMarkPaid(ctx, req)
}

func (a orderClientAdapter) CancelOrder(ctx context.Context, req *pb.CancelOrderRequest, _ ...grpc.CallOption) (*pb.Order, error) {
	return a.svc.CancelOrder(ctx, req)
}

type paymentClientAdapter struct {
	pb.PaymentServiceClient
	svc *payment.Service
}

func (a paymentClientAdapter) GetPaymentByOrder(ctx context.Context, req *pb.GetPaymentByOrderRequest, _ ...grpc.CallOption) (*pb.Intent, error) {
	return a.svc.GetPaymentByOrder(ctx, req)
}

func (a paymentClientAdapter) RefundOrder(ctx context.Context, req *pb.RefundOrderRequest, _ ...grpc.CallOption) (*pb.RefundOrderReply, error) {
	return a.svc.RefundOrder(ctx, req)
}

type paymentPortAdapter struct {
	svc *payment.Service
}

func (a paymentPortAdapter) GetIntent(ctx context.Context, req *pb.GetIntentRequest, _ ...grpc.CallOption) (*pb.Intent, error) {
	return a.svc.GetIntent(ctx, req)
}

func (a paymentPortAdapter) ListOrderIntents(ctx context.Context, req *pb.ListOrderIntentsRequest, _ ...grpc.CallOption) (*pb.IntentList, error) {
	return a.svc.ListOrderIntents(ctx, req)
}

func (a paymentPortAdapter) GetRefundByKey(ctx context.Context, req *pb.GetRefundByKeyRequest, _ ...grpc.CallOption) (*pb.Refund, error) {
	return a.svc.GetRefundByKey(ctx, req)
}

func (a paymentPortAdapter) RefundBatch(ctx context.Context, req *pb.RefundBatchRequest, _ ...grpc.CallOption) (*pb.RefundBatchReply, error) {
	return a.svc.RefundBatch(ctx, req)
}

func (a paymentPortAdapter) Refund(ctx context.Context, req *pb.RefundRequest, _ ...grpc.CallOption) (*pb.Empty, error) {
	return a.svc.Refund(ctx, req)
}
