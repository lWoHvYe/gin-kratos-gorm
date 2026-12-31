package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/gen/mall/v1"

	"github.com/redis/go-redis/v9"
)

const cartDraftTTL = 10 * time.Minute

type CartDraftWriter interface {
	Save(ctx context.Context, draftID string, userID int64, draft any) error
	PopRecent(ctx context.Context, userID int64) ([]byte, bool)
}

type redisCartDraftWriter struct{ cache redis.UniversalClient }

func NewCartDraftWriter(cache redis.UniversalClient) CartDraftWriter {
	return &redisCartDraftWriter{cache: cache}
}

type storedCartDraft struct {
	UserID int64           `json:"user_id"`
	TurnID string          `json:"turn_id"`
	Draft  json.RawMessage `json:"draft"`
}

func (w *redisCartDraftWriter) Save(ctx context.Context, draftID string, userID int64, draft any) error {
	turnID, ok := turnIDFromContext(ctx)
	if !ok {
		return fmt.Errorf("cart draft requires a turn id")
	}
	raw, err := json.Marshal(draft)
	if err != nil {
		return err
	}
	body, err := json.Marshal(storedCartDraft{UserID: userID, TurnID: turnID, Draft: raw})
	if err != nil {
		return err
	}
	if err := w.cache.Set(ctx, "ai:cart:draft:"+draftID, body, cartDraftTTL).Err(); err != nil {
		return err
	}
	recent := "ai:cart:recent:" + fmt.Sprintf("%d", userID)
	_ = w.cache.LPush(ctx, recent, raw).Err()
	_ = w.cache.LTrim(ctx, recent, 0, 4).Err()
	_ = w.cache.Expire(ctx, recent, cartDraftTTL).Err()
	return nil
}

func (w *redisCartDraftWriter) PopRecent(ctx context.Context, userID int64) ([]byte, bool) {
	raw, err := w.cache.LPop(ctx, "ai:cart:recent:"+fmt.Sprintf("%d", userID)).Bytes()
	if err != nil {
		return nil, false
	}
	return raw, true
}

func (s *Service) requireCartDraftTurn(ctx context.Context, stored storedCartDraft) error {
	if stored.TurnID == "" {
		return apperr.NotFound("cart draft not found")
	}
	if s.turns == nil {
		return apperr.Unavailable("turn state is unavailable", nil)
	}
	marker, ok, err := s.turns.Done(ctx, stored.UserID, stored.TurnID)
	if errors.Is(err, errTurnStateCorrupt) {
		return apperr.Conflict("cart draft turn state is invalid")
	}
	if err != nil {
		return apperr.Unavailable("turn state is unavailable", err)
	}
	if !ok || marker.UserID != stored.UserID {
		return apperr.NotFound("cart draft not found")
	}
	return nil
}

func (s *Service) GetCartDraft(ctx context.Context, req *pb.GetCartDraftRequest) (*pb.CartDraftReply, error) {
	if req.GetUserId() <= 0 || req.GetDraftId() == "" {
		return nil, apperr.Invalid("draft_id and user_id are required")
	}
	key := "ai:cart:draft:" + req.GetDraftId()
	if done, err := s.cache.Get(ctx, "ai:cart:done:"+req.GetDraftId()).Int64(); err == nil {
		if done == req.GetUserId() {
			return &pb.CartDraftReply{Confirmed: true}, nil
		}
		return nil, apperr.NotFound("cart draft not found")
	}
	raw, err := s.cache.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, apperr.NotFound("cart draft not found or expired")
	}
	if err != nil {
		return nil, apperr.Unavailable("load cart draft", err)
	}
	var stored storedCartDraft
	if err := json.Unmarshal(raw, &stored); err != nil {
		return nil, apperr.Conflict("cart draft is invalid; regenerate it")
	}
	if stored.UserID != req.GetUserId() {
		return nil, apperr.NotFound("cart draft not found")
	}
	if err := s.requireCartDraftTurn(ctx, stored); err != nil {
		return nil, err
	}
	return &pb.CartDraftReply{DraftJson: string(stored.Draft)}, nil
}

func (s *Service) CompleteCartDraft(ctx context.Context, req *pb.CompleteCartDraftRequest) (*pb.Empty, error) {
	if req.GetUserId() <= 0 || req.GetDraftId() == "" {
		return nil, apperr.Invalid("draft_id and user_id are required")
	}
	key := "ai:cart:draft:" + req.GetDraftId()
	if done, err := s.cache.Get(ctx, "ai:cart:done:"+req.GetDraftId()).Int64(); err == nil {
		if done == req.GetUserId() {
			return &pb.Empty{}, nil
		}
		return nil, apperr.NotFound("cart draft not found")
	}
	raw, err := s.cache.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, apperr.NotFound("cart draft not found or expired")
	}
	if err != nil {
		return nil, apperr.Unavailable("load cart draft", err)
	}
	var stored storedCartDraft
	if err := json.Unmarshal(raw, &stored); err != nil {
		return nil, apperr.Conflict("cart draft is invalid; regenerate it")
	}
	if stored.UserID != req.GetUserId() {
		return nil, apperr.NotFound("cart draft not found")
	}
	if err := s.requireCartDraftTurn(ctx, stored); err != nil {
		return nil, err
	}
	if err := s.cache.Set(ctx, "ai:cart:done:"+req.GetDraftId(), fmt.Sprintf("%d", req.GetUserId()), cartDraftTTL).Err(); err != nil {
		return nil, apperr.Internal("complete cart draft", err)
	}
	_ = s.cache.Del(ctx, key).Err()
	return &pb.Empty{}, nil
}
