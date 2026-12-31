package ai

import (
	"context"
	"strings"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/gen/mall/v1"

	"github.com/cloudwego/eino/schema"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestChatRejectsTooLongMessage(t *testing.T) {
	svc := newTestService(t, fakeAgent{chunks: []*schema.Message{}}, &fakeSessions{}, fakeLimiter{allowed: true})
	stream := &fakeChatStream{ctx: context.Background()}
	err := svc.Chat(&pb.AIChatRequest{UserId: 7, Message: strings.Repeat("a", maxMessageRunes+1)}, stream)
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("error = %v, want InvalidArgument", err)
	}
	if len(stream.events) != 0 {
		t.Fatalf("events = %+v, want none", stream.events)
	}
}

func TestSessionKeyIsScopedAndStable(t *testing.T) {
	a := sessionKey(7, "s1")
	b := sessionKey(7, "s1")
	c := sessionKey(8, "s1")
	if a != b {
		t.Fatal("session key not stable")
	}
	if a == c {
		t.Fatal("session key not user-scoped")
	}
	if !strings.HasPrefix(a, "ai:sess:7:") {
		t.Fatalf("key = %s", a)
	}
}
