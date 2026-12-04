package order

import (
	"context"
	"testing"

	pb "gin-kratos-gorm/api/gen/mall/v1"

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
