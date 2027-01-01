package gateway

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	aiv1 "github.com/lWoHvYe/mall-ai/contracts/ai/api/gen/mall/ai/v1"

	"gin-kratos-gorm/internal/platform/metrics"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type fakeAIChatStream struct {
	aiv1.AIService_ChatClient
	events []*aiv1.AIChatEvent
	index  int
	err    error
}

func (s *fakeAIChatStream) Recv() (*aiv1.AIChatEvent, error) {
	if s.err != nil {
		return nil, s.err
	}
	if s.index >= len(s.events) {
		return nil, io.EOF
	}
	ev := s.events[s.index]
	s.index++
	return ev, nil
}

func (s *fakeAIChatStream) CloseSend() error { return nil }

type fakeAIChatClient struct {
	aiv1.AIServiceClient
	got       *aiv1.AIChatRequest
	calls     int
	err       error
	streamErr error
}

func (f *fakeAIChatClient) Chat(_ context.Context, in *aiv1.AIChatRequest, _ ...grpc.CallOption) (grpc.ServerStreamingClient[aiv1.AIChatEvent], error) {
	f.calls++
	f.got = in
	if f.err != nil {
		return nil, f.err
	}
	return &fakeAIChatStream{events: []*aiv1.AIChatEvent{
		{Type: "delta", Delta: "ok", TurnId: "turn-1"},
		{Type: "done", TurnId: "turn-1"},
	}, err: f.streamErr}, nil
}

