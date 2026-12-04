package order

import (
	"context"
	"encoding/json"
	"strings"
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

func TestHandleRefundExecutedSuccessEmitsCaseUpdated(t *testing.T) {
	svc, _ := refundCaseService(t)
	ctx := context.Background()
	c := &RefundCase{CaseID: "EVT-OK", Kind: refundKindCorrection, OrderNo: "O", Source: "payment", AmountCent: 100}
	if _, err := svc.SubmitRefundCase(ctx, c, []RefundItem{{ItemID: "EVT-I", RefundID: "EVT-OK", AmountCent: 100}},
		[]RefundAllocation{{PaymentNo: "P", AmountCent: 100}}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AdmissionResult(ctx, "EVT-OK", "PRE"); err != nil {
		t.Fatal(err)
	}
	exec, err := svc.ExecuteRefundCase(ctx, "EVT-OK")
	if err != nil {
		t.Fatal(err)
	}
	payload := []byte(`{"case_id":"EVT-OK","order_no":"O","command_id":"` + exec.CommandID + `","state":"SUCCEEDED"}`)
	if err := handleRefundExecuted(ctx, svc, payload); err != nil {
		t.Fatal(err)
	}
	var state string
	if err := svc.db.QueryRow(`SELECT payload FROM outbox_events WHERE event_type='refund.case_updated' AND aggregate_id='EVT-OK'`).Scan(&state); err != nil {
		t.Fatalf("case_updated missing: %v", err)
	}
	if !strings.Contains(state, `"SUCCEEDED"`) {
		t.Fatalf("payload = %s", state)
	}
}

func TestHandleRefundFailedMarksCaseFailed(t *testing.T) {
	svc, _ := refundCaseService(t)
	ctx := context.Background()
	c := &RefundCase{CaseID: "FAIL-EVT", Kind: refundKindAfterSale, OrderNo: "O", Source: "aftersale", AmountCent: 10}
	if _, err := svc.SubmitRefundCase(ctx, c, []RefundItem{{ItemID: "FI", RefundID: "FR", AmountCent: 10}}, []RefundAllocation{{PaymentNo: "P", AmountCent: 10}}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AdmissionResult(ctx, "FAIL-EVT", "PRE"); err != nil {
		t.Fatal(err)
	}
	exec, err := svc.ExecuteRefundCase(ctx, "FAIL-EVT")
	if err != nil {
		t.Fatal(err)
	}
	payload := []byte(`{"case_id":"FAIL-EVT","order_no":"O","command_id":"` + exec.CommandID + `","state":"FAILED_PERMANENT"}`)
	if err := handleRefundFailed(ctx, svc, payload); err != nil {
		t.Fatal(err)
	}
	got, err := svc.LoadRefundCase(ctx, "FAIL-EVT")
	if err != nil || got.State != refundCaseFailed {
		t.Fatalf("case = %+v, %v", got, err)
	}
}
