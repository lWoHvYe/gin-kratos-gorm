package order

import (
	"context"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

func TestGetOrderExposesRefundReviewMarker(t *testing.T) {
	db := orderTestDB(t)
	seedAC27ATwoGroupOrder(t, db, "ORD-REVIEW-PROJ")
	if _, err := db.Exec(`INSERT INTO order_refund_admissions
		(refund_id, order_no, group_no, result, state, amount_cent)
		VALUES ('RF-REVIEW-PROJ','ORD-REVIEW-PROJ','G1','REVIEW_REQUIRED','PENDING_REMOTE',100)`); err != nil {
		t.Fatal(err)
	}
	svc := New(db, nil, nil, nil, nil, nil, nil)
	got, err := svc.GetOrder(context.Background(), &pb.GetOrderRequest{OrderNo: "ORD-REVIEW-PROJ", Admin: true})
	if err != nil {
		t.Fatal(err)
	}
	g1 := projectedGroup(t, got, "G1")
	if !g1.GetRefundReviewRequired() || g1.GetRefundReviewTicket() != "RVW:RF-REVIEW-PROJ" {
		t.Fatalf("G1 review = %v/%q", g1.GetRefundReviewRequired(), g1.GetRefundReviewTicket())
	}
	g2 := projectedGroup(t, got, "G2")
	if g2.GetRefundReviewRequired() || g2.GetRefundReviewTicket() != "" {
		t.Fatalf("G2 review leaked: %v/%q", g2.GetRefundReviewRequired(), g2.GetRefundReviewTicket())
	}
}
