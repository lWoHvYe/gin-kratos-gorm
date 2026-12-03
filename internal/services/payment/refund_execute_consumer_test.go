package payment

import (
	"context"
	"encoding/json"
	"testing"
)

func TestHandleRefundExecute(t *testing.T) {
	db := refundExecutorTestDB(t)
	seedCapturedIntent(t, db, "P1", 500)
	svc := New(db, nil, "", nil)
	payload, _ := json.Marshal(map[string]any{
		"case_id": "C1", "order_no": "O1", "command_id": "cmd-1",
		"allocations": []map[string]any{{"payment_no": "P1", "amount_cent": 500}},
	})
	if err := handleRefundExecute(context.Background(), svc, payload); err != nil {
		t.Fatalf("handle: %v", err)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM payment_refunds WHERE case_id='C1'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("refunds = %d", n)
	}
}

func TestHandleRefundExecuteInvalidJSON(t *testing.T) {
	if err := handleRefundExecute(context.Background(), nil, []byte("not-json")); err == nil {
		t.Fatal("invalid json accepted")
	}
}
