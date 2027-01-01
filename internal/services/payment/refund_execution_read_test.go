package payment

import (
	"context"
	"io"
	"log/slog"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

func TestGetRefundExecutionsReadsFacts(t *testing.T) {
	db := refundExecutorTestDB(t)
	if _, err := db.Exec(`INSERT INTO payment_refund_executions
		(execution_id, case_id, command_id, state) VALUES ('EX1','CASE1','CMD1','SUCCEEDED')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO payment_refunds
		(refund_no, case_id, command_id, payment_no, amount_cent) VALUES ('RFD1','CASE1','CMD1','P1',100)`); err != nil {
		t.Fatal(err)
	}
	svc := New(db, nil, "", slog.New(slog.NewTextHandler(io.Discard, nil)))
	got, err := svc.GetRefundExecutions(context.Background(), &pb.GetRefundExecutionsRequest{CaseId: "CASE1"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.GetExecutions()) != 1 || got.GetExecutions()[0].GetState() != "SUCCEEDED" ||
		len(got.GetExecutions()[0].GetRefundNos()) != 1 {
		t.Fatalf("executions = %+v", got.GetExecutions())
	}
}
