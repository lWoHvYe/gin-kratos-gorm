---
id: SPEC-0039
title: AI Chat 上下文会话绑定与历史隔离
status: superseded
version: 1.2.0
updated_at: 2027-01-01
owner: lead
approved_by: human
approved_at: 2026-12-31
change_id: AI-CONTEXT-SESSION-BIND-01
domain: ai
supersedes: ["SPEC-0007 AC-AIC-18", "SPEC-0007 AC-AIC-20"]
superseded_by: "ADR-0002 (mall-ai)：AI-CSB-01..06 去向；SPEC-0007 §4.1/§9"
adr: [0056]
---

# Feature Specification: AI Chat 上下文会话绑定与历史隔离

> **2027-01-01（ADR-0002 / SPEC-0040 阶段 1）**：本 SPEC 已停止，并由 mall-ai `docs/adr/0002-spec-0039-adr-0056-supersede.md` 显式 supersede；AI-CSB-01..06 去向与阶段 3 承接边界见 ADR-0002，SPEC-0007 §4.1/§9 已完成 §7a 同步；本仓仅保留历史记录/指针（`specs/README.md` 历史行）。

**Feature Branch**: `0039-ai-context-session-binding`
**Created**: 2026-12-31
**Status**: Approved 1.2.0（human 2026-12-31 初批；human 2027-01-01 确认 B1 修订：升级后所有旧会话对新版本失效、新会话全部使用版本化范围，并确认 B3 canonical merge 范围及 AC-AIC-18/20 会话兼容子句的部分 supersession；PRE-REVIEW 复审与实现尚未完成）
**Input**: 2026-12-31 human 要求选择一个明显大于 `draft_cart` 超时修复的 AI 相关需求再走一次 Spec Kit pilot。本 change 选取 [SPEC-0007](../../specs/0007-ai-chat/spec.md) §3.4 保留的服务端 follow-up：当前只有 storefront 用独立 episode/session 规避上下文复用，AI 服务本身不按 `AIChatContext` 重键 session，第三方客户端或手写请求仍可把其他上下文的历史带入当前回答。本 change 让服务端在既有可选上下文路径上强制会话历史隔离，同时保持身份、授权、只读、Turn/Action 和业务语义不变。

> **2027-01-01 v1.1.0 修订（高风险 PRE-REVIEW B1，human 确认）**：新版本对上下文、无上下文和 admin 会话全部使用新的版本化会话命名空间，升级后不再读取任何旧 base 会话；所有在途会话需要重新开始。旧键不迁移、不删除、不重写，在最后一次旧版本写入后按既有 30 分钟空闲 TTL 过期。滚动发布期间尚未升级的旧实例仍按旧行为运行；回滚旧版本只读旧 base，未过期的旧键会恢复旧行为。新版本不读取旧格式历史，但不能宣称旧键或旧实例行为已消失。

> **2027-01-01 v1.2.0 修订（高风险 PRE-REVIEW B3，human 确认）**：canonical merge 范围扩展到 SPEC-0007 §3.1/§3.3/§3.4/§4/§5/§6/§8/§9；AC-AIC-18 的旧客户端会话兼容子句与 AC-AIC-20 的“现有…会话行为不变”子句分别由 `AI-CSB-04/06` 部分承接。旧 AC 原文与其他条款保留；Release 时在 SPEC-0007 §4.1 写 history mapping，未新增 B1 之外的行为。

## Change delta

| operation | canonical reference | 变化 | 结果 |
|---|---|---|---|
| MODIFIED | [SPEC-0007](../0007-ai-chat/spec.md) §3.1/§3.3/§3.4/§5/§6/§8/§9 | 客户上下文 Chat 的模型历史按服务端验证的上下文记录分范围；无上下文与 admin 也使用新的版本化范围，升级后不读取旧 base 会话；Turn/Action、身份、只读等语义保持，旧会话失效及滚动/回滚边界同步到 canonical | pending Release |
| ADDED | [SPEC-0007](../0007-ai-chat/spec.md) §4.4 | 新增 `AI-CSB-01..06`：同上下文连续性、跨上下文隔离、校验/安全、生命周期与兼容、Turn/Action 不变、升级/回滚与并发边界 | pending Release |
| MODIFIED | [SPEC-0007](../0007-ai-chat/spec.md) §4.1 / AC-AIC-18, AC-AIC-20 | 仅对 AC-AIC-18 的旧客户端会话兼容子句与 AC-AIC-20 的“现有…会话行为不变”子句做部分 supersession，由 `AI-CSB-04/06` 承接；旧 AC 原文、上下文 UI/所有权与只读/Turn/Action/偏好条款保持；Release 时记录 AC history mapping | pending Release |
| REMOVED | [SPEC-0007](../0007-ai-chat/spec.md) §3.4/§9 | Release 合入后移除“服务端不强制第三方客户端按 context 重键 session”的 residual；真实模型 live/UAT 等无关缺口保留 | pending Release |

