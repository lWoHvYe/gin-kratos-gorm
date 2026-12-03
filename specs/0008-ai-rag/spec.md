---
id: SPEC-0008
title: ai-rag
status: approved           # backfill baseline；人类 2026-12-03 批准
version: 1.0.0
updated_at: 2026-12-03
owner: lead
change_id: AI-BACKFILL-01
approved_by: human
approved_at: 2026-12-03
domain: ai
backfill: true
adr: [0021]
---

# SPEC-0008 — ai-rag（as-is module contract，backfilled）

> 人类 2026-12-03 批准为 backfill baseline；不是 Release PASS，不声称 AC-VERIFIED。AC 状态保持审查者填写（`有引用/未验证`），known gaps 仍开放。

## 1. 目标/非目标

**目标**：定义 AI RAG 的版本化索引、build/follower、catalog 事件同步、reconcile、lazy 降级；作为后续 AI change 的基线。

**非目标**：不定义 chat/工具/HITL/provider；不定义 catalog 主数据写入；不把 RAG 索引当 catalog 权威。

## 2. 边界/角色

- Build Job：`OpenRAG` 构建新 index/prefix，发布 current pointer/alias。
- Follower Pod：`OpenRAGFollower`/`RunRAGFollower` 只读 pointer/alias，不 build。
- 增量：`RunCatalogIndexConsumer` 消费 `shop.catalog.product.changed.v1`。
- 对账：`RunRAGReconcile` 周期修复漏事件。
- 降级：`lazyRAG` 未就绪 fail-closed，后台 swap。

## 3. 关键行为

### 3.1 索引/版本

- `OpenRAG` 用 embedder 生成文档向量，写版本化 index/prefix；发布 `ai:rag:current` pointer（无 TTL）+ alias。
- build lock 短 lease + 续约；并发 build 等待 current/alias 或接管过期 lease。
- Follower 只读 current/alias；不 embed catalog、不拿 build lock。

### 3.2 增量/对账

- `ON_SALE` -> `UpsertProduct`；其他/NotFound -> `DeleteProduct`；wrapped payload 兼容。
- at-least-once，重复 upsert/delete 幂等。
- reconcile 周期调用 `ReconcileProducts`；不是 watermark 替代。

### 3.3 降级/失败

- `lazyRAG` 未 Set 时 Search/Upsert/Delete/Reconcile 返回错误；Set 后可用。
- provider/Redis 不可用：RAG 不可用；chat 可继续（工具降级），不影响浏览/下单/支付。
- 旧 index 保留；pointer 切换；清理策略待定。

## 4. 验收标准（AC）

| AC | 行为 | 检查类型 | 检查引用 | 状态 |
|---|---|---|---|---|
| AC-RAG-01 | hash embedder 确定性/dim；OpenAI embedder 契约 | 测试 | `rag_test.go:TestHashEmbedderIsDeterministic`/`TestOpenAIEmbedderContract` | 有引用 |
| AC-RAG-02 | Redis index/search | 测试 | `rag_test.go:TestRAGRedisIndexAndSearch` | 有引用 |
| AC-RAG-03 | RRF/lexical/CJK/rerank | 测试 | `rag_test.go:TestFuseRRFRanksAgreementFirst`/`TestLexicalTermsSplitsCJK`/`TestRerankLexicalBoostsExactCoverage` | 有引用 |
| AC-RAG-04 | build 发布 current/alias；pointer 无 TTL；并发 build 等待/接管 | 测试 | `rag_follower_test.go:TestOpenRAGFollowerLoadsPublishedVersion`/`TestRunRAGFollowerFollowsPublishedPointer`/`TestRAGBuildDueFreshness` | 有引用 |
| AC-RAG-05 | follower 只读 current/alias，不 build | 测试 | `rag_follower_test.go:TestOpenRAGFollowerLoadsPublishedVersion`/`TestRunRAGFollowerFollowsPublishedPointer` | 有引用 |
| AC-RAG-06 | build lease 续约/释放 | 测试 | `rag_lease_test.go:TestRenewRAGLockExtendsOwnedLease` | 有引用 |
| AC-RAG-07 | catalog 事件 upsert/delete/status；wrapped payload | 测试 | `rag_consumer_test.go:TestApplyCatalogChangeUpsertsAndDeletes`/`TestDecodeCatalogEventAcceptsWrappedPayload` | 有引用 |
| AC-RAG-08 | reconcile 周期修复漏事件 | 契约检查 | `rag_reconcile.go`；**无直接测试** | 未验证 |
| AC-RAG-09 | lazyRAG 未就绪 fail-closed；Set 后可用 | 测试 | `lazy_rag_test.go:TestLazyRAGFailsClosedUntilSet`/`TestLazyRAGDelegatesAfterSet` | 有引用 |
| AC-RAG-10 | RAG 故障不影响 chat/主链路 | 契约检查 | **无 check ref（架构不变量）** | 未验证 |

## 5. 状态所有权

| 数据 | 唯一写入方 | 说明 |
|---|---|---|
| Redis index/version/current/alias | ai-rag build Job | pointer 发布；旧版本保留 |
| catalog product data | catalog | RAG 只读 |
| consumer offset | NATS durable | at-least-once |
| lazy pointer | ai-rag process | in-process，fail-closed |

## 6. 接口/事件/错误

- Go API：`RAGSearcher.Search`、`RAGIndex.UpsertProduct/DeleteProduct/ReconcileProducts`、`OpenRAG`/`OpenRAGFollower`/`RunRAGFollower`/`RunRAGReconcile`/`NewLazyRAG`。
- 事件：`shop.catalog.product.changed.v1`。
- 依赖：Redis、embedding provider、catalog、NATS。
- 错误：provider/redis/catalog 不可用；lazy 未就绪；consumer permanent。

## 7. 异常/恢复

- build lock 被占：等待 current/alias 或过期 lease；不并行全量 build。
- pointer 缺失/alias-only：follower 等待/加载 alias；无版本则不可用。
- consumer 失败：durable 重试；permanent -> DLQ（NATS 配置）。
- reconcile 漏事件：周期修复；不保证实时。
- provider 不可用：lazy fail-closed；chat 只读工具降级。
- 旧 index 清理：待定；不自动删。

## 8. 兼容/回滚

- index/prefix 版本化；pointer 回滚到旧版本。
- wrapped payload 兼容历史 backlog。
- pointer/alias 命名是运维契约；改名需迁移。
- RAG 故障不影响主链路。

## 9. Known gaps

| # | Gap | owner/expiry |
|---|---|---|
| 1 | reconcile 无直接测试 | lead / 2026-12-31 |
| 2 | lazyRAG 已有测试；provider 恢复后的 swap/健康检查未覆盖 | lead / 2026-12-31 |
| 3 | 旧 index 清理/保留时长未定 | lead / 2026-12-31 |
| 4 | RAG 失败隔离无故障注入 | lead / 2026-12-31 |

## 10. ADR

- [ADR-0021](../../docs/adr/0021-ai-rag-versioned-index.md)：版本化索引/build Job/follower/alias/consumer/reconcile/lazy。
- 多租户/多 index/清理策略需新 ADR。

## 11. Backfill

- 来源：`internal/services/ai/{rag,rag_consumer,rag_reconcile,lazy_rag}.go`、`rag_*_test.go`。
- 置信度：中高；AC-RAG-08/10 未验证；AC-RAG-09 有引用。
- 未知项按 §9 处理。
