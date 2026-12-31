# Implementation Plan: AI Chat 上下文会话绑定与历史隔离

**Branch**: `0039-ai-context-session-binding` | **Date**: 2027-01-01 | **Spec**: [spec.md](./spec.md)
**ADR**: [ADR-0056](../../docs/adr/0056-ai-context-session-binding.md)（ACCEPTED 2026-12-31，v1.1.0 B1 修订 2027-01-01；human 批准并选择高风险流程）
**Risk**: 高风险（human 2026-12-31 明确选择；安全/隐私敏感的会话分区，不改变资金、库存、权限/审批、跨服务状态机、迁移或业务写入）。按 [high-risk-review.md](../../docs/guides/high-risk-review.md) 执行：实现前独立 PRE-REVIEW，实现后独立 CODE-REVIEW，核心 seam 红先行，负例/并发/race，以及真实 Redis 会话存储 seam 在同一 head 连续两次通过。

## Summary

在 AI Chat 的模型历史层引入服务端派生的会话范围：非 admin 客户 Chat 携带经校验的上下文时，范围由“认证用户 + 客户端 `session_id` + 已校验的 `kind/ref`”组成；无上下文和 admin 使用同一版本化命名空间下的空上下文范围。本期所有会话（含无上下文/admin）改用新的版本化键，新版本不再读取任何旧 base 会话；所有在途旧会话升级后重新开始。上下文范围只决定 `sessions.Load/Append`，延续同一记录对话并隔离不同记录的历史，不改变上下文快照生成、身份校验、Turn/Action、draft 确认、偏好、预算/限流/熔断、SSE 或业务写入。旧键不迁移、不删除、不重写，按最后一次旧版本写入后的 30 分钟空闲 TTL 退出。

## Technical Context

**Language/Version**: Go 1.27.0（仓库 `go.mod`）

**Primary Dependencies**: `internal/services/ai/service.go` 的 Chat 生命周期、`chat_context.go` 的上下文形状/归属校验与安全快照、`session.go` 的 Redis/内存 session Store；Eino agent、现有 gRPC 订单/售后读客户端、既有 turn/action store。无新增依赖。

**Storage**: 仅使用既有 Redis session list（30 分钟 TTL、最多 20 条）。上下文、无上下文与 admin 都使用新的版本化服务端内部键命名空间；生产代码不读取/写入 legacy `ai:sess:<uid>:<hash>`。不迁移或删除旧键，不新增数据模型、表/列、schema、迁移、长期记忆或用户画像。上下文 ref 和快照不落库/不写历史。

**Testing**: `internal/services/ai` 的 Go tests：范围键派生与碰撞/域分离、Chat 入口下同上下文连续性、A→B→A/无上下文/order-vs-after_sale 隔离、非法/非本人/不存在/依赖失败的零 session 读写和零模型调用、admin/旧客户端请求语义与新的空起点、旧 base 任何路径都不可读、同 client session 的 turn 冲突语义；配合内存 scope-aware session、捕获模型输入的 agent。真实 Redis 的 Load/Append/TTL/20 条、legacy base 隔离与回滚可达性测试使用本机真实 Redis（`TEST_REDIS_ADDR=127.0.0.1:6380`）；不可用时停下并取得 human 书面 waiver，不能以 NOT RUN 作为交接通过。

**Target Platform**: Linux Go 服务（AI 服务）；无 BFF/前端/proto 改动。

**Project Type**: Web service（Go 内部 AI 服务 + gRPC/SSE Chat）。

**Performance Goals**: 每次 Chat 只做本地确定性范围派生和一次哈希；不新增 RPC、上下文读取、Redis 操作或配置。既有上下文读取 5 秒预算、Chat 流预算、turn lease 和 30 分钟 TTL 不变。

**Constraints**: 历史范围不是授权、身份或业务幂等键；上下文仍只读；AI 失败不影响浏览/下单/支付；不修改生成物、schema、proto、工具 allowlist、BFF 或 storefront。

