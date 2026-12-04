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

func TestRefundExecutePermanentFailureGoesToDLQ(t *testing.T) {
	url := os.Getenv("TEST_NATS_URL")
	if url == "" {
		t.Skip("set TEST_NATS_URL to run real DLQ test")
	}
	client, err := mq.Connect(url)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	dlq, err := client.Conn.SubscribeSync("shop.refund.execute.v1.dlq")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = dlq.Unsubscribe() }()
	db := paymentTestDB(t)
	svc := New(db, nil, "", slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go RunRefundExecuteConsumer(ctx, client, svc, slog.New(slog.NewTextHandler(io.Discard, nil)))
	time.Sleep(300 * time.Millisecond)
	if err := client.Publish(ctx, "shop.refund.execute.v1", []byte(`{bad`)); err != nil {
		t.Fatal(err)
	}
	msg, err := dlq.NextMsg(5 * time.Second)
	if err != nil {
		t.Fatalf("DLQ message: %v", err)
	}
	if len(msg.Data) == 0 {
		t.Fatal("empty DLQ payload")
	}
}