本 change 不新增独立 canonical；[SPEC-0007](../0007-ai-chat/spec.md) 仍是 AI Chat 的长期权威。`supersedes` 仅指向 `AC-AIC-18` 和 `AC-AIC-20` 的会话兼容子句；旧 AC 原文与其他条款保留，其余 `AC-AIC-*`/`AI-TA-*` 不被替代。Release 时在 SPEC-0007 §4.1 增加这两条部分替代的历史映射，并由 §4.4 的 `AI-CSB-04/06` 承接当前行为。改变会话分区和兼容/回滚方式的决定记录在 ADR-0056。

## User Scenarios & Testing *(mandatory)*

### User Story 1 - 同一记录的对话保持连续 (Priority: P1)

客户从订单或售后详情页带着当前记录与 AI 连续交流。第二次、第三次提问仍针对同一记录时，助手能看到这段对话中该用户此前得到的回答，因此可以追问状态、下一步或政策，而不必重复说明背景；会话仍受既有的 30 分钟有效期和 20 条历史上限约束。

**Why this priority**: 强制隔离不能以用户每次重新描述问题为代价。同一记录、同一客户会话内需要保持可用的对话连续性。

**Independent Test**: 通过真实 Chat 入口和上下文校验路径，使用记录感知的假订单/售后读取、捕获模型输入的 agent 与会话存储，先在同一 `user_id + client session_id + context` 下成功完成一轮，再发起同上下文的追问，验证历史连续、快照不落历史且成功/失败轮次的 append 规则不变。

**Acceptance Scenarios**:

1. **Given** 用户在同一 client session 中已就订单 A 成功对话一次，**When** 再以订单 A 提问，**Then** 模型输入包含该订单 A 对话范围内此前的 user/assistant 消息，不包含其他记录或无上下文对话的历史。
2. **Given** 订单 A 的对话历史已达 20 条或已超过 30 分钟有效期，**When** 用户继续提问，**Then** 仍遵守既有历史上限和过期规则，不因上下文绑定扩大保留量或延长 TTL。
3. **Given** 一次带上下文请求成功，**When** 本轮历史被保存，**Then** 保存的只有既有 user/assistant 消息，不保存服务端上下文快照。

---

### User Story 2 - 切换或移除上下文不会串用历史 (Priority: P1)

同一客户在同一 client session 中查看订单 A 后切换到订单 B，或移除上下文回到通用助手，再回到订单 A。不同上下文不能把彼此的对话历史送给模型；回到订单 A 时只恢复订单 A 自己仍在有效期内的对话。订单与售后即使公开单号恰好相同，也是两个不同上下文。

**Why this priority**: 这是本 change 的核心安全/正确性结果。当前客户端可以自行复用 session，服务端必须保证不同页面记录的既有历史不会互相成为模型事实来源。

**Independent Test**: 在同一 `user_id + client session_id` 下按 A→B→无上下文→A 顺序调用真实 Chat 入口，使用按范围隔离的内存会话存储和捕获模型输入/写入范围的 agent，断言每次读取与追加只落在当前上下文自己的范围；再覆盖 `order` 与 `after_sale` 使用相同 ref 的情况。

**Acceptance Scenarios**:

1. **Given** 用户与订单 A 已有一段对话，**When** 同一 client session 改为订单 B 提问，**Then** 订单 B 的模型输入不包含订单 A 的历史，订单 B 的新回答也不追加到订单 A 或通用历史。
2. **Given** 同一 client session 中存在订单 A、订单 B 与无上下文的独立历史，**When** 用户切回订单 A，**Then** 只读取订单 A 自己未过期的历史，不读取订单 B 或通用历史。
3. **Given** 同一公开单号同时被表示为 `order` 和 `after_sale`，**When** 用户以其中一个上下文对话后切换到另一个，**Then** 两者历史互不读取、互不追加。
4. **Given** 用户移除上下文发起通用 Chat，**When** 该请求执行，**Then** 使用版本化命名空间中的无上下文范围，不读取此前任何记录上下文的历史，也不把通用历史追加到上下文范围。

---

### User Story 3 - 失败关闭、兼容性与可控升级 (Priority: P2)

