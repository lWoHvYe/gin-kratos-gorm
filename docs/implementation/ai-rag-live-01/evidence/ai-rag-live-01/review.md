# AI-RAG-LIVE-01 独立 R3 代码阶段审查（live evidence）

> 状态：round 1 **PASS**（1/2，无 blocker）；`release_status: NOT RELEASE`（Release 只由人类做）。审查者未参与本 change 写作。

| 项 | 值 |
|---|---|
| change_id | `AI-RAG-LIVE-01` |
| 级别 / 阶段 / 风险层 | 实现变更 / 代码（live evidence）/ R3（作者声明；审查者未升级） |
| base..head | 任务书 `ed2d9ab..ed2d9ab`；代码 diff 为空。证据提交 `11da158`（docs-only）；本审查时 `HEAD=11da158`。`git diff ed2d9ab..ed2d9ab` 空；`git diff ed2d9ab..11da158 --name-only` 仅 `docs/`，无 `internal/`、`cmd/`、`deploy/`、`scripts/` 变更。 |
| Spec/ADR | 无 active Spec（AI）；[ai-rag-rollback](../../../ai-rag-rollback.md) §1–7；`AI-READY-UAT-01`；[ai-roadmap](../../../ai-roadmap.md) Phase 6；[ai-hardening-review](../../../ai-hardening-review.md) #1 |
| 审查者 | `reviewer-ai-rag-live-01`（独立 subagent，未参与写作；只读取证 + 一次 crash/restart 复跑 + 一次 rollback/roll-forward 复跑，事后恢复最新 index） |
| 裁决 | **PASS**（声明范围内；无 blocker） |
| 轮次 | 1/2 |

## 1. 结论

**PASS（声明范围：UAT `mall-uat` 的 crash/restart + forced build + rollback/roll-forward + retrieval hit@5 + 保留/metrics）。**

- 作者的核心声明经独立 oracle 成立：两个 index 版本各 42 docs；`ai_kb_current` 与 `ai:rag:current` 均指向最新 `ai_kb_v1795926399987860145`；alias `num_docs=42`；4 次 follower reload 时间戳与证据逐字一致；`ai-rag-build-force-01` Complete 且日志 `documents:42`；删 AI pod 后只 load、不重建；rollback 四件套后 follower ≤1m reload 且 eval 5/5，之后已回到最新。
- 独立 oracle：`make ai-rag-eval` 在最新 index 上 **5/5**；在审查者复跑的旧 index 上 **5/5**；直接 `FT.SEARCH ai_kb_current` 对 5 个 case 的期望文档均命中（且 alias 与具体 index 计数一致，旧 index 仍可搜）。
- 无 blocker。若按“只复跑失败项/delta-only”本应 SCOPED-PASS，但本审查复跑了受影响的 crash/restart 与 rollback/roll-forward 两个状态迁移及其后置条件，故按 R3 给 PASS（§4 模型一致性）。
- 非阻断差异/观察项见 §5、§6；已知限制与 owner/expiry 由作者声明（owner `lead`，expiry 2026-12-31），不影响本范围裁决。
- 不声称 AC-VERIFIED、不声称 Release；AI 无 active Spec，本 change 无 AC 位移。

## 2. 审查范围

- 文档：`docs/implementation/ai-rag-live-01/{plan,tasks}.md`、`evidence/ai-rag-live-01/evidence.md` 与 `t1-*`…`t5-*`、[ai-rag-rollback](../../../ai-rag-rollback.md)、[ai-roadmap](../../../ai-roadmap.md) Phase 6、[ai-hardening-review](../../../ai-hardening-review.md) #1、`AI-READY-UAT-01`（`docs/review-tracking.md` 顶部）、台账本条目。
- 代码（只读核对，非本 change diff）：`internal/services/ai/rag.go` 的 build/follower/alias/pointer/cache/0-doc guard；`cmd/ai-rag-eval/main.go` 与 `deploy/eval/rag-cases.yaml`；`internal/services/gateway/checkout_handlers.go`。
- live：`kubectl` context `mall-k3s`；只操作 `mall-uat`/`mall-uat-data`（未触碰 `mall`/`mall-data`）。复用作者 port-forward `18080/18081/19111`；未改代码/配置/helm release。
- 未覆盖（不阻断，见 §6）：失败 build/0-doc 的 live 构造、并发 build、多副本/HA/备份、grounded/refusal/真实 embedding/真实模型、`POST /api/v1/checkout/place` 写路径端到端。

