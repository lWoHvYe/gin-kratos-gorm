package ai

import (
	"context"
	"strings"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/gen/mall/v1"

	"github.com/cloudwego/eino/schema"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type contextOrderClient struct {
	orderClient
	calls  int
	gotReq *pb.GetOrderRequest
	order  *pb.Order
	err    error
}

func (f *contextOrderClient) GetOrder(_ context.Context, in *pb.GetOrderRequest, _ ...grpc.CallOption) (*pb.Order, error) {
	f.calls++
	f.gotReq = in
	if f.err != nil {
		return nil, f.err
	}
	return f.order, nil
}

type contextAfterSaleClient struct {
	afterSalesClient
	calls  int
	gotReq *pb.GetAfterSaleRequest
	record *pb.AfterSale
	err    error
}

func (f *contextAfterSaleClient) GetAfterSale(_ context.Context, in *pb.GetAfterSaleRequest, _ ...grpc.CallOption) (*pb.AfterSale, error) {
	f.calls++
	f.gotReq = in
	if f.err != nil {
		return nil, f.err
	}
	return f.record, nil
}

type capturingContextAgent struct {
	calls  int
	inputs [][]*schema.Message
	chunks []*schema.Message
	err    error
}

func (a *capturingContextAgent) Stream(_ context.Context, input []*schema.Message) (*schema.StreamReader[*schema.Message], error) {
	a.calls++
	a.inputs = append(a.inputs, append([]*schema.Message(nil), input...))
	if a.err != nil {
		return nil, a.err
	}
	chunks := a.chunks
	if len(chunks) == 0 {
		chunks = []*schema.Message{{Role: schema.Assistant, Content: "好的"}}
	}
	return schema.StreamReaderFromArray(chunks), nil
}

func newContextTestService(t *testing.T, agent agentRunner, sessions *fakeSessions, orders *contextOrderClient, afterSales *contextAfterSaleClient) *Service {
	t.Helper()
	svc := newTestService(t, agent, sessions, fakeLimiter{allowed: true})
	svc.orders = orders
	svc.afterSales = afterSales
	return svc
}

func activeTurnCount(t *testing.T, svc *Service) int {
	t.Helper()
	store, ok := svc.turns.(*memoryTurnStore)
	if !ok {
		t.Fatalf("turn store = %T, want *memoryTurnStore", svc.turns)
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	return len(store.active)
}

func validContextOrder() *pb.Order {
	return &pb.Order{
		OrderNo:          "ORD-1",
		UserId:           7,
		Status:           "PAID",
		PayCent:          5000,
		PaidCent:         5000,
		RefundedCent:     100,
		RefundStatus:     "PARTIAL",
		RefundState:      "PARTIAL",
		ShipmentStatus:   "SHIPPED",
		PackageCount:     2,
		WarehouseCount:   2,
		AvailableActions: []string{"apply_after_sale", "receive"},
		Items:            []*pb.OrderItem{{Name: "Widget", Quantity: 1}},
		FulfillmentGroups: []*pb.OrderFulfillmentGroup{{
			GroupNo: "G1", WarehouseId: 1, Status: "SHIPPED", RefundState: "NONE",
		}},
		GroupActions:    []*pb.OrderGroupAction{{GroupNo: "G1", Action: "apply_after_sale"}},
		ReceiverName:    "Secret Name",
		ReceiverPhone:   "13800000000",
		ReceiverAddress: "Secret Address",
	}
}

func validContextAfterSale() *pb.AfterSale {
	return &pb.AfterSale{
		AfterSaleNo:         "AS-1",
		OrderNo:             "ORD-1",
		UserId:              7,
		Type:                "RETURN_REFUND",
		Status:              "RETURNING",
		AmountCent:          500,
		EffectiveAmountCent: 500,
		RefundedCent:        0,
		RefundNo:            "REF-1",
		AmountState:         "CONSUMED",
		RestockState:        "NONE",
		Reason:              "Secret reason",
		ReturnCarrier:       "SF",
		ReturnTrackingNo:    "Secret tracking",
		ResponsibilityParty: "Secret party",
	}
}

func TestValidateChatContext(t *testing.T) {
	valid := []*pb.AIChatContext{
		{Kind: "order", Ref: "ORD-1"},
		{Kind: " order ", Ref: " ORD-1 "},
		{Kind: "after_sale", Ref: "AS-1"},
	}
	for _, c := range valid {
		if _, _, err := validateChatContext(c); err != nil {
			t.Fatalf("valid context %+v rejected: %v", c, err)
		}
	}
	invalid := []*pb.AIChatContext{
		{Kind: "bogus", Ref: "ORD-1"},
		{Kind: "order", Ref: ""},
		{Kind: "order", Ref: strings.Repeat("x", chatContextMaxRef+1)},
		{Kind: "order", Ref: "ORD-1\nnext"},
		{Kind: "order", Ref: "ORD-1\x00"},
	}
	for _, c := range invalid {
		if _, _, err := validateChatContext(c); status.Code(err) != codes.InvalidArgument {
			t.Fatalf("invalid context %+v err = %v, want InvalidArgument", c, err)
		}
	}
}

func TestContextSnapshotExcludesPIIAndFreeText(t *testing.T) {
	orderPrompt := orderContextSnapshotPrompt(validContextOrder())
	for _, want := range []string{`"order_no":"ORD-1"`, `"status":"PAID"`, `"available_actions":["apply_after_sale","receive"]`, `"group_actions":[{"group_no":"G1","action":"apply_after_sale"}]`} {
		if !strings.Contains(orderPrompt, want) {
			t.Fatalf("order context missing %q: %s", want, orderPrompt)
		}
	}
	for _, bad := range []string{"Secret Name", "13800000000", "Secret Address", "receiver_name", "receiver_phone", "receiver_address"} {
		if strings.Contains(orderPrompt, bad) {
			t.Fatalf("order context leaked %q: %s", bad, orderPrompt)
		}
	}

	afterSalePrompt := afterSaleContextSnapshotPrompt(validContextAfterSale())
	for _, want := range []string{`"after_sale_no":"AS-1"`, `"order_no":"ORD-1"`, `"status":"RETURNING"`, `"refund_no":"REF-1"`, `"restock_state":"NONE"`} {
		if !strings.Contains(afterSalePrompt, want) {
			t.Fatalf("after-sale context missing %q: %s", want, afterSalePrompt)
		}
	}
	for _, bad := range []string{"Secret reason", "Secret tracking", "Secret party", "reason", "return_tracking_no", "responsibility_"} {
		if strings.Contains(afterSalePrompt, bad) {
			t.Fatalf("after-sale context leaked %q: %s", bad, afterSalePrompt)
		}
	}
}

func TestContextSnapshotBoundsIndividualStrings(t *testing.T) {
	order := validContextOrder()
	order.Items = []*pb.OrderItem{{Name: strings.Repeat("x", 300), Quantity: 1}}
	order.AvailableActions = []string{strings.Repeat("a", 300)}
	order.GroupActions = []*pb.OrderGroupAction{{GroupNo: strings.Repeat("g", 100), Action: strings.Repeat("b", 100)}}
	orderPrompt := orderContextSnapshotPrompt(order)
	if strings.Contains(orderPrompt, strings.Repeat("x", chatContextMaxTextRunes+1)) ||
		!strings.Contains(orderPrompt, strings.Repeat("x", chatContextMaxTextRunes)) {
		t.Fatalf("item name was not bounded to %d runes", chatContextMaxTextRunes)
	}
	if strings.Contains(orderPrompt, strings.Repeat("a", chatContextMaxTextRunes+1)) {
		t.Fatalf("available action string was not bounded: %s", orderPrompt)
	}
	if strings.Contains(orderPrompt, strings.Repeat("g", chatContextMaxRef+1)) ||
		strings.Contains(orderPrompt, strings.Repeat("b", chatContextMaxShorts+1)) {
		t.Fatalf("group action strings were not bounded: %s", orderPrompt)
	}

	afterSale := validContextAfterSale()
	afterSale.RefundNo = strings.Repeat("r", 300)
	afterSale.Status = strings.Repeat("s", 300)
	afterSalePrompt := afterSaleContextSnapshotPrompt(afterSale)
	if strings.Contains(afterSalePrompt, strings.Repeat("r", chatContextMaxRef+1)) ||
		strings.Contains(afterSalePrompt, strings.Repeat("s", chatContextMaxShorts+1)) {
		t.Fatalf("after-sale strings were not bounded: %s", afterSalePrompt)
	}
}

func TestResolveChatContextOwnershipAndErrors(t *testing.T) {
	ctx := context.Background()
	uid := int64(7)

	orders := &contextOrderClient{order: validContextOrder()}
	afterSales := &contextAfterSaleClient{record: validContextAfterSale()}
	svc := &Service{orders: orders, afterSales: afterSales}

	prompt, err := svc.resolveChatContext(ctx, uid, &pb.AIChatContext{Kind: "order", Ref: "ORD-1"})
	if err != nil || !strings.Contains(prompt, `"order_no":"ORD-1"`) {
		t.Fatalf("resolve order = %q, %v", prompt, err)
	}
	if orders.gotReq.GetUserId() != uid || orders.gotReq.GetOrderNo() != "ORD-1" {
		t.Fatalf("GetOrder request = %+v", orders.gotReq)
	}

	orders.order = &pb.Order{OrderNo: "ORD-1", UserId: 99}
	if _, err := svc.resolveChatContext(ctx, uid, &pb.AIChatContext{Kind: "order", Ref: "ORD-1"}); status.Code(err) != codes.NotFound {
		t.Fatalf("unowned order err = %v, want NotFound", err)
	}

	orders.order = nil
	orders.err = status.Error(codes.Unavailable, "order down")
	if _, err := svc.resolveChatContext(ctx, uid, &pb.AIChatContext{Kind: "order", Ref: "ORD-1"}); status.Code(err) != codes.Unavailable {
		t.Fatalf("order unavailable err = %v, want Unavailable", err)
	}

	orders.err = nil
	orders.order = nil
	orders.err = status.Error(codes.NotFound, "missing")
	if _, err := svc.resolveChatContext(ctx, uid, &pb.AIChatContext{Kind: "order", Ref: "ORD-1"}); status.Code(err) != codes.NotFound {
		t.Fatalf("missing order err = %v, want NotFound", err)
	}

	orders.err = status.Error(codes.Internal, "boom")
	if _, err := svc.resolveChatContext(ctx, uid, &pb.AIChatContext{Kind: "order", Ref: "ORD-1"}); status.Code(err) != codes.Unavailable {
		t.Fatalf("internal order err = %v, want Unavailable", err)
	}

	orders.err = nil
	afterSales.record = &pb.AfterSale{AfterSaleNo: "AS-1", UserId: 99}
	if _, err := svc.resolveChatContext(ctx, uid, &pb.AIChatContext{Kind: "after_sale", Ref: "AS-1"}); status.Code(err) != codes.NotFound {
		t.Fatalf("unowned after-sale err = %v, want NotFound", err)
	}

	afterSales.record = validContextAfterSale()
	afterSales.err = status.Error(codes.NotFound, "missing")
	if _, err := svc.resolveChatContext(ctx, uid, &pb.AIChatContext{Kind: "after_sale", Ref: "AS-1"}); status.Code(err) != codes.NotFound {
		t.Fatalf("missing after-sale err = %v, want NotFound", err)
	}
	afterSales.err = nil
	prompt, err = svc.resolveChatContext(ctx, uid, &pb.AIChatContext{Kind: "after_sale", Ref: "AS-1"})
	if err != nil || !strings.Contains(prompt, `"after_sale_no":"AS-1"`) {
		t.Fatalf("resolve after-sale = %q, %v", prompt, err)
	}

	if _, err := svc.resolveChatContext(ctx, uid, &pb.AIChatContext{Kind: "bogus", Ref: "X"}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("bogus kind err = %v, want InvalidArgument", err)
	}

	nilSvc := &Service{}
	if _, err := nilSvc.resolveChatContext(ctx, uid, &pb.AIChatContext{Kind: "order", Ref: "ORD-1"}); status.Code(err) != codes.Unavailable {
		t.Fatalf("nil order client err = %v, want Unavailable", err)
	}
	if _, err := nilSvc.resolveChatContext(ctx, uid, &pb.AIChatContext{Kind: "after_sale", Ref: "AS-1"}); status.Code(err) != codes.Unavailable {
		t.Fatalf("nil after-sale client err = %v, want Unavailable", err)
	}
}

func TestChatInjectsOrderContextWithoutPersistingSnapshot(t *testing.T) {
	agent := &capturingContextAgent{chunks: []*schema.Message{{Role: schema.Assistant, Content: "当前订单已发货"}}}
	sessions := &fakeSessions{}
	orders := &contextOrderClient{order: validContextOrder()}
	svc := newContextTestService(t, agent, sessions, orders, &contextAfterSaleClient{})
	stream := &fakeChatStream{ctx: context.Background()}
	err := svc.Chat(&pb.AIChatRequest{
		UserId: 7, SessionId: "ctx-order", Message: "这个订单什么状态",
		Context: &pb.AIChatContext{Kind: "order", Ref: "ORD-1"},
	}, stream)
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if agent.calls != 1 || len(agent.inputs) != 1 {
		t.Fatalf("agent calls = %d, inputs = %d", agent.calls, len(agent.inputs))
	}
	if !strings.Contains(agent.inputs[0][0].Content, `"order_no":"ORD-1"`) || !strings.Contains(agent.inputs[0][0].Content, "当前客户页面订单上下文") {
		t.Fatalf("context system message missing: %+v", agent.inputs[0])
	}
	if orders.gotReq.GetUserId() != 7 {
		t.Fatalf("context order user = %d", orders.gotReq.GetUserId())
	}
	if len(sessions.appended) != 2 || sessions.appended[0].Role != schema.User || sessions.appended[1].Role != schema.Assistant {
		t.Fatalf("session appended = %+v, want user+assistant only", sessions.appended)
	}
	if strings.Contains(sessions.appended[0].Content, "当前客户页面订单上下文") || strings.Contains(sessions.appended[1].Content, "order_no") {
		t.Fatalf("context snapshot persisted to session: %+v", sessions.appended)
	}
}

func TestChatInjectsAfterSaleContext(t *testing.T) {
	agent := &capturingContextAgent{}
	sessions := &fakeSessions{}
	afterSales := &contextAfterSaleClient{record: validContextAfterSale()}
	svc := newContextTestService(t, agent, sessions, &contextOrderClient{}, afterSales)
	stream := &fakeChatStream{ctx: context.Background()}
	err := svc.Chat(&pb.AIChatRequest{
		UserId: 7, SessionId: "ctx-after-sale", Message: "售后进度",
		Context: &pb.AIChatContext{Kind: "after_sale", Ref: "AS-1"},
	}, stream)
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if !strings.Contains(agent.inputs[0][0].Content, `"after_sale_no":"AS-1"`) || !strings.Contains(agent.inputs[0][0].Content, "售后上下文") {
		t.Fatalf("after-sale context prompt missing: %+v", agent.inputs[0])
	}
	if strings.Contains(agent.inputs[0][0].Content, "Secret reason") || strings.Contains(agent.inputs[0][0].Content, "Secret tracking") {
		t.Fatalf("after-sale context leaked free text: %+v", agent.inputs[0])
	}
}

func TestChatRejectsBadContextBeforeModel(t *testing.T) {
	cases := []struct {
		name   string
		req    *pb.AIChatRequest
		orders *contextOrderClient
		after  *contextAfterSaleClient
		code   codes.Code
	}{
		{
			name:   "unowned order",
			req:    &pb.AIChatRequest{UserId: 7, Message: "订单", Context: &pb.AIChatContext{Kind: "order", Ref: "ORD-1"}},
			orders: &contextOrderClient{order: &pb.Order{OrderNo: "ORD-1", UserId: 99}},
			code:   codes.NotFound,
		},
		{
			name:   "malformed kind",
			req:    &pb.AIChatRequest{UserId: 7, Message: "订单", Context: &pb.AIChatContext{Kind: "bogus", Ref: "ORD-1"}},
			orders: &contextOrderClient{order: validContextOrder()},
			code:   codes.InvalidArgument,
		},
		{
			name:   "downstream unavailable",
			req:    &pb.AIChatRequest{UserId: 7, Message: "订单", Context: &pb.AIChatContext{Kind: "order", Ref: "ORD-1"}},
			orders: &contextOrderClient{err: status.Error(codes.Unavailable, "down")},
			code:   codes.Unavailable,
		},
		{
			name:  "unowned after-sale",
			req:   &pb.AIChatRequest{UserId: 7, Message: "售后", Context: &pb.AIChatContext{Kind: "after_sale", Ref: "AS-1"}},
			after: &contextAfterSaleClient{record: &pb.AfterSale{AfterSaleNo: "AS-1", UserId: 99}},
			code:  codes.NotFound,
		},
		{
			name:   "empty record",
			req:    &pb.AIChatRequest{UserId: 7, Message: "订单", Context: &pb.AIChatContext{Kind: "order", Ref: "ORD-1"}},
			orders: &contextOrderClient{},
			code:   codes.NotFound,
		},
		{
			name:   "missing record",
			req:    &pb.AIChatRequest{UserId: 7, Message: "订单", Context: &pb.AIChatContext{Kind: "order", Ref: "ORD-1"}},
			orders: &contextOrderClient{err: status.Error(codes.NotFound, "missing")},
			code:   codes.NotFound,
		},
		{
			name:   "downstream internal",
			req:    &pb.AIChatRequest{UserId: 7, Message: "订单", Context: &pb.AIChatContext{Kind: "order", Ref: "ORD-1"}},
			orders: &contextOrderClient{err: status.Error(codes.Internal, "boom")},
			code:   codes.Unavailable,
		},
		{
			name:  "missing after-sale",
			req:   &pb.AIChatRequest{UserId: 7, Message: "售后", Context: &pb.AIChatContext{Kind: "after_sale", Ref: "AS-1"}},
			after: &contextAfterSaleClient{err: status.Error(codes.NotFound, "missing")},
			code:  codes.NotFound,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			agent := &capturingContextAgent{}
			sessions := &fakeSessions{}
			if tc.orders == nil {
				tc.orders = &contextOrderClient{}
			}
			if tc.after == nil {
				tc.after = &contextAfterSaleClient{}
			}
			svc := newContextTestService(t, agent, sessions, tc.orders, tc.after)
			stream := &fakeChatStream{ctx: context.Background()}
			err := svc.Chat(tc.req, stream)
			if status.Code(err) != tc.code {
				t.Fatalf("code = %v, want %v (err=%v)", status.Code(err), tc.code, err)
			}
			if ref := tc.req.GetContext().GetRef(); ref != "" && strings.Contains(err.Error(), ref) {
				t.Fatalf("error echoed client context ref %q: %v", ref, err)
			}
			if agent.calls != 0 {
				t.Fatalf("agent calls = %d, want 0", agent.calls)
			}
			if sessions.loads != 0 || len(sessions.appended) != 0 || len(stream.events) != 0 {
				t.Fatalf("failure had side effects: loads=%d appended=%d events=%d", sessions.loads, len(sessions.appended), len(stream.events))
			}
			if got := activeTurnCount(t, svc); got != 0 {
				t.Fatalf("failed context left %d active turn(s)", got)
			}
		})
	}
}

func TestChatAdminIgnoresContextAndMissingContextUnchanged(t *testing.T) {
	customerAgent := &capturingContextAgent{}
	adminAgent := &capturingContextAgent{}
	sessions := &fakeSessions{}
	orders := &contextOrderClient{order: validContextOrder()}
	svc := newContextTestService(t, customerAgent, sessions, orders, &contextAfterSaleClient{})
	svc.adminAgent = adminAgent

	// Admin chat ignores context and never reads a customer record.
	stream := &fakeChatStream{ctx: context.Background()}
	err := svc.Chat(&pb.AIChatRequest{
		UserId: 7, SessionId: "admin-ctx", Message: "经营数据", Admin: true,
		Context: &pb.AIChatContext{Kind: "order", Ref: "ORD-1"},
	}, stream)
	if err != nil {
		t.Fatalf("admin Chat: %v", err)
	}
	if orders.calls != 0 {
		t.Fatalf("admin context read order client %d times", orders.calls)
	}
	if adminAgent.calls != 1 || strings.Contains(adminAgent.inputs[0][0].Content, "当前客户页面订单上下文") {
		t.Fatalf("admin agent received context: %+v", adminAgent.inputs)
	}

	// A no-context customer request keeps the original message shape.
	stream = &fakeChatStream{ctx: context.Background()}
	err = svc.Chat(&pb.AIChatRequest{UserId: 7, SessionId: "plain", Message: "你好"}, stream)
	if err != nil {
		t.Fatalf("plain Chat: %v", err)
	}
	if orders.calls != 0 {
		t.Fatalf("plain request read order client %d times", orders.calls)
	}
	if customerAgent.calls != 1 || len(customerAgent.inputs[0]) != 1 || customerAgent.inputs[0][0].Role != schema.User {
		t.Fatalf("plain request messages = %+v", customerAgent.inputs)
	}
}
