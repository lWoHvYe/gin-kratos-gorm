# 0008 ai-rag — discovery（不是契约）

> 状态：discovery；未批准。边界：`internal/services/ai/{rag,rag_consumer,rag_reconcile,lazy_rag}.go`；不覆盖 chat/tools/provider。

## 1. 边界/角色

- 索引构建：`OpenRAG` 只由 build Job 调用；embeddings + Redis 版本化 index。
- 跟随：`OpenRAGFollower`/`RunRAGFollower` 只读当前 pointer/alias，不构建。
- 增量：消费 `shop.catalog.product.changed.v1`，按 status upsert/delete。
- 对账：`RunRAGReconcile` 周期修复漏事件；不是 watermark 替代。
- 降级：`lazyRAG` 在 provider 不可达时 fail-closed，后台 swap。
- 不负责：catalog 主数据写入、chat 编排、工具/HITL。

## 2. 状态/所有权

| 数据 | 所有者 | 说明 |
|---|---|---|
| Redis index/version/current/alias | ai-rag | `ragCurrentKey`; build Job published |
| catalog product data | catalog | RAG 只读 |
| consumer offset | NATS durable | at-least-once |
| lazy index pointer | ai-rag | in-process; fail-closed |

## 3. 候选 AC

| ID | 行为 | 检查引用 | 状态 |
|---|---|---|---|
| RAG-01 | hash embedder 确定性/dim；OpenAI embedder 契约 | `rag_test.go:TestHashEmbedderIsDeterministic`/`TestOpenAIEmbedderContract` | 有引用 |
| RAG-02 | Redis index/search | `rag_test.go:TestRAGRedisIndexAndSearch` | 有引用 |
| RAG-03 | RRF/lexical/CJK/rerank | `rag_test.go:TestFuseRRFRanksAgreementFirst`/`TestLexicalTermsSplitsCJK`/`TestRerankLexicalBoostsExactCoverage` | 有引用 |
| RAG-04 | build 发布 current/alias，pointer 无 TTL；build lock | `rag.go:OpenRAG`；`rag_follower_test.go`（部分路径） | 有引用 |
| RAG-05 | follower 只读 current/alias，不 build | `rag_follower_test.go` | 有引用 |
| RAG-06 | build lease 续约/释放 | `rag_lease_test.go:TestRenewRAGLockExtendsOwnedLease` | 有引用 |
| RAG-07 | catalog 事件 upsert/delete/status；wrapped payload | `rag_consumer_test.go:TestApplyCatalogChangeUpsertsAndDeletes`/`TestDecodeCatalogEventAcceptsWrappedPayload` | 有引用 |
| RAG-08 | reconcile 周期修复漏事件 | `rag_reconcile.go`；**无直接测试** | 未验证 |
| RAG-09 | lazyRAG 未就绪 fail-closed；Set 后可用 | `lazy_rag.go`；**无直接测试** | 未验证 |
| RAG-10 | RAG 故障不影响 chat/主链路 | 架构不变量；**无测试** | 未验证 |

## 4. 未知/待裁决

- index version/alias 的迁移/清理；旧版本保留多久。
- current pointer 丢失但 alias 存在时的 fallback 是否正式。
- consumer 失败/重复的幂等；DLQ/watermark。
- reconcile 频率/上限；漏事件检测口径。
- lazyRAG 在 provider 恢复后的 swap/健康检查。
- RAG 结果是否进入 chat prompt/attribution 的边界。

## 5. ADR 触发

- 版本化索引/build Job/follower/alias（不可逆部署结构）。
- 事件消费/对账；lazy fail-closed。

## 6. 下一步

1. 确认 unknown。
2. 写 `specs/0008-ai-rag/spec.md`；契约 B。
