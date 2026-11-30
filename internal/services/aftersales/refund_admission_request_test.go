package aftersales

import (
	"testing"

	pb "gin-kratos-gorm/api/gen/mall/v1"
)

// AC-12: the admitted line composition is capped by the effective amount in
// line order; the request must remain internally consistent (sum+freight=amount).
func TestBuildRefundAdmissionRequestCapsLines(t *testing.T) {
	cases := []struct {
		name     string
		amount   int64
		lines    []*pb.RefundLine
		wantGood []int64
		wantFre  int64
	}{
		{
			name:   "uncapped path unchanged",
			amount: 1000,
			lines: []*pb.RefundLine{
				{LineNo: 1, Quantity: 1, GoodsCent: 600},
				{LineNo: 2, Quantity: 1, GoodsCent: 400},
			},
			wantGood: []int64{600, 400},
			wantFre:  0,
		},
		{
			name:   "single line capped to captured remainder",
			amount: 300,
			lines: []*pb.RefundLine{
				{LineNo: 1, Quantity: 1, GoodsCent: 1000},
			},
			wantGood: []int64{300},
			wantFre:  0,
		},
		{
			name:   "multiple lines capped in line order",
			amount: 500,
			lines: []*pb.RefundLine{
				{LineNo: 1, Quantity: 1, GoodsCent: 300},
				{LineNo: 2, Quantity: 1, GoodsCent: 400},
			},
			wantGood: []int64{300, 200},
			wantFre:  0,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req, err := buildRefundAdmissionRequest("AS-1", "ORD-1", "G1", "aftersale", tc.amount, "", "", tc.lines)
			if err != nil {
				t.Fatal(err)
			}
			var sum int64
			if len(req.GetLines()) != len(tc.wantGood) {
				t.Fatalf("lines = %d, want %d", len(req.GetLines()), len(tc.wantGood))
			}
			for i, line := range req.GetLines() {
				if line.GetGoodsCent() != tc.wantGood[i] {
					t.Fatalf("line %d goods = %d, want %d", i, line.GetGoodsCent(), tc.wantGood[i])
				}
				sum += line.GetGoodsCent()
			}
			if req.GetFreightRefundableCent() != tc.wantFre {
				t.Fatalf("freight = %d, want %d", req.GetFreightRefundableCent(), tc.wantFre)
			}
			if sum+req.GetFreightRefundableCent() != tc.amount {
				t.Fatalf("sum+freight = %d, want amount %d", sum+req.GetFreightRefundableCent(), tc.amount)
			}
		})
	}
}
