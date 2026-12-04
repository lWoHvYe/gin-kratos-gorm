package payment

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"

	"gin-kratos-gorm/internal/platform/mq"
)

func TestRunRefundConsumerFlagOnDoesNotSubscribe(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	svc := New(nil, nil, "", slog.New(slog.NewTextHandler(io.Discard, nil)))
	svc.EnableRefundOrchestrator()
	RunRefundConsumer(context.Background(), (*mq.Client)(nil), svc, logger)
	if !strings.Contains(buf.String(), "legacy refund consumer disabled") {
		t.Fatalf("flag-on did not take disabled path: %s", buf.String())
	}
}
