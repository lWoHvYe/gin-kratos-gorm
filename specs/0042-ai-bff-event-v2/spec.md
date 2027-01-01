---
id: SPEC-0042
title: AI BFF/前端事件协议 v2 消费切片（阶段 2 consumer）
status: approved
version: 1.0.0
updated_at: 2027-01-01
owner: lead
approved_by: human
approved_at: 2027-01-01
change_id: AI-STREAM-V2-01-consumer
domain: gateway-admin
supersedes: []
superseded_by: null
adr: []
---

# Feature Specification: AI BFF/前端事件协议 v2 消费切片（阶段 2 consumer）

**Feature Branch**: `0042-ai-bff-event-v2`
**Created**: 2027-01-01
**Status**: Draft 0.3.0（specify+clarify 定稿候选 + analyze 闭环 + PRE-REVIEW PASS（BLOCKER=0，M1–M4/N 系列已修入本版），待 human 批准）
**Risk class**: **高**（SSE 对外事件契约消费面切换 + action 判定面回归；对齐 mall-ai SPEC-0041 §Risk class 与本仓 AGENTS §4）。完整原生路径 + 实施前独立预审 + 实施后独立代码/测试审查；root 侧 T030 联合 CODE-REVIEW 不豁免本仓切片审查。
**Input**: Human 2027-01-01 指示：从 SPEC-0042 骨架起步走原生路径（T023–T028），重点是**未知事件降级的正式 AC 化**与**两个前端的解析重做**（历史上被低估的那块）。骨架来源：mall-ai `specs/0041-ai-stream-v2/`（SPEC-0041 approved 1.0.0；T011 冻结契约 SHA `e52bc1c`，BINDING 见 mall-ai `contracts/ai/cb/BINDING.md`）。

**权威边界**：事件语义与载荷结构权威在 mall-ai C-B（`contracts/ai/cb/events.schema.json` + `cb/wire-mapping.md` @冻结 e52bc1c）。本仓只写 BFF/前端消费行为条款，不复制契约本体；场景断言直接消费同一 scenarios 源。

## Change delta（draft；条款级替代清单随本仓定稿，Release 合并回 0021/0022 canonical）

| operation | canonical reference | 变化 | 结果 |
|---|---|---|---|
| MODIFIED | [SPEC-0021](../0021-gateway/spec.md) §4/§5 | BFF SSE 转发事件集 → v2（9 类 + `payload_json`→SSE `payload` 映射，权威在 mall-ai `contracts/ai/cb/` @e52bc1c）；**未知事件类型降级正式 AC 化：skip + warn/metrics + 不断流**；mid-stream error 合成复用 last known turn_id（AI-TA-01 回归保持）；§4 "既有……流错误语义不变"锚句的流错误部分由 v2 条款替代（原句保留 historical），§5 追加 AC 行 `G12..` | pending |
| ADDED | [SPEC-0022](../0022-admin/spec.md) §2/§5/§6 | 现文无事件显示条款，本次**新增** admin Chat 事件集/显示行为条款与 §5 AC 行 `A10`（既有 A1..A9 ID 不 supersede；对齐 mall-ai SPEC-0041 TA-07/12 的"回归+断言更新"分类——该分类指 mall-ai 仓 TA AC，与本仓 A 系列无关）；§6 "remaining AI/SSE" known gap 随 OpenAPI 描述更新收敛 | pending |
| ADDED | storefront/admin-web 消费行为 | 事件解析按 v2 重做（v1 `tool`→`tool_call`/`tool_result`、usage 展示、未知类型/坏帧降级容忍）+ TS 事件类型经生成链绑定契约版本（提案 §11 风险 2；验收 typecheck/vitest/E2E 同 head×2） | pending |
| UNCHANGED | C-C api、业务服务、AI 域 canonical | 不触碰；引用 mall-ai 权威 | pending |

