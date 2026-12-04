package payment

import (
	"context"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/mq"
)

func TestRunRefundCaseUpdatedConsumerNATS(t *testing.T) {
	url := os.Getenv("TEST_NATS_URL")
	if url == "" {
		t.Skip("set TEST_NATS_URL to run real consumer test")
	}
	client, err := mq.Connect(url)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	db := paymentTestDB(t)
	if _, err := db.Exec(`INSERT INTO payment_duplicate_captures
		(payment_no, order_no, amount_cent, refund_id, state)
		VALUES ('PAY-NATS','ORD-NATS',100,'pay:PAY-NATS:dup','PENDING')`); err != nil {
		t.Fatal(err)
	}
	svc := New(db, nil, "", slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go RunRefundCaseUpdatedConsumer(ctx, client, svc, slog.New(slog.NewTextHandler(io.Discard, nil)))
	time.Sleep(300 * time.Millisecond)
	if err := client.Publish(ctx, "shop.refund.case_updated.v1",
		[]byte(`{"case_id":"pay:PAY-NATS:dup","state":"SUCCEEDED","kind":"PAYMENT_CORRECTION"}`)); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var state string
		if err := db.QueryRow(`SELECT state FROM payment_duplicate_captures WHERE payment_no='PAY-NATS'`).Scan(&state); err == nil && state == "REFUNDED" {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("duplicate fact not closed by real consumer")
}