## 3. 独立取证（命令与结果）

### 3.1 状态/保留（只读）

| # | 命令 | 结果 |
|---|---|---|
| 1 | `kubectl -n mall-uat-data exec redis-0 -- redis-cli FT._LIST` | `ai_kb_v1795926399987860145`、`ai_kb_v1795924742976298530`（2 个版本） |
| 2 | `... GET ai:rag:current` | `{"index":"ai_kb_current","prefix":"ai_kb_v1795926399987860145:","created_at":1795926400}`（最新） |
| 3 | `... FT.INFO ai_kb_current` | `index_name=ai_kb_v1795926399987860145`、`num_docs=42`（alias 与 pointer 一致） |
| 4 | `... --scan --pattern 'ai_kb_v<ver>:*' \| wc -l` | 旧 `...7462976298530`=42；新 `...399987860145`=42 |
| 5 | `... TTL <old-key>` / `... TTL <new-key>` | 均 `-1`（保留由 7d dual-write 注册表裁剪，不是 key TTL） |
| 6 | `... SMEMBERS ai:rag:versions` | 两个版本 JSON 均在（`created_at` 1795924742 / 1795926399） |
| 7 | `kubectl -n mall-uat get jobs` | `ai-rag-build-force-01` Complete 1/1（4s，completionTime 04:26:43）；`ai-rag-build-scheduled-29932080` Complete（04:00 附近，UAT-TRUST-01 起点） |
| 8 | `kubectl -n mall-uat logs job/ai-rag-build-force-01` | `ai rag indexed ... "documents":42`、`rag build complete ... prefix ai_kb_v1795926399987860145:`、`post-build reconcile complete` |
| 9 | `kubectl -n mall-uat get pods -l app.kubernetes.io/name=ai` | `ai-598f7bbdb6-2n89c`（审查开始时；后由审查者复跑删除） |

### 3.2 独立 oracle（不是作者输出）

| # | 路径 | 结果 |
|---|---|---|
| 10 | `make ai-rag-eval`（`AI_RAG_EVAL_ADMIN_URL=http://127.0.0.1:18081`、`AI_RAG_EVAL_USER_URL=http://127.0.0.1:18080`，GOCACHE 在仓库 `.tmp/`） | `hit@5: 5/5 (100.0%)`，5 个 case 全 HIT（最新 index） |
| 11 | 直接 `redis-cli FT.SEARCH ai_kb_current '@terms:<case token>'`：`降噪`/`退货`/`学生`/`咖啡`/`笔记` | 期望文档均在当前 index：`声谷 Max/声谷 Air 3`、`退货退款流程`、`云舟 M3`、`山野 精品咖啡豆 500g`、`远峰 Air 14 轻薄笔记本`；`FT.SEARCH ai_kb_current` 与具体 index 的计数一致 |
| 12 | 同样 `FT.SEARCH ai_kb_v1795924742976298530` | 旧 index 仍可检索（`降噪` 返回 2 条，旧 prefix key），证明旧版本未删除/未损坏 |
| 13 | 复跑 rollback（见 3.4） | 旧 index 上 `make ai-rag-eval` 仍 **5/5**；`FT.SEARCH ai_kb_current` 返回旧 prefix key |
| 14 | `GET /api/v1/products`（catalog） | `total=36`；index 内 `product:` 36 + `policy:` 6 = 42，与 `num_docs` 一致 |

