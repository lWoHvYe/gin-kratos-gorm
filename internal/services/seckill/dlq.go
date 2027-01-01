package seckill

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// ReplayDLQ re-publishes stored DLQ commands for FAILED and ORDERING
// qualifications. FAILED is conditionally moved to ORDERING before publishing
// (never ISSUED), and ORDERING is left unchanged. Every other status, including
// legacy ISSUED, is skipped without publishing or rewriting the qualification.
// It is deliberately operator-triggered; a permanent failure can be retried
// after the upstream problem is fixed.
func (s *Service) ReplayDLQ(ctx context.Context, req *pb.ReplaySeckillDLQRequest) (*pb.ReplaySeckillDLQReply, error) {
	if s.mq == nil || s.mq.JS == nil {
		return nil, apperr.Unavailable("nats is not configured", fmt.Errorf("jetstream client is nil"))
	}
	info, err := s.mq.JS.StreamInfo(seckillStream)
	if err != nil {
		return nil, apperr.Unavailable("read seckill stream", err)
	}
	limit := int(req.GetLimit())
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	reply := &pb.ReplaySeckillDLQReply{}
	var errs []string
	for seq := info.State.FirstSeq; seq <= info.State.LastSeq && int(reply.Replayed+reply.Skipped) < limit; seq++ {
		raw, err := s.mq.JS.GetMsg(seckillStream, seq)
		if err != nil || raw == nil || !strings.HasPrefix(raw.Subject, "seckill.order.dlq.") {
			continue
		}
		if req.GetActivityId() > 0 && !strings.HasSuffix(raw.Subject, fmt.Sprintf(".%d", req.GetActivityId())) {
			continue
		}
		var envelope struct {
			Command orderCommand `json:"command"`
		}
		if err := json.Unmarshal(raw.Data, &envelope); err != nil || envelope.Command.TokenHash == "" {
			reply.Skipped++
			continue
		}
		cmd := envelope.Command
		q, err := s.getQualification(ctx, cmd.TokenHash, cmd.UserID)
		if err != nil {
			reply.Skipped++
			continue
		}
		switch q.status {
		case "FAILED":
			// Claim the row as ORDERING before publishing. A failed publish
			// must not strand the row in a state the expiry worker can release.
			res, err := s.db.ExecContext(ctx, `UPDATE seckill_qualifications
				SET status='ORDERING', version=version+1 WHERE token_hash=? AND user_id=? AND status='FAILED'`,
				cmd.TokenHash, cmd.UserID)
			if err != nil {
				errs = append(errs, fmt.Sprintf("token %s: %v", cmd.TokenHash, err))
				reply.Skipped++
				continue
			}
			changed, _ := res.RowsAffected()
			if changed == 0 {
				current, readErr := s.getQualification(ctx, cmd.TokenHash, cmd.UserID)
				if readErr != nil || current.status != "FAILED" {
					reply.Skipped++
					continue
				}
				// The row is still FAILED (a concurrent transition may have
				// lost a race); try the conditional claim once more.
				res, err = s.db.ExecContext(ctx, `UPDATE seckill_qualifications
					SET status='ORDERING', version=version+1 WHERE token_hash=? AND user_id=? AND status='FAILED'`,
					cmd.TokenHash, cmd.UserID)
				if err != nil {
					errs = append(errs, fmt.Sprintf("token %s: %v", cmd.TokenHash, err))
					reply.Skipped++
					continue
				}
				if changed, _ = res.RowsAffected(); changed == 0 {
					reply.Skipped++
					continue
				}
			}
		case "ORDERING":
			// An ORDERING qualification is already owned by the worker path;
			// keep its state and version untouched.
		default:
			// Terminal, EXPIRING, legacy ISSUED and unknown statuses are never
			// replayed: retain the DLQ record for audit/runbook handling.
			reply.Skipped++
			continue
		}
		if err := s.publishReplayOrderCommand(ctx, cmd); err != nil {
			errs = append(errs, fmt.Sprintf("token %s: %v", cmd.TokenHash, err))
			reply.Skipped++
			continue
		}
		if err := s.mq.JS.DeleteMsg(seckillStream, seq); err != nil {
			errs = append(errs, fmt.Sprintf("erase %d: %v", seq, err))
		}
		reply.Replayed++
	}
	reply.Errors = strings.Join(errs, "; ")
	return reply, nil
}
