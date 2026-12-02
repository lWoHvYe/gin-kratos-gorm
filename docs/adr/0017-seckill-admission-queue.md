# 0017 — Seckill admission, mirror, and order queue

| 项 | 值 |
|---|---|
| Status | Accepted 2026-12-02（backfill 回填，人类按建议确认） |
| Deciders | Human；lead（backfill） |
| Related | SPEC-0004；ADR-0007（结算/准入边界） |
| Supersedes | 无 |

## 背景

seckill 模块已有代码/测试，但没有 active Spec。回填时命中三个不可逆/跨服务选择：库存权威、Redis 准入镜像、order 队列/DLQ。本文记录当前决策，不把历史偶然写成新设计。

## Decision

1. **库存权威**：inventory 的 `seckill_stocks`/ledger 是唯一权威；seckill 只调用 Allocate/Release/GetSeckillStock；`seckill_activities.stock_total` 是申请量，不是可售余额。
2. **Redis 准入镜像**：`seckill:{id}:meta/stock/users/tokens` 是准入镜像，不是权威；未预热/镜像丢失时 **fail-closed**，不继续扣减；恢复需 warmup。
3. **准入原子性**：Lua 脚本原子完成“状态检查/售罄/同 token/扣减/写 users/tokens”；同一用户同一活动一个资格；token=HMAC(activity,user,secret) 派生，DB 唯一约束兜底。
4. **order 队列**：`seckill.order.requested.>` JetStream WorkQueue；order+payment 成功后才 ack；transient 最多 5 次；永久失败进 DLQ + 资格 FAILED；DLQ replay 仅 operator、仅 FAILED/非终态、按 token 幂等。
5. **per_user_limit**：当前只支持每用户一个资格（quantity=1）；`per_user_limit>1` 是 known gap，未实现前不得声称支持。

## Alternatives

- Redis 作为权威库存：否决，无法与 inventory ledger/对账一致。
- 准入失败后自动重建 Redis：否决，重建前无法判定是否超卖；先 fail-closed。
- DLQ 自动无限重放：否决，重复下单/支付风险；operator-only。

## Consequences

- Redis 丢失会短时拒绝准入，但不会超卖；需要 warmup/恢复流程。
- `per_user_limit>1` 不能靠现有代码满足；要新 Spec/ADR。
- DLQ replay 是人工运维动作，不是自动补偿。
- 对账只告警，不自动修复库存。

## Verification

- SPEC-0004 AC-SECK-03/04/05/06/09（有引用）；AC-SECK-12 未验证（known gap，见 SPEC §9 Gap 2）；S1/S2/S3 脚本；chaos/reserve 测试。
- 回填未执行生产演练；Redis 重建/多仓/限购>1 仍是 known gap。
- ADR accepted ≠ Spec approved；SPEC-0004 仍 `draft`，AC 状态由契约 B 更新。
