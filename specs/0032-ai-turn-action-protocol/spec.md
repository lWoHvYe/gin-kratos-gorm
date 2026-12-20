---
id: SPEC-0032
title: AI Turn 与 turn-scoped Action 协议（P3-1 v1）
status: approved
version: 1.0.0
updated_at: 2026-12-20
owner: lead
approved_by: human
approved_at: 2026-12-20
change_id: AI-TURN-ACTION-01
domain: ai
supersedes: ["SPEC-0007 AC-AIC-10"]
superseded_by: null
adr: [0050]
---

# Feature Specification: AI Turn 与 turn-scoped Action 协议（P3-1 v1）

**Feature Branch**: `0032-ai-turn-action-protocol`
**Created**: 2026-12-20
**Status**: Approved 1.0.0
**Input**: P3-1 AI Turn/Action protocol（[roadmap-status](../../docs/roadmap-status.md)、[ADR-0004](../../docs/adr/0004-p3-0-contract-and-production-scope.md) 要求独立的 Turn/Action protocol ADR，涵盖 turn identity、session concurrency、draft/confirm、cancellation、recovery、mesh read-only allowlist）。本 change 是第一块有界切片：不增加新的业务写入动作；让现有 AI Chat 有 turn 身份和单会话并发边界，并把已有 `draft_cart` 与 admin campaign HITL 草案都确认为 turn-scoped 的 Action。

## Change delta

| operation | canonical reference | 变化 | 结果 |
|---|---|---|---|
| ADDED | [SPEC-0007](../../specs/0007-ai-chat/spec.md) §3.1–§3.2／§6 | 为已接受的 AI Chat 增加 server-issued turn identity、每 `(user, session)` 单活跃 turn、取消/恢复与流事件绑定；既有消息/事件语义保留 | merged 2026-12-20；Release `AI-TURN-ACTION-01-R1` |
| ADDED | [SPEC-0006](../../specs/0006-ai-tools-hitl/spec.md) §3.1–§3.3／§6 | 现有 `draft_cart` 与 admin campaign HITL 草案都改为 turn-scoped Action：admin HITL 的 turn 只能来自同一 admin Chat turn，只有本人、与之匹配的 turn 产生的草案可经既有确认入口写入；取消/失败/过期不写 | merged 2026-12-20；Release `AI-TURN-ACTION-01-R1` |
| ADDED | [SPEC-0007](../../specs/0007-ai-chat/spec.md) §5／§8 | 明确 AI 服务只读 allowlist 与不新增写入工具/RPC；不新增业务动作类型 | merged 2026-12-20；Release `AI-TURN-ACTION-01-R1` |
| ADDED | admin-web AI 助手页（admin BFF 的 `/api/admin/v1/ai/chat` 与 `.../campaign-draft/*`，SPEC-0022 §2/§3 的 admin 鉴权边界；无独立 admin UI canonical） | 新增管理端 Chat 页面，显示流式回答/工具事件/campaign draft action，并以 turn_id+action_id 发起现有 HITL Start/confirm/abort；不改后端权限 | merged 2026-12-20；Release `AI-TURN-ACTION-01-R1` |
| MODIFIED | [SPEC-0007](../../specs/0007-ai-chat/spec.md) §3.2／AC-AIC-10 | 移除 `PopRecent` 跨 turn/跨 session 的 draft 重放；Chat 只发送当前 turn action sink 产生的 draft/action。该旧客户端可见变化已把 AC-AIC-10 标 historical，并由新的 AI-TA AC 承接 | merged 2026-12-20；Release `AI-TURN-ACTION-01-R1` |

本 change 不替代其他既有 AI AC；仅 AC-AIC-10 的 `PopRecent` 跨 turn 重放部分将在 Release 时作 supersession。现有 Chat、`draft_cart` 与 campaign HITL 的成功路径继续成立，但两者的草案/确认都受 turn-scoped Action 约束，且不再重放上一 turn 的草案。


## Clarifications

### Session 2026-12-20

- Q: v1 的 Action 范围是否只包含现有购物车草案 `draft_cart`，而把 admin campaign HITL 留到后续？ → A: `draft_cart` 与 admin campaign HITL 都纳入本 change 的 turn-scoped Action 范围；仍不新增业务写入动作。
- Q: admin campaign HITL 的 turn 身份从哪里产生？ → A: 必须来自 admin Chat 的同一 turn；`StartCampaignDraft` 不得绕过 Chat 单独铸造一个 HITL turn。
- Q: 当 admin campaign HITL 必须来自同一 admin Chat turn 时，Start 需要绑定到什么程度？ → A: 必须匹配该 turn 生成的同一草案（action_id + draft hash）；不能重新提交成另一份 draft。
- Q: 同一 `(user, session)` 已有一个活跃 Chat turn 时，第二个请求是立即拒绝还是排队执行？ → A: 立即拒绝第二个请求；在模型/工具调用前返回并发冲突，客户端稍后可发起新 turn。
- Q: 部署前已存在、没有 turn 绑定的 `draft_cart` 草案与 admin campaign HITL checkpoint 在升级后怎么处理？ → A: 全部 fail-closed，不可确认；用户/管理员重新生成。
- Human Spec/ADR gate：原先的 admin API-level 边界（不新增 admin Chat UI）被拒绝；用户要求把 **admin Chat UI 纳入本 change**，并接受旧 `CampaignDraftView` 的直接 Start 不再作为有效入口。