非法、非本人、不存在或暂时无法读取的上下文仍在模型和会话之前失败；无权或伪造的请求不能借会话绑定读取其他客户的数据。未携带上下文的旧客户端、admin Chat 与现有 Turn/Action 流程保持请求/语义兼容，但升级后所有路径都从新的空会话范围开始。部署或回滚不会执行数据迁移，也不会让新版本读取旧 base 历史；滚动发布与回滚的旧实例边界必须明确披露。

**Why this priority**: 只有绑定本身安全、兼容且可回滚，才可以把服务端隔离作为可发布契约。此故事保护已有客户端和会话生命周期，不改变权限或业务写入边界。

**Independent Test**: 服务层负例验证非法/不存在/非本人/依赖失败的上下文在会话读写和模型调用前失败且不泄露存在性；不带上下文与 admin 请求保持既有请求语义但在新版本从新的空范围开始；真实 Redis 或受控会话存储验证新版本对所有路径都不读取旧 base 历史、新的无上下文范围自身连续、旧上下文键不被读取；构造等于内部范围标签或超长的 client session 值不能跨范围访问。

**Acceptance Scenarios**:

1. **Given** 请求携带格式非法、不存在、属于其他用户或读取依赖失败的上下文，**When** 进入 Chat，**Then** 返回既有错误分类，不读取/追加会话历史、不调用模型、不回显 ref、不泄露记录存在性。
2. **Given** 旧客户端不带 `AIChatContext`，或 admin 请求携带了 context，**When** 发起 Chat，**Then** 保持既有请求语义并从新的版本化空范围开始，不读取客户订单/售后记录，也不产生上下文范围。
3. **Given** 两个不同用户使用相同 `session_id` 和相同的上下文引用，**When** 分别对话，**Then** 他们的历史始终按用户隔离，不能相互读取或追加。
4. **Given** 客户端把 `session_id` 构造成看似内部上下文范围的字符串，**When** 发起带或不带上下文的 Chat，**Then** 不能进入另一上下文范围；同一合法上下文与 client session 仍保持稳定绑定。
5. **Given** 服务已升级且旧 base 中存在升级前的上下文或普通历史，**When** 发起带上下文、无上下文或 admin Chat，**Then** 新版本不读取、不迁移、不删除旧键；所有新会话在版本化新范围中从头开始，旧键在最后一次旧版本写入后按既有空闲 TTL 过期。滚动发布中尚未升级的旧实例仍按旧行为运行，不宣称新旧实例混合窗口已完全隔离。

## Clarifications

