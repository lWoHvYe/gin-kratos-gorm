---
id: SPEC-0010
title: ai-ops-brief
status: approved           # backfill baseline；人类 2026-12-03 批准
version: 1.0.0
updated_at: 2026-12-03
owner: lead
change_id: AI-BACKFILL-01
approved_by: human
approved_at: 2026-12-03
domain: ai
backfill: true
adr: [0023]
---

# SPEC-0010 — ai-ops-brief（as-is module contract，backfilled）

> 人类 2026-12-03 批准为 backfill baseline；不是 Release PASS，不声称 AC-VERIFIED。AC 状态保持审查者填写（`有引用/未验证`），known gaps 仍开放。

## 1. 目标/非目标

**目标**：定义 AI ops brief 的确定性聚合、调度、webhook、反馈、失败隔离；作为后续 AI change 的基线。

**非目标**：不定义 chat/tools/RAG/provider；不定义业务数据写入；不用模型生成数字。

## 2. 边界/角色

- `OpsBrief`：聚合订单/售后/低库存；summary/links。
- `LatestOpsBrief`：Redis latest；无 -> NotFound。
- `OpsFeedback`：rating/comment/day list。
- Scheduler：每日一次、lock/done、webhook HMAC、成功后发布。
- 不写业务数据；失败不影响主链路。

## 3. 关键行为

### 3.1 Brief

- days 默认 1、上限 30；from=now-days，to=now。
- 聚合：订单 stats、售后 stats、低库存 threshold=10/limit=5。
- summary 数字来自聚合；links 由低库存 SKU 生成。
- 聚合失败 -> Unavailable；不写 latest。

### 3.2 Latest/Feedback

- `LatestOpsBrief`：Redis `ai:ops:latest`；无 -> NotFound；解码失败 -> Internal。
- `OpsFeedback`：rating±1；comment≤500；day 默认今天；LPUSH/LTRIM 1000/180d。

### 3.3 Scheduler/Webhook

- 每日一次：done key + 30m lock；失败释放 lock、不写 done。
- webhook：`X-Mall-Timestamp` + `X-Mall-Signature: sha256=HMAC(secret, timestamp.body)`；secret≥16；非 2xx 失败。
- 成功后 latest/done 48h；失败不发布。
- ops brief 失败不影响主链路。

## 4. 验收标准（AC）

| AC | 行为 | 检查类型 | 检查引用 | 状态 |
|---|---|---|---|---|
| AC-AIO-01 | days 默认1/上限30；聚合订单/售后/低库存；summary/links | 测试 | `ops_brief_test.go:TestOpsBriefAggregatesAndClampsDays` | 有引用 |
| AC-AIO-02 | 聚合 RPC 失败 -> Unavailable；不写 latest | 契约检查 | `ops_brief.go`；**无直接测试** | 未验证 |
| AC-AIO-03 | Latest：无 -> NotFound；有 -> 解码 | 契约检查 | `ops_brief.go`；**无直接测试** | 未验证 |
| AC-AIO-04 | OpsFeedback rating±1/comment≤500/day/LTRIM 1000/180d | 契约检查 | `ops_brief.go`；**无直接测试** | 未验证 |
| AC-AIO-05 | scheduler 每日一次；done/lock；失败释放 lock | 契约检查 | `ops_brief_scheduler.go`；**无直接测试** | 未验证 |
| AC-AIO-06 | webhook HMAC timestamp/body；secret≥16；2xx | 测试 | `ops_brief_scheduler_test.go:TestPostOpsBriefWebhookSignsRequest`/`TestPostOpsBriefWebhookFailsClosedWithoutSecret`/`TestPostOpsBriefWebhookRejectsNon2xx`/`TestWebhookSignatureBindsTimestampAndBody` | 有引用 |
| AC-AIO-07 | webhook 失败不写 latest/done；成功后 48h | 契约检查 | `ops_brief_scheduler.go`；**无直接测试** | 未验证 |
| AC-AIO-08 | AI/ops brief 失败不影响主链路 | 契约检查 | **无 check ref（架构不变量）** | 未验证 |

## 5. 状态所有权

| 数据 | 唯一写入方 | 说明 |
|---|---|---|
| `ai:ops:latest` | scheduler | 48h |
| `ai:ops:brief:<day>` | scheduler | done 48h |
| `ai:ops:brief:lock:<day>` | scheduler | 30m |
| `ai:ops:feedback:<day>` | OpsFeedback | 180d/1000 |
| 业务数据 | order/aftersales/inventory | AI 只读 |

## 6. 接口/事件/错误

- gRPC：`OpsBrief`、`LatestOpsBrief`、`OpsFeedback`。
- 依赖：order/aftersales/inventory stats、Redis、webhook。
- 错误：Invalid（rating/comment）、Unavailable（聚合）、NotFound（latest）、Internal（decode/store）。

## 7. 异常/恢复

- 聚合失败：Unavailable，不写 latest/done。
- webhook 失败：不写 latest/done，lock 释放，允许重试。
- latest 缺失：NotFound。
- scheduler 多副本：lock 30m；过期可重复生成，latest/done 覆盖幂等。
- ops brief 失败：不影响主链路。

## 8. 兼容/回滚

- webhook headers/signature 是外部契约；变更需兼容。
- latest/done 48h；反馈 180d；key 变更需迁移。
- 回滚：停止 scheduler；保留 latest；不写业务数据。

## 9. Known gaps

| # | Gap | owner/expiry |
|---|---|---|
| 1 | Latest/Feedback/Scheduler 无直接测试 | lead / 2026-12-31 |
| 2 | webhook 重试/DLQ 未定义 | lead / 2026-12-31 |
| 3 | 多副本 lock 过期重复生成边界 | lead / 2026-12-31 |
| 4 | 失败隔离无故障注入 | lead / 2026-12-31 |

## 10. ADR

- [ADR-0023](../../docs/adr/0023-ai-ops-brief.md)：确定性聚合/调度/webhook 签名/失败语义。
- 模型生成/多副本调度/重试队列需新 ADR。

## 11. Backfill

- 来源：`internal/services/ai/{ops_brief,ops_brief_scheduler}.go`、`ops_brief_scheduler_test.go`。
- 置信度：中高；AC-AIO-02/03/04/05/07/08 未验证。
- 未知项按 §9 处理。
