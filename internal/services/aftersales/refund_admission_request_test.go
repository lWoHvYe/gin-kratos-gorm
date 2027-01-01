package aftersales

import (
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

func TestBuildRefundAdmissionRequest(t *testing.T) {
	lines := []*pb.RefundLine{{LineNo: 1, Quantity: 1, GoodsCent: 1000}}
	req, err := buildRefundAdmissionRequest("AS-1", "ORD-1", "G1", "aftersale", 1200,
		"MERCHANT_WAREHOUSE", "OUT_OF_STOCK", lines)
	if err != nil {
		t.Fatal(err)
	}
	if len(req.GetLines()) != 1 || req.GetFreightRefundableCent() != 200 ||
		req.GetResponsibility() != "MERCHANT_WAREHOUSE" || req.GetReasonCode() != "OUT_OF_STOCK" {
		t.Fatalf("request = %+v", req)
	}
}

func TestBuildRefundAdmissionRequestLegacyAmountOnly(t *testing.T) {
	req, err := buildRefundAdmissionRequest("AS-2", "ORD-2", "G1", "aftersale", 5000, "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(req.GetLines()) != 0 || req.GetAmountCent() != 5000 || req.GetFreightRefundableCent() != 0 {
		t.Fatalf("legacy request = %+v", req)
	}
}

func TestBuildRefundAdmissionRequestCapsOverAmount(t *testing.T) {
	req, err := buildRefundAdmissionRequest("AS-3", "ORD-3", "G1", "aftersale", 500,
		"MERCHANT_WAREHOUSE", "OUT_OF_STOCK", []*pb.RefundLine{{LineNo: 1, Quantity: 1, GoodsCent: 1000}})
	if err != nil {
		t.Fatal(err)
	}
	if req.GetLines()[0].GetGoodsCent() != 500 || req.GetFreightRefundableCent() != 0 {
		t.Fatalf("capped request = %+v", req)
	}
}

func TestBuildRefundAdmissionRequestHoldsUndeterminedFreight(t *testing.T) {
	if _, err := buildRefundAdmissionRequest("AS-4", "ORD-4", "G1", "aftersale", 1200,
		"UNDETERMINED", "PENDING_REVIEW", []*pb.RefundLine{{LineNo: 1, Quantity: 1, GoodsCent: 1000}}); err == nil {
		t.Fatal("UNDETERMINED freight was released")
	}
}

func TestBuildRefundAdmissionRequestNormalizesResponsibility(t *testing.T) {
	// Lower-case input is normalized before the UNDETERMINED freight guard.
	if _, err := buildRefundAdmissionRequest("AS-5", "ORD-5", "G1", "aftersale", 1200,
		" undetermined ", "pending_review", []*pb.RefundLine{{LineNo: 1, Quantity: 1, GoodsCent: 1000}}); err == nil {
		t.Fatal("normalized UNDETERMINED freight was released")
	}
	req, err := buildRefundAdmissionRequest("AS-6", "ORD-6", "G1", "aftersale", 1200,
		"merchant_warehouse", "out_of_stock", []*pb.RefundLine{{LineNo: 1, Quantity: 1, GoodsCent: 1000}})
	if err != nil {
		t.Fatal(err)
	}
	if req.GetResponsibility() != "MERCHANT_WAREHOUSE" || req.GetReasonCode() != "OUT_OF_STOCK" {
		t.Fatalf("normalized request = %+v", req)
	}
}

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
		{
			name:   "later line capped to zero",
			amount: 300,
			lines: []*pb.RefundLine{
				{LineNo: 1, Quantity: 1, GoodsCent: 300},
				{LineNo: 2, Quantity: 1, GoodsCent: 400},
			},
			wantGood: []int64{300, 0},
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

func TestBuildRefundAdmissionRequestRejectsZeroAmountWithLines(t *testing.T) {
	if _, err := buildRefundAdmissionRequest("AS-7", "ORD-7", "G1", "aftersale", 0, "", "",
		[]*pb.RefundLine{{LineNo: 1, Quantity: 1, GoodsCent: 100}}); err == nil {
		t.Fatal("zero amount with positive lines was accepted")
	}
}

func TestBuildRefundAdmissionRequestRejectsNegativeAmount(t *testing.T) {
	if _, err := buildRefundAdmissionRequest("AS-8", "ORD-8", "G1", "aftersale", -1, "", "", nil); err == nil {
		t.Fatal("negative amount was accepted")
	}
}

func TestBuildRefundAdmissionRequestRejectsNegativeLine(t *testing.T) {
	if _, err := buildRefundAdmissionRequest("AS-9", "ORD-9", "G1", "aftersale", 1000, "", "",
		[]*pb.RefundLine{{LineNo: 1, Quantity: 1, GoodsCent: -1}}); err == nil {
		t.Fatal("negative line goods was accepted")
	}
}