本 change 不新增澄清门；采用以下已写入 Assumptions 的默认边界：服务端按“用户 + 客户端 session_id + 已校验上下文 kind/ref”形成模型历史范围；同一范围恢复自身未过期历史；Turn/Action 等仍使用既有客户端 session 语义。human 2026-12-31 批准初始边界并选择高风险流程；2027-01-01 确认高风险 PRE-REVIEW B1 修订：升级后所有会话（含无上下文/admin）使用新版本化范围，新版本不读取任何旧 base 会话，旧会话不迁移也不删除。实现前还需 PRE-REVIEW 复审。

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: 对非 admin 且携带合法 `AIChatContext` 的客户 Chat，服务端 MUST 将模型会话历史绑定到“认证用户 + 客户端 `session_id` + 经服务端校验的 `kind/ref`”这一范围；该范围只决定历史读取与追加，不改变接口字段、用户身份或授权判断。
- **FR-002**: 同一用户、同一 client session 与同一上下文记录再次对话时，MUST 恢复该范围自身未过期的历史，并继续遵守既有的 30 分钟 TTL 与最多 20 条消息；上下文快照 MUST NOT 写入历史。
- **FR-003**: 不同上下文（不同 `kind` 或不同规范 ref）之间、上下文与无上下文之间 MUST NOT 读取、注入或追加彼此的历史；切换到其他上下文或移除上下文时 MUST NOT 把原上下文的模型历史带入新请求；切回原上下文时 MUST 只恢复原上下文自身未过期的历史。
- **FR-004**: 只有经既有形状与用户归属校验成功的上下文才能参与历史范围；对非法、不存在、非本人或依赖失败的上下文，本次 Chat MUST 在会话读取/追加与模型调用前按既有错误分类失败关闭，不泄露记录存在性或原始 ref，也不产生历史变更。上下文 MUST NOT 成为身份或授权来源。
- **FR-005**: 历史范围 MUST 在服务端进行无歧义隔离，不同用户、不同 kind/ref、上下文与无上下文彼此不碰撞；客户端提供的 session id 即使模拟内部标签或使用最大允许长度，也 MUST NOT 访问另一范围。有效范围对同一正常输入 MUST 稳定。
- **FR-006**: 既有 Turn/Action、draft 确认、偏好加载/attribution、限流/预算/熔断、SSE 事件、工具 allowlist 与只读边界 MUST 保持既有语义。同一 `(user, client session)` 的 active turn 约束不变；上下文不限制或扩大业务动作确认权限，也不新增 Cart/Order/AfterSale/Promotion 写入。
- **FR-007**: 会话生命周期 MUST 保持：只保存既有成功 turn 的 user/assistant 消息；失败、取消、超时或空答案不追加；append 失败不改变已经交付的答案；30 分钟 TTL、最多 20 条与 append 失败仅 warn 的行为不变。
- **FR-008**: 不带上下文的客户 Chat、admin Chat 和旧客户端请求 MUST 继续可用，并保持既有消息校验、错误分类、admin 上下文忽略/agent 选择、会话 TTL/最多 20 条、Turn/Action 与业务语义；但升级后它们同样从新的版本化空范围开始，不继承升级前 base 历史。不得修改 proto、BFF/前端请求字段、工具集合或业务 RPC。
- **FR-009**: 升级后新版本 MUST NOT 读取或写入任何旧 base 会话历史；所有新会话（上下文、无上下文、admin） MUST 使用新的版本化命名空间。旧 base 键不迁移、不删除、不重写，在最后一次旧版本写入后按既有 30 分钟空闲 TTL 过期；升级前所有在途会话都需重新开始。回滚版本只读取旧 base，不读取新命名空间；新范围按 TTL 自然过期。若回滚时旧 base 键尚未过期，旧版本会恢复旧行为，这是必须披露的回滚边界。滚动发布期间尚未升级的旧实例仍按旧代码运行；所有实例升级后新版本才完全不再读取旧会话。本 change 不新增 schema 或数据迁移，旧键不形成长期记忆。
- **FR-010**: 并发与异常路径 MUST 不产生跨用户或跨上下文的历史读写；同一用户对同一上下文范围的请求仍服从既有 active-turn 冲突语义，冲突或失败的请求不得追加历史。服务端不得因绑定而扩大历史窗口、绕过预算/限流或改变错误分类。

### Key Entities

- **Conversation history scope**：服务端内部用于模型历史读取/追加的分区，由认证用户、客户端 client session 标识与可选的已验证上下文记录身份组成；不是新的授权对象，也不暴露给客户端。
- **Verified record context**：既有可选 `AIChatContext` 经形状与归属校验后的 `kind/ref`，决定本次请求的只读记录快照与历史范围；快照仍只属于当前请求。
- **Session history**：既有每用户/会话的 user/assistant 消息窗口，30 分钟 TTL、最多 20 条；不包含上下文快照，也没有长期用户画像。
- **Turn / Action**：既有 Chat turn、Draft、HITL 与确认记录；本次只沿用其身份/所有权/幂等语义，不改变生成或确认规则。

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 在所有受控的上下文切换场景（A→B、上下文→无上下文、order→after_sale、同 ref 不同类型、A→B→A）中，100% 的模型输入与历史追加只使用当前请求自己的范围，跨范围历史暴露为 0。
- **SC-002**: 同一上下文范围的连续追问在未过期且未超出上限时 100% 能读取该范围自身的历史；保留窗口仍为最多 20 条、TTL 仍为 30 分钟，保存内容中上下文快照为 0。
- **SC-003**: 对非法、不存在、非本人及依赖失败上下文的受控请求，100% 在模型与会话读写前失败关闭；会话读写数为 0、模型调用数为 0、存在性/ref 泄露为 0，错误分类保持既有语义。
- **SC-004**: 无上下文客户 Chat、admin Chat 和旧客户端回归全部保持请求语义；升级后新版本对旧 base（无论其中是否含上下文历史）的读取为 0，所有新会话使用版本化范围并从头开始；proto、BFF/前端字段、工具/RPC、业务状态和 schema 变更数为 0。
- **SC-005**: 受控并发/race 验证中跨用户和跨范围历史读写为 0；同一 client session 的 active-turn 冲突语义保持，冲突或失败请求的历史追加为 0。
- **SC-006**: 升级与回滚演练不执行数据迁移或旧键改写；升级后所有新版本路径对旧 base 读取为 0，旧键只在最后一次旧写入后的空闲 TTL 内存在；回滚旧版本不读取新命名空间，新范围在 TTL 内自然过期；滚动发布中的旧实例行为必须单独披露，不能被当作新版本隔离证据。

