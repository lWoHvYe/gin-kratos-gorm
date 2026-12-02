# AI-RAG-LIVE-01 plan（R3，live evidence，无生产代码）

| 项 | 值 |
|---|---|
| change_id | `AI-RAG-LIVE-01` |
| 级别 | 实现变更（live drill / evidence；无生产代码） |
| 风险层 | R3（RAG index/alias/rollback；live 状态） |
| base | `ed2d9ab`（UAT-TRUST-01 PASS 后） |
| 依据 | [ai-roadmap](../ai-roadmap.md) Phase 6；[ai-hardening-review](../ai-hardening-review.md) #1；[ai-rag-rollback](../ai-rag-rollback.md)；`deploy/k8s/charts/mall/templates/ai-rag-build.yaml`；[ai-design](../ai-design.md) |
| 环境 | 本机 k3s `debian`；**UAT `mall-uat`/`mall-uat-data`**（`AI-READY-UAT-01`：生产就绪 = UAT）；UAT AI/RAG 已由 `UAT-TRUST-01` 打开（rev 8，mock + hash，`ai-rag-build-scheduled` CronJob）；eval 经 port-forward：`gateway:8080`→`127.0.0.1:18080`、`admin:8081`→`127.0.0.1:18081` |

## 目标

在 live k3s 上完成 `ai-rag-build` 的 crash/restart + rollback drill：
1. 记录 baseline（`ai_kb_current`、`ai_kb_v*`、`ai:rag:current`、AI pod、build 日志、hit@5；起点为 `UAT-TRUST-01` 的 build：42 docs，`ai_kb_v1795924742976298530`）。
2. crash/restart AI pod → 仍服务 last good index，hit@5 不变，无 browse/checkout 影响。
3. 触发一次 build（`RAG_BUILD_FORCE=true`）→ 新版本、`_current` 切换、AI pods 1m 内 reload。
4. rollback 到上一版本 → alias/cache/pointer 三件套、AI pods reload、hit@5 恢复、catch-up。
5. 记录 metrics/日志/DB/Redis 快照；绑定 HEAD；交 R3 审查。

## 模型表

| 状态/事实 | 所有者 | 迁移/后置 | 触发 | 权威 |
|---|---|---|---|---|
| `ai_kb_v<ts>` index | ai build Job | 新建/保留 7d | build | ai-roadmap Phase 6 |
| `ai_kb_current` alias | ai build/ops | 指向最新/回滚 | build/rollback | ai-rag-rollback §3 |
| `ai:rag:current` pointer | ai build/ops | index+prefix+created_at | build/rollback | ai-rag-rollback §5 |
| AI Pod | ai deployment | load-only；1m reload；crash 后重建 | pod delete/rollout | ai-design；RAG_ALIAS_REFRESH |
| query cache `ai:rag:q/sem` | ai | rollback 时失效 | rollback | ai-rag-rollback §4 |
| `mall_ai_rag_search_total` 等 | ai/metrics | 单调/记录 | search | ai-roadmap Phase 6 |
| hit@5 | eval | `make ai-rag-eval` | eval | ai-eval |

## AC→检查（AI 无 active Spec；以 roadmap exit gate 为准）

| 检查 | 期望 |
|---|---|
| crash/restart | AI pod 重建后 `ai_kb_current` 可搜；hit@5 不降；无重启 needed |
| build | Job 成功；新 `ai_kb_v<ts>`；`num_docs` 与 catalog 一致；`_current` 切换；AI pods 1m 内 reload |
| rollback | `FT.ALIASUPDATE` + cache 失效 + pointer；AI pods reload；hit@5 恢复；catch-up |
| 质量 | `make ai-rag-eval` hit@5；grounded/refusal 不回归（本 drill 只做 retrieval） |
| 恢复 | 旧版本保留；不删 active rollback 版本；build 失败不切换 0-doc |

## 已知限制（owner/expiry）

- **UAT `mall-uat`**；`EMBEDDING_PROVIDER=hash`（256d）/demo index 可接受；>500 docs、真实 embedding/全量真实模型**不再是硬门槛**（`AI-READY-UAT-01`）。owner `lead`；expiry 2026-12-31。
- 本 drill 验证 **UAT retrieval hit@5 + crash/restart/rollback**；grounded/refusal/真实模型延迟按 UAT 适度，不作硬门槛。owner `lead`；expiry 2026-12-31。
- AI 无 active Spec；本 change 是 **UAT live evidence**，不改 AI 行为；**UAT 通过即视为生产就绪（AI-READY-UAT-01）**，但不声称生产部署/Release。owner `lead`；expiry 2026-12-31。

## stop_conditions

- live cluster/Redis/admin token/catalog 不可用 → 停，记录未覆盖。
- build 失败/0-doc → 停，不切换；保留 last good。
- rollback 后 hit@5 下降或 search 失效 → 停，切回 last good，记录。
- 任何 browse/checkout 受影响 → 立即停止并回滚。