> 映射位注（PRE-REVIEW M3 修订，ADR-0046 决策 3/4 + spec-guide §6）：SPEC-0021 现有 §4.1 是 Orchestration、非 history 映射节；两 canonical 均不新建 §4.1。**Release 时 canonical 侧留 dated pointer**：① 0021 §4 锚句原句保留并注"流错误语义部分自 SPEC-0042 Release 起 historical，由本包 v2 条款替代（quota/限流语义仍现行）"；② §5 新增行 `G12..`（0022 `A10`）承载行为，行注回指本包 `SSE2-AC-*` 登记 ID（映射表在本包 delta 表，canonical 不复述验证内容）；③ 0022 §2 新条款同样带 dated pointer 回指本包。不产生第二长期权威。

## User Scenarios & Testing *(mandatory)*

### User Story 1 - BFF 按 v2 事件集转发，未知事件降级不断流 (Priority: P1)

C 端/管理员用户经 gateway/admin BFF 使用 AI 聊天。上游 mall-ai runtime 产出 v2 事件流（9 类 + 全事件 `turn_id`；`tool_call`/`tool_result`/`usage` 的结构化载荷经 proto `payload_json` 承载）。BFF MUST 按 `cb/wire-mapping.md` 把它重封装为 SSE JSON（`payload_json`→`payload` 对象）；遇到词表外事件类型（含 v1 遗留 `tool`、未来新增类型）时 skip 该事件并产生可观测告警，**流不中断**——用户继续看到后续回答。

**Why this priority**: 契约切换的核心对外行为；历史上"被低估的那块"正是降级路径——v1 实现静默 skip、零可观测，协议演进时无人知道丢了事件。
**Independent Test**: 用 `contracts/ai/cb/scenarios/` 的 7 个 yaml（尤其 `unknown-type-degradation`、`turn-identity`）驱动 BFF 转发层，断言输出帧序列、告警计数与流完整性。

**Acceptance Scenarios**:

1. **Given** v2 事件流（`single-tool-roundtrip`：tool_call→tool_result→delta×2→usage→done），**When** 走 gateway 或 admin BFF SSE 转发，**Then** 客户端按序收到等价 JSON（`payload_json` 已重封装为 `payload` 对象，`summary≤256`/`truncated` 等字段原样承载），且 usage 先于 done。
2. **Given** 事件流中夹带一个词表外类型（`unknown-type-degradation` 的 `future_event`），**When** BFF 转发，**Then** 该事件被 skip，转发流为 delta,delta,done；warn 日志与未知事件 metrics 计数各 +1；流不断、无 error 帧、其余事件不丢。
3. **Given** 上游事件夹带 v1 遗留 `tool` 类型，**When** v2 BFF 转发，**Then** 与未知类型同路径降级（skip+warn/metrics+不断流），不转发 `tool` 帧。
4. **Given** 流中途 gRPC `Recv` 错误（非 EOF），**When** BFF 合成终止，**Then** 写出 `{type:"error",error:"assistant stream interrupted",turn_id}`，`turn_id` 复用本流最后一个非空 turn_id（AI-TA-01）；无历史 turn_id 时不伪造。
5. **Given** 收到 `done` 或 `error` 后，**When** 转发继续，**Then** 终态即停，不再产生任何事件帧（终态唯一）。

---

### User Story 2 - 两个前端按 v2 重做解析并容忍降级 (Priority: P1)

storefront（Nuxt）与 admin-web（Vite）的 SSE 解析从 v1 手写类型重做：事件类型定义由 C-B 契约生成链产出并绑定契约版本；解析器按类型判别联合处理 `tool_call`/`tool_result`/`usage` 等新事件；未知类型、坏帧、缺字段只降级单帧不毁整个会话。历史上前端解析被低估：v1 是手写 interface + 静默 `JSON.parse` 吞错，storefront 甚至没有 `turn_id`。