## User Scenarios & Testing *(mandatory)*

### User Story 1 - 一次 AI 请求有稳定身份，同一会话不交叠 (Priority: P1)

顾客在同一个会话里发送一条消息，AI 产生的一次完整处理就是一个 turn。客户端从流事件中拿到服务器签发且全流一致的 turn 身份；上一条还在执行时，同一 `(user, session)` 的第二个请求不能同时调用模型或工具，避免两个回答交错写入同一段会话历史。正常结束、客户端取消或后端故障后，新的请求可以继续。

**Why this priority**: 这是 P3-1「turn identity / session concurrency / cancellation / recovery」的最小、可独立验证的安全边界；没有它，任何后续动作都不能可靠绑定到某次 AI 处理。

**Independent Test**: 用真实流入口打开一个挂起的 turn，在它结束前对同一用户同一 session 再发请求，断言第二个请求在模型/工具调用前被拒；换 session 或换用户可同时执行。释放第一个 turn 后同一 session 可以再次开始；并断言历史没有被第二个请求改动。

**Acceptance Scenarios**:

1. **Given** 一个已接受的 Chat 请求，**When** 它产生 delta、tool、draft、attribution、error 或 done 事件，**Then** 每个该 turn 的事件都携带同一个 server-issued turn 身份，客户端不能自己指定或覆盖它。
2. **Given** 某用户的 session 已有一个活跃 turn，**When** 同一用户同一 session 又发起 Chat，**Then** 在调用模型或工具前失败为并发冲突，且不会改动会话、已有 turn 或业务状态。
3. **Given** 某用户 session 的活跃 turn，**When** 另一个用户使用同一个 session_id 或同一用户开另一个 session，**Then** 两个 turn 可以独立执行，turn 身份/并发互不影响。
4. **Given** 活跃 turn 完成或失败，**When** 同一会话的新请求到达，**Then** 新 turn 可以开始；旧 turn 的终止不会释放或改动别人的并发占用。

### User Story 2 - 取消、失败和崩溃不会留下可被确认的 Action (Priority: P1)

顾客在 AI 生成「购物车草案」期间取消请求，或流在中途失败。系统不能把这个 turn 的草案继续当作可确认动作；客户端断开后的迟到事件也不能产生可确认草案。已成功完成的旧 turn 与会话历史不能被错误清理。

**Why this priority**: 草案是通往购物车写入的审批材料。若已取消/失败的 turn 的草案仍可被确认，或客户端断开后可被利用，就把 AI 失败变成了写边界漏洞。

**Independent Test**: 在草案已生成但 turn 尚未成功的窗口取消流并调用既有确认入口，断言不写购物车；成功完成同样草案后再确认，断言既有 Cart 写入只发生一次。另用真实 Redis 检查活跃槽在取消后可再次使用。

**Acceptance Scenarios**:

1. **Given** `draft_cart` 已生成草案但 turn 尚未成功结束，**When** 客户端确认该草案，**Then** 确认被拒绝且购物车没有变化。
2. **Given** turn 因客户端取消、模型/流错误、超时或空答案而未成功，**When** 之后确认它的草案，**Then** 被拒绝且不产生购物车写入；该 turn 不追加未完成的 assistant 消息。
3. **Given** 一个已成功完成的 turn 的草案，**When** 用户在其有效期内确认，**Then** 仍走原有 Cart 确认与价格/库存校验，且成功确认只产生一次 Cart 写入；重复确认保持既有幂等结果。
4. **Given** 服务在 turn 执行中断电或重启，**When** 活跃占用的租约到期，**Then** 后续同会话请求可开始；不能自动重放旧 turn、自动追加历史或恢复一个未确认的草案。

### User Story 3 - Action 只来自自己的成功 turn (Priority: P1)

本 v1 的 Action 包括客户的 `draft_cart` 草案与 admin campaign HITL 草案。用户/管理员只能确认自己在成功 turn 中产生且归属自己、仍有效的草案或 checkpoint；不能通过猜测、复用、跨用户 ID 或错误 turn 绑定确认不属于自己的草案。（Cart 按生成该草案的 owner+turn 判定，同 owner 的后续 turn 仍可确认仍有效旧草案；admin Start 则须请求 turn 与 action 的 turn 一致。）草案仍然是只读提案，真正写入仍由用户/管理员显式确认并经既有 Cart 或 promotion 入口完成。

**Why this priority**: P3-1 的 draft/confirm 边界必须把「谁、哪次 turn、什么动作」绑定起来；否则新增 turn 身份没有安全价值。

**Independent Test**: 分别用同用户成功 turn、同用户失败/取消 turn、其他用户、其他 session 和目标草案 ID 调用确认入口；断言只有“生成该草案的同 owner 且该 turn 成功”的记录可以进入 Cart 确认，其他都不产生写入，且错误不泄露别人草案的内容。同 owner 在后续 turn 确认更早成功 turn 的草案在有效期内仍是允许的。

