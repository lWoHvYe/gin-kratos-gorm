package order

import (
	"context"
	"encoding/json"
	"testing"
)

func TestHandleRefundExecuted(t *testing.T) {
	db := refundCaseTestDB(t)
	svc := &Service{db: db}
	ctx := context.Background()
	c := &RefundCase{CaseID: "RC1", Kind: refundKindAfterSale, OrderNo: "O", Source: "aftersale", AmountCent: 10}
	if _, err := svc.SubmitRefundCase(ctx, c, []RefundItem{{ItemID: "I", RefundID: "R", AmountCent: 10}}, []RefundAllocation{{PaymentNo: "P", AmountCent: 10}}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AdmissionResult(ctx, "RC1", "PRE"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ExecuteRefundCase(ctx, "RC1"); err != nil {
		t.Fatal(err)
	}
	payload, _ := json.Marshal(map[string]any{"case_id": "RC1", "order_no": "O", "command_id": "rfc:RC1", "state": "SUCCEEDED"})
	if err := handleRefundExecuted(ctx, svc, payload); err != nil {
		t.Fatalf("handle: %v", err)
	}
	got, _ := svc.LoadRefundCase(ctx, "RC1")
	if got.State != refundCaseSucceeded {
		t.Fatalf("state = %s", got.State)
	}
}