### 3.3 crash/restart 复跑（审查者独立执行）

- 删除作者新 pod `ai-598f7bbdb6-2n89c`；新 pod `ai-598f7bbdb6-ckbkv` 在 04:33:53 记录
  `ai rag follower loaded current version ... prefix ai_kb_v1795926399987860145:`。
- 在 AI pod 不可用期间（04:33:45–04:34:04 多轮）只读探测：
  `GET /api/v1/products` **200**、`/api/v1/cart` **200**、`/api/v1/orders` **200**、`/api/v1/addresses` **200**（带 admin token；`checkout_handlers.go` 的 `placeOrder` 不依赖 AI client，静态核对）。
- 复跑后 `FT._LIST` 仍 2 个版本、`num_docs=42`、pointer 仍最新 → **只 load、未重建**；build Job 历史未增加。
- 观察：新容器首次启动 04:33:52 `ERROR connect redis: EOF`，exit 1 后重启并成功（与 UAT-TRUST-01 审查 #16 记录的同类瞬时依赖失败一致；非 blocker，非本 change 引入）。

### 3.4 rollback/roll-forward 复跑（审查者独立执行，已恢复）

按 [ai-rag-rollback](../../../ai-rag-rollback.md) §3–§6：

| 步 | 审查者命令/结果 |
|---|---|
| 3 alias | `FT.ALIASUPDATE ai_kb_current ai_kb_v1795924742976298530` → `OK`（04:36:09） |
| 4 cache | flush 后 `ai:rag:q:*`=0、`ai:rag:sem:*`=0 |
| 5 pointer | `SET ai:rag:current '{"index":"ai_kb_current","prefix":"ai_kb_v1795924742976298530:","created_at":1795924743}'` → `OK`；`FT.INFO ai_kb_current` `num_docs=42` |
| 6 follower | 04:36:53 reload 到旧 prefix（**44s**，≤1m） |
| 7 verify | 旧 index 上 `make ai-rag-eval` **5/5**；`FT.SEARCH ai_kb_current` 返回旧 prefix key |
| 回到最新 | `FT.ALIASUPDATE ... 399987860145` → `OK`（04:36:58）；cache flush（q 5→0、sem 1→0）；pointer 回最新；04:37:53 reload（**55s**，≤1m）；最新 index `make ai-rag-eval` **5/5** |
| 终态 | `FT._LIST` 2 版本、两版本各 42 keys、TTL -1、`SMEMBERS ai:rag:versions` 2 条、pointer/alias 最新、`num_docs=42`；旧版本未删除 |

### 3.5 metrics / 代码核对

| # | 检查 | 结果 |
|---|---|---|
| 15 | `/metrics`（19111） | `mall_ai_rag_documents 0`、`mall_ai_rag_versions 0`（follower）；`search_total{cache}` 随 eval 增长，`hybrid 15`；`empty_total/truncated/rebuild_failures_total` 均 0 |
| 16 | `internal/services/ai/rag.go:148,476` | `AIRAGDocuments.Set` 只在 build 路径；`AIRAGVersions.Set` 在 `pruneVersions`（build/switch 路径）；`OpenRAGFollower` 不设置 → follower 恒 0 **属实** |
| 17 | `internal/services/ai/rag.go:383` | `len(docs)==0` → `no documents to index`，在 `FT.CREATE`/`FT.ALIASUPDATE` 之前返回 → 0-doc 不切换**代码路径存在** |
| 18 | `rag.go:618-620,1037-1043` | q cache key 含 `writeIndex()`（版本绑定）、TTL 5m；sem key 版本绑定、TTL 10m → 当前 cache 非 0 是 eval 复填，不是未清 |

## 4. R3 模型一致性（状态 / 所有者 / 迁移 / 后置 / 权威）

