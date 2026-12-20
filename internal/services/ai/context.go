package ai

import (
	"context"
	"encoding/json"
	"sync"
)

// userIDKey carries the authenticated user from the gRPC handler into tools.
// Tools must never take a user id from model-generated arguments.
type userIDKey struct{}

func withUserID(ctx context.Context, id int64) context.Context {
	return context.WithValue(ctx, userIDKey{}, id)
}

func userIDFromContext(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(userIDKey{}).(int64)
	return id, ok && id > 0
}

// turnIDKey carries the server-issued turn into tool/draft code. It is never
// derived from model arguments.
type turnIDKey struct{}

func withTurnID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, turnIDKey{}, id)
}

func turnIDFromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(turnIDKey{}).(string)
	return id, ok && id != ""
}

// turnActionStoreKey gives the campaign tool access to the server-owned action
// record store created for this Chat request.
type turnActionStoreKey struct{}

func withTurnActionStore(ctx context.Context, store turnActionStore) context.Context {
	return context.WithValue(ctx, turnActionStoreKey{}, store)
}

func turnActionStoreFromContext(ctx context.Context) turnActionStore {
	store, _ := ctx.Value(turnActionStoreKey{}).(turnActionStore)
	return store
}

// draftSink holds at most one action-bearing proposal for the current turn.
// publishActionDraft is called only after the proposal record is persisted.
type draftSink struct {
	mu         sync.Mutex
	data       []byte
	actionID   string
	actionType string
	actionN    int
	actionErr  error
}

type draftSinkKey struct{}

func withDraftSink(ctx context.Context) (context.Context, *draftSink) {
	s := &draftSink{}
	return context.WithValue(ctx, draftSinkKey{}, s), s
}

func publishActionDraft(ctx context.Context, actionID, actionType string, v any) {
	s, ok := ctx.Value(draftSinkKey{}).(*draftSink)
	if !ok || s == nil {
		return
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return
	}
	s.mu.Lock()
	s.data = raw
	s.actionID = actionID
	s.actionType = actionType
	s.actionN++
	s.mu.Unlock()
}

func recordActionError(ctx context.Context, err error) {
	s, ok := ctx.Value(draftSinkKey{}).(*draftSink)
	if !ok || s == nil || err == nil {
		return
	}
	s.mu.Lock()
	s.actionErr = err
	s.mu.Unlock()
}

func actionSinkError(ctx context.Context) error {
	s, ok := ctx.Value(draftSinkKey{}).(*draftSink)
	if !ok || s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.actionErr
}

func actionDraftCount(ctx context.Context) int {
	s, ok := ctx.Value(draftSinkKey{}).(*draftSink)
	if !ok || s == nil {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.actionN
}

// take returns this turn's draft payload and metadata. The caller must treat
// actionN > 1 as a failed turn; no last-wins action is exposed.
func (s *draftSink) take() (data []byte, actionID, actionType string, actionN int) {
	if s == nil {
		return nil, "", "", 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	data, actionID, actionType, actionN = s.data, s.actionID, s.actionType, s.actionN
	s.data, s.actionID, s.actionType, s.actionN = nil, "", "", 0
	return data, actionID, actionType, actionN
}