**Why this priority**: 提案 §11 风险 2 明示不可漏项；BFF 切了前端不切=用户可见回归。
**Independent Test**: 各前端 vitest 对解析器直接喂 v2/未知/坏帧样本；E2E 用 route mock 的 v2 SSE 流跑通渲染与终止态。

**Acceptance Scenarios**:

1. **Given** v2 事件流（含 tool_call/tool_result/usage），**When** storefront/admin 聊天界面接收，**Then** 工具状态与用量按 v2 字段渲染；v1 `tool` 事件不再产生任何工具展示。
2. **Given** 未知类型事件或坏 JSON 帧，**When** 前端解析，**Then** 仅该帧被忽略并产生可观测告警（console warn 级），后续帧继续处理，会话不崩、终止态判断不受影响。
3. **Given** draft 事件带 `action_id`/`action_type`，**When** admin-web 判定 action 面，**Then** `campaign_draft` 判定与 HITL 入口行为与 v1 等值保持（不放宽）；storefront `draft`（cart_draft）确认路径不变。
4. **Given** 流以 error 或断流结束，**When** 前端收尾，**Then** 展示可重试提示且不伪造成功态（admin 现有 `!finished` 兜底语义保持）。
5. **Given** 契约 schema（e52bc1c），**When** 前端类型生成链运行，**Then** 两前端共享的事件 TS 类型来自同一生成产物，且生成输入版本与 go.mod 绑定的 contracts/ai 版本一致。

---

### User Story 3 - 双侧 CDC 与版本闸门 (Priority: P2)

消费者与生产者共用同一场景源（mall-ai `contracts/ai/cb/scenarios/` 7 yaml）做 conformance：本仓 BFF/handler 层断言 `expected_events`/`invariants`/`forbidden_events`；版本纪律由机制承接——联调分支允许绑定冻结草稿 SHA `e52bc1c`（pseudo-version），合 main 前 go.mod 必须锁 `contracts/ai v1.1.0` 正式 tag。

**Why this priority**: 防双事实源与"草稿泄漏进 main"；机制优先（AGENTS §0.1 L-A）。
**Independent Test**: 场景 harness 独立可跑（不依赖 mall-ai 进程）；guard 脚本对 go.mod 引用形态可判定。

**Acceptance Scenarios**:

1. **Given** 7 个场景 yaml，**When** 本仓 consumer CDC 测试运行，**Then** 7/7 通过；`interrupt-reserved-negative` 断言转发流永不出现 `interrupt`（阶段 2 产生端缺席）；`turn-identity` 断言含 BFF 合成 error 的全事件 turn_id 同值。
2. **Given** go.mod 引用 contracts/ai 为非登记伪版本/replace，**When** 运行版本闸门（任一模式），**Then** FAIL 并给出可执行指引；引用登记草稿伪版本时开发模式通过、main-merge 模式（`--require-tag`）FAIL；正式 tag 两模式均通过。
3. **Given** UAT 栈以新默认 mock 剧本运行（mall-ai T015 形态：无工具直答 / 单工具环 / 并行≥2），**When** admin Chat/storefront UAT E2E 执行，**Then** 断言更新到新剧本且**不放宽**；执行时点依赖 mall-ai Phase 4 可用构建（见 Clarifications Q1）。

### Edge Cases

