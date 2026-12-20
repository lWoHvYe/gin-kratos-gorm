package ai

import (
	"context"
	"sync"
	"time"
)

// memoryTurnStore is an explicit test double for the production Redis turn
// store. It is never installed by New; production constructs fail closed.
type memoryTurnStore struct {
	mu     sync.Mutex
	active map[string]string
	done   map[string]turnDoneMarker
}

func newMemoryTurnStore() *memoryTurnStore {
	return &memoryTurnStore{active: map[string]string{}, done: map[string]turnDoneMarker{}}
}

func (s *memoryTurnStore) Acquire(_ context.Context, userID int64, sessionID, turnID string, _ time.Duration) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := turnActiveKey(userID, sessionID)
	if _, ok := s.active[key]; ok {
		return false, nil
	}
	s.active[key] = turnID
	return true, nil
}

func (s *memoryTurnStore) Commit(_ context.Context, userID int64, sessionID string, admin bool, turnID string, _ time.Duration) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active[turnActiveKey(userID, sessionID)] != turnID {
		return false, nil
	}
	s.done[turnID] = turnDoneMarker{UserID: userID, SessionID: sessionID, Admin: admin}
	return true, nil
}

func (s *memoryTurnStore) Release(_ context.Context, userID int64, sessionID, turnID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := turnActiveKey(userID, sessionID)
	if s.active[key] == turnID {
		delete(s.active, key)
	}
	return nil
}

func (s *memoryTurnStore) Done(_ context.Context, _ int64, turnID string) (turnDoneMarker, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	marker, ok := s.done[turnID]
	return marker, ok, nil
}

type memoryTurnActionStore struct {
	mu   sync.Mutex
	recs map[string]turnActionRecord
}

func newMemoryTurnActionStore() *memoryTurnActionStore {
	return &memoryTurnActionStore{recs: map[string]turnActionRecord{}}
}

func (s *memoryTurnActionStore) Save(_ context.Context, id string, rec turnActionRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.recs[id] = rec
	return nil
}

func (s *memoryTurnActionStore) Load(_ context.Context, id string) (turnActionRecord, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.recs[id]
	return rec, ok, nil
}

func (s *memoryTurnActionStore) Claim(_ context.Context, id string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.recs[id]
	if !ok {
		return false, nil
	}
	if rec.State != turnActionProposed {
		return false, nil
	}
	rec.State = turnActionConsumed
	s.recs[id] = rec
	return true, nil
}

func (s *memoryTurnStore) expireActiveForTest(userID int64, sessionID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.active, turnActiveKey(userID, sessionID))
}
