package payment

import (
	"context"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"gin-kratos-gorm/internal/platform/mq"

	"github.com/prometheus/client_golang/prometheus"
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

func TestRefundExecuteTransientFailureRetries(t *testing.T) {
	url := os.Getenv("TEST_NATS_URL")
	if url == "" {
		t.Skip("set TEST_NATS_URL to run real retry test")
	}
	client, err := mq.Connect(url)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	db := paymentTestDB(t)
	svc := New(db, nil, "", slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go RunRefundExecuteConsumer(ctx, client, svc, slog.New(slog.NewTextHandler(io.Discard, nil)))
	time.Sleep(300 * time.Millisecond)
	payload := []byte(`{"case_id":"RETRY-CASE","order_no":"O","command_id":"C","allocations":[{"payment_no":"MISSING","amount_cent":100}]}`)
	if err := client.Publish(ctx, "shop.refund.execute.v1", payload); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		families, err := prometheus.DefaultGatherer.Gather()
		if err == nil {
			for _, mf := range families {
				if mf.GetName() != "mall_consumer_messages_total" {
					continue
				}
				for _, m := range mf.GetMetric() {
					var subject, outcome string
					for _, l := range m.GetLabel() {
						switch l.GetName() {
						case "subject":
							subject = l.GetValue()
						case "result":
							outcome = l.GetValue()
						}
					}
					if subject == "shop.refund.execute.v1" && outcome == "retry" && m.GetCounter().GetValue() > 0 {
						return
					}
				}
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("transient failure did not increment retry metric")
}
