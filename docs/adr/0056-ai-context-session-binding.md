# ADR-0056: AI Chat 上下文会话绑定与历史隔离

| 项 | 值 |
|---|---|
| Status | **ACCEPTED 2026-12-31（human 批准 SPEC-0039+ADR-0056，并选择按高风险流程执行；PRE-REVIEW、实现与 Release 尚未完成）** |
| Change ID | `AI-CONTEXT-SESSION-BIND-01` |
| Tier | 高风险（human 2026-12-31 明确选择；安全/隐私敏感的会话分区，不改变资金、库存、权限/审批、跨服务状态机或迁移） |
| Date | 2026-12-31 |
| Deciders | human（最终批准）；lead（作者） |
| Related Spec | [SPEC-0039](../../specs/0039-ai-context-session-binding/spec.md) |
| Related | [SPEC-0007](../../specs/0007-ai-chat/spec.md)、[SPEC-0035](../../specs/0035-order-context-assistant/spec.md)、[ADR-0001](0001-internal-trust.md)、[ADR-0020](0020-ai-chat-orchestration.md) |
| Integration owner | ai |

## 背景

AI 客户 Chat 已支持可选 `AIChatContext {kind, ref}`。服务端会以当前认证用户读取并校验记录，生成本次请求专用的安全快照；快照不写入 session 历史。Turn/Action、draft 确认、限流/预算、熔断和 SSE 已按既有合同运行。

当前缺口只在会话历史分区：`session_id` 由客户端提供，服务端只用用户与 `session_id` 读取/追加历史。storefront 通过为每个 context episode 分配独立 session 规避复用，但第三方客户端或手写请求可以在同一 `session_id` 下切换订单/售后上下文并复用旧历史。SPEC-0007 §3.4 与 SPEC-0035 Release record 已把“服务端不强制按 context 重键 session”保留为 follow-up。仅在模型输入前追加最新快照不能消除旧上下文的 assistant/user 消息对当前回答的影响，尤其当用户要求继续追问、比较或总结时。

本次选择是让服务端在模型历史层强制分区，而不是继续依赖客户端自觉；同时不把上下文提升为身份、授权或业务作用域。

## Clarify decisions

以下为本 ADR 的拟定边界；human 与 SPEC-0039 一并批准前不视为已批准。没有另建澄清门或二次文本确认。

| question | decision | owner | status | approved_by | date |
|---|---|---|---|---|---|
| 同记录、同 client session 再次对话是否延续历史 | 延续该上下文范围自身未过期历史；要全新 episode 由客户端使用新 session_id | author | closed | human | 2026-12-31 |
| 上下文历史与无上下文历史是否互通 | 不互通；首次带上下文不继承通用历史，移除上下文也不继承上下文历史 | author | closed | human | 2026-12-31 |
| 上下文切换是否改变 Turn/Action/draft/配额语义 | 不改变；仍使用既有 client session、owner、turn/action 与幂等规则 | author | closed | human | 2026-12-31 |
| 旧上下文 session 是否迁移 | 不迁移、不启发式重建；新上下文范围不读取旧范围，旧数据按既有 30 分钟 TTL 过期 | author | closed | human | 2026-12-31 |
| 是否新增 proto/会话 API | 不新增；客户端 `session_id` 与请求/响应字段不变 | author | closed | human | 2026-12-31 |

## 决策

1. **模型历史范围由服务端派生。** 对非 admin 且携带经校验 `AIChatContext` 的客户 Chat，模型历史读取/追加范围 MUST 由以下全部维度确定：认证用户、客户端 `session_id`、经形状和归属校验的上下文 `kind` 与规范化 `ref`。客户端无法直接指定内部范围标签；范围只决定 session history，不是授权、身份或业务作用域。
2. **同一范围连续，不同范围隔离。** 同用户、同 client session、同上下文回到该范围时读取其自身未过期历史；任何 kind/ref 变化或无上下文切换都必须使用独立历史，不得把别的范围的消息送入模型或追加到别的范围。`order` 与 `after_sale` 即使 ref 字符串相同也必须不同。
3. **服务端无歧义、无碰撞地实现分区。** 历史范围 MUST 通过服务端、带域分离的派生方式与既有用户隔离组合，不能仅靠把客户端输入与内部标签做裸拼接；构造的 session_id、最大长度或其他范围标签不得访问另一范围。同一合法输入 MUST 派生同一范围。
4. **只改变历史，不改变授权或协议。** 上下文快照仍仅用于当前请求，不进入历史；Turn/Action、draft 确认、偏好 attribution、feedback、预算/限流/熔断、SSE 事件、工具 allowlist、错误分类及业务写入边界 MUST 保持现有语义。上下文不限制也不扩大业务动作，客户仍可用既有只读工具访问自己的其他合法记录。
5. **失败关闭在历史读取/模型之前。** 非法、不存在、非本人或依赖失败的上下文继续在 session load/append 与模型前失败；错误不回显 ref、不泄露存在性。现有 turn lease 的 `(user, client session)` 活跃约束不变，冲突或失败请求不得读写历史或调用模型。admin context 继续被忽略。
6. **不迁移旧历史，不新增长期状态。** 本次不重写既有会话数据，不将旧上下文 session 启发式拆分到新范围。升级前无上下文会话仍按原范围读取；升级前混在旧范围中的上下文历史不被新的上下文范围读取，最多按既有 30 分钟 TTL 过期。若运营要求立即清除旧历史，须另行决定清理既有 AI session 数据，本 change 不自动执行。回滚后旧版本不读取新上下文范围，新范围在既有 TTL 内自然过期。
7. **有界且可回滚。** TTL 30 分钟、最多 20 条历史、仅成功 turn 追加 user/assistant、append 失败不改变已交付答案等既有生命周期保持。不新增表、列、迁移、工具、RPC、proto 字段、BFF/前端字段或业务事件，也不形成长期用户记忆。