**Acceptance Scenarios**:

1. **Given** A 的成功 turn 生成了购物车草案，**When** A 确认该草案，**Then** 可以进入现有价格/库存/草案状态校验与 Cart 写入。
2. **Given** A 的草案 ID 被 B 使用，或该草案的生成 turn 未成功/已过期/未知、没有 turn 绑定，**When** 尝试确认，**Then** 返回与不存在草案相同的 not-found，不写购物车、不泄露草案。A 在后续 turn 中确认自己先前成功 turn 的仍有效草案是允许的（Cart 确认 API 不接收当前 turn）。
3. **Given** 草案已过期、已确认或 turn 已取消/失败，**When** 用户再次确认，**Then** 按既有已确认幂等或 not-found/冲突规则处理，不得新增第二次业务写入。
4. **Given** turn 成功后再确认草案，**When** 价格或库存已变化、草案未关闭，**Then** 仍按既有 `draft_cart` 的校验与失败语义处理；admin campaign 的草稿校验、draft hash 与 promotion 写入语义也保持既有规则，不能因新协议绕过。

### User Story 4 - 既有入口与只读边界不被破坏 (Priority: P2)

旧 Chat 客户端、现有 `draft_cart` 成功路径与 admin campaign HITL 流程继续可用（新增 turn-scoped 绑定与不再重放旧 draft 的约束见前文）。新增字段是 additive；本次不增加任何 AI 可直接调用的业务写入 RPC 或工具，AI 只能读取既有只读投影，真正写入仍由人工确认后的 BFF 与业务服务负责。v1 **包含 admin Chat UI**：新增 admin-web 助手页面，经既有管理员鉴权的 admin Chat 取得 action 并接现有 Start/确认/Abort；旧 `CampaignDraftView` 的直接 Start 入口必须禁用/改为明确提示，不能绕过；人工填写的 preview/manual save 路径不受影响。

**Why this priority**: 这是安全协议，不是新业务能力；不能破坏当前顾客助手或把 AI 权限悄然放宽。

**Independent Test**: 旧客户端不用新字段仍完成原 Chat 与草案确认；admin campaign HITL 的 Start/Check/Resume/Abort 正常流程仍可用且遵守新的 turn 绑定；检查 AI 工具和只读 RPC allowlist，无新增写入入口。

**Acceptance Scenarios**:

1. **Given** 旧 Chat 客户端，**When** 它按旧请求重放且不读取新字段，**Then** 原 delta/tool/error/attribution/done 语义与既有正常流程继续成立；新增字段是 additive；但上一 turn 的 `PopRecent` 草案不再重放（本 change 的明确兼容例外）。
2. **Given** 旧 `draft_cart` 成功流程，**When** 正常生成并确认，**Then** 既有 10 分钟有效期、recent 5、价格/库存变化、未关闭草案与幂等语义继续成立。
3. **Given** 管理员在 admin Chat 的成功 turn 中得到 campaign draft，**When** 管理员对该 draft 发起 Start/Check/Resume/Abort，**Then** HITL 只能绑定该同一 admin Chat turn，既有审批状态机、管理员权限和 promotion 写路径继续成立；没有 Chat turn 的 Start 被拒。admin Chat UI 在 admin-web 可达并显示 draft action；旧直接 Start 表单被禁用/明确提示，不能绕过。
4. **Given** AI 服务依赖的只读 allowlist，**When** 检查工具与实际 RPC 客户端，**Then** 没有新增写 Order/Payment/Inventory/Cart/Catalog 的入口；AI 不直接写业务状态。

### User Story 5 - 管理员在 admin Chat UI 中生成并确认 campaign draft (Priority: P1)

管理员打开 admin-web 的 AI 助手页，在受管理员权限保护的 Chat 中描述活动；助手通过 SSE 返回回答与 campaign draft action（turn_id、action_id、payload）。管理员点击“发起审核”时，页面必须把该 turn_id+action_id 交给现有 Start，得到 checkpoint 与 exact draft，再通过既有 Check/确认/Abort 完成或取消保存。旧 `CampaignDraftView` 的 ADK 生成草案按钮不得继续绕过 turn 校验。

**Why this priority**: human Spec/ADR gate 明确要求 admin Chat UI 是本 change 的一部分；否则管理员没有可用的页面路径取得并审核 Chat-originated campaign action。

**Independent Test**: 在 admin-web 以管理员登录，打开 AI 助手页；用 fake SSE 或真实 AI 返回 campaign draft action，点击“发起审核”，断言请求带 turn_id/action_id；显示 checkpoint/draft；confirm/abort 仍调用既有 admin 路由；旧 CampaignDraftView 的 ADK Start 路径被禁用或明确提示，不再发无 turn 的 Start。已有 `frontend/e2e/playwright.config.ts` harness 必须跑真实浏览器路径（admin 登录→/admin/ai/chat→SSE draft→同 ids Start→confirm/abort）并在同一 head 连跑两次。

**Acceptance Scenarios**:

