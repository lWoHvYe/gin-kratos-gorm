# 0021 — AI RAG versioned index, builder, and follower

| 项 | 值 |
|---|---|
| Status | Proposed 2026-12-02（backfill 回填；待契约 B/人类批准） |
| Deciders | lead（backfill）；human 待批 |
| Related | SPEC-0008；宪法 C4；AGENTS v5.0.0 |
| Supersedes | 无 |

## 背景

AI RAG 已有代码/测试但没有 active Spec。回填需固定版本化索引、build Job 与 follower Pod 的职责、catalog 事件同步、reconcile、lazy fail-closed。

## Decision

1. **版本化索引**：build Job 用 `OpenRAG` 生成新 index/prefix，发布 `ai:rag:current` pointer（无 TTL）与 alias；旧版本保留，切换由 pointer 完成。
2. **单 builder**：只有 build Job 构建；AI Pod 用 `OpenRAGFollower`/`RunRAGFollower`，只读 pointer/alias，不 embed catalog、不拿 build lock。
3. **build lock**：短 lease + 续约；并发 build 等待 current/alias 或接管过期 lease；不并行 embedding 全量 catalog。
4. **增量同步**：消费 `shop.catalog.product.changed.v1`；`ON_SALE` upsert，其他/NotFound 删除；支持 wrapped payload；at-least-once，重复幂等。
5. **对账**：`RunRAGReconcile` 周期修复漏事件；不是 watermark 替代。
6. **降级**：`lazyRAG` 在 index 未就绪时 fail-closed；后台 swap 后可用；RAG 故障不影响 chat 主链路（工具可降级）。

## Alternatives

- 每个 AI Pod 启动时全量 build：否决，重复 embedding/锁竞争/启动慢。
- 无版本直接覆盖同一 index：否决，无法回滚/灰度；用 pointer/alias。
- RAG 失败让 chat 失败：否决，RAG 是可选增强；fail-closed 到知识工具。

## Consequences

- 需要 build Job/Redis pointer/alias；运维复杂度上升。
- 旧 index 保留占用 Redis；清理策略待定。
- consumer at-least-once；重复 upsert/delete 必须幂等。
- reconcile 不是实时；漏事件窗口存在。

## Verification

- SPEC-0008 AC-RAG-01/02/03/04/05/06/07/09（有引用）。
- AC-RAG-08/10 未验证/known gap。
- 不执行 AI 代码/测试；回填只写契约。