## 状态所有权与状态机

| 状态/字段 | 唯一写入方 | 允许迁移 | 终态 |
|---|---|---|---|
| 上下文模型历史范围 | ai 服务（由认证用户、client session、已验证上下文派生） | 决定本次请求读写哪个既有会话窗口；不持久化为独立状态机 | 随每次 Chat 请求产生 |
| 会话历史 | ai 服务（既有成功 turn 的 append） | 同范围追加；30 分钟 TTL、最多 20 条 | 自然过期，无长期归档 |
| 已验证上下文中 ref/快照 | ai 服务本次请求 | 请求结束丢弃，不写 session/业务状态 | 不持久化 |
| Turn / Action / draft / HITL | 既有 ai + 业务 owner | 既有状态机与幂等语义不变 | 既有终态 |
| 业务事实（Cart/Order/AfterSale/Promotion） | 既有业务服务 | 本 change 不写不改 | 既有事实 |

上下文范围不是并发锁、授权令牌或业务幂等键；它不写库，也不在 Redis 中形成新的长期状态类型。旧 session 数据属于现有会话存储，只在升级/回滚时按 TTL 自然退出。

## 5 个崩溃窗口

| 窗口 | 预期行为 | 恢复所有者 | 幂等/唯一约束 | 证据 |
|---|---|---|---|---|
| 本地提交后崩溃 | 若在成功 turn 提交后、session append 前崩溃，可能缺少本轮历史；不改变已交付答案，也不写错范围。下一次同范围请求读取已有历史 | 既有 turn lease/TTL 与会话读取方 | 范围由本次请求确定性派生；历史窗口仍是既有列表 | 计划中的会话/服务测试 |
| RPC 成功后崩溃 | 本 change 不新增/改变外部业务 RPC；会话 append 沿用既有成功后 best-effort 语义。服务恢复后不会把本范围历史写入另一范围 | 既有 ai 服务 | 同一范围键稳定，失败不回滚已交付答案 | 计划中的服务与 Redis 测试 |
| 重复/乱序/延迟 | 相同用户/session/context 请求可靠地映射到同一范围；不同范围请求不共享历史。迟到 turn 的历史/action 写入仍受既有 terminal-commit fencing 约束 | 既有 ai turn/action owner | turn fencing 不变；不新增重试 | 计划中的隔离/并发测试 |
| 取消/确认竞态 | 取消/超时仍不追加历史；上下文无效/依赖失败在任何 session load/append/model 前退出。上下文切换不参与 draft 授权，旧 draft 仍按既有 owner/turn 规则确认 | 既有 ai + 业务确认 owner | 既有幂等与 owner 校验不变 | 计划中的服务测试与既有 turn 测试回归 |
| 外部重放缺失 | 无新增外部事件、consumer 或持久队列；不存在需要重放的历史消息来源 | 无 | 不适用 | 本 change 无新消息/事件 |

## 备选与否决

- **继续只依赖 storefront episode/session 隔离**：否决。它只覆盖已改造的 UI，第三方或直接客户端仍可在同一 session 复用上下文，正是本 follow-up 的缺口。
- **在同一旧 session key 上按 context 清空或切换**：否决。A→B→A 会破坏 A 自身历史，且多个上下文并发时对同一 key 的覆盖/清理无法提供稳定分区；“下次换上下文时清空”也会保留竞态窗口。
- **把旧会话历史迁移或合并进新范围**：否决。既有消息没有可靠上下文标签，无法安全拆分；启发式迁移可能把混合历史永久带入新范围。
- **新增客户端 conversation_id/context_key 协议字段**：否决。无需改变客户端契约，服务端已有足够的认证与上下文信息；新增字段会增加兼容和伪造面。
- **把上下文也纳入 turn/action 授权或锁**：否决。上下文不是授权；改变 draft 确认或 Turn/Action 所有权会越出本 change，并破坏既有“同 owner 可在后续 turn 确认成功草案”等语义。
- **全量删除所有既有 session 以消除升级残留**：不作为自动行为。它会无差别清空无上下文会话，超出隔离缺口；如 human/运维要求立即清除旧混合历史，应单独决定并记录操作。
- **用新的长期记忆/偏好存储解决**：否决。本 change 只隔离短期会话历史，不建立长期档案。

## 反模式自省