| 状态/事实 | 所有者 | 迁移/后置 | 权威 | 审查结果 |
|---|---|---|---|---|
| `ai_kb_v<ts>` index | build Job | 新建；旧版本保留（7d 注册表） | roadmap Phase 6 | ✅ 2 版本、各 42 keys、TTL -1 |
| `ai_kb_current` alias | build/ops | 指向最新；rollback/roll-forward 可切换 | runbook §3 | ✅ `FT.INFO` `index_name` 最新/旧均可，`num_docs=42` |
| `ai:rag:current` pointer | build/ops | 与 alias 同目标；含 prefix/created_at | runbook §5 | ✅ pointer 最新；复跑时置旧并恢复 |
| AI Pod | Deployment | load-only；≤1m reload；pod 重建后重建并 load | ai-design / runbook §6 | ✅ 复跑只 load，不重建；44s/55s reload |
| query cache | ai | rollback 时失效；版本绑定 | runbook §4 | ✅ flush 0/0；eval 后复填（5m/10m） |
| hit@5 | eval | `make ai-rag-eval` | ai-eval | ✅ 最新 5/5、旧 5/5 |
| 0-doc 保护 | build | `len(docs)==0` 在切换前报错 | runbook §2 | ✅ 代码路径存在；未 live 构造（作者已声明） |

未发现无主状态、歧义迁移或未声明后置条件。

## 5. 与 evidence.md 的差异 / 注记（均非阻断）

1. **cache 的“现在应为 0”**：审查开始时 `--scan 'ai:rag:q:*'`=10、`'ai:rag:sem:*'`=2，不是 0。原因是 q cache TTL 5m、sem 10m，且 rollback 后的 eval 会复填对应版本 key；`t4-rollback.txt` 记录的是 flush 当时的 `0/0`。审查者复跑时：rollback flush 前 q=0/sem=2（q 已过 5m TTL），roll-forward flush 前 q=5/sem=1 → 均 0/0；随后 eval 复填 5/1，属正常。**“11+2→0”** 与 live 搜索日志相容：旧版本 6 个 q（baseline 5 + 04:22:21 单次）+ 新版本 5 个 q = 11，sem 2；但 `t4-rollback.txt` 只留下 flush 后 `0 0` 与两行 `1 1`，未归档 flush 前的 11/2 计数 → 属**证据完整性小缺口**，不与 live 事实冲突。
2. **browse 200 无独立证据文件**：`evidence.md` §2 写了 browse 200，但 `t2-*` 中没有对应 artifact。审查者 live 复核 `GET /api/v1/products`=200，并补了 `cart/orders/addresses`=200（AI pod 不在时），结论成立；建议后续把该 probe 归档（非阻断）。
3. **`t5-retention.txt` 的 `== alias ==` 段**：输出两行 index 名，实际是 `FT._LIST` 的结果而非 alias 目标（alias 目标只有一个）。属标签错误，数据本身正确。
4. **回滚到最新缺命令 artifact**：`t4-roll-forward.txt` 只有 follower log，没有 `FT.ALIASUPDATE`/`SET` 输出。live 终态（pointer/alias=最新）与审查者复跑已证明该动作发生；建议补命令输出（非阻断）。
5. **head 口径**：任务书/evidence 写 `head=ed2d9ab`，但证据提交是 `11da158`（docs-only）。与仓库既有“证据随后提交”惯例一致；代码 `ed2d9ab..ed2d9ab` 确实为空。
6. **t1 中的 dead-letter**：`t1-baseline-ai-log.txt` 有 13 条 03:54:38 `consumer message dead-lettered ... rag index is not ready`，发生在本次 drill 之前（UAT-TRUST-01 开启 AI 到首个 build 之间的空窗）；04:08:02 有 `rag reconcile complete`，且当前 index 42 docs 与 catalog 36+6 一致。不属本 change，但建议在 UAT 观察项中跟踪。
7. **metrics 0/0**：`mall_ai_rag_documents/versions` 在 follower 恒 0 已在 evidence §5/§7 明示，代码核对属实；不是 follower 健康信号。