## Assumptions

- 客户端 `session_id` 仍是会话分组输入；服务端产生的上下文历史范围是内部概念，不新增返回字段。客户端若希望同一记录另起全新对话，应使用新的 `session_id`；同一 `session_id` 与同一记录会恢复该范围尚未过期的历史。
- 升级前可能已有由旧版写入的上下文或普通历史，它们共用旧 base 范围且没有可可靠拆分的标签。本 change 不迁移、不删除、不重写旧键；新版本对上下文、无上下文和 admin 都不读取旧 base，因此所有在途会话升级后都重新开始。旧键在最后一次旧版本写入后按既有 30 分钟空闲 TTL 过期，持续有旧实例/旧版本写入时 TTL 会继续刷新；若需要立即清除，应由 human/运维另行决定清理既有 AI session 数据，不属于自动迁移。
- 滚动发布期间尚未升级的旧实例仍按旧代码运行，可能继续读取旧 base 并产生旧行为；新版本本身不读取旧 base，但在所有实例升级前不能宣称混合版本窗口已完全隔离。回滚到旧版本也会只读旧 base；若旧键仍在 TTL 内，旧行为（包括旧混合历史）会恢复。这是部署/回滚边界，不能由新版本代码消除。
- 上下文仍不是授权；客户仍可通过既有只读工具询问自己拥有的其他记录。此变更只消除不同页面上下文之间的模型历史串用，不承诺“模型永不提及用户本人其他合法记录”。
- Turn/Action 的 `turn_id/action_id`、draft 确认、偏好 attribution、feedback 与既有日志字段保持现有 client session 语义；它们不是新的上下文历史范围，因而不改变权限、幂等或 SSE 合同。
- 本次不改变真实模型、检索、提示词行为或 AI 质量评测；上下文会话的隔离是确定性的服务端行为，不需要以真实模型 live 结果证明历史分区。真实模型 live/UAT 的既有缺口仍由 SPEC-0007 记录，不被本 change 关闭。
- 因会话范围从既有按用户/客户端 session 扩展并版本化为上下文分区，本 change 需要新的 ADR 记录决策、兼容和回滚；不把上下文变成长期记忆或新的业务状态。
- 本 change 不新增工具、RPC、proto 字段、前端交互、数据结构或迁移；storefront 已按 episode 隔离会话，本 change 主要补齐第三方/直接客户端路径的服务端保证。

## 项目验收与契约约定

| AC | 验收标准 |
|---|---|
| AI-CSB-01 | 同一用户、同一 client session 与同一已校验上下文（kind+ref）的连续客户对话保留该范围自身的 user/assistant 历史，仍受 30 分钟 TTL 与 20 条上限约束；上下文快照不写入历史；首次进入该上下文时不继承同 client session 的无上下文历史 |
| AI-CSB-02 | 同一用户/client session 在不同 kind/ref、不同上下文之间、上下文与无上下文之间切换时，不读取、注入或追加彼此历史；切回原上下文只能恢复其自身未过期历史；不同用户永不共享历史 |
| AI-CSB-03 | 只有经既有形状与归属校验成功的上下文才形成绑定；非法、不存在、非本人或依赖失败在模型和会话读写前按既有错误分类失败关闭，不回显 ref、不泄露存在性；客户端构造的 session id 不能冒充内部范围或跨范围访问历史；上下文仍不是授权 |
| AI-CSB-04 | 不带上下文、admin 和旧客户端请求语义保持；升级后所有路径使用新的版本化范围并从头开始，不读取旧 base；成功/失败/取消/空答案/append 失败的既有历史与答案语义、30 分钟 TTL、最多 20 条保持不变；不新增/修改 proto、BFF/前端字段、工具、RPC、业务状态或 schema |
| AI-CSB-05 | Turn/Action、draft 确认、SSE、偏好 attribution、预算/限流/熔断和工具 allowlist 保持既有所有权/幂等/只读语义；同一 client session 仍至多一个 active turn；上下文不授权业务动作，不产生任何业务写入 |
| AI-CSB-06 | 升级不迁移或删除旧 base；新版本对所有路径（上下文、无上下文、admin）的旧 base 读取为0，旧键不重写并在最后一次旧写入后的空闲 TTL 内过期；回滚旧版本只读旧 base、不读新范围；滚动旧实例仍在运行，未全部升级前不得宣称混合窗口已完全隔离；回滚旧键恢复风险明确披露；无数据迁移；受控并发/race 下无跨用户或跨范围历史读写 |