**Scale/Scope**: AI Chat 的模型历史分区与版本化 session 命名空间：上下文、无上下文与 admin 全部改用新键，旧 base 会话对新版本不可读并全部不续；上下文、无上下文与 admin 的请求校验/错误语义、Turn/Action、draft、HITL、偏好和业务服务行为保持。

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- **I 行为契约**：SPEC-0039 只定义连续性、隔离、错误、兼容和回滚行为；范围派生与键编码属于本 plan/ADR-0056。PASS。
- **II 人类决定与审查**：human 2026-12-31 批准 SPEC-0039+ADR-0056+高风险流程。实现前必须由独立上下文完成 PRE-REVIEW 并 PASS，实施后完成独立 CODE-REVIEW；作者不自行豁免，不越过 human Release。PASS（带高风险双审查门）。
- **III 工程不变量**：C4 要求身份只来自服务端、AI 只读、失败不影响主链路；本次只改历史范围，不增加写入、授权或工具，不改变失败隔离。C1 既有 turn fencing/append 语义不变，无跨服务写。PASS。
- **IV 验证与流程**：行为测试必须经真实 Chat 入口与上下文校验路径，断言模型收到的历史、session 读写范围与副作用；计划中的负例、真实 Redis 会话存储 seam（同 head 两次）、兼容、并发/race 与治理检查在 Tasks 中安排。不使用 helper/unit 或 Docs CI 代替行为证明。PASS。
- **V 提交边界**：只提交 Spec/ADR/plan/tasks/checklist、代码/测试和 Release record/canonical 更新；`.tmp/review`、运行日志与临时探针不提交。PASS。

无 Constitution violation，无需 Complexity Tracking。

## Project Structure

### Documentation (this feature)

```text
specs/0039-ai-context-session-binding/
├── spec.md
├── plan.md
├── tasks.md
└── checklists/requirements.md

docs/adr/0056-ai-context-session-binding.md   # ACCEPTED 2026-12-31；B1 v1.1.0 修订 2027-01-01
specs/0007-ai-chat/spec.md                    # human Release delta: §3.1/§3.3/§3.4/§4.1/§4.4/§5/§6/§8/§9; AC-AIC-18/20 partial history
specs/README.md                               # canonical/change-packet index at Release
docs/adr/README.md                            # ADR index
```

本 change 没有新的外部 API/数据结构/迁移：研究结论与备选已写入 ADR-0056，行为边界已写入 Spec，验证由 tasks/测试承担，因此不硬造 `research.md`、`data-model.md`、`contracts/` 或 `quickstart.md`。storefront/第三方客户端的现有 episode/session 流程无需变更。

### Source Code (repository root)

```text
internal/services/ai/
├── chat_context.go              # 上下文校验成功后返回已验证身份与快照
├── session.go                   # 内部 session scope；范围键派生；Redis/memory Load/Append
├── service.go                   # Chat 只把范围传给 sessions；其他 session_id 消费者不变
├── session_scope_test.go        # 新：键稳定/域分离/碰撞/旧 base 不可读
├── session_redis_test.go        # 新：真实 Redis + Chat 入口的会话范围/TTL/20 条 seam
├── service_context_session_test.go  # 新：真实 Chat 入口的连续性/隔离/负例/兼容/并发
├── service_test.go              # 更新内部 fake sessionStore 接口
├── chat_context_test.go         # 更新 resolveChatContext 返回签名并保留既有所有权负例
└── …existing tests             # 仅因内部 fake 接口变化做必要编译适配
```

**Structure Decision**: 单 Go 模块、单 AI 服务内部变更。业务、BFF、前端、proto 和数据库目录不改。`docs/ai-design.md` 与 `docs/ai-roadmap.md` 在 Release 时记录最终行为与关闭的 follow-up；不成为第二份 canonical。SPEC-0007 的 Release 合并范围按 §3.1/§3.3/§3.4/§4.1/§4.4/§5/§6/§8/§9 执行，并对 AC-AIC-18/20 的会话兼容子句保留旧文并写部分 supersession history；此处只允许为满足 `supersedes` 结构检查暂存 pending 映射指针，不把新行为写成 current。

## 设计

### 1. 上下文解析只成功一次，并产出可验证身份

`resolveChatContext` 在现有形状与归属校验成功后，返回本次快照 prompt 以及已验证的 `kind/ref`（例如 `resolvedChatContext{prompt, kind, ref}`）；失败路径、错误映射、5 秒读取预算、admin 不读取客户记录以及快照内容均不变。只有成功结果才允许参与历史范围；不得从客户端原始输入或仅通过形状校验但未通过归属校验的值派生最终范围。调用顺序保持现状：turn 获取、breaker/usage/limiter 在前，上下文解析随后，session load/模型在其后；失败的上下文仍不触发 session 读取/追加或模型调用。