1. **Given** 管理员在 admin-web 的 AI 助手页输入消息，**When** 流返回 delta/tool/campaign draft action，**Then** 页面显示回答、tool/操作状态、turn_id/action_id 与 draft 内容；没有 action 时不显示伪造的 draft。
2. **Given** 页面显示成功的 campaign draft action，**When** 管理员点击“发起审核”，**Then** admin BFF 只以同一 turn_id/action_id 调 Start；返回 checkpoint 后展示 draft，并允许既有确认保存或 Abort。
3. **Given** Start/确认前的校验失败（例如 Check 拒绝或 save 失败）或 AI 被禁用，**When** 页面收到错误，**Then** 显示安全错误与可重试/需重新生成提示，不回退旧无 turn 的 Start，不写业务状态。**Given** 业务 save 已成功但 checkpoint close 失败，**When** BFF 返回成功且 `checkpoint_closed=false`，**Then** 页面必须显示“已保存、未关闭”并允许重试关闭，不能误报未保存或自动重写。
4. **Given** 旧 `CampaignDraftView`，**When** 管理员查看 AI HITL 入口，**Then** ADK 生成草案按钮已被禁用或提示使用 AI 助手，不能直接调用旧无绑定 Start；人工填写的 preview/manual save 路径仍不受影响。

### Edge Cases