- `error`/`done` 之后上游仍送事件：终态后 BFF 已停流，多余事件不转发。
- 首个 `Recv` 即失败：保持现有真实 HTTP 状态码路径（429/503 等），不发 200+error 帧。
- `payload_json` 存在但 JSON 非法（provider bug）：该事件按降级路径 skip+warn/metrics，不断流。
- 事件 `turn_id` 为空：不更新 last known turn_id；合成 error 用最近非空值（可能为空则省略字段，不伪造）。
- usage 数值/摘要字段只透传不改写（redaction 责任在产出端 ADR-0004 d4）。
- 切换窗口：排空切换，新旧互读不假设（v2 BFF 对 v1 `tool` 即未知事件；反向兼容读取不入本契约），披露入 Release record。

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: BFF（gateway 与 admin 两条链路）MUST 按冻结映射表（`cb/wire-mapping.md` @e52bc1c）转发 v2 9 类事件；`payload_json` MUST 解析并重封装为 SSE `payload` 对象，前端不得见 `payload_json` 字符串字段。
- **FR-002**: 未知事件类型（词表外，含 v1 `tool`）MUST 降级为 skip + warn 日志 + metrics 计数，且 MUST NOT 断流（SSE2-AC-02/03）。静默丢弃不再合规。
- **FR-003**: mid-stream 传输失败的合成 error MUST 复用 last known 非空 `turn_id`（AI-TA-01 回归），既有行为不得削弱。
- **FR-004**: `done`/`error` 为终态帧：写出后本流不再有任何事件帧；provider 断流合成 error 后不追加 `done`（`error-then-no-done`）。
- **FR-005**: consumer CDC MUST 直接消费 mall-ai `contracts/ai/cb/scenarios/` 场景源（7 yaml，不复制不摘抄），在共享转发层与两条 handler 链路断言；red seam 先行。
- **FR-006**: storefront 与 admin-web 的事件解析 MUST 按 v2 重做：判别联合类型 + 逐帧容错；未知类型/坏帧单帧降级 + 告警，不毁会话；v1 `tool` 处理路径删除。
- **FR-007**: 两前端事件 TS 类型 MUST 由 C-B schema 生成链产出并绑定 contracts/ai 版本（Q6 裁入）；生成物入库、可再生成、CI 可查 drift。
- **FR-008**: draft/HITL/action 判定面（`action_id`/`action_type` 语义、`campaign_draft` 显示、cart draft-confirm）MUST 行为等值保持，不随事件协议切换放宽。
- **FR-009**: pre-main guard：合 main 时 go.mod `contracts/ai` 引用 MUST 为正式 tag（目标 v1.1.0）；联调分支允许 `e52bc1c` pseudo-version；guard 进检查脚本。
- **FR-010**: UAT 执行形态随新默认 mock 剧本重定基线（不放宽断言），执行时点与 mall-ai Phase 4 依赖关系按 Clarifications Q1 裁决。
- **FR-011**: OpenAPI 文件中 AI chat SSE 响应的事件集描述 MUST 同步 v2（响应体形态描述仍为流式文本；不改变其余 OpenAPI 契约面）。
- **FR-012**: 本仓不新增/修改事件语义与 C-A 字段；不改 C-C/api、业务服务、AI 域 canonical；`interrupt` 仅作为保留词被解析容忍，阶段 2 不产生。

### Key Entities

- **C-B v2 事件**：`type∈{delta,tool_call,tool_result,interrupt,draft,attribution,usage,done,error}` + 全事件 `turn_id`；per-type 载荷规则以 `events.schema.json` 为唯一权威（本仓不复制字段表）。
- **场景（scenario）**：`contracts/ai/cb/scenarios/*.yaml`，含 `expected_events`/`invariants`/`forbidden_events`/`expected_consumer_behavior`，双侧共用。
- **绑定登记**：BINDING FROZEN `e52bc1c`；正式版本 `contracts/ai v1.1.0`；gin consumer 绑定行状态回写为交接项（mall-ai 仓写所有权在对方会话）。

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 场景 CDC 7/7 通过（含 unknown-type-degradation 与 turn-identity 回归），与 BFF 单点实现同源；切换前该套测试先行失败（red seam 证据）。
- **SC-002**: 未知事件降级可观测覆盖率 100%：每一次 skip 均有 warn 日志 + metrics 计数，测试断言两者非零。
- **SC-003**: 两前端 typecheck/vitest/build 全绿；v2 解析与降级各有针对测试；E2E（含 v2 事件流/降级/断流 UI）同 head 连续两次通过。
- **SC-004**: 版本闸门有效：guard 对草稿 SHA 判 FAIL、对正式 tag 判 PASS 均有测试证明；main 历史上无草稿引用。
- **SC-005**: v1→v2 切换后既有 AI 聊天用户可见行为无回归：draft/HITL 判定面、错误映射（429/503/404 路径）、120s 流超时不变；admin/storefront 既有 E2E 断言不放宽。