func postAIChat(t *testing.T, ai *fakeAIChatClient, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	manager := gatewayTestJWT(t)
	token, _, err := manager.Generate(7, []string{"user"}, 1)
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngine(nil, manager, &Clients{
		AI:       ai,
		Identity: &fakeGatewayIdentity{status: "ACTIVE", version: 1},
	}, Options{AIEnabled: true})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ai/chat", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func TestAIChatForwardsOptionalContextAndUsesTokenUserID(t *testing.T) {
	ai := &fakeAIChatClient{}
	rec := postAIChat(t, ai, `{"session_id":"s1","message":"看看这个订单","user_id":999,"context":{"kind":"order","ref":"ORD-1"}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if ai.got == nil {
		t.Fatal("AI Chat was not called")
	}
	if ai.got.GetUserId() != 7 {
		t.Fatalf("AI user_id = %d, want token user 7", ai.got.GetUserId())
	}
	if ai.got.GetContext().GetKind() != "order" || ai.got.GetContext().GetRef() != "ORD-1" {
		t.Fatalf("AI context = %+v", ai.got.GetContext())
	}
	if !strings.Contains(rec.Body.String(), `"type":"delta"`) || !strings.Contains(rec.Body.String(), `"type":"done"`) {
		t.Fatalf("SSE response missing expected events: %s", rec.Body.String())
	}
}

func TestAIChatOldRequestHasNoContext(t *testing.T) {
	ai := &fakeAIChatClient{}
	rec := postAIChat(t, ai, `{"session_id":"s1","message":"你好"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if ai.got == nil || ai.got.GetContext() != nil {
		t.Fatalf("old request context = %+v, want nil", ai.got.GetContext())
	}
}

func TestAIChatRejectsInvalidContextBeforeCallingAI(t *testing.T) {
	for _, body := range []string{
		`{"message":"hi","context":{"kind":"bogus","ref":"ORD-1"}}`,
		`{"message":"hi","context":{"kind":"order","ref":""}}`,
		`{"message":"hi","context":{"kind":"order","ref":"bad\nref"}}`,
		`{"message":"hi","context":{"kind":"after_sale","ref":"` + strings.Repeat("x", 65) + `"}}`,
	} {
		ai := &fakeAIChatClient{}
		rec := postAIChat(t, ai, body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("body=%s status = %d, want 400 (%s)", body, rec.Code, rec.Body.String())
		}
		if ai.calls != 0 {
			t.Fatalf("body=%s AI calls = %d, want 0", body, ai.calls)
		}
	}
}

func TestAIChatMapsAIStreamUnavailable(t *testing.T) {
	ai := &fakeAIChatClient{err: status.Error(codes.Unavailable, "down")}
	rec := postAIChat(t, ai, `{"message":"hi"}`)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503 (%s)", rec.Code, rec.Body.String())
	}
}

func TestAIChatMapsFirstStreamRecvContextErrors(t *testing.T) {
	cases := []struct {
		code codes.Code
		want int
	}{
		{codes.NotFound, http.StatusNotFound},
		{codes.InvalidArgument, http.StatusBadRequest},
		{codes.Unavailable, http.StatusServiceUnavailable},
	}
	for _, tc := range cases {
		ai := &fakeAIChatClient{streamErr: status.Error(tc.code, "context failure")}
		rec := postAIChat(t, ai, `{"message":"hi","context":{"kind":"order","ref":"ORD-1"}}`)
		if rec.Code != tc.want {
			t.Fatalf("stream error %v status = %d, want %d (%s)", tc.code, rec.Code, tc.want, rec.Body.String())
		}
	}
}

// gatewayAIChatServer is a real gRPC server on the C-A draft contract
// (mall.ai.v1). It proves the gateway's streaming call reaches the draft full
// method path /mall.ai.v1.AIService/Chat without a fake client.
type gatewayAIChatServer struct {
	aiv1.UnimplementedAIServiceServer
	got *aiv1.AIChatRequest
}

func (s *gatewayAIChatServer) Chat(in *aiv1.AIChatRequest, stream grpc.ServerStreamingServer[aiv1.AIChatEvent]) error {
	s.got = in
	if err := stream.Send(&aiv1.AIChatEvent{Type: "delta", Delta: "hello", TurnId: "turn-grpc"}); err != nil {
		return err
	}
	// v2 vocabulary over the real C-A hop (SPEC-0042 SSE2-AC-01/02/05):
	// payload_json-carrying events plus an unknown type mid-stream.
	if err := stream.Send(&aiv1.AIChatEvent{Type: "tool_call", TurnId: "turn-grpc",
		PayloadJson: `{"name":"search_products","arguments":"{\"query\":\"键\"}"}`}); err != nil {
		return err
	}
	if err := stream.Send(&aiv1.AIChatEvent{Type: "ghost_event", TurnId: "turn-grpc"}); err != nil {
		return err
	}
	if err := stream.Send(&aiv1.AIChatEvent{Type: "usage", TurnId: "turn-grpc",
		PayloadJson: `{"prompt_tokens":2,"completion_tokens":3,"total_tokens":5}`}); err != nil {
		return err
	}
	return stream.Send(&aiv1.AIChatEvent{Type: "done", TurnId: "turn-grpc"})
}

func startGatewayAIChatServerForTest(t *testing.T, srv *gatewayAIChatServer) aiv1.AIServiceClient {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	aiv1.RegisterAIServiceServer(server, srv)
	go func() { _ = server.Serve(lis) }()
	t.Cleanup(server.Stop)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, err := grpc.DialContext(ctx, lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return aiv1.NewAIServiceClient(conn)
}

func TestAIChatGatewayToDraftContractGRPCSeam(t *testing.T) {
	gin.SetMode(gin.TestMode)
	manager := gatewayTestJWT(t)
	token, _, err := manager.Generate(7, []string{"user"}, 1)
	if err != nil {
		t.Fatal(err)
	}
	srv := &gatewayAIChatServer{}
	client := startGatewayAIChatServerForTest(t, srv)
	baseUnknown := testutil.ToFloat64(metrics.AIUnknownEvents.WithLabelValues("gateway", "unknown-type"))
	engine := NewEngine(nil, manager, &Clients{
		AI:       client,
		Identity: &fakeGatewayIdentity{status: "ACTIVE", version: 1},
	}, Options{AIEnabled: true})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ai/chat",
		strings.NewReader(`{"session_id":"s1","message":"hi","context":{"kind":"order","ref":"ORD-1"}}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if srv.got == nil || srv.got.GetUserId() != 7 || srv.got.GetContext().GetRef() != "ORD-1" || srv.got.GetMessage() != "hi" {
		t.Fatalf("grpc server got = %+v", srv.got)
	}
	body := rec.Body.String()
	for _, want := range []string{`"type":"delta"`, `"type":"tool_call"`, `"type":"usage"`, `"type":"done"`, `"total_tokens":5`} {
		if !strings.Contains(body, want) {
			t.Fatalf("SSE response missing %s: %s", want, body)
		}
	}
	if strings.Contains(body, "ghost_event") || strings.Contains(body, "payload_json") {
		t.Fatalf("unknown type or payload_json leaked through the real gRPC hop: %s", body)
	}
	if got := testutil.ToFloat64(metrics.AIUnknownEvents.WithLabelValues("gateway", "unknown-type")) - baseUnknown; got != 1 {
		t.Fatalf("gateway-service degradation metric: got %v want 1", got)
	}
}