- 同一会话的第二个请求恰好在第一个完成同时到达：只能有一个成功获得活跃槽；不能两个都调用模型。
- 客户端的 turn 身份/authorization 必须来源服务器；模型输出或工具参数不能选择 turn、user 或其他人的草案。
- 客户端断开后，模型/工具可能已产生副作用（如草案）；该 turn 不得因此被当成成功，草案也不得可确认。
- 取消一个 turn 不得删除先前成功 turn 的历史，也不得释放其他用户/会话的活跃槽。
- 服务 Redis 不可用或 turn 状态损坏：在调用模型/工具之前 fail-closed，返回不可用/冲突，不创建会话、草案或业务写入。
- 同一用户同一 session 的 turn 成功之后立刻发起新 turn，旧 turn 的草案在它的自身有效期内仍可由本人按成功 turn 规则确认。
- 一个 turn 可能包含多个普通只读工具调用；v1 只让现有的 `draft_cart` 与 admin campaign HITL 草案成为 Action。若同一 turn 出现多于一个 action-bearing 提案，按 FR-012 整个 turn 失败（不 set done、不追加答案历史），该 turn 的草案/action 均不可确认；不是 last-wins。
- 服务重启后残留的活跃槽必须自动过期释放；不得把过期槽误认为成功 turn。
- 部署前遗留的旧草案或旧 HITL checkpoint 没有 turn 绑定：升级后一律拒绝确认（fail-closed），不得为了兼容默认接受无 turn 的旧记录。
- 同一 `(user, session)` 并发时第二个请求立即失败，不能排队等待第一个 turn；用户稍后重新发送形成新 turn。
- 活跃 lease 被 TTL 回收或被新 turn 取代后，旧 handler 迟到恢复也不得追加历史、set done 或暴露可确认 Action；释放旧 lease 不得删除新 turn 的 lease。
- 取消/超时发生在 terminal commit 前：turn 失败、无历史/无 done；发生在 commit 后：commit 的结果保留，不因断线反向撤销。
- `PopRecent` 不再把上一 turn 的 draft 作为当前 turn 的 `draft`/Action 事件；没有本 turn action sink 就不发 draft 事件。
- admin-web 必须新增 AI 助手页；旧表单的 ADK Start 入口必须禁用或明确提示；这不是可以绕过 turn_id 校验的兼容理由。

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: 每个已接受并开始执行的 Chat 请求 MUST 成为一个 Turn，由服务器生成不可由客户端指定或覆盖的 opaque `turn_id`；该 Turn 的每个 AI 服务事件与其 SSE 事件（包括 BFF 本地合成的 mid-stream error）MUST 携带同一个 `turn_id`。若第一条事件前即失败返回 gRPC/HTTP 错误，则没有已可见的 turn 事件，无需伪造 turn_id。turn 身份不是授权凭证，不能替代 user/session 身份。
- **FR-002**: 系统 MUST 对 `(user_id, session_id)` 施加单活跃 Turn：已有未终止 Turn 时，新 Chat MUST 在模型/工具调用前以稳定并发错误失败，且不改变既有历史、Turn 状态或业务状态；不同 user 或不同 session MUST 互不阻塞。
- **FR-003**: Turn MUST 在成功完成、失败、取消或超时后释放活跃槽；崩溃/重启遗留的槽 MUST 在 `配置的 Chat timeout + 5 秒 grace` 内过期，不能永久阻塞同一会话。成功 terminal commit MUST 以 Redis 原子比较确认 active lease 仍为本 turn_id 后才可设置 done；若 lease 已丢失/被替代，旧 turn MUST NOT 追加会话、set done 或暴露可确认 Action。释放 MUST 使用不依赖已取消请求 ctx 的短超时调用并 compare-and-delete，失败仅由 TTL 兜底。v1 不自动恢复/重放未完成 Turn。
- **FR-004**: 成功 turn 的线性化点是 FR-003 的已获授权 terminal commit（非空答案且租约仍属本 turn 时设置 done）；commit 之后才追加既有 user+assistant history，追加失败只 warn、不回滚成功或 action。commit 前取消/超时/流错误/空答案 MUST NOT 追加不完整 assistant/history；commit 后的事件发送失败不撤销已完成成功/action。v1 不自动重放。
- **FR-005**: 现有 `draft_cart` 与 admin campaign HITL 草案 MUST 保持只读提案并成为 v1 的 Action，MUST 绑定它被生成时的 `(actor_id, turn_id, action_id)` 与 payload/hash；只有该所有者、该匹配 Turn 成功完成后，草案才可进入既有确认入口；取消、失败或过期 Turn 的草案 MUST 不可确认。Admin campaign HITL 的 turn MUST 来自管理员自己的同一 admin Chat turn：`StartCampaignDraft` 请求 MUST 只使用 `turn_id` 与 `action_id`（旧草稿字段不参与，也不能 fallback）；AI 服务 MUST 从 `ai:action:<action_id>` 读取 server-written exact payload，校验 owner/admin、action_type=`campaign_draft`、action 的 turn 等于请求 turn 且 done/admin、未过期/未 consumed，并**由服务器重算 stored payload 的 hash 与 stored `draft_hash` 比对**；然后用 stored payload 创建 checkpoint。不得要求或接受调用方填 draft_hash/campaign/rule 来“重新匹配”；也不能由 Start 自行开出无 Chat 的 HITL turn。
- **FR-006**: Cart 确认 MUST 以草案记录自身的 owner + 生成该草案的 turn（done/有效/未 unbound）判定，**不接收也不比较“当前 turn”**：同一 owner 在后续 turn 确认先前成功 turn 的仍有效草案是允许的。admin campaign 的 Start 还 MUST 比较请求 `turn_id` 与 action 记录的 turn，并校验 action_id/type/hash；错 turn/turn 未成功/错 type/错 owner/未知 ID/旧无绑定记录 MUST 按 contract 的 not-found/conflict 分类拒绝，不泄露 payload、不写业务。已确认草案 MUST 保持既有幂等语义，不得产生第二次业务写入。
- **FR-007**: 成功 turn 的草案确认 MUST 继续走现有价格/库存校验、现有购物车确认及未关闭草案处理；不得绕过或改变既有 `draft_cart` 的价格、库存、有效期（10 分钟）、recent 5、确认幂等和失败隔离语义。
- **FR-008**: 本 change MUST 不增加 AI 工具可调用的写 Order/Payment/Inventory/Cart/Catalog 入口，不新增写工具；既有 AI 读取依赖的 allowlist 必须保持只读。新 Turn/Action 状态只能由 AI 服务写，真正业务写入仍由既有 BFF/业务服务负责。
- **FR-009**: Admin campaign HITL 的 Start/Check/Resume/Abort 权限与 promotion 写路径 MUST 保持不变；Start MUST 只从同一成功 admin Chat turn 的 action 按 FR-005 的 server-stored payload/hash 校验创建 checkpoint，缺 turn/action 或 old fields 不作为 fallback。Start 后 Check/Resume MUST 用 checkpoint meta 中捕获的 action/turn/draft_hash 验证请求的既有 campaign/rule/draft hash，并保留原有 HITL 状态机/CAS/TTL/权限；Check/Resume 不再依赖会过期的 live done marker 或 action record。
- **FR-010**: 新增 schema/迁移/新业务事件 MUST 为 none；Turn/Action 状态使用现有可用状态存储并带 TTL。Redis/Turn 状态连接错误、done/action 写失败 MUST 分类为 `UNAVAILABLE` 并在模型/工具调用前 fail-closed；缺失记录（redis.Nil）才可按 contract 为 `NOT_FOUND`；不得把存储错误伪装为不存在继续写。AI 故障 MUST 不影响浏览、下单、支付和结算主链路。
- **FR-011**: 旧 Chat 客户端 MUST 保持可用：新增响应字段 additive；旧请求不传新字段仍得到与原来一致的成功/失败/事件语义。部署前没有 turn 绑定的旧 `draft_cart` 草案与 campaign HITL checkpoint MUST 全部 fail-closed、不可确认，返回既有的 not-found/冲突分类且不写业务；用户/管理员必须重新生成。旧记录如果已经完成确认，其既有 done 幂等读取可返回已确认状态，但不得触发新的业务写入。
- **FR-012**: v1 每个 turn MUST 至多有一个 action-bearing 提案；若同一 turn 发出多于一个，整个 turn MUST 失败：不设 done、不追加答案历史、不产生该 turn 可确认的 draft/action（不是 last-wins，不得确认其中任一个）。普通只读工具调用次数不受此限制。
- **FR-013**: v1 Chat MUST NOT 通过 per-user `PopRecent`/最近列表把上一 turn（或跨 session）的 draft 作为当前 turn 的 `draft`/Action 事件重放；仅当前 turn 的 action sink 产出的 Action 可被发送。这是对既有 SPEC-0007 AC-AIC-10 “sink or PopRecent” 的可见变化，Release 时旧 AC 标 historical 并由新的 AI-TA AC 承接，不得静默保留。
- **FR-014**: admin-web MUST 提供 admin Chat UI（新页面/路由/菜单，使用 admin 角色保护的 `/api/admin/v1/ai/chat`），显示回答、tool 状态、turn_id/action_id 与 campaign draft 内容，并 MUST 用同一 turn_id+action_id 调用既有 Start/确认/Abort 路由；无 action/失败时不得伪造 draft 或回退 old Start。已保存但 checkpoint close 失败时 MUST 显示“已保存、未关闭”并允许重试，不能误报未保存或自动重写。旧 `CampaignDraftView` 的 ADK Start 入口 MUST 禁用或改为明确提示；人工填写路径保持。

