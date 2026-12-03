# AI-BACKFILL-01 — 复盘（2026-12-03）

| 项 | 值 |
|---|---|
| 状态 | 契约 B PASS；Spec v1.0.0；ADR Accepted（2026-12-03） |
| 测试 | `go test ./internal/services/ai` PASS；Redis Stack 下 **61 PASS / 0 SKIP**；普通 Redis 59/2；无 Redis 49/12（Redis-gated skip） |
| 改动 | 只加 Spec/ADR/测试/索引；未改 AI 业务实现 |
| 审查 | tools/chat/rag/provider/knowledge/ops brief 均 PASS；报告在 `.tmp/review/AI-BACKFILL-01/` |

## 1. 模块

| Spec | 模块 | ADR | AC（有引用/未验证） | 契约 B |
|---|---|---|---:|---|
| SPEC-0006 | ai-tools-hitl | 0019 | 10/3 | PASS |
| SPEC-0007 | ai-chat | 0020 | 9/5 | PASS |
| SPEC-0008 | ai-rag | 0021 | 8/2 | PASS |
| SPEC-0009 | ai-provider | 0022 | 4/2 | PASS |
| SPEC-0010 | ai-ops-brief | 0023 | 2/6 | PASS |
| SPEC-0011 | ai-knowledge | 0024 | 4/2 | PASS |

合计：**57 条 AC，37 有引用 / 20 未验证**；未验证均标 known gap/owner/expiry，不冒充已验证。

## 2. 新增测试

- `cart_draft_tool_test.go`：draft 校验/库存/身份/read-only/save。
- `chat_validation_test.go`：超长消息、session key。
- `lazy_rag_test.go`：未就绪 fail-closed、Set 后委托。
- `quality_test.go`：SearchKnowledge nil/空/limit。
- `feedback_test.go`：rating/comment/存储缺失。
- `limiter_test.go`：无 Redis noop。
- `usage_key_test.go`：usage key/itoa。
- `ops_brief_test.go`：聚合/天数 clamp/反馈校验。

## 3. 主要 known gaps

- `draft_cart` Redis `Get/Complete`、HITL 并发/清理无直接测试。
- chat timeout/session TTL/20/usage chat 直接测试/失败隔离。
- RAG reconcile/失败隔离。
- limiter Redis window/失败隔离。
- ops brief Latest/Feedback/Scheduler/webhook 失败发布/重试。
- 知识面失败隔离。

## 4. 结论

- AI 模块的 Spec/ADR/check ref 基线已建立；不是 Release，不声称 AC-VERIFIED。
- 下一步：人类批准 6 份 Spec/ADR；后续 change 用 Spec Kit 做 delta；需要覆盖率时补 Redis/HTTP 集成测试。