- 没有把上下文写进身份/权限字段：上下文继续只影响只读快照和会话历史分区，不会授权其他记录或业务动作。
- 没有把范围实现成客户端可控标签：服务端派生并使用域分离，避免 session_id 拼接碰撞。
- 没有把历史范围与 Turn/Action/draft 幂等键混为一谈：两套语义保持分离，防止扩大变更面。
- 没有留下永久切换 flag 或半成品协议：服务端隔离一旦启用即一致生效；无配置开关。
- 没有把旧数据当作可无成本迁移：明确无迁移、旧范围按 TTL 过期，回滚也按 TTL 自然收敛。
- 没有用“删除全部 session 数据”掩盖边界；立即清理是可选的运维决策，不是默认实现。

## 假设与不确定性

- 客户端 `session_id` 仍可能由用户/第三方客户端任意生成；服务端只把它当作分组输入，不信任它代表真实页面实体。内部范围不是客户端可寻址对象。
- 升级前已存在的上下文历史没有可辨认标签，无法在没有额外元数据的情况下可靠迁移。旧范围最多保留既有 30 分钟；本 change 不会自动删除它，也不会让新的上下文范围读取它。
- 同一 client session 的 active-turn 锁保持现状，因此同一用户在同一 client session 下切换上下文时可能得到既有 `ABORTED` 冲突，而不是并行对话。此行为是既有单 writer 保护，不是跨上下文共享历史。
- 本 change 不依赖真实模型/provider 行为；会话隔离是确定性的服务端行为。真实模型 live、真实 UAT 等 SPEC-0007 既有缺口不被本 ADR/change 关闭。
- 安全边界是“不会把不同上下文范围的历史送给模型/追加到另一范围”，不是“模型不会提到用户自己的其他合法记录”。用户仍可通过只读工具查询自己有权访问的数据。
- 不新增 Redis 持久化类型、字段或 DB schema；计划只扩展既有 session 的派生范围与读取/写入路径。

## 兼容/回滚

- **兼容**：客户端 `session_id`、`AIChatContext`、proto、BFF/前端字段、SSE、Turn/Action、draft 确认、偏好/feedback 和业务 RPC 语义保持。带上下文的请求在升级后由服务端分区，storefront 已使用的 episode/session 方式继续有效（可能形成更强的客户端隔离）。无上下文客户 Chat 与 admin Chat 仍按原范围运行。
- **升级**：旧无上下文会话仍在原范围可读；新的上下文范围不读取旧范围。升级前混在旧范围中的上下文历史不迁移，只按既有 30 分钟 TTL 自然退出；因此可能有短暂的升级残留，且带有旧上下文的在途对话不会延续到新的上下文范围，需要重新提问。若要求立即清除，须由 human/运维另行决定清理既有 AI session 数据。
- **回滚**：回退代码后旧版本只读取原范围；新上下文范围成为不可达数据并在 TTL 内自然过期。无数据迁移、无 schema 回滚；不需停机清理。回滚后同样继续既有 TTL 行为。
- **无新增长期状态**：不新增偏好/画像/业务数据；旧 session 数据仍遵守原 TTL。

## 验证

- SPEC-0039 的 `AI-CSB-01..06` 定义可判定的行为；由 Tasks/Review 安排真实 Chat 入口、上下文校验、会话存储/Redis 分区、负例、兼容、升级/回滚及并发/race 验证。
- 必要的源码 oracle 包括：同范围回到自身历史；A→B→A、上下文→无上下文、order/after_sale 同 ref 无串用；非法/非本人/不存在/失败上下文零会话读写和零模型调用；admin/无上下文旧行为；同 client session 的 turn 冲突；构造 session_id 不碰撞；旧无上下文会话仍可读；新范围 TTL/回滚不可达。
- 本 ADR 不把 helper 测试或 Docs CI 当作行为证明；真实模型 live 不用于证明确定性的 session 分区，其既有质量缺口仍按 SPEC-0007 记录。
- human 2026-12-31 明确选择按高风险流程执行。实施前必须取得独立 PRE-REVIEW PASS，实施后完成独立 CODE-REVIEW；真实会话存储 seam 在同一 head 连续两次通过，并补负例、并发/race。若真实 Redis 不可用，必须停下并取得 human 书面 waiver，不能用 fake/跳过冒充。最终 Release 仍由 human 决定；若实现发现需要新协议、迁移或权限语义变化，必须回退 scope 并重新评审。

## 后果

- 优点：服务端统一保证上下文历史隔离，不再依赖特定前端；同范围连续对话仍可用，上下文快照不进入历史。
- 代价：升级时带上下文的历史不迁移，最多 30 分钟内旧混合历史仍可能按旧范围被读取；如果要求零残留需人工清理。会话 TTL 和既有存储语义保持一致。
- 运维观察：不新增长期队列或业务状态；debug/日志不记录上下文 ref 或内部范围标签。现有 session_id 日志与 metrics 保持，避免引入新的隐私面。
- 取代关系：补充 ADR-0020 的会话语义，并关闭 SPEC-0035 保留的服务端 session-reuse residual；不取代 ADR-0020 其他决定，也不关闭其真实模型 live 缺口。