### Key Entities *(include if feature involves data)*

- **AI Turn**: 一次已接受的 Chat 执行。至少包含服务器签发的 turn 身份、user、session、活跃/成功/失败/取消等生命周期与过期边界；它不是业务订单或支付状态。
- **AI Action Proposal**: 本 v1 中为现有 `draft_cart` 草案或 admin campaign HITL 草案的只读提案；至少关联 `action_id`（既有草案 ID / checkpoint ID）、所属 actor、生成它的 turn、有效性和确认状态。
- **AIChatEvent**: 既有流事件；本 change 增加 turn 身份并保持原事件类型/内容语义。
- **Session history**: 既有 `(user_id, session_id)` 会话记录；成功 Turn 追加，失败/取消 Turn 不追加。

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 在所有被接受且产生事件的 Chat 流中，同一 turn 的事件 100% 携带同一个 turn 身份；在并发测试中，被拒绝的第二个同会话请求产生 0 次模型调用、0 次工具调用和 0 次会话写入。
- **SC-002**: 对所有取消、失败、超时、空答案或已过期 turn 的草案，确认尝试 100% 不产生 Cart 写入；跨用户确认 100% 不泄露草案内容。
- **SC-003**: 在取消、异常结束和重启场景下，同一会话在活跃槽/租约到期后可再次发起 Turn，不需要人工清理，且已有成功历史不丢失。
- **SC-004**: 既有 AI Chat、`draft_cart`、admin HITL 测试的所有既有断言强度保留；为新增 turn 绑定/禁用旧 direct Start 可迁移 fixture/前置，但不得放宽失败、幂等、零副作用断言。检查 AI 工具/RPC 依赖，未新增写入工具或写 RPC。
- **SC-005**: 管理员在 admin-web 的 AI 助手页可完成一次从 Chat 回答→campaign draft action→Start→确认/Abort 的可见流程；页面始终通过同 turn_id/action_id 与既有后端路由交互，旧 direct Start 按钮 100% 被禁用/明确提示，admin-web typecheck/build 通过；现有 Playwright harness 的真实 admin 浏览器路径须在实现后同一 head 连跑两次通过。

## Assumptions

- 用户和 `session_id` 的来源沿用现有 BFF 注入与会话语义；本 change 不定义新的用户身份或登录系统。
- v1 把现有 `draft_cart` 与 admin campaign HITL 都作为 Action；不新增可确认的业务动作类型。admin campaign 的 turn 必须来自同一 admin Chat turn（不设独立 HITL turn），其现有 HITL 状态机仍为 action 的权威状态。一个 turn 至多一个 action-bearing 提案；多于一个则整个 turn 失败，不是 last-wins（FR-012）。
- 单会话并发采用「拒绝第二个请求」而不是排队；客户端可以稍后发起新的 turn（Clarify 已确认）。
- 本 v1 包含 **admin Chat UI**：admin-web 新页面使用既有 admin `/api/admin/v1/ai/chat`（admin 角色保护）取得 turn/action，并必须用同一 turn_id/action_id 接 Start/确认/Abort；旧 `CampaignDraftView` 的 ADK Start 必须禁用或明确提示，不能绕过 turn 校验；人工填写 preview/manual save 仍保留。
- Turn 身份由服务器生成，v1 不提供客户端指定 ID 的幂等重放或断线续传；恢复仅指释放活跃槽并保证状态不悬挂。
- 状态使用现有 Redis（带 TTL）即可，不新增 DB schema/迁移；重启后的残留槽会在有界时间后过期。
- 旧客户端不读取新字段仍可创建新 turn；部署前没有 turn 绑定的旧草案/HITL checkpoint 一律 fail-closed，不可确认，用户/管理员需重新生成（Clarify 已确认）。
- 服务重启/滚动期间不保证中断的 Turn 能继续；只保证不会重复写或永久占用槽。

## 项目验收与契约约定

