package order

import "testing"

func TestAvailableActionsRefundStateMatrix(t *testing.T) {
	cases := []struct {
		name     string
		status   string
		refund   string
		mustHave []string
		mustNot  []string
	}{
		{"pending", statusPendingPayment, refundStateNone, []string{actionPay, actionCancel}, nil},
		{"pending_refunding", statusPendingPayment, refundStateRefunding, nil, []string{actionPay, actionCancel}},
		{"paid", statusPaid, refundStateNone, []string{actionShip, actionApplyAfterSale}, nil},
		{"paid_refunding", statusPaid, refundStateRefunding, nil, []string{actionShip, actionApplyAfterSale}},
		{"paid_full", statusPaid, refundStateFull, nil, []string{actionShip, actionApplyAfterSale}},
		{"allocated_refunding", statusAllocated, refundStateRefunding, nil, []string{actionShip, actionApplyAfterSale}},
		{"shipped", statusShipped, refundStateNone, []string{actionReceive, actionApplyAfterSale}, nil},
		{"shipped_refunding", statusShipped, refundStateRefunding, []string{actionReceive}, []string{actionApplyAfterSale}},
		{"shipped_full", statusShipped, refundStateFull, []string{actionReceive}, []string{actionApplyAfterSale}},
		{"completed", statusCompleted, refundStateNone, []string{actionApplyAfterSale}, nil},
		{"completed_refunding", statusCompleted, refundStateRefunding, nil, []string{actionApplyAfterSale}},
		{"completed_full", statusCompleted, refundStateFull, nil, []string{actionApplyAfterSale}},
		{"cancelled", statusCancelled, refundStateNone, nil, []string{actionPay, actionShip, actionReceive, actionApplyAfterSale}},
	}
	for _, tc := range cases {
		got := availableActions(&orderRecord{Status: tc.status, RefundState: tc.refund})
		for _, action := range tc.mustHave {
			if !containsAction(got, action) {
				t.Fatalf("%s: missing %s in %v", tc.name, action, got)
			}
		}
		for _, action := range tc.mustNot {
			if containsAction(got, action) {
				t.Fatalf("%s: unexpected %s in %v", tc.name, action, got)
			}
		}
	}
}

func TestGroupActionsRequireOpenPermitAndNoFullRefund(t *testing.T) {
	base := func(refund string) *orderRecord {
		return &orderRecord{Status: statusAllocated, RefundState: refund}
	}
	open := &fulfillmentGroup{GroupNo: "G1", Status: statusAllocated, PermitState: permitNone}
	if actions := newOrderActionPolicy(base(refundStateNone), []*fulfillmentGroup{open}).groupActions(); !containsGroupAction(actions, "G1", actionShip) {
		t.Fatalf("open permit actions = %+v, want G1 ship", actions)
	}
	revoked := &fulfillmentGroup{GroupNo: "G1", Status: statusAllocated, PermitState: permitRevoked}
	if actions := newOrderActionPolicy(base(refundStateNone), []*fulfillmentGroup{revoked}).groupActions(); containsGroupAction(actions, "G1", actionShip) {
		t.Fatalf("revoked permit exposed ship: %+v", actions)
	}
	consumed := &fulfillmentGroup{GroupNo: "G1", Status: statusAllocated, PermitState: permitConsumed}
	if actions := newOrderActionPolicy(base(refundStateNone), []*fulfillmentGroup{consumed}).groupActions(); containsGroupAction(actions, "G1", actionShip) {
		t.Fatalf("consumed permit exposed ship: %+v", actions)
	}
	if actions := newOrderActionPolicy(base(refundStateFull), []*fulfillmentGroup{open}).groupActions(); containsGroupAction(actions, "G1", actionShip) {
		t.Fatalf("full refund exposed ship: %+v", actions)
	}
	shipped := &fulfillmentGroup{GroupNo: "G1", Status: statusShipped}
	actions := newOrderActionPolicy(&orderRecord{Status: statusAllocated, RefundState: refundStateNone}, []*fulfillmentGroup{shipped}).groupActions()
	if !containsGroupAction(actions, "G1", actionReceive) || !containsGroupAction(actions, "G1", actionApplyAfterSale) {
		t.Fatalf("shipped group actions = %+v", actions)
	}
	actions = newOrderActionPolicy(&orderRecord{Status: statusAllocated, RefundState: refundStateFull}, []*fulfillmentGroup{shipped}).groupActions()
	if !containsGroupAction(actions, "G1", actionReceive) || containsGroupAction(actions, "G1", actionApplyAfterSale) {
		t.Fatalf("full-refund shipped actions = %+v", actions)
	}
}

func TestActionCompatibilityProjection(t *testing.T) {
	single := (&orderRecord{
		OrderNo: "ORD-ACT-1", Status: statusShipped, RefundState: refundStateNone,
	}).toProto(nil, []*fulfillmentGroup{{GroupNo: "G1", Status: statusShipped}})
	if len(single.GetAvailableActions()) == 0 || single.GetAvailableActions()[0] != actionReceive {
		t.Fatalf("single-group actions = %v, want unsuffixed receive", single.GetAvailableActions())
	}
	if len(single.GetGroupActions()) != 0 {
		t.Fatalf("single-group typed actions = %+v, want none", single.GetGroupActions())
	}

	multi := (&orderRecord{
		OrderNo: "ORD-ACT-2", Status: statusAllocated, RefundState: refundStateNone,
	}).toProto(nil, []*fulfillmentGroup{
		{GroupNo: "G1", Status: statusShipped},
		{GroupNo: "G2", Status: statusAllocated, PermitState: permitNone},
	})
	for _, action := range multi.GetAvailableActions() {
		switch action {
		case actionShip, actionReceive, actionApplyAfterSale:
			t.Fatalf("multi-group order leaked a bare group action: %v", action)
		}
	}
	if !containsString(multi.GetAvailableActions(), actionShip+"_group:G2") ||
		!containsString(multi.GetAvailableActions(), actionReceive+"_group:G1") {
		t.Fatalf("multi-group actions = %v", multi.GetAvailableActions())
	}
	typed := map[string]bool{}
	for _, action := range multi.GetGroupActions() {
		typed[action.GetGroupNo()+"/"+action.GetAction()] = true
	}
	if !typed["G2/ship"] || !typed["G1/receive"] || typed["G1/ship"] {
		t.Fatalf("multi-group typed actions = %+v", multi.GetGroupActions())
	}

	// A multi-group order that has not paid yet keeps its order-level pay/cancel
	// unsuffixed; only the group-level actions use the compatibility suffix.
	pending := (&orderRecord{
		OrderNo: "ORD-ACT-3", Status: statusPendingPayment, RefundState: refundStateNone,
	}).toProto(nil, []*fulfillmentGroup{
		{GroupNo: "G1", Status: "PENDING", PermitState: permitNone},
		{GroupNo: "G2", Status: "PENDING", PermitState: permitNone},
	})
	for _, action := range []string{actionPay, actionCancel} {
		if !containsString(pending.GetAvailableActions(), action) {
			t.Fatalf("multi-group pending actions = %v, want unsuffixed %s", pending.GetAvailableActions(), action)
		}
	}
	for _, action := range pending.GetAvailableActions() {
		if action == actionPay+"_group:G1" || action == actionCancel+"_group:G2" {
			t.Fatalf("multi-group pending suffixed an order-level action: %v", pending.GetAvailableActions())
		}
	}
}

func containsGroupAction(actions []groupAction, groupNo, want string) bool {
	for _, action := range actions {
		if action.GroupNo == groupNo && action.Action == want {
			return true
		}
	}
	return false
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
