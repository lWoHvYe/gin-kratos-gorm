# AI Runtime v2 —— AI 能力重做设计提案（rev 0.5）

> **状态：Proposed（设计草案 rev 0.5：rev 0.2/0.3 并入两轮独立评审与“直接切换”指示；rev 0.4 按 human 指示新增 §14 社区对标与扩展蓝图；rev 0.5 按 human 指示改用独立仓 2A 试点载体，见 §12-7 与 mall-governance 仓 `pilots/ai-2a/ai-2a-pilot-plan.md`（Approved））**。不是 canonical spec，不构成任何 AC/Release 依据；未获人类批准前不得据此修改产品代码。**SPEC-0040 立项后本文件归档，以 change packet 为唯一输入**（防止悬置为影子权威）。
> **日期**：2027-01-01。作者：lead（作者帽）。
> **评审记录**（不提交）：[DESIGN-REVIEW-ARCH.md](../../.tmp/review/AI-RUNTIME-V2-DESIGN/DESIGN-REVIEW-ARCH.md)、[DESIGN-REVIEW-GOV.md](../../.tmp/review/AI-RUNTIME-V2-DESIGN/DESIGN-REVIEW-GOV.md)。本 rev 逐条响应该两份报告的 BLOCKER/MAJOR；MINOR 采纳情况见文末。
> **决策输入**：human 2027-01-01 指示——(1) 扩展 AI 的目标之一是**以电商场景验证 AI 框架（Eino ADK）能力**；(2) 不必背历史包袱，AI 实现必要时整个重做，**不做兼容、不做新老并行（无 strangler / 无 coexistence / 无 flag 回退窗口），直接切换**；(3) 执行中的 SPEC-0039 已停止；(4) **载体按多仓治理权威稿路径 2A 执行：新 AI 服务落独立仓 `mall-ai`（名称已批），本仓转为契约与服务的消费方**——本文中“storefront/admin-web/BFF 同 repo 同步发布”“同一 change 内落地”等单仓原子发布前提相应修订为“跨仓契约 PR + 版本锁定 + 各自独立合入 + 部署次序披露”，顶层方案与切换细则见 mall-governance 仓 `pilots/ai-2a/ai-2a-pilot-plan.md`（human 2027-01-01 批准 D-7a/b/d，裁决与执行记录见其 §10）。
> **关联**：SPEC-0006..0011（六份 ai canonical，见 [specs/README.md](../../specs/README.md)）、[SPEC-0032](../../specs/0032-ai-turn-action-protocol/spec.md)、[SPEC-0039](../../specs/0039-ai-context-session-binding/spec.md)、ADR-0019..0024/0050/0056、[ai-design.md](../ai-design.md)、[ai-roadmap.md](../ai-roadmap.md)、[ai-hardening-review.md](../ai-hardening-review.md)。

## 1. 目的与原则

把 AI 服务从“自研代码包裹 Eino 的固定剧本”重做为“**Eino/ADK 作为一等运行时**”，使每次功能扩展同时产出框架能力验证证据。

四条原则：

1. **契约继承，实现裁撤。** 经人类批准的行为不变量保留；未经批准的实现技巧可删。但“继承”必须逐条核对到 AC 粒度（§8 影响映射表），不得总括宣称——事件协议、mock 行为、检索构成等**已批 AC 的实际行为**属于本提案的变更对象。
2. **验证对象清晰。** “框架行为正确性”与“业务答案质量”是两个测试体系；框架验证结论必须如实标注覆盖面（验证了什么形态、在哪个端点、最后一次 live 日期）。
3. **裁决留痕、一页一决策。** 本提案推翻的历史决定（Phase 10 证据门、SPEC-0039 路线、AI-READY-UAT-01 口径）按 §12 拆成**多条独立 ADR/人类记录**，不捆绑。
4. **直接切换。** 每个 change 落地即替换旧实现并删除旧代码；storefront/admin-web/BFF 同 repo 同步发布。回滚=整版本回退，**不为旧路径保留兼容层**。已知的直接切换代价（§6“切换语义”）必须向人类如实披露，不得包装成优势。**该指示的含义是允许删除旧实现，不等于放宽已 Release 的 AC**——一切对外行为变更仍按 §8 逐条走行为 AC 批准，不得借“不做兼容”直接改写契约。

## 2. 保留的不变量（重做时原样继承）

- AI 是可选面：`AI_ENABLED=false`、provider 故障、限流、超时均不影响 browse/checkout。
- 工具默认只读；写入必须 draft → 人工确认 → 既有业务 RPC；AI 无直接写工具；不在交易路径内。
- 身份只来自服务端 token；mesh AuthorizationPolicy 只允许 gateway/admin。
- **Turn / turn-scoped Action 协议语义**（SPEC-0032 / ADR-0050）：turn 身份、`(user, client session)` 单活跃 turn lease（**AI-TA-02 键语义保持不变**，见 §4-D3 决策表）、原子终态提交、仅当前 turn 的 action sink、FR-005 exact payload 绑定、FR-012 每 turn 至多一个 action（**并行 tool_calls 下该判定仍以 sink 计数为准**）。
- 配额、日预算、熔断、工具级超时与失败关闭（含 `draft_cart` 5s 预算，现居 SPEC-0006 v1.2.0 `AI-DCT-01..04`）。
- RAG **运维模型**：版本化 index + alias + build Job/CronJob + load-only follower + 保留/回滚 runbook。注意：这层运维模型在 Eino 抽象之外**必然仍为自研**（§4-D6）。
- OpsBrief 确定性：数字只来自聚合 RPC，AI 不生成数字（SPEC-0010 `INV-AIO-EX-01`）——v2 阶段不动 OpsBrief 数据面。
- Preferences/attribution：显式偏好注入与 owner-scoped attribution 记录（SPEC-0011 `AC-AIK-03`、SPEC-0007 `AC-AIC-09`）——attribution 进 v2 事件流是**实现替换**，语义不变。
- 上下文快照不入 history（现居 SPEC-0007 §3.4，SPEC-0035 已合入 canonical）。
- 会话 30 分钟 TTL / 20 条历史上限等既有资源边界（§4-D3 补充 per-user 总量上界决定）。

## 3. 现状问题与 v2 处置（裁撤清单）