| AC | 状态 | 检查类型 | 检查引用 | 审查者/日期 |
|---|---|---|---|---|
| AI-TA-01 已接受 Chat 的每个 AI/SSE 事件（含 BFF 合成 mid-stream error）携带同服务器签发 turn 身份；首个事件前错误无可见 turn；客户端不能指定/覆盖 | 已验证 | test | `internal/services/ai/turn_integration_test.go::TestTurnIdentityAndSingleFlight`；`internal/platform/bff/aistream_test.go::TestProxyAIStreamForwardsTurnActionAndKeepsTurnIDOnSynthesizedError` | ai-turn-action-code-reviewer / 2026-12-20 |
| AI-TA-02 同一 `(user, session)` 单活跃 turn；并发冲突在模型/工具前拒绝，0 会话/业务改动 | 已验证 | test | `internal/services/ai/turn_integration_test.go::TestTurnIdentityAndSingleFlight` | ai-turn-action-code-reviewer / 2026-12-20 |
| AI-TA-03 成功/失败/取消/超时释放槽；terminal commit 以 active lease 原子 fencing，失租旧 turn 不能 append/done；崩溃残留有界过期后可再次发起，无自动恢复 | 已验证 | test | `internal/services/ai/turn_integration_test.go::TestTurnTerminalCommitFencesLostLease`；`internal/services/ai/turn_integration_test.go::TestTurnCancelReleasesAndNextTurnWorks` ；`internal/services/ai/turn_integration_test.go::TestTurnCommitKeysShareRedisClusterSlot`| ai-turn-action-code-reviewer / 2026-12-20 |
| AI-TA-04 失败/取消/超时/空答案不追加 assistant 历史；既有历史保留 | 已验证 | test | `internal/services/ai/turn_integration_test.go::TestTurnCancelReleasesAndNextTurnWorks`；`internal/services/ai/turn_integration_test.go::TestTurnCommitFailureFailsClosedWithoutHistory`；`internal/services/ai/service_test.go::TestChatSendsErrorEventWhenModelFails` | ai-turn-action-code-reviewer / 2026-12-20 |
| AI-TA-05 `draft_cart` 与 admin campaign HITL 草案绑定 owner+生成 turn；admin HITL Start 还须请求 turn 与 action turn 一致且来自同一 admin Chat；Cart 允许同 owner 后续 turn 确认先前成功草案；跨 owner、生成 turn 未成功/过期、未知/旧 unbound 不写 | 已验证 | test | `internal/services/ai/turn_action_integration_test.go::TestCartDraftRequiresSuccessfulTurnAndAllowsPriorDraftConfirmation`；`internal/services/ai/turn_action_integration_test.go::TestAdminCampaignActionStartRequiresSameTurnAndConsumesOnce`；`internal/services/ai/turn_action_integration_test.go::TestAdminCampaignOldUnboundCheckpointCanNotConfirm` ；`internal/services/ai/turn_action_integration_test.go::TestTurnMultipleRealCartActionsFailWholeTurn`；`internal/services/ai/turn_action_integration_test.go::TestTurnMultipleRealCampaignActionsFailWholeTurn`| ai-turn-action-code-reviewer / 2026-12-20 |
| AI-TA-06 成功 turn 的确认保留既有价格/库存/幂等/未关闭草案语义且只写一次 | 已验证 | test | `internal/services/ai/turn_action_integration_test.go::TestCartDraftRequiresSuccessfulTurnAndAllowsPriorDraftConfirmation`；`internal/services/gateway/cart_draft_test.go::TestConfirmCartDraftRejectsPriceAndStockChanges`；`internal/services/gateway/cart_draft_test.go::TestConfirmCartDraftReportsUnclosedComplete` | ai-turn-action-code-reviewer / 2026-12-20 |
| AI-TA-07 旧 Chat 客户端与既有成功 `draft_cart` 流程兼容（fixture 可迁移、断言不放宽）；新增字段 additive；不再重放 PopRecent 旧草案 | 已验证 | test | `internal/services/ai/service_test.go::TestChatStreamsDeltasAndPersistsTurn`；`internal/services/ai/service_test.go::TestChatDoesNotEmitPreviousTurnRecentDraft`；`internal/services/ai/turn_action_integration_test.go::TestCartDraftRequiresSuccessfulTurnAndAllowsPriorDraftConfirmation` | ai-turn-action-code-reviewer / 2026-12-20 |
| AI-TA-08 不新增 AI 写工具/写 RPC，只读 allowlist 不变；admin campaign HITL 原有审批权限与 promotion 写入语义保持（Start 新增同一 Chat turn 绑定） | 已验证 | contract | `internal/services/ai/turn_action_integration_test.go::TestAIDependenciesStayReadOnly`；`internal/services/admin/ai_hitl_test.go::TestStartCampaignDraftAdminToGRPCActualSeam` | ai-turn-action-code-reviewer / 2026-12-20 |
| AI-TA-09 Redis/Turn 状态连接/写失败→UNAVAILABLE 且在模型/工具前 fail-closed，缺失记录才 NOT_FOUND；含 fault-injection，AI 故障不影响主链路 | 已验证 | test | `internal/services/ai/turn_integration_test.go::TestTurnCommitFailureFailsClosedWithoutHistory`；`internal/services/ai/turn_integration_test.go::TestCartDraftTurnStateErrorMapsToUnavailable` ；`internal/services/ai/turn_action_integration_test.go::TestTurnAcquireFailureFailsBeforeAgent`；`internal/services/ai/turn_action_integration_test.go::TestTurnActionSaveFailureFailsClosedBeforeHistory`；`internal/services/ai/turn_action_integration_test.go::TestStartActionLoadClaimAndDoneFailuresFailClosed`| ai-turn-action-code-reviewer / 2026-12-20 |
| AI-TA-10 并发/race：同会话并发一胜一冲突、同草案并发确认至多一次 Cart 写入；同 turn >1 action-bearing proposal 时整个 turn 失败（无 done/history/action） | 已验证 | test | `internal/services/ai/turn_integration_test.go::TestTurnMultipleActionProposalsFailWholeTurn`；`internal/services/ai/turn_integration_test.go::TestTurnIdentityAndSingleFlight`；`internal/services/ai/turn_action_integration_test.go::TestAdminCampaignActionStartRequiresSameTurnAndConsumesOnce` ；`internal/services/ai/turn_action_integration_test.go::TestTurnMultipleRealCartActionsFailWholeTurn`；`internal/services/ai/turn_action_integration_test.go::TestTurnMultipleRealCampaignActionsFailWholeTurn`；`internal/services/cart/cart_integration_test.go::TestConfirmCartDraftConcurrentOnce`| ai-turn-action-code-reviewer / 2026-12-20 |
| AI-TA-11 v1 不再通过 PopRecent 跨 turn/跨 session 重放 draft；无本 turn sink 不发 draft；Release 时将 SPEC-0007 AC-AIC-10 标 historical | 已验证 | test | `internal/services/ai/service_test.go::TestChatDoesNotEmitPreviousTurnRecentDraft`；`internal/services/ai/service_test.go::TestChatDoesNotEmitDraftFromToolJSONWithoutActionSink` | ai-turn-action-code-reviewer / 2026-12-20 |
| AI-TA-12 admin Chat UI 可流式显示回答/tool/campaign draft action 与 turn/action 身份；发起审核只用同 turn_id/action_id 并接既有 Start/确认/Abort；失败无 fallback；旧 direct Start 按钮禁用，admin-web typecheck/build 及既有 Playwright E2E 同 head 两次通过 | 已验证 | test | `frontend/apps/admin-web/src/__tests__/adminAiStream.spec.ts`；`frontend/e2e/admin-ai-turn-action.spec.ts` | ai-turn-action-code-reviewer / 2026-12-20 |


