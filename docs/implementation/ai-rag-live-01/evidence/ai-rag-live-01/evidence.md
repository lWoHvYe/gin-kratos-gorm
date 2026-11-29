# evidence — AI-RAG-LIVE-01

| 项 | 值 |
|---|---|
| change_id | `AI-RAG-LIVE-01` |
| 级别 | 实现变更（live drill / evidence；无生产代码） |
| 风险层 | R3（RAG index/alias/rollback；live 状态） |
| 依据 | [ai-roadmap](../../../ai-roadmap.md) Phase 6；[ai-hardening-review](../../../ai-hardening-review.md) #1；[ai-rag-rollback](../../../ai-rag-rollback.md)；`AI-READY-UAT-01` |
| base | `ed2d9ab`（UAT-TRUST-01 PASS 后） |
| head | `ed2d9ab`（**本 change 无代码 diff**；drill 跑在该 HEAD 的 live `mall-uat` 上，证据随后的 docs 提交记录） |
| 阶段 | 代码（live evidence） |
| 结论 | drill 完成，**待独立 R3 审查**；不声称 AC-VERIFIED、不是 Release |

## 0. 前置

`UAT-TRUST-01`（R2 2/2 PASS）之后：`mall-uat` rev 8 deployed，AI/RAG 已开（mock + hash），`ai-rag-build-scheduled` CronJob 存在；起点 index = `ai_kb_v1795924742976298530`（42 docs）。

eval 接入：`kubectl -n mall-uat port-forward svc/gateway 18080:8080`、`svc/admin 18081:8081`，然后
`AI_RAG_EVAL_ADMIN_URL=http://127.0.0.1:18081 AI_RAG_EVAL_USER_URL=http://127.0.0.1:18080 make ai-rag-eval`。

## 1. T1 baseline

| 事实 | 值 | 证据 |
|---|---|---|
| index | `ai_kb_v1795924742976298530`（42 docs） | `t1-baseline-redis.txt` |
| alias | `ai_kb_current` → 同上 | 同上 |
| pointer | `{"index":"ai_kb_current","prefix":"ai_kb_v1795924742976298530:","created_at":1795924743}` | 同上 |
| AI pod | `ai-598f7bbdb6-72bqz`（Running） | `t1-baseline-ai-pod.txt` |
| follower 日志 | `ai rag follower loaded current version ... prefix ai_kb_v1795924742976298530:` | `t1-baseline-ai-log.txt` |
| hit@5 | **5/5 (100%)** | `t1-eval-baseline.txt` |

## 2. T2 crash/restart

- 删除 `ai-598f7bbdb6-72bqz`；新 pod `ai-598f7bbdb6-2n89c` Running/ready。
- 新 pod 只 load：`ai rag follower loaded current version ... prefix ai_kb_v1795924742976298530:`，**未重建**（`FT._LIST` 仍 1 个 index）。
- hit@5 = **5/5**；读路径（admin token）`products/cart/orders/addresses` 均 200。

证据：`t2-crash-restart.txt`、`t2-new-pod-log.txt`、`t2-eval-after-restart.txt`、`t2-browse-after-restart.txt`。

## 3. T3 build（`RAG_BUILD_FORCE=true`）

- Job `ai-rag-build-force-01`：Complete；`42 documents`；新 prefix `ai_kb_v1795926399987860145:`。
- `FT._LIST` = 2 个 index；`FT.INFO ai_kb_current` num_docs = 42；pointer 切到新 prefix。
- follower 在 **04:26:55** reload（build 04:26:40，约 15s，< 1m）。
- hit@5 = **5/5**。

证据：`t3-build-job.txt`、`t3-build-job-status.txt`、`t3-after-build-redis.txt`、`t3-follower-reload.txt`、`t3-eval-after-build.txt`。

## 4. T4 rollback → 回滚到上一版本

按 [ai-rag-rollback](../../../ai-rag-rollback.md) 四件套：

| 步骤 | 结果 |
|---|---|
| `FT.ALIASUPDATE ai_kb_current ai_kb_v1795924742976298530` | OK |
| 缓存失效 `ai:rag:q:*`（11→0）、`ai:rag:sem:*`（2→0） | 0/0 |
| `SET ai:rag:current` 为旧 prefix | OK，pointer 一致 |
| follower reload | **04:27:55**（≤1m），prefix = 旧版本 |
| hit@5（reload 后复跑） | **5/5** |
| 回滚后回滚到最新（恢复 UAT 到最新版本） | 04:28:55 reload 到 `ai_kb_v1795926399987860145:` |

证据：`t4-rollback.txt`、`t4-follower-reload.txt`、`t4-eval-after-rollback.txt`、`t4-roll-forward.txt`、`t4-final-state.txt`。

注：flush 前的计数（q=11、sem=2）来自 drill 当时的命令输出，未单独归档；归档的是 flush 后 `0/0`。cache TTL q=5m、sem=10m，rollback 后的 eval 会重新填充（复审时实测 5/1，属正常）。

## 5. T5 metrics / 保留 / 日志

- `mall_ai_rag_search_total{mode="cache"}` 5→6（一次 search 后 +1）；`hybrid` 15；`empty/truncated/rebuild_failures` 均为 0。
- `mall_ai_rag_documents` / `mall_ai_rag_versions` 在 AI follower 上为 **0**：这两个 gauge 只在 build 路径设置（`internal/services/ai/rag.go:148,476`），follower 不设置 → 不是 follower 的健康信号（见已知限制）。
- 保留：两个版本各 42 keys 均存在；key `TTL=-1`（保留由 `pruneVersions` 的 7 天 dual-write 注册表裁剪完成，不是 key TTL）。
- 观察项（审查者发现）：drill 前（03:54）有 13 条 `rag index is not ready` dead-letter；04:08 reconcile 后 42 docs 与 catalog（36+6）一致。owner `lead`；expiry 2026-12-31；不阻断本次 drill。
- DB：本 drill 不写 MySQL；无 schema/数据变更。

证据：`t5-metrics-before.txt`、`t5-metrics-after.txt`、`t5-retention.txt`。

## 6. 恢复/失败路径

- 旧版本未删除，仍可回滚；两次切换的 `num_docs` 都是 42（未切到 0-doc）。
- build 失败不切换：本 drill 未构造失败 build（已有 `rebuild_failures_total` 与 `post-build reconcile` 日志；0-doc 保护属代码路径，未 live 构造）。

## 7. 已知限制（owner/expiry）

- `EMBEDDING_PROVIDER=hash`（256d）、`AI_PROVIDER=mock`：UAT 口径可接受，不是语义检索质量证据。owner `lead`；expiry 2026-12-31。
- 只验证 retrieval hit@5；grounded/refusal/真实模型延迟不在本 drill（`AI-READY-UAT-01` 不作硬门槛）。owner `lead`；expiry 2026-12-31。
- `mall_ai_rag_documents` / `mall_ai_rag_versions` 在 follower 恒 0（build-only gauge）；作为 metrics 观察项，不阻断。owner `lead`；expiry 2026-12-31。
- 单节点 k3s、单 AI 副本；未做多副本/HA/备份。owner `lead`；expiry 2026-12-31。
- 未构造失败 build（0-doc）与并发 build；`rebuild_failures_total` 路径未 live 触发。

## 8. 证据文件

`t1-*`（baseline/eval）、`t2-*`（crash/restart/browse）、`t3-*`（build）、`t4-*`（rollback/roll-forward/final state）、`t5-*`（metrics/retention）、`review.md`（审查者）。
