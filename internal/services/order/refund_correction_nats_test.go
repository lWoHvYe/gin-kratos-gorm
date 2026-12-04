package order

import (
	"context"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/mq"
)

func TestRunRefundCorrectionConsumerNATS(t *testing.T) {
	url := os.Getenv("TEST_NATS_URL")
	if url == "" {
		t.Skip("set TEST_NATS_URL to run real consumer test")
	}
	client, err := mq.Connect(url)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	db := orderTestDB(t)
	svc := New(db, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil, nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go RunRefundCorrectionConsumer(ctx, client, svc, slog.New(slog.NewTextHandler(io.Discard, nil)))
	time.Sleep(300 * time.Millisecond)
	if err := client.Publish(ctx, "shop.refund.correction_requested.v1",
		[]byte(`{"payment_no":"PAY-NATS","order_no":"ORD-NATS","amount_cent":100,"reason":"dup"}`)); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		c, err := svc.LoadRefundCase(ctx, "pay:PAY-NATS:dup")
		if err == nil && c.State == refundCaseAdmitted {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("correction case not created by real consumer")
}