## Release record — AI-TURN-ACTION-01-R1

| 项 | 值 |
|---|---|
| release_id | `AI-TURN-ACTION-01-R1` |
| approved_by | human |
| approved_at | 2026-12-20 |
| source | SPEC-0032 / ADR-0050（human 批准 Spec/ADR 2026-12-20；release 批准 2026-12-20） |
| scope | P3-1 v1 AI Turn 身份、同 user/session 单活跃 turn、取消/过期/terminal commit fencing、cart draft 与 admin campaign HITL 的 turn-scoped Action、单 action-bearing 提案整 turn 失败、PopRecent 退役、admin Chat UI 与旧 direct Start 禁用 |
| merged canonical | SPEC-0007 v1.1.0 §3.1–§3.2、§4.1、§4.2（AI-TA-01..12）、§5–§8；SPEC-0006 v1.1.0 §3.2–§3.3、§4.1 pointer、§5–§8；`specs/README.md`/ADR 索引/roadmap/open-work 同步；`AC-AIC-10` → historical，superseded_by `AI-TA-11`（SPEC-0007 §4.1） |
| AC | AI-TA-01..12 已验证，审查者 `ai-turn-action-code-reviewer`（2026-12-20）；CODE-REVIEW R1 FAIL → 修复后 R2 **PASS**（head `b20559c`，runtime `4f19ff9`）；checklist 38/38（reviewer） |
| test evidence | 真实 Redis AI turn/action suite 同 head 两次、targeted `-race`、`go test ./...`、admin/gateway/bff、`go vet`、proto-guard、governance、admin-web typecheck/vitest/build、API typecheck；UAT Playwright 4 分支同 head 两次 **4 passed**（confirm/abort/Start 失败无 fallback/close=false 重试）；真实 MySQL `TestConfirmCartDraftConcurrentOnce` PASS |
| known_limitation | `human_spot_check=not_run`；未实际触发 GitHub Actions；未做全仓 `-race`；未做真实 TTL 到期/整机崩溃/滚动部署/真实 provider 调用；UAT 的失败/close 分支以 request route 拦截注入；campaign double-action 测试的 action store 用 memory double；Start/Resume checkpoint store 未做直接故障注入；UAT 镜像 digest 未独立核对。另：**red-first 时序偏差已由 human 明确书面豁免**（`.tmp/review/AI-TURN-ACTION-01/HUMAN-WAIVER-CR01.md`），本 Release 不声称 test-first；后验 base worktree probe 与完整真实 seam 测试为替代证据 |
| rollback | 回滚需另立 human 批准 change；停用 admin Chat 新入口/恢复旧的人工 preview/save（不恢复旧 direct Start 或 PopRecent）；不回退旧无 turn 绑定确认路径、不反向补偿库存/订单/支付；turn/action/HITL Redis key 自然过期，无 DB migration |
