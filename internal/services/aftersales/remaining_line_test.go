package aftersales

import "testing"

// AC-12 read model: when the line quantity is exhausted, no refundable amount
// may remain, even if the captured-capped payment was below line_paid.
func TestRemainingLineFacts(t *testing.T) {
	cases := []struct {
		name                   string
		linePaid, refundedCent int64
		lineQty, refundedQty   int64
		wantQty, wantCent      int64
	}{
		{name: "partial quantity", linePaid: 1000, refundedCent: 300, lineQty: 3, refundedQty: 1, wantQty: 2, wantCent: 700},
		{name: "quantity exhausted with captured cap", linePaid: 1000, refundedCent: 300, lineQty: 1, refundedQty: 1, wantQty: 0, wantCent: 0},
		{name: "nothing refunded", linePaid: 1000, refundedCent: 0, lineQty: 1, refundedQty: 0, wantQty: 1, wantCent: 1000},
		{name: "over-refunded quantity clamps", linePaid: 1000, refundedCent: 500, lineQty: 1, refundedQty: 2, wantQty: 0, wantCent: 0},
		{name: "negative cent clamps", linePaid: 100, refundedCent: 200, lineQty: 2, refundedQty: 0, wantQty: 2, wantCent: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			qty, cent := remainingLineFacts(tc.linePaid, tc.refundedCent, tc.lineQty, tc.refundedQty)
			if qty != tc.wantQty || cent != tc.wantCent {
				t.Fatalf("remaining = %d/%d, want %d/%d", qty, cent, tc.wantQty, tc.wantCent)
			}
		})
	}
}
