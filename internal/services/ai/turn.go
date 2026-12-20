package ai

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// turnDoneMarker is stored only by the atomic terminal commit. It is not
// authorization on its own: confirmations also check action ownership/type.
type turnDoneMarker struct {
	UserID    int64  `json:"user_id"`
	SessionID string `json:"session_id"`
	Admin     bool   `json:"admin"`
}

// turnStore owns the live chat lease and success marker. It is an interface so
// unit tests can install an explicit store without bypassing the lease.
type turnStore interface {
	Acquire(ctx context.Context, userID int64, sessionID, turnID string, ttl time.Duration) (bool, error)
	Commit(ctx context.Context, userID int64, sessionID string, admin bool, turnID string, doneTTL time.Duration) (bool, error)
	Release(ctx context.Context, userID int64, sessionID, turnID string) error
	Done(ctx context.Context, userID int64, turnID string) (turnDoneMarker, bool, error)
}

var errTurnStateCorrupt = fmt.Errorf("turn state is corrupt")

type redisTurnStore struct {
	cache redis.UniversalClient
}

func newRedisTurnStore(cache redis.UniversalClient) turnStore {
	return &redisTurnStore{cache: cache}
}

func turnSessionHash(sessionID string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(sessionID)))
	return hex.EncodeToString(sum[:12])
}

func turnActiveKey(userID int64, sessionID string) string {
	return fmt.Sprintf("ai:turn:{%d}:active:%s", userID, turnSessionHash(sessionID))
}

func turnDoneKey(userID int64, turnID string) string {
	return fmt.Sprintf("ai:turn:{%d}:done:%s", userID, turnID)
}

var turnCommitScript = redis.NewScript(`
if redis.call('get', KEYS[1]) ~= ARGV[1] then return 0 end
redis.call('set', KEYS[2], ARGV[2], 'PX', ARGV[3])
return 1
`)

var turnReleaseScript = redis.NewScript(`
if redis.call('get', KEYS[1]) == ARGV[1] then
  return redis.call('del', KEYS[1])
end
return 0
`)

func (s *redisTurnStore) Acquire(ctx context.Context, userID int64, sessionID, turnID string, ttl time.Duration) (bool, error) {
	if s == nil || s.cache == nil {
		return false, fmt.Errorf("turn store is unavailable")
	}
	if ttl <= 0 {
		ttl = 5 * time.Second
	}
	ok, err := s.cache.SetNX(ctx, turnActiveKey(userID, sessionID), turnID, ttl).Result()
	if err != nil {
		return false, err
	}
	return ok, nil
}

func (s *redisTurnStore) Commit(ctx context.Context, userID int64, sessionID string, admin bool, turnID string, doneTTL time.Duration) (bool, error) {
	if s == nil || s.cache == nil {
		return false, fmt.Errorf("turn store is unavailable")
	}
	if doneTTL <= 0 {
		doneTTL = 30 * time.Minute
	}
	marker, err := json.Marshal(turnDoneMarker{UserID: userID, SessionID: sessionID, Admin: admin})
	if err != nil {
		return false, err
	}
	result, err := turnCommitScript.Run(ctx, s.cache,
		[]string{turnActiveKey(userID, sessionID), turnDoneKey(userID, turnID)},
		turnID, string(marker), doneTTL.Milliseconds()).Int64()
	if err != nil {
		return false, err
	}
	return result == 1, nil
}

func (s *redisTurnStore) Release(ctx context.Context, userID int64, sessionID, turnID string) error {
	if s == nil || s.cache == nil {
		return fmt.Errorf("turn store is unavailable")
	}
	return turnReleaseScript.Run(ctx, s.cache, []string{turnActiveKey(userID, sessionID)}, turnID).Err()
}

func (s *redisTurnStore) Done(ctx context.Context, userID int64, turnID string) (turnDoneMarker, bool, error) {
	if s == nil || s.cache == nil {
		return turnDoneMarker{}, false, fmt.Errorf("turn store is unavailable")
	}
	raw, err := s.cache.Get(ctx, turnDoneKey(userID, turnID)).Bytes()
	if err == redis.Nil {
		return turnDoneMarker{}, false, nil
	}
	if err != nil {
		return turnDoneMarker{}, false, err
	}
	var marker turnDoneMarker
	if err := json.Unmarshal(raw, &marker); err != nil || marker.UserID <= 0 || marker.SessionID == "" {
		return turnDoneMarker{}, false, fmt.Errorf("%w: invalid done marker", errTurnStateCorrupt)
	}
	return marker, true, nil
}