## Clarifications

### Session 2026-01-01（本包 clarify）

| # | 问题 | 裁决 |
|---|---|---|
| Q1 | T027 UAT 执行形态重定的执行时点：本会话是否等待 mall-ai Phase 4 构建后跑 UAT 栈，还是本地全绿即交接 | ✅ **本地全绿即交接**（human 2027-01-01）：本会话按契约写好新剧本断言并以 route mock/route fulfill 级 E2E 全绿收口；真 UAT 栈执行留 T029 联合阶段（mall-ai Phase 4 就绪后），作为已知依赖在交接与 Release record 披露；SSE2-AC-12 的"同 head 两次"在 route mock E2E 口径上判定 |

## Assumptions

- mall-ai Phase 4（provider v2 产出）与本切片并行；本仓 consumer 测试全部以场景 harness 驱动，不依赖 mall-ai 进程在线。
- `contracts/ai@e52bc1c` 可从远端解析为 pseudo-version（分支 `0041-ai-stream-v2` 已在远端，tip 43a1a4b 含该祖先）。
- 未知事件 metrics 挂接复用本仓现有 Prometheus 基建（`internal/platform/metrics`），命名细则属 plan 决策。
- OpenAPI SSE 响应体保持 `type: string`（流式文本），仅描述文字更新，不触发生成链结构。

## Out of Scope

产生端行为（真流式/并行解锁/默认 mock 剧本实现——mall-ai Phase 4）；`interrupt` 产生端语义（阶段 4）；v1 历史事件回放的兼容读取；`contracts/ai` 正式 tag 本身（T031 human）；BINDING 行的跨仓写入执行（回报 root/mall-ai 会话）；真实 provider live 验证（known limitation 口径不变）。

## 项目验收与契约约定

- 验收路径：本 Spec SSE2-AC-01..12 + tasks 中的测试/验证工作；AC 表只写行为，验证安排在 Tasks、判断在 Review（AGENTS §3）。
- 合入顺序（brief 同步清单）：contracts/ai 契约先行（T031 tag）→ 本仓联调分支实现与测试绿 → 锁 v1.1.0 重测全链 → 独立 human 合门；Release 时回写 SPEC-0021/0022 条款与映射位（见 Change delta 注）。
- **会话起点（live §4 起点声明）**：分支 `0042-ai-bff-event-v2`，起点 `5b63abf5`；驻留本分支至合门。绑定契约冻结点：mall-ai `e52bc1c`（FROZEN）。
- 证据一律 `.tmp/review/AI-STREAM-V2-01-consumer/`，不提交。

## 验收表（SSE2 AC）

