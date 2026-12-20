package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gin-kratos-gorm/internal/platform/id"

	"github.com/redis/go-redis/v9"
)

const (
	turnActionTTL       = 30 * time.Minute
	turnActionProposed  = "PROPOSED"
	turnActionConsumed  = "CONSUMED"
	turnActionCartDraft = "cart_draft"
	turnActionCampaign  = "campaign_draft"
)

type turnActionRecord struct {
	OwnerID    int64           `json:"owner_id"`
	Admin      bool            `json:"admin"`
	TurnID     string          `json:"turn_id"`
	ActionType string          `json:"action_type"`
	DraftHash  string          `json:"draft_hash,omitempty"`
	Payload    json.RawMessage `json:"payload"`
	State      string          `json:"state"`
}

type turnActionStore interface {
	Save(ctx context.Context, actionID string, rec turnActionRecord) error
	Load(ctx context.Context, actionID string) (turnActionRecord, bool, error)
	Claim(ctx context.Context, actionID string) (bool, error)
}

type redisTurnActionStore struct{ cache redis.UniversalClient }

func newRedisTurnActionStore(cache redis.UniversalClient) turnActionStore {
	return &redisTurnActionStore{cache: cache}
}

func turnActionKey(actionID string) string { return "ai:action:" + actionID }

var turnActionClaimScript = redis.NewScript(`
local raw = redis.call('get', KEYS[1])
if not raw then return 0 end
local decoded, rec = pcall(cjson.decode, raw)
if not decoded or type(rec) ~= 'table' then return -1 end
if rec['state'] ~= 'PROPOSED' then return 0 end
rec['state'] = 'CONSUMED'
redis.call('set', KEYS[1], cjson.encode(rec), 'KEEPTTL')
return 1
`)

func (s *redisTurnActionStore) Save(ctx context.Context, actionID string, rec turnActionRecord) error {
	if s == nil || s.cache == nil {
		return fmt.Errorf("turn action store is unavailable")
	}
	raw, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	return s.cache.Set(ctx, turnActionKey(actionID), raw, turnActionTTL).Err()
}

func (s *redisTurnActionStore) Load(ctx context.Context, actionID string) (turnActionRecord, bool, error) {
	if s == nil || s.cache == nil {
		return turnActionRecord{}, false, fmt.Errorf("turn action store is unavailable")
	}
	raw, err := s.cache.Get(ctx, turnActionKey(actionID)).Bytes()
	if err == redis.Nil {
		return turnActionRecord{}, false, nil
	}
	if err != nil {
		return turnActionRecord{}, false, err
	}
	var rec turnActionRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		return turnActionRecord{}, false, fmt.Errorf("%w: invalid action record", errTurnStateCorrupt)
	}
	return rec, true, nil
}

func (s *redisTurnActionStore) Claim(ctx context.Context, actionID string) (bool, error) {
	if s == nil || s.cache == nil {
		return false, fmt.Errorf("turn action store is unavailable")
	}
	result, err := turnActionClaimScript.Run(ctx, s.cache, []string{turnActionKey(actionID)}).Int64()
	if err != nil {
		return false, err
	}
	switch result {
	case 0:
		return false, nil
	case -1:
		return false, fmt.Errorf("%w: invalid action record", errTurnStateCorrupt)
	case 1:
		return true, nil
	default:
		return false, fmt.Errorf("unexpected turn action claim result %d", result)
	}
}

// publishCampaignAction stores the exact admin-chat draft as a server-issued
// action proposal, then registers it with the current turn sink. Save succeeds
// before the sink counts the proposal; a failed save yields no action.
func publishCampaignAction(ctx context.Context, out *campaignDraftOutput) (string, error) {
	store := turnActionStoreFromContext(ctx)
	if store == nil {
		return "", fmt.Errorf("turn action store is unavailable")
	}
	uid, ok := userIDFromContext(ctx)
	if !ok || uid <= 0 {
		return "", fmt.Errorf("authenticated admin is required")
	}
	turnID, ok := turnIDFromContext(ctx)
	if !ok {
		return "", fmt.Errorf("chat turn id is required")
	}
	payload, err := json.Marshal(out)
	if err != nil {
		return "", err
	}
	actionID := id.Event()
	rec := turnActionRecord{
		OwnerID: uid, Admin: true, TurnID: turnID,
		ActionType: turnActionCampaign, DraftHash: draftOutputHash(out),
		Payload: payload, State: turnActionProposed,
	}
	if err := store.Save(ctx, actionID, rec); err != nil {
		recordActionError(ctx, err)
		return "", err
	}
	publishActionDraft(ctx, actionID, turnActionCampaign, out)
	return actionID, nil
}