## 6. 未覆盖项 / 已知限制

- 失败 build（0-doc）与并发 build 未 live 构造；`rebuild_failures_total` 路径未触发。作者已明示，`rag.go:383` 0-doc guard 代码存在。
- 单节点 k3s、单 AI 副本；未做多副本/HA/备份。作者已明示。
- `AI_PROVIDER=mock`、`EMBEDDING_PROVIDER=hash`（256d）；只验证 retrieval hit@5，grounded/refusal/真实 embedding/真实模型延迟不在本 drill。作者已明示，符合 `AI-READY-UAT-01`。
- 未执行 `POST /api/v1/checkout/place` 写路径（UAT 不建议由审查者造单）；以 `cart/orders/addresses` 只读 200 + `checkout_handlers.go:102` 不依赖 AI client 作为等价代理。如需写路径证据，属后续 change。
- 未复跑 forced build（避免新增第三版本、破坏“两版本/42 keys”的可核对终态）；build 的 live artifacts（Job Complete、42 docs、alias/pointer、reload）已足够核对，见 §3.1。

## 7. 硬化 / 观察项（观察项，不阻断 PASS）

- **可机械化检查（backlog）**：本 drill 的终态可脚本化，例如 `make ai-rag-live-check`（或 `scripts/` 下只读脚本）断言：`FT._LIST` 版本数、`ai:rag:current` 与 `FT.INFO ai_kb_current index_name` 一致、`num_docs==catalog`、follower 最近一次 reload、`make ai-rag-eval` 5/5。作者未登记，按 review-task §7 只记 backlog，不作为 PASS 条件。
- **Job 残留**：`ai-rag-build-force-01` 与 scheduled Job 仍在（已记录在 evidence）。是否清理属运维偏好，非隐藏变更。
- **alias/pointer 非原子**：`rag.go` 的 build 路径先 `FT.ALIASUPDATE` 后 `SET ai:rag:current`；两步之间崩溃会短暂 alias/pointer 不一致，下一次 build 会重新切换 alias 并发布 pointer。本 change 无代码 diff，未在本 drill 注入该窗口；作为观察项记录，不属本 change blocker。
- **follower gauges 0**：已明示；若要让 operator 从 metrics 看 follower 健康，后续可另立观察项（不在本 change 修）。

## 8. 审查者在 live 上做过的改动（已恢复）

- 删除作者 pod `ai-598f7bbdb6-2n89c`；新 pod `ai-598f7bbdb6-ckbkv`（首次启动瞬时 `connect redis: EOF`，重启 1 次后成功），仅用于 crash/restart 复跑；未改 index。
- 复跑 rollback：04:36:09 alias→旧、flush cache、pointer→旧；04:36:53 follower reload 旧；旧 index eval 5/5。
- 复跑 roll-forward：04:36:58 alias→最新、flush cache、pointer→最新；04:37:53 follower reload 最新；最新 index eval 5/5。
- 终态：`ai_kb_current`/`ai:rag:current` = `ai_kb_v1795926399987860145`（最新）；两版本各 42 keys、TTL -1、注册表 2 条、旧版本未删除；未改代码/配置/helm release；未动 `mall`/`mall-data`；作者的两个 build Job 未删。
- 未新增 index/Job/alias；未删除任何旧版本。

## 9. 裁决

**PASS（R3 1/2，声明范围）**：模型自洽、HEAD 绑定、独立 oracle（eval + FT.SEARCH + 复跑 crash/restart + 复跑 rollback/roll-forward）、未决 0。非阻断注记见 §5/§7；已知限制按 owner `lead`/expiry 2026-12-31 跟踪。不是 AC-VERIFIED、不是 Release。
