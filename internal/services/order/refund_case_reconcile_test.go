package order

import (
	"context"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"google.golang.org/grpc"
)

type fakeExecutionReader struct {
	paymentPort
	list *pb.RefundExecutionList
}

func (f *fakeExecutionReader) GetRefundExecutions(context.Context, *pb.GetRefundExecutionsRequest, ...grpc.CallOption) (*pb.RefundExecutionList, error) {
	return f.list, nil
}

func TestReconcileUnknownRefundCase(t *testing.T) {
	db := refundCaseTestDB(t)
	reader := &fakeExecutionReader{list: &pb.RefundExecutionList{Executions: []*pb.RefundExecution{
		{State: "SUCCEEDED", RefundNos: []string{"RFD-UNK"}},
	}}}
	svc := &Service{db: db, payments: reader}
	ctx := context.Background()
	c := &RefundCase{CaseID: "UNK", Kind: refundKindAfterSale, OrderNo: "O", Source: "aftersale", AmountCent: 10}
	if _, err := svc.SubmitRefundCase(ctx, c, []RefundItem{{ItemID: "UI", RefundID: "UR", AmountCent: 10}}, []RefundAllocation{{PaymentNo: "P", AmountCent: 10}}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AdmissionResult(ctx, "UNK", "PRE"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ExecuteRefundCase(ctx, "UNK"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.MarkRefundUnknown(ctx, "UNK"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE refund_cases SET updated_at = DATE_SUB(NOW(3), INTERVAL 2 MINUTE) WHERE case_id='UNK'`); err != nil {
		t.Fatal(err)
	}
	if err := runRefundCaseReconcileOnce(ctx, db, svc, nil); err != nil {
		t.Fatal(err)
	}
	got, err := svc.LoadRefundCase(ctx, "UNK")
	if err != nil {
		t.Fatal(err)
	}
	if got.State != refundCaseSucceeded {
		t.Fatalf("state = %s", got.State)
	}
}

func TestRefundCaseExecutedReplayIsNoOp(t *testing.T) {
	db := refundCaseTestDB(t)
	svc := &Service{db: db}
	ctx := context.Background()
	c := &RefundCase{CaseID: "REPLAY", Kind: refundKindAfterSale, OrderNo: "O", Source: "aftersale", AmountCent: 10}
	if _, err := svc.SubmitRefundCase(ctx, c, []RefundItem{{ItemID: "I", RefundID: "R", AmountCent: 10}}, []RefundAllocation{{PaymentNo: "P", AmountCent: 10}}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AdmissionResult(ctx, "REPLAY", "PRE"); err != nil {
		t.Fatal(err)
	}
	exec, err := svc.ExecuteRefundCase(ctx, "REPLAY")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RefundCaseExecuted(ctx, "REPLAY", exec.CommandID, true, true, "RFD"); err != nil {
		t.Fatal(err)
	}
	var before int
	if err := db.QueryRow(`SELECT COUNT(*) FROM outbox_events WHERE aggregate_id='REPLAY' AND event_type='refund.case_updated'`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RefundCaseExecuted(ctx, "REPLAY", exec.CommandID, true, true, "RFD"); err != nil {
		t.Fatalf("replay: %v", err)
	}
	var after int
	if err := db.QueryRow(`SELECT COUNT(*) FROM outbox_events WHERE aggregate_id='REPLAY' AND event_type='refund.case_updated'`).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if before != 1 || after != 1 {
		t.Fatalf("case_updated before/after = %d/%d", before, after)
	}
}

func TestOrderSucceededRefundTotalMixedSources(t *testing.T) {
	db := refundCaseTestDB(t)
	ctx := context.Background()
	for _, row := range []struct {
		id, kind string
		amount   int64
	}{
		{"AS", refundKindAfterSale, 100},
		{"TCC", refundKindTCCGroup, 200},
		{"TCCP", refundKindTCCBatch, 999},
		{"CORR", refundKindCorrection, 999},
	} {
		if _, err := db.Exec(`INSERT INTO refund_cases
			(case_id, refund_id, parent_case_id, kind, order_no, source, amount_cent, state, version)
			VALUES (?,?,?,?,?,?,?,?,1)`, row.id, row.id, "", row.kind, "MIX", "test", row.amount, refundCaseSucceeded); err != nil {
			t.Fatal(err)
		}
	}
	got, err := orderSucceededRefundTotal(ctx, db, "MIX")
	if err != nil {
		t.Fatal(err)
	}
	if got != 300 {
		t.Fatalf("total = %d, want 300", got)
	}
}