| # | 现状（核对属实，个别表述已按评审修正） | v2 处置 | 验证的框架能力 |
|---|---|---|---|
| C1 | `toolAwareModel.Stream` 全量缓冲后重放“delta”（`mall-ai/internal/services/ai/tool_stream.go#L38-L84`（tool_stream.go:38-84））→ 伪流式，TTFB=全量生成 | 删除。改为**按端点形态分派的增量 merge-by-Index**（前提见 §4-D7：形态是端点事实，须先录制固化） | ADK 流式事件、chunk 合并、断流恢复 |
| C2 | `mockModel` 固定剧本（`mall-ai/internal/services/ai/provider.go#L55-L64`（provider.go:55-144））→ CI 只验证管道，决策路径零覆盖 | 分两步：**阶段 1** 仅在测试/eval harness 内引入 YAML 场景 mock 引擎（经 runtime 注入，**默认 `AI_PROVIDER=mock` 的对外可观察行为不变**）；**阶段 2** 才替换默认 mock 剧本（record/replay 仅作升级回归网）。默认剧本替换触及 SPEC-0009 AC-AIP-02 且 mock 是 UAT 执行形态——列为行为 AC 变更、承接阶段 2（§8 行 3） | 框架对模型输出各种形态的处理 |
| C3 | 手写确定性 `draftReviewAgent`（`mall-ai/internal/services/ai/adk_hitl.go#L46-L74`（adk_hitl.go:46-74））绕开模型驱动 interrupt | 重做，但**先回答 §4-D4 的四个结构性问题**；若结论是“resume 输出被抑制、仅作状态终结”，矩阵按实际验证面（窄于“全链路”）如实记录 | ADK interrupt/checkpoint/resume |
| C4 | `ExecuteSequentially: true`（`mall-ai/internal/services/ai/adk_agent.go#L113`（adk_agent.go:113））从未对照验证 | 解除的**完整前置条件**：C1 按端点形态修好；FR-012 单 action 在并行交错下以 sink 计数的判定有 conformance 用例；工具级 5s 预算与 Chat 总时限的**并发计时口径**定稿；tool/delta 事件交错顺序进入 v2 事件契约并有断言；usage 归因顺序定稿 | 并行 tool_calls 分派与归并 |
| C5 | 现状**已是两个 agent**（customer/admin 工具集互斥，`mall-ai/internal/services/ai/adk_agent.go#L95-L104`（adk_agent.go:95-104））——rev 0.1 表述过强，已更正。真问题是**客户 surface 内单 agent 混挂全域工具**（catalog/order/aftersale/cart/knowledge/policy，`mall-ai/internal/services/ai/tools.go`（tools.go） 892 行） | 入口分发 + 域子 agent（§4-D5）；相对现状的增量如实表述 | AgentAsTool 协作（官方推荐模式，[agent_collaboration](https://www.cloudwego.io/zh/docs/eino/core_modules/eino_adk/agent_collaboration/)；区别于被 v0.9 劝退的 Agent Transfer，矩阵分行） |
| C6 | Eino 类型渗入**9 个生产文件**（+11 测试）；`sessionStore` 接口契约即 `[]*schema.Message`（`mall-ai/internal/services/ai/session.go#L16-L19`（session.go:16-19）） | `runtime` 包为唯一 Eino 边界；迁移面按 §4-D1 契约类型清单逐文件处理 | 升级爆炸半径可度量 |
| C7 | 会话按客户端 `session_id` 键控、隔离靠 storefront 规避（SPEC-0007 §9 gap5） | 服务端派生 scope（§4-D3 决策表）。**如实披露：v2 新命名空间上线一刻在途会话同样一次性作废——与 SPEC-0039 B1 是同一种悬崖，不是 D3 的相对优势**；D3 的相对优势只是“悬崖发生在 v2 切换点（本就要切）而非补丁的独立切换点” | 框架会话/checkpoint 状态边界 |
| C8 | 手写 BM25+RRF+rerank+双写 registry；**`rag.go` 现状零 import eino**——“迁移”实为全新引入 | 拆“确属 Eino 组件（loader/splitter/indexer/retriever）”与“必然自研（版本化 alias/双写 registry/reconcile/rerank——eino-ext 未证有一等 rerank 抽象）”两部分；**取舍与排序由人类单独裁决**（§12-5），建议独立后置 change | Eino RAG data-pipeline |
| C9 | 钉 v0.7.13；官方推荐 v0.9.x（[quickstart](https://www.cloudwego.io/zh/docs/eino/core_modules/eino_adk/agent_quickstart/)、[v0.9.24](https://github.com/cloudwego/eino/releases/tag/v0.9.24)） | 升级在**阶段 1 连现役代码一起升**并回归现役 AC（单 go.mod 下无“旁路升级”可言，rev 0.1 的阶段划分错误已更正）；升级前先从 v0.7.13 现役实现录制 fixture 作回归网（§5-2） | 0.x churn 承受力、升级回归有效性。破坏面清单（核实）：v0.8 AgentEvent callback→Middleware 不兼容、`AgentMiddleware` Deprecated（[v0.8 breaking](https://www.cloudwego.io/zh/docs/eino/release_notes_and_migration/eino_v0.8._-adk_middlewares/eino_v0.8_breaking_changes/)）；v0.9 `WrapModel` 工具列表修改不被 checkpoint/resume 继承（直接命中 `toolAwareModel.WithTools` 包装，[v0.9 migration notes](https://www.cloudwego.io/docs/eino/release_notes_and_migration/eino_v0.9._agentic-runtime/eino_v0.9_migration_notes/)）；新增 AgenticMessage 路径与 `*schema.Message` 并存——矩阵按两条路径分列 |

## 4. 目标架构与设计决定

```
storefront / admin-web（同 repo，随每阶段同步发布）
      │ SSE 协议 v2（§4-D2 事件契约）
      ▼
gateway / admin BFF ──gRPC stream──▶ ai service
   ① 策略层：入口校验、身份注入、配额/预算/breaker、失败隔离（无 Eino 类型）
   ② runtime 包（★唯一 import cloudwego/eino）
        AgentRuntime：类型化事件流 | StateStore：scope 化历史+checkpoint | ModelPolicy：provider/重试/超时/并行/场景 mock
   ③ tools/ 域适配器：catalog | order | aftersale | cart-draft | campaign-draft | knowledge | ops
   ④ rag/（若人类裁决执行 C8）
   ▼
既有业务 gRPC（不新增写 RPC）
```

- **D1 单一框架边界。** runtime 包外不得出现 `schema.Message`/`adk.*`。需新定义的中性契约词汇表（迁移面清单，逐项）：事件类型、消息/历史条目、工具 schema 与结果包装、checkpoint 句柄、scope/state 键类型、`SearchKnowledge` 等对外函数签名。**这套词汇表本身即 SSE 协议 v2 的上游，是对外契约：按宪法 I.4 版本化，写进 SPEC-0040/阶段 spec，不留给实现即兴。**
- **D2 事件流唯一真相。** 事件集 v2：`delta | tool_call | tool_result | interrupt | draft(action_id,type) | attribution | usage | done | error`；每事件仍带 `turn_id`（AI-TA-01 对新事件同样成立）。SSE 转发、metrics、usage 记账、history append、draft/action 发布同源于此流。事件集相对现契约的重命名/增列是**行为 AC 变更**（§8 行 1），随阶段 2 一并 supersede。
- **D3 服务端派生会话 scope。** scope = (user_id, surface, context_kind?, context_ref?, runtime_ns)；客户端 `session_id` 保留为 scope 输入之一（保住“用户开新对话”语义与 AC-AIC-18 域，不移除）。**关键键决策表（spec 前定死，不留开放）：**

  | 键/记录 | v2 权威 | 触及已批 AC |
  |---|---|---|
  | history 装载 | 服务端 scope | AC-AIC-13/14、AI-CSB 目标（吸收 SPEC-0039） |
  | active-turn lease | 维持 `(user, client session)`（粗粒度超集，不外溢） | AI-TA-02 不变 |
  | draft/action 绑定 | 维持 owner/turn/action 现键 | AI-TA-05 不变 |
  | preference 使用记录（现按 sessionID，`mall-ai/internal/services/ai/preferences.go#L166`（preferences.go:166）） | 随 history 迁入 scope 或保持现键——spec 二选一并写理由 | AC-AIC-09 行为回归 |
  | feedback 条目（现存原 client session_id，`mall-ai/internal/services/ai/feedback.go#L14-L45`（feedback.go:16-45）） | 增记 scope 维度，保留 client session_id 字段 | 无 |
  | BFF 铸造 session_id | 不变 | SPEC-0021 不变 |
  | per-user 历史驻留总量 | 新定上限（scope 维度使并存窗口数上升）；spec 给数值或声明不设限理由 | 新增条款 |

  迁移悬崖披露见 C7。
- **D4 HITL 模型驱动化——进入 spec 前必须回答的四个结构问题**（来自架构评审 BL-1，全部列为 SPEC 门，不得留给实现）：
  1. **运行边界**：现行 Start 要求 turn done 后才建 checkpoint（`mall-ai/internal/services/ai/adk_hitl.go#L110-L125`（adk_hitl.go:110-125））；工具内 interrupt 只发生在 turn 提交前。二者调和方案（interrupt 发生在 turn 内、Start=同一 turn 的挂起态视图？还是允许一次“无 turn 归属的续跑”？）必须选定，且不得违反 AI-TA-02 单活跃 turn。
  2. **resume 语义**：ADK resume=继续运行 agent，模型可能产生额外 tool_calls/第二个 action，与 FR-005 exact payload、FR-012 单 action 冲突，且续跑无 turn 身份/sink/done。若定案为“resume 输出抑制、仅作状态终结”，C3 的验证宣称缩窄为“interrupt+checkpoint 持久化”，矩阵如实；若允许续跑，须定义其 turn 归属与事件出口。
  3. **abort 语义**：定死“不 resume”（现状 CAS 语义，AC-AIH-10 保住）；“以拒绝反馈 resume 让模型改稿”被写边界否决，不作为选项。
  4. **checkpoint 权威**：模型驱动 checkpoint 携带完整 agent 消息态（体积上限、Redis 30m TTL 下的敏感度/重放面），而 draft_hash/turn/action 绑定不变式仍由旁路 meta 保证——写明谁是权威、resume 时如何校验防篡改。
  5. **in-turn interrupt 与终态提交前提的组合语义**（ROUND2 残留点，随 D4-1 一并定稿）：D2 的 `interrupt` 事件暗示中断发生在 turn 内，而现契约的终态提交以非空答案为前提（SPEC-0032 FR-004）——interrupted turn 是否算提交、done marker 语义、以及此时 `draft`/action 的发布窗口，须在 D4-1 决策时同批定义，纳入 §8 行 5 回归面。
  对外 Start/confirm/abort 契约（`turn_id`+`action_id`）与 admin UI 协议不变。
- **D5 入口分发 + 域子 agent（AgentAsTool）。** 前提事实：子 Agent 默认**不向父发内部事件**（需 `EmitInternalEvents`）、**不继承父历史**（官方文档核实）。因此 spec 必须定义：draft/tool/usage 事件跨子 agent 边界的透出机制；本仓自定义 ctx sink（`mall-ai/internal/services/ai/context.go`（context.go））跨边界的传递契约（官方 SessionValues 共享不覆盖自定义 value，需验证用例）；子 agent 工具选择质量对 eval 基线的影响 → 阶段 5 出口须**先在阶段 4 结束点冻结 eval 基线**（数据集、指标、容差）再拆分。
- **D6 RAG 管线**：见 C8 拆分；本提案仅主张“若做，只做确属 Eino 抽象的部分；版本化 alias/registry/reconcile/rerank 保留自研”，排序与取舍由人类裁决。**共享存储切换约束**：RAG index/alias/pointer 是 build Job、consumer、follower 共用的运行态——切换必须保持该存储契约字节级兼容，或在同一 change 内把 build Job/consumer/follower 整体重切；不允许“半新半旧管线读写同一 alias”。
- **D7 provider 形态事实化。** 撤销 rev 0.1 “DeepSeek 累计流是事实”的表述：真实端点是阿里云 MaaS OpenAI-compatible（[ai-design.md:250-255](../ai-design.md#L250-L255)），增量/累计、args 分片形态、reasoning 片段、提前 finalize **是每端点每模型的属性**。v2 ModelPolicy：每配置端点先录流固化形态 fixture，merge 按形态分派；现役代码 content 按累计取末条（`mall-ai/internal/services/ai/tool_stream.go#L60`（tool_stream.go:60））而 args 按增量拼接（:114）的混合假设在 conformance 中按端点 fixture 判生死。多 provider 仅留结构位，不预接第二真模型。

## 5. 验证体系

1. **conformance 套件**（CI，无网络）：YAML 场景 mock 为**主来源**，声明任意模型输出形态——多/并行 tool_calls、乱序/跳号 Index、args 累计 vs 增量 vs 畸形截断 JSON、unknown tool、MaxIterations 逃逸、interrupt、断流——逐事件断言 runtime 输出。场景引擎在阶段 1 只作为 harness 注入件存在，不改变线上 `AI_PROVIDER=mock` 的对外行为（默认剧本替换属阶段 2 行为 AC 变更，§8 行 3）。
2. **record/replay 回归网**：升级/重构前先从**当前实现 + 当前 Eino 版本**录制真模型 fixture，使阶段 1 升级本身有回归网。脱敏为可判定规则（入 `deploy/eval/fixtures/` 受宪法 V.14 提交边界约束）：录制一律使用 demo 种子数据环境；fixture 中除模型输出形态外，system prompt 版本占位符化、工具结果内容字段掩码/哈希、任何 user 文本不落盘；脱敏字段清单进 spec。
3. **框架能力矩阵**：行=能力×消息路径（`schema.Message` / `AgenticMessage` 分列），列=结论（已验证/支持未用/不支持需自研）+ **最后 live 验证日期 + owner + 触发节奏**（与季度升级评估合并触发；过期格子自动降级为“支持未验证”，不得计入“已验证”）。矩阵是证据交付物；canonical 登记的是 `ai-runtime` **行为契约 Spec**（事件词汇表、scope 模型、StateStore 语义），矩阵在 spec 内引用。
4. **业务 eval 分层**：`cmd/ai-eval`/`ai-pref-eval`/`ai-rag-eval` 保留；框架 conformance 报告与业务质量报告分离。每阶段出口含至少一条量化指标：**一切切换型阶段（2-5）出口均须含 TTFB/端到端时延分位的可量化验收**（直接切换的收益否则无法验收）；阶段 4/5 另加 token 放大口径与 usage 预算基线。
5. **live 验证环境与 Release 门口径**：live 环境=dev 集群真 provider（UAT 维持 mock 现状）；触发 owner=lead，节奏=每阶段出口 + 季度。Release 门口径二选一，由人类裁决（§12-4）：A 沿用 AI-READY-UAT-01（live 证据为 known limitation，不阻断）；B 对 v2 各阶段显式收紧为 Release 门（需批准对 AI-READY-UAT-01 的修订）。rev 0.1 把“live 仍是门”说成“沿用该口径”是错误表述，已撤销。

## 6. 迁移阶段（直接切换，无并行）

前提变更：人类已指示不做兼容并行。rev 0.1 的“旧服务保持现状运行、v2 旁路生长、flag 可回退”整段作废——单 go.mod 下“旁路升级”本就不成立（架构评审 BL-2 指出，接受）。

**切换语义与披露（每阶段 spec 必须承接）：**
- **在途状态处置表**（每阶段 spec 对下列各态逐一定稿“跨切可用”或“fail-closed 重生成+披露”，二选一；措辞先例对齐 SPEC-0032 FR-011、SPEC-0039 FR-009）：

  | 在途状态 | 现状 TTL/键 | 切换要求 |
  |---|---|---|
  | active turn / lease | 部署窗在途请求断裂属披露项 | lease 键不变（D3）；新实例对未完成 turn 的处置定稿 |
  | `ai:action` 未 claim 提案 | turn 绑定 | 跨切可用或 fail-closed 重生成 + 披露，spec 定 |
  | `draft_cart` 草案 | 10m | 跨切保持或失效重出，spec 定 + Release record 披露 |
  | HITL checkpoint | 30m；阶段 4 起 payload 级→完整 agent 态 | 新格式跨版本不可读 → fail-closed 重出草案 + 披露 |
  | 会话历史 | 30m；各阶段键变化即悬崖（C7） | 一次性作废 + 披露 |
  | usage/预算/feedback 记录 | 日窗/既有键 | 目标为跨切可用（D3 表保持键不变） |
  | RAG alias/pointer | 共享运行态 | 存储契约兼容或整链路同 change 重切（§4-D6） |

- 回滚统一=整版本回退（旧镜像+旧代码）：v2 已写键回退后不可读（会话重开+action 重发）；**每个 change 的 spec 含“切换与回滚”节并做回退演练**（口径对齐 SPEC-0039 SC-006）。发布窗口内 K8s 滚动新旧 pod 瞬时混布是部署事实而非兼容层：checkpoint/历史新格式跨版本不可读，须选定手段——(a) 排空后原子换版（短暂 AI 不可用，AI 是可选面可接受），或 (b) 键/记录带版本标记、旧版遇新标记 fail-closed 等待 TTL。spec 阶段定死，不允许“混布互读”幻想。
- **前后端同发布原子性**：ai / gateway BFF / admin BFF / storefront / admin-web 在同一 change 内落地，出口含**联合验收**（AI-TA-12 的 Playwright 先例）；部署次序与窗口内交叉行为（新前端×旧后端、反之）写入切换节披露。
- 每阶段一次性会话失效悬崖（C7）在 Release record 中披露。
- 阶段依赖：1 → 2 → 3 → 4 → 5，**严格串行**——阶段 3（history scope 键）与阶段 4（action/checkpoint 键）同触 turn/action 状态面，且本节承诺 WIP=1，不留并行例外；6 独立排期。

| 阶段 | change_id | 单一 outcome | 风险分级（AGENTS §4） | 出口条件（可判定） |
|---|---|---|---|---|
| 1 | `AI-RUNTIME-V2-01`（SPEC-0040+ADR） | Eino 升 v0.9.x（连现役代码，含 v0.8/v0.9 破坏面改造）+ runtime 包与中性契约类型 v0 + 验证基建（场景 mock/replay/矩阵骨架） | 中（不改对外行为） | 现役 Release AC 全量回归通过；升级前录制的 v0.7.13 fixture 在 v0.9.x 上 replay 逐事件一致；conformance CI 绿；矩阵 v0 含破坏面清单 |
| 2 | `AI-STREAM-V2-01` | 真流式（端点形态 fixture 先行）+ 事件协议 v2 + 并行 tool_calls 按 C4 完整前置条件解锁 + 默认 mock 剧本替换 | **高**（SSE 对外契约变更+action 判定面） | 每配置端点形态 fixture 入库；TTFB ≤ 目标值（spec 定数）；§8 行 1 **与行 3（AC-AIP-02）** 全部 AC 显式 supersede 后经 human；AI-TA-01/07/12 回归；storefront/admin-web 同步切换 |
| 3 | `AI-SESSION-SCOPE-V2-01` | D3 scope 决策表落地（吸收 SPEC-0039 目标），旧键随切换废弃 | **高**（权限/隐私分区；参照 SPEC-0039 同类判定） | D3 表逐键测试；真 Redis seam 同 head ×2 + race + 跨用户/跨上下文负例；悬崖披露入 Release record |
| 4 | `AI-HITL-V2-01` | D4 模型驱动 interrupt（四问已答进 spec），确定性 review agent 删除 | **高**（审批/写入口安全面） | §4-D4 四问的 spec 定稿；AC-AIH-06/07（措辞按 §7 修正）+ AI-TA-05/08/12 回归；UAT HITL E2E 含保存失败/重复确认/Abort 负例 |
| 5 | `AI-AGENT-SPLIT-01` | 入口分发+域子 agent（D5 事件透出/sink 跨边界用例先行） | 中-高（办事写入口经子 agent 路径） | 阶段 4 末冻结 eval 基线（数据集/指标/容差入 spec）后拆分，指标不低于基线；AgentAsTool 事件/sink conformance 用例绿 |
| 6（裁决后排期） | `AI-RAG-PIPELINE-01` | C8 拆分出的“确属 Eino 组件”部分迁移 | 中 | AC-RAG-01/03 影响按 §8 行 4 处置；`make ai-rag-eval` 不劣化于冻结基线 |

**阶段 1 升级落点决定**（回应架构评审 BL-2 的二选一）：选定“**阶段 1 连现役实现一起升 v0.9.x**，出口以现役 Release AC 全量回归为门”，而非把升级挪到生产切换 change——理由：版本升级与行为切换分成两次硬断点，故障可归因（D1 的归因目标）；代价是阶段 1 本身即线上变更，须按上表处理在途状态并演练回退。若 v0.8/v0.9 破坏面超出预期升不动，回到人类裁决（§11 风险 3），不私降目标。

每阶段按 AGENTS §2 走完整原生路径（specify→[clarify]→plan→[checklist]→tasks→analyze→implement→converge）；标“高”的阶段执行 §4 全部要求：实施前独立 PRE-REVIEW、实施后独立代码/测试审查、核心 seam 红测试先行、负例断言 0 副作用、真实 seam 同 head 双跑、并发/race。SPEC-0039 tasks.md 的门槛写法（T001-T014）作各阶段 tasks 的基线参照。WIP=1：一个阶段未 converge 不开下一阶段的实现上下文。

## 7. canonical 合并映射（ADR-0046；补全评审指出的遗漏）

| Capability | Canonical | 触及内容 | 操作 |
|---|---|---|---|
| ai-chat | SPEC-0007 | 事件集、history scope、上下文/偏好回归 | 阶段 2/3 升版 + supersession 表（含 §4.1 两条 pending 行处置，见 §7a） |
| ai-tools-hitl | SPEC-0006 | HITL 机制替换；`AC-AIH-07` 现文本含“ADK interrupt”**实现泄漏措辞**——合并时经 human 批准改为行为表述（措辞 supersession，行为不变），避免“AC 字面禁止新实现”悖论 | 阶段 4 |
| ai-provider | SPEC-0009 | mock 契约变更；ModelPolicy 迁入 runtime | 阶段 1/2 |
| ai-rag | SPEC-0008 | 检索构成（若阶段 6 执行） | 阶段 6 |
| ai-knowledge | SPEC-0011 | SearchKnowledge/preference/attribution 契约随 runtime 重接 | 阶段 2/5（如 knowledge 成子 agent） |
| **gateway** | **SPEC-0021** | §2/§4/§6 AI chat/SSE 转发、mid-stream error 合成、`context.WithoutCancel`、§4 已含 context 契约 | **随阶段 2/3 同步升版**（rev 0.1 遗漏，已补） |
| **admin** | **SPEC-0022** | admin BFF AI 路由/`aiEnabled` 门禁 | **随阶段 2 同步**（rev 0.1 遗漏，已补） |
| ai-ops-brief | SPEC-0010 | 不变（§2 已列入继承；阶段 5 若触 admin agent 路由再评） | 无（除非阶段 5 波及） |
| storefront UI（SPEC-0035 change record 承载） | SPEC-0035 §change record | 上下文 episode 隔离的 UI 侧语义随 D3 服务端 scope 生效后退让为展示层 | 阶段 3 时处置该 change record 的承载行为 |
| **新 canonical `ai-runtime`** | 待建 | 事件词汇表、scope 模型、StateStore/ModelPolicy 行为契约 | 登记入 specs/README Canonical inventory 须 human 批准；**必须写清从 SPEC-0007/0009（及 0006 相关段）双向迁出的条款映射**（partial supersede），否则 ai-runtime 自身即第二份长期权威——rev 0.1 缺陷，已修正。能力矩阵作为该 Spec 的证据交付物引用，不是 canonical 本体 |

### §7a SPEC-0039 supersede 包（治理评审 BL-2 清单，随 §12-2 的 ADR 一并执行）

1. 新 ADR 显式 supersede SPEC-0039 与 ADR-0056（或标注 ADR-0056 决策 1..n 的逐条去向），**不得由单一“重做授权 ADR”代批**（宪法 I.5）。
2. SPEC-0039 frontmatter `superseded_by` 指向 **canonical 承接条款**（SPEC-0007 相应 AC/条款，或标 `historical`）——AI-CSB-01..06 逐条映射：可由 D3 承接者指向阶段 3 生效后的 SPEC-0007 新条款；不承接者标 historical；ADR-0047 结构照办。
3. **撤销 SPEC-0007 §4.1 两条 pending supersession 行**（AC-AIC-18/20 → AI-CSB-04/06），恢复 AC-AIC-18/20 为完整 current（其 scope 相关变更并入 §8 行 2 的处置）。
4. **session-reuse residual 重登记**回 SPEC-0007 §9 known gaps（owner lead / expiry=阶段 3 Release），直至 D3 生效；覆盖窗口内权威状态无悬空。
5. 索引同步：specs/README 补 SPEC-0039 历史行（原表本就缺）、[docs/adr/README.md](../adr/README.md) ADR-0056 行改状态、roadmap-status/open-work 记停止与替代。
6. 论据修正：向人类呈现 D3 与 SPEC-0039 B1 的**等效一次性悬崖**（见 C7），真实差异仅是悬崖发生位置与少一次独立迁移；rev 0.1 的“不再有迁移悬崖”表述作废。

## 8. AC 影响映射（治理评审 BL-1；取代 rev 0.1 “无 AC 因此变更”总括声明）

| # | 受影响 AC（canonical 位置） | v2 变化 | 分类 | 承接阶段 |
|---|---|---|---|---|
| 1 | SPEC-0007 §3.2/§6、AC-AIC-06；SPEC-0007 §4.2 AI-TA-01/07/12；SPEC-0021 §4/§6；SPEC-0022 | 事件集 `tool`→`tool_call/tool_result`，新增 `interrupt/usage`，时序反映真流式与并行交错 | **行为 AC 变更**（supersession 表 + human） | 2 |
| 2 | SPEC-0007 AC-AIC-13/14、§3.1/§3.3（history 键语义）；SPEC-0007 §4.1 AC-AIC-18/20（随 §7a-3 恢复 current 后再评） | history 装载键从 client session 改服务端 scope；lease/action 键不变（D3 表） | **行为 AC 变更** | 3 |
| 3 | SPEC-0009 §3.1、AC-AIP-02（“调一次 tool 并回答”；mock 为 UAT 执行形态） | 固定剧本→新默认 mock，对外可观察行为变化（阶段 1 仅 harness 注入场景引擎，不动默认行为） | **行为 AC 变更**（含 UAT 执行形态影响声明；从 canonical 起步写 Change delta） | 2 |
| 4 | SPEC-0008 AC-RAG-01/03（embedder 契约、RRF/lexical/rerank 构成） | 若阶段 6 执行，top-k 构成/排序可能变 | **行为 AC 变更**（或裁定不改检索构成则纯实现替换，spec 判定） | 6 |
| 5 | SPEC-0006 AC-AIH-06/07；SPEC-0032 FR-005/FR-012 相关回归面 | 确定性 review agent→模型驱动 interrupt（D4 四问定稿后精确化）；AC-AIH-07 措辞修正 | **行为 AC 变更 + 措辞 supersession** | 4 |
| 6 | SPEC-0006 §3.2 `draft_cart`、SPEC-0007 §3.4 快照、SPEC-0011 attribution、SPEC-0010 INV-AIO-EX-01 | 换 runtime 实现，对外行为不变 | 纯实现替换（回归既有 AC） | 2-5 |
| 7 | SPEC-0006 HITL/预算、SPEC-0038 AI-DCT-01..04、SPEC-0035 所有权/PII 边界 | 概念与数值继承，落新实现 | 纯实现替换 | 1-4 |

**任何标“行为 AC 变更”的行，对应阶段必须从 canonical 起步写 Change delta（spec-guide §2/§6），不得以“重做授权 ADR”预批替代逐条 AC 批准。**

## 9. known gaps 债务处置（评审 MA-4：五份 canonical §9 的 owner/expiry 已于 2026-12-31 过期）

v2 不自动吸收旧缺口——旧实现删除会使“无直接测试”的旧缺口失去被测对象。规则（随 §12-5 请人类批准）：
- **每条过期 gap 由阶段对应 change 显式判三类之一**：`继承`（新实现出现同类测试义务，写入该阶段 tasks，例：SPEC-0008 gap1 reconcile → 阶段 6；SPEC-0009 limiter 真 Redis → 阶段 1 conformance；SPEC-0006 HITL Check/Resume 并发 → 阶段 4）；`关闭`（重做使其消失，记入 supersession/Release record）；`顺延`（owner/expiry 续期）。
- 未判定前不得开始对应阶段的 plan；判定结果汇总入 open-work.md 一次快照。

## 10. 安全边界（显式清单，替代散落表述）

- 只读工具/draft→确认→原 RPC/服务端身份/mesh allowlist：不因架构迁移变化（§2）。
- checkpoint 从 payload 级变完整 agent 态：新增敏感度与体积评估、Redis 30m TTL 重放面约束、防篡改校验（D4-4）。
- 子 agent 输出回灌入口 agent 的 prompt-injection 链：阶段 5 须有对抗用例。
- fixture 脱敏规则（§5-2）与 V.14 提交边界。

## 11. 风险与开放问题（更新）

1. D4 四问（§4-D4）若答不出与 FR-005/FR-012 兼容的设计 → C3 降级为“部分验证”（保留确定性 agent 为产品路径），阶段 4 重排；这是本提案最大的技术不确定项。
2. 事件 v2 与并行交错的**前端解析面**：本 repo 同步发布消除了兼容问题，但 admin-web/storefront 的 SSE 解析重做在阶段 2 tasks 中不可漏（rev 0.1 遗漏，接受评审指出）。
3. 阶段 1 升级即改现役代码：与“阶段 1 不改线上行为”不再兼容——升级回归以现役 Release AC 全集为门；若升不动（v0.8/v0.9 破坏面超预期）回到人类裁决，不私降目标。
4. 矩阵腐化风险：live 触发 owner/节奏未与日历绑定则重蹈 Phase 10“无证据”成因（§5-3/5-5 已给机制，执行归 SPEC-0040 tasks）。
5. token 成本：真模型录制/live 触发需要显式预算口径（§5-4），spec 阶段定数。

## 12. 需要人类的决定（拆分，不捆绑；宪法 I.5）

1. **重做授权 ADR**：目标加入“框架能力验证”；允许整层重写、直接切换；§2 不变量清单确认。
2. **SPEC-0039/ADR-0056 supersede ADR**：按 §7a 完整包（含 AI-CSB-01..06 去向、SPEC-0007 §4.1/§9 同步、悬崖等效性如实陈述）。
3. **Phase 10 证据门改写 ADR**：新门=“矩阵+评测证据齐备才可**生产启用** multi-agent/路由”；写明检查人/检查 gate（矩阵评审、Release record）。
4. **AI-READY-UAT-01 口径裁决**：§5-5 选项 A（维持：live 为 known limitation）或 B（收紧：live 为 v2 各阶段 Release 门）。
5. **C8/D6 取舍**：RAG 管线迁移做/不做/后置（评审建议后置，且明确覆盖面小于 rev 0.1 宣称）。
6. **§9 known gaps 债务规则**批准。
7. **载体与 2A 试点（rev 0.5 新增）**：批准 ai-2a-pilot-plan.md——mall-ai 独立仓、契约域切分（C-A/C-B/C-C）、P-1/P0/阶段顺序、N/A 证据范围与 D-7a..d。**✅ 已批准（human 2027-01-01，D-7a/b/d）**：正文现居 mall-governance 仓 `pilots/ai-2a/ai-2a-pilot-plan.md`，裁决记录见其 §10.1 与该仓 ADR-0001；批准本项不等于批准 1–6，1–6 仍逐项独立裁决。

批准 1-6 后按 §6 顺序开 SPEC-0040（`/speckit-specify`），本文件归档为输入。

## 13. rev 0.1 → 0.2 变更摘要（评审响应台账）

- 接受并修复：gov BL-1/2/3（§8/§7a/§7）、gov MA-1..5（§1-3、§5-5、§6、§9、D3 表）、arch BL-1（D4 四问）、arch BL-2（阶段 1 升级落点 + 破坏面清单）、arch BL-3（D7 端点事实化、C4 前置条件补全）、arch M1-M6、arch MINOR-1..6（C5 更正、C6 口径、引用指向 canonical、量化指标、§10、矩阵 owner/降级规则）、gov MI-1（归档指针）、MI-2（AC-AIH-07 措辞处置）、MI-5（D3 表）、MI-6（升级前录 fixture）。
- 因人类“直接切换”指示而删除：strangler/并存窗口/flag 回退（§6 前言与切换语义重写）、rev 0.1 §7 风险 4（并存双份状态）；gov MI-3、arch M1 中关于 flag 回退的部分前提不再适用（结论仍以阶段拆分为准）。
- **ROUND2 复核结果**：arch 5/5 resolved（三 BLOCKER 清零），gov 全部指定条目 resolved；gov NEW-1（阶段 1 “不改对外行为” vs mock 承接阶段）已修——场景 mock 引擎阶段 1 仅 harness 注入，默认 mock 剧本替换连同 AC-AIP-02 supersession 移入阶段 2；arch 两个残留点已并入（D4-5 in-turn interrupt×FR-004、§6 阶段 3/4 串行化）。
- 未采纳：无原则性未采纳项；MINOR 中涉及 spec 细节（如各阶段数值指标定数）留待对应 change 的 clarify 阶段。
- arch rev2（“直接切换”指示后重审）新增要求已并入：在途状态处置表（跨切/fail-closed 二选一）、回退演练（SC-006 口径）、前后端联合验收（AI-TA-12 先例）、阶段 1 升级落点定稿、RAG 共享存储切换约束、全切换阶段时延分位验收、“不做兼容≠放宽 AC”显式化（§1-4）。rev 0.2 中预先删除的 strangler/flag 回退表述与 rev2 撤回项一致。
- **rev 0.4**：按 human 指示新增 §14（社区对标与扩展蓝图），为“框架能力验证”补主流实践参照与想象面；不改变 §6 已评审的阶段结构，蓝图项以 v2.x 独立 change 承接。
- **rev 0.5**：按 human “按 B 执行”指示修订载体前提——ai 服务迁独立仓 mall-ai、本仓转消费方，单仓同发布原子性改为跨仓契约节奏（§6 切换语义、§7 canonical 归属与 §12-7 随试点顶层方案生效）；行为 AC、阶段划分与评审结论不变。

## 14. 社区对标与扩展蓝图（rev 0.4，方向性；每项仍是独立 change，但不以既有 Spec 为想象力上限）

本节回答两个问题：**主流社区 2025-2026 的 Agent 工程共识是什么；Eino 对每条已经提供/尚未提供什么一等支持**——这本身就是“验证框架”命题的题库。已核实的上游事实：Eino v0.9 主题为 agentic-runtime——`AgenticMessage` content-block 模型（文本/推理/工具调用/工具结果/**服务端工具/MCP 工具**/多模态）、typed agent/event/runner、运行中断与恢复、Cancel、模型调用可靠性与 middleware 扩展点系统化增强（[v0.9 agentic-runtime](https://www.cloudwego.io/zh/docs/eino/release_notes_and_migration/eino_v0.9._agentic-runtime/)）；预置 **DeepAgents**（write_todos 规划、task 子 agent 委派、文件系统、大输出自动落盘；[DeepAgents](https://www.cloudwego.io/zh/docs/eino/core_modules/eino_adk/agent_implementation/deepagents/)）；eino-ext 组件面覆盖 MCP tool、Claude/Gemini/Ark/Ollama 模型、Milvus/ES/Redis 检索、Embedding/Retriever/Indexer/文档管线等（[eino-component guide](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/skills/eino-component/SKILL.md)）。

### 14.1 社区共识 → 本设计的印证（先校准方向）

| 社区经验 | 出处 | 对本提案的印证/修正 |
|---|---|---|
| 确定性工作流（链/路由/并行/编排-工人/评估-优化）优先于自由 agent；agent 只留给开放任务 | [Anthropic multi-agent research](https://www.anthropic.com/research/multi-agent-research-system) | D5“入口分发+域子 agent”即 orchestrator-worker 缩微版；`compose` 图对五种 workflow 模式的支持度列为矩阵行 |
| 动态 interrupt + 持久 checkpoint + resume-with-payload 是 HITL 的行业形状；“线程 id = 状态游标、服务端持有” | [LangGraph interrupts](https://docs.langchain.org.cn/oss/javascript/langgraph/interrupts) | D4 路线与社区同形（不再需要论证合理性）；D3“服务端键为权威”被同一模式印证 |
| 输入/输出分侧 guardrails + tripwire、handoff（作为特殊工具调用）、sessions、tracing 是 agent SDK 四件套 | [OpenAI Agents SDK](https://openai.github.io/openai-agents-python/zh/agents/) | v2 缺输出侧 guardrails 概念 → B4；handoff 与 AgentAsTool 两种协作语义都进矩阵对照，不只验证后者 |
| 大模型规划 + 小模型执行的两级经济学已是标准玩法 | [Claude cookbook big-plan/small-execute](https://platform.claude.com/cookbook/managed-agents-cma-plan-big-execute-small)、[并行 agent 团队成本曲线实证](https://www.anthropic.com/institute/scaling-agents) | Phase 10 的“路由需先有证据”按指示解除：改为“先建 per-intent 成本/质量测量（B3），生产启用仍以数据为门” |

### 14.2 扩展蓝图（按验证价值排序）

- **B1 MCP server 面（最高优先）**：把商城只读工具与 draft→confirm 动作封装为对外 **MCP server**。MCP 已是 agent 接入外部能力的事实标准（[AISI 对 17.7 万 MCP server 的实证分析](https://www.aisi.gov.uk/blog/how-are-ai-agents-used-evidence-from-177000-ai-agent-tools)），电商目录/订单是教科书级 demo 域；eino-ext 有 MCP 消费端（[tool/mcp](https://github.com/cloudwego/eino-ext/blob/03db0f5c5bdf69f798db7ca6418fa499cf86a228/skills/eino-component/SKILL.md)），服务端封装是增量。**验证点**：同一 tool registry 双协议输出（内部 Eino tool / 对外 MCP）；AgenticMessage 的 MCP tool block；外部宿主（Claude/ChatGPT 类客户端）下的身份与 draft→confirm 边界——“宿主不可信”压力测试是现 mesh 信任模型给不出的考题。
- **B2 深度购物助手（DeepAgents 直上）**：多约束任务（“预算 5000 配一套开学装备，含比价与凑单”）用预置 `adk/prebuilt/deep`：write_todos→任务拆解、task 子 agent 上下文隔离、大输出落盘映射为我们的 draft/artifact。**验证点**：预置 agent 与 runtime 事件流、turn lease、scope 模型的组合性——比自拼 AgentAsTool 更狠的框架压力测试；产出“开箱 DeepAgents 在业务约束下缺什么”。
- **B3 模型路由与两级编排**：入口小模型做意图分发/检索改写，强模型做规划与大合成；per-intent 质量/时延/成本先测后切（§5 基建 + usage 事件 + `AI_PRICE_*` 即数据源）。**验证点**：ModelPolicy 抽象、fallback/retry 语义、`schema.Message`→`AgenticMessage` 迁移后路由不变。
- **B4 Guardrails 中间件层**：输入侧注入检测（商品描述/评价/检索回灌文本是现成攻击面）、输出侧 PII/价格/承诺话术拦截、动作前置策略钩子（发布 draft 前的确定性校验，不依赖模型自觉）。优先用 v0.9 middleware 扩展点承载，而非继续自研包装层。**验证点**：middleware 链与 breaker/预算的组合顺序；把“retrieved text is data, not instructions”从 prompt 约定升级为可测防线。
- **B5 分层记忆 + sleep-time compute**：超越“显式偏好”：core memory（有界用户事实块，agent 可编辑）、recall memory（跨会话历史可检索，复用 RAG 栈）、夜间闲时作业做记忆整理与预研——OpsBrief 顺势升级为 sleep-time 分析体（[Letta sleep-time compute](https://www.letta.com/blog/sleep-time-compute/)；[MemGPT 分层记忆综述](https://raw.githubusercontent.com/MohamedAbdallah-14/prompt-to-asset/refs/heads/main/docs/research/30-agent-memory-state/30a-agent-memory-architectures.md)）。**验证点**：ADK checkpoint/StateStore 抽象能否承载 agent 自管理读写的记忆模式；隐私边界（可见/可编辑/可清）沿用 §2 并作为 spec 硬门。
- **B6 评估-优化闭环（agent-as-judge）**：运营文案、活动草案说明、ops 因果解释走 generator→rubric evaluator→修订的有界循环（[Anthropic harness design：GAN 式评估器](https://www.anthropic.com/research/harness-design-long-running-apps)；[Agent-as-a-Judge 综述](https://ar5iv.labs.arxiv.org/html/2508.02994)）。eval 升级：生产 trace 抽样→轨迹级断言→judge 对齐人工标注；观测词表直接采用 [OTel GenAI semconv](https://datatracker.ietf.org/doc/draft-palanisamy-scitt-aac-otel/)（`gen_ai.operation.name = chat/execute_tool/invoke_agent/invoke_workflow`），替代自造字段。**验证点**：compose 图跑有界循环、callbacks→OTel exporter 现成度、judge 校准成本。
- **B7 CodeAct 沙箱工具**：预算计算、凑单枚举、促销模拟等组合逻辑交沙箱内脚本（WASM/容器），遏制工具面无限加宽。**验证点**：tool 接口挂外部计算进程时，工具超时/interrupt/失败关闭语义是否成立。
- **B8 Agent gym（对抗演练）**：模拟买家 agent（注入 payload、非理性需求）对打系统 agent，持续产对抗评测集与回归位；远期“卖家调参 agent vs 买家 agent”的市场仿真。**验证点**：多 agent 互搏下的预算/step 上限与事件流归因。
- **B9 多模态检索**：v0.9 AgenticMessage 原生含多模态 block——“拍照找同款”从 Phase 10 的“无治理不开”改为“**能力先验、治理先行**”：先在矩阵记录 embedding/多模态 provider 支持度，商品图数据治理另立 change。

### 14.3 承接与顺序

- 蓝图不推翻 §6 阶段 1-6（那是地基）。插入建议：B4 随阶段 2（middleware 就位即做）；B3 随阶段 5（子 agent 拆分为路由提供结构位）；B1/B2 为 v2.x 首批新能力 change；B5/B6 依赖阶段 3 scope 与 §5 基建；B7/B8/B9 列观察池。
- 每项蓝图落地时按 §8 先列 AC 影响表。**既有 Spec 是行为基线，不是上限**：触及即升版重订，不绕行、不静默豁免。

### 14.4 矩阵扩展

§5-3 能力矩阵在“能力×消息路径”外增加**模式维度**行：workflow 五模式（compose 图）、handoff vs AgentAsTool、guardrails 挂载点、MCP client/server、prebuilt DeepAgents、记忆分层原语、codeact、agent-as-judge、多模态 block。每行同样标“最后 live 验证日期 + owner”——社区经验与框架支持度合并成一张表，就是本 repo 对“电商场景验证 Eino”的完整答卷。