| AC | 验收标准 |
|---|---|
| SSE2-AC-01 | BFF 按冻结映射转发 v2 9 类事件：`payload_json` 重封装为 SSE `payload` 对象，字段承载与 `cb/wire-mapping.md` 一致；前端不见 `payload_json` |
| SSE2-AC-02 | 未知事件类型（词表外含 v1 `tool`）：skip 不转发 + warn 日志 + metrics 计数各恰一次，流不断、无 error 帧、后续事件照常（负例 0 副作用） |
| SSE2-AC-03 | 流中途上游传输失败时合成 `{type:"error",error:"assistant stream interrupted",turn_id}`：turn_id 复用本流最后非空值，无值不伪造；上游正常收尾（EOF）不合成 |
| SSE2-AC-04 | `done`/`error` 终态唯一：终态帧后本流无任何事件帧；断流合成 error 不追加 `done`（error-then-no-done） |
| SSE2-AC-05 | gateway `/api/v1/ai/chat` 与 admin `/api/admin/v1/ai/chat` 呈现与 AC-01..04 相同的转发语义，auth/flag 差异不改变事件行为 |
| SSE2-AC-06 | 以契约同源场景（7 yaml）驱动时，各场景的转发帧序列、降级计数与流完整性符合场景声明（转译规则见 data-model E4）；任何 consumer 输出流不出现 `interrupt` 帧 |
| SSE2-AC-07 | storefront：v2 事件流渲染正确；未知类型/坏帧单帧忽略 + 告警，会话与终止态不受影响；`turn_id` 进入事件类型 |
| SSE2-AC-08 | admin-web：v2 解析同 AC-07；`campaign_draft` action 判定与 HITL 入口行为与 v1 等值；断流兜底提示保持 |
| SSE2-AC-09 | 两前端事件 TS 类型来自 C-B schema 生成链，输入版本与 go.mod contracts/ai 绑定一致，drift 可被检查捕获 |
| SSE2-AC-10 | 切换披露：v1 `tool` 在切换后不再产生、按未知事件降级；排空窗口与新旧互读不假设写入 Release record |
| SSE2-AC-11 | 版本闸门判定：`contracts/ai` 引用为非登记伪版本/replace → FAIL + 指引；登记草稿伪版本 → 开发模式 PASS、main-merge 模式（`--require-tag`）FAIL；正式 semver tag → 两模式均 PASS |
| SSE2-AC-12 | 新默认 mock 剧本形态（无工具直答/单工具环/并行≥2）下，admin Chat 与 storefront 的可观察断言与新剧本一致且相对 v1 不放宽（执行口径按 Clarifications Q1） |

## Release record — `AI-STREAM-V2-01-R1`（consumer 侧）

| 项 | 值 |
|---|---|
| release_id | `AI-STREAM-V2-01-R1`（与 mall-ai SPEC-0041 同一阶段 Release，本仓记录消费侧） |
| approved_by | human（2027-01-01 会话授权：批准两仓独立合入并授权作者记录批准，同阶段 1 模式） |
| approved_at | 2027-01-01 |
| scope | BFF/gateway/admin AI SSE 转发 v2（SSE2-AC-01..12 家族合入 SPEC-0021 §5.1；SPEC-0022 A10 交叉引用）；降级可观测（skip+warn+metrics，含 v1 `tool`/坏 payload/保留 interrupt 三类，N2 不转发已登记 mall-ai BINDING）；storefront/admin-web v2 解析重做 + TS 生成链入漂移门；`contracts/ai` 绑定正式 v1.1.0（`93947330` 换绑，`--require-tag` main-merge 闸实测 PASS） |
| verification | 本仓 PRE-REVIEW PASS（session 记录）+ 联合 CODE-REVIEW APPROVE WITH COMMENTS（code-reviewer-0041c，F3 语义更正后补档 CB_MODULE_DIR 漂移负例）；consumer CDC 7/7；gateway 真 gRPC seam count=2；全仓 race；bff/gateway/admin 定向复绿（root T029 + 换绑后）；admin route-mock E2E×3（session）+ storefront 自包含 E2E 同 head ×2（root，本地 v2 bundle，VM 栈 503 未起——如实记录）；make verify 合 main 后复跑 |
| known_limitation | 真 UAT 栈（VM）全链断言重定为部署观察项（含非 AI 旧 spec 回归），本地自包含证据为当前口径（SSE2-AC-12 按 SPEC-0042 Clarify Q1 判定）；live provider 数字延续 §12-4 A；N2 不转发为 consumer 策略非契约文本 |
| rollback | 整版本回退（BFF 回旧镜像后不再产生 v2 帧；前端 bundle 随站点版本回退）；无数据迁移；SSE 新旧互读不假设（排空披露见 mall-ai runbook/SPEC-0041 record） |