### 2. 会话 Store 接收内部范围，而不是字符串拼接

引入内部值类型，例如：

```go
type sessionScope struct {
    SessionID   string // 已 trim/截断的客户端 session_id
    ContextKind string // "" 表示无上下文；仅客户上下文成功时非空
    ContextRef  string // 已验证的规范化 ref
}
```

`sessionStore.Load/Append` 改为接收该值，调用方继续传 user id；接口仍只在 AI 包内部。服务层为每个请求先建立基础范围 `{SessionID: sessionID}`；仅当非 admin 上下文解析成功时填入 `ContextKind/ContextRef`。`sessions.Load` 和最终 `sessions.Append` 使用同一个请求局部范围；模型调用后发生的其他请求不能改变它。context-free/admin 范围字段为空，但和上下文范围一样落在新的版本化命名空间，不读取旧 base。

### 3. 范围键与版本化命名空间

- 所有新会话（上下文、无上下文、admin）使用**新的版本化服务端键命名空间**；无上下文/admin 与上下文使用不同的 key form 和服务端域分离。生产 `Load/Append` MUST NOT 读取或写入 legacy `ai:sess:<uid>:<hash>`，旧函数/旧键仅可在测试中作为外部历史预置或回滚可达性 oracle。
- 带上下文范围对客户端 session、已校验 `kind`、`ref` 做无歧义的定长编码后做版本化 SHA-256，user id 属于键前缀，完整摘要写成合法 Redis 键；无上下文/admin 的新 key 也带版本与域分离，不与 legacy 或带 context 的 key 重叠。不得用冒号/控制字符裸拼接或直接暴露 ref；客户端自行构造任何 `session_id` 都不能命中另一范围，也不能与另一组 `kind/ref` 产生编码歧义。
- 同一输入派生相同键；不同 user、不同 kind/ref、上下文与无上下文、不同 client session 互不相同。键实现留在 `session.go`，不改 Redis 集群既有 turn/action 的 hash-tag 规则。
- 不增加新的 Redis 状态类型或永久配置；不修改 TTL 30 分钟、最多 20 条、仅成功 turn append 以及 append 失败只 warn 的生命周期。

### 4. 使用范围的路径保持最小

只有 `sessions.Load` 和成功后的 `sessions.Append` 使用内部 `sessionScope`（无上下文/admin 的 context 字段为空，但仍使用新的版本化 key form）。以下继续使用原 client `sessionID`：turn Acquire/Commit/Release、turn done marker、draft/action、HITL、偏好 attribution/log、feedback、SSE/日志和清理逻辑。因此：

- 同一 `(user, client session)` 的 active turn 约束不变（上下文切换不能绕过客户端 session 的并发保护）；
- Turn/Action 与 draft 确认仍按 owner/turn/幂等规则，不受上下文授权或作用域限制；
- 模型历史范围隔离（以及由此带来的旧 base 会话在升级后不续）是本 change 唯一新增行为。

### 5. 升级、旧会话失效与回滚

- 升级后，所有路径（上下文、无上下文、admin）都在新的版本化命名空间读写；旧 base 不被任何新版本路径读取或迁移。所有在途旧会话因此都需要重新开始，包括升级前无上下文的会话。旧 base 中即使混有旧上下文历史也不会进入新版本；它不再被新版本读取，只在最后一次旧版本写入后按既有 30 分钟空闲 TTL 过期。
- 旧 base 键不迁移、不删除、不重写；若 human/运维要求立即清除，需另行决定清理既有 AI session 数据；本 change 不执行批量删除、不引入迁移或后台任务。
- 回滚版本只读旧 base，不读取新的版本化命名空间；新范围成为不可达数据并按 TTL 自然过期。若回滚时旧 base 键尚未过期（或旧实例仍在写入），旧行为会恢复，这是回滚边界。无 DB/schema 回滚、无数据重写、无配置开关。
- 滚动发布期间尚未升级的旧实例仍按旧代码读写旧 base；新版本自身不读旧 base，但在所有实例升级前不能宣称混合版本窗口已完全隔离；发布记录/Release 必须披露该窗口。

### 6. 验证策略

- **先红后绿**：先写范围键/服务行为测试，让“当前只按 client session 读取历史”的实现失败；再实现并通过。断言具体上下文内容、模型输入、session 读写次数/键范围、错误分类和副作用，不只断言存在某个字段。真实 Redis legacy base 预置和读取拒绝必须在 T013 的真实 Chat+Redis seam 中执行，不能只用 fake/单测。
- **真实 Chat 入口**：用 scope-aware 内存 store 与捕获模型输入/响应内容的 agent，顺序执行同上下文追问、A→B→无上下文→A、order/after_sale 同 ref、非法/非本人/不存在/依赖失败、admin/无上下文/不同用户，以及同 client session 的 active-turn 冲突；同时验证 append 失败/空回答生命周期和旧 base 任何路径都不可读。
- **键与持久化（真实 seam）**：单元测试验证新键稳定性、完整域分离、长度/控制字符/伪造输入的不可碰撞性、带 context 与无 context 的新键不重叠且都不等于 legacy base；另用真实 Redis（当前本机 `redis-ai-turn-test` 映射 `127.0.0.1:6380`，通过 `TEST_REDIS_ADDR` 注入）经真实 Chat 入口预置 legacy base 并验证 context/no-context/admin 都不读取新版本内外旧键、新无上下文范围自身连续、上下文范围隔离、TTL/裁剪和回滚可达性，并在同一 head 连续运行两次。真实 Redis 不可用时必须停下并取得 human 书面 waiver，不能用 fake/跳过冒充；fake 只用于服务逻辑的正负例补充。
- **回归**：AI 包全量、目标/全量 `-race`、`go vet`、`gofmt`、`git diff --check`、治理检查、`make tmp-check`；既有 turn/action/draft、偏好、上下文 PII/所有权负例回归。无 proto/BFF/前端变更，不把 Docs CI 当行为证明。
- **高风险测试真实性**：核心 seam 测试先红后绿；负例断言错误分类、状态不变和 0 副作用/调用；A→B→A 覆盖非首个上下文；真实 Chat+Redis 会话存储 seam 同 head 两次，并加并发/race。真实模型 live 不能替代确定性的 session/store 行为测试；其既有质量缺口不因本 change 关闭。旧 base 预置/读取拒绝、append 失败与空回答在真实 Redis seam 至少要有一个可执行的独立场景（详见 tasks T013）。

## 项目约束（仅列本变更实际受约束的项）

- **ADR/INV**：[ADR-0056](../../docs/adr/0056-ai-context-session-binding.md) 是本 change 的机制决策，不得在 plan 外另行发明范围语义；[ADR-0020](../../docs/adr/0020-ai-chat-orchestration.md) 的会话 TTL、失败隔离及除历史范围外的决定保持；[ADR-0001](../../docs/adr/0001-internal-trust.md) 的身份/信任边界不变。上下文 MUST 仍不作为授权；历史范围 MUST NOT 影响 Turn/Action/业务确认。
- **状态所有权 / 异常恢复**：AI 服务是新版本会话历史唯一写入方；每个请求由服务端派生范围，Turn/Action 仍是既有 owner。成功 turn 由既有 terminal commit 线性化，之后才 append；append 失败不改变已交付答案。失败/取消/过期/上下文校验失败不追加历史；无跨范围回滚或补偿。崩溃/超时由现有 turn lease TTL 与 session TTL 恢复，无新后台任务。旧 base 不再由新版本写入，旧实例写入/回滚恢复是外部边界。
- **测试**：见上；新增行为使用真实 Chat 入口 + 上下文校验 + session 范围读写；高风险要求真实 Redis seam 同 head 两次、负例、兼容和并发/race。真实 Redis 不可用必须停下并取得 human 书面 waiver；不把 fake/unit/precheck/Docs CI 当作行为证明。
- **范围**：只改 `internal/services/ai` 与 ADR/Spec/plan/tasks/Release 记录；不改 turn/action/preferences/session TTL/constant、BFF、前端、proto、工具、业务服务或数据模型。Task 中发现需要改变 Turn/Action 语义、增加 API 或迁移即停止回 Spec/ADR，不顺手扩展。
