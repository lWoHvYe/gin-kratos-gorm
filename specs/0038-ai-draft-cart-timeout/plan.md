# Implementation Plan: AI draft_cart 工具的执行时限与失败关闭

**Branch**: `0038-ai-draft-cart-timeout` | **Date**: 2026-12-31 | **Spec**: [spec.md](./spec.md)
**ADR**: 无。理由是只补齐既有一类 AI 工具的既有超时边界，不引入跨服务协议、状态机、迁移或不可逆技术选择；不为形式另写 ADR。
**Risk**: 非高风险（AI 只读工具可靠性；不涉及资金、库存、权限/审批、跨服务状态机、迁移或安全入口）。按普通变更的正常 code review 与 native quality gates 交付。

## Summary

`draft_cart` 是唯一未纳入既有 5 秒工具时限的 AI 读取/草案工具；它的商品读取、库存读取、可选名称查询和草案保存都继承整个 Chat 请求的长上下文。本 change 在该工具的单次 handler 入口施加一个工具级截止时间，所有下游调用传播同一预算；超时或过期后不得返回成功草案、发布草案提案或保存后继续成功。正常草案生成及既有只读/用户绑定/价格库存/10 分钟 TTL/确认语义不变，不新增工具、配置、schema、迁移或后台重试。

## Technical Context

**Language/Version**: Go 1.27.0（仓库 `go.mod`）

**Primary Dependencies**: `internal/services/ai/cart_draft_tool.go` 的 `newDraftCartTool`、`tools.go` 的 `toolTimeout`/`newTools`、`context.go` 的 `publishActionDraft`/`draftSink`、`cart_draft_store.go` 的 `CartDraftWriter.Save`、`catalogClient`/`inventoryClient`（gRPC 读接口）。

**Storage**: 使用既有 Redis `CartDraftWriter`（草稿 TTL 10 分钟）；不新增/修改表、列、索引、迁移。失败超时可能留下按既有 TTL 过期的未暴露草稿，需保证不返回其 ID/成功结果且不发布确认事件。

**Testing**: `internal/services/ai` 的 Go tests（无外部依赖的 context-aware blocking fakes）：核对工具注入的截止时间、在商品/库存/可选名称/草稿保存各等待点超时的失败、错误不发布 draft、无部分结果、父 context 更短截止时间和成功回归；如现有测试运行器允许，再补 `-race` 的阻塞/并发用例与全 AI 包回归。不新增浏览器/E2E 依赖。

**Target Platform**: Linux Go 服务（AI 服务）；现有 Chat/SSE/BFF 调用链不变。

**Project Type**: Web service（Go 内部 AI 服务 + 既有 gRPC 工具层）。

**Performance Goals**: 新截止时间不增加正常路径的网络调用或持久化；工具最迟在 5 秒预算内结束，父上下文更短时更早结束。正常成功路径仅增加一次 context deadline 设置。

**Constraints**:
- 只改 `draft_cart` 的工具执行边界；不改变其他 AI 工具的 timeout、整个 Chat 请求时限、BFF/前端、工具集合或业务状态。
- 预算由工具入口创建一次，整个调用（包括所有行和可选名称查询）共享；不能按行重新计时，也不能因某次可选查询错误被忽略而绕过已过期的预算。
- 超时后 MUST 不返回成功 `cartDraft`，不调用 `publishActionDraft`，也不把已保存草稿作为成功结果返回；已有 `drafts.Save` 错误路径不得发布。
- 可选 `GetProduct` 的非超时错误仍可无名称回退；`ctx.Err() != nil` 时不得忽略它继续保存或发布。
- 不新增自动重试、后台清理、配置开关、API/proto/schema/migration 或跨服务写；不改变 1–10 行、SKU/价格/库存/用户身份校验和 10 分钟 TTL。
- 所有下游调用继续使用传入的同一 context；依赖若返回超时/取消错误，工具按其现有错误路径失败，但当调用在 context 已经过期后仍返回 nil 时，工具必须在保存/发布/成功返回前检查 `ctx.Err()`.

**Scale/Scope**: 一个 Go handler 与它的测试；不涉及数据规模、容量规划或外部部署变更。

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- **I.1 Spec 是行为契约**：SPEC-0038 是 change packet；它修改 SPEC-0006 §3.1 的同类工具边界并新增 `AI-DCT-01..04`；Release 时合回 canonical，当前不提前改 canonical。
- **I.2 What/why 与机制分层**：用户可见的超时/failure semantics 在 spec；handler 内 context 传播、错误检查位置和测试 fake 设计在 plan/tasks。
- **I.3 AC 回归行为契约**：AC 表为 `AC | 验收标准`，不含状态/引用/审查者；验证责任由 Tasks/Review 承担。
- **I.5 ADR 分层**：无新 ADR（见上）；不改历史 ADR。
- **II.6 人类决定**：Spec 批准、合入和 Release 由 human；本 plan 不授权提前实现或自批。
- **IV.10 行为变更必须有测试**：测试在实现前覆盖 timeout、可选查询被忽略、保存后过期、无草案发布及成功回归；以真实工具 handler + blocking context-aware fakes 验证，而非只检查常量。
- **IV.11 Spec Kit 原生闭环**：沿用 specify → plan → tasks → analyze → implement → converge；不新增 workflow、验证台账或状态机。
- **IV.13 验证真实性**：不以“有 timeout 字段”或 helper 存在单独证明；要断言实际在预算内返回、错误分类/无非预期副作用。
- **V 提交边界**：只提交本 change 的 Spec Kit 产物、工具代码/测试和必要文档；审查/运行证据放 `.tmp`，不提交。

**重新评估**：设计不改变跨服务协议或数据模型，不新增高风险能力；上述检查仍通过。

## Project Structure

### Documentation (this feature)

```text
specs/0038-ai-draft-cart-timeout/
├── spec.md
├── plan.md
├── checklists/requirements.md
└── tasks.md                  # /speckit-tasks（下一阶段生成）
```

没有单独的 research/data-model/contracts/quickstart：本 change 复用一个既有工具/context 机制，无数据模型、外部 API 或新契约；探针和基础测试结论集中在本 plan，避免硬造空文件。

### Source Code (repository root)

```text
internal/services/ai/
├── cart_draft_tool.go        # 单次工具调用预算、全路径失败关闭
├── cart_draft_tool_test.go   # 成功、各等待点超时、可选查询/保存/无 writer、父上下文
└── tools.go                  # 仅读取既有 toolTimeout；无改其他工具
```

**Structure Decision**：改动只在 AI 工具的 `draft_cart` handler 与其测试。下游 gRPC/Redis 客户端、`publishActionDraft`、草案存储、Chat 服务、BFF、前端和 proto/schema 均不改；不为测试新增生产 API 或配置。

## Design

### 1. 工具执行时限

- 在 `draft_cart` 的 handler 入口基于调用方 context 创建一次 5 秒子 context，并在返回时取消；整个工具调用共享这个截止时间。沿用 `tools.go` 的 `toolTimeout`，不新增常量/配置项。
- 先用 parent context 的更早 deadline（`context.WithTimeout` 语义）；工具不得延后父 deadline。正常依赖路径继续使用原业务校验和保存/发布逻辑。
- 若实现需要把预算注入测试，只使用包内可测试 seam（例如 handler helper 或包级测试可控的 duration），不扩大到生产配置；测试不能以修改生产全局配置来逃避默认 5 秒。

### 2. 失败关闭与不可被忽略的截止时间

- 必需商品/库存读取失败立即返回；不调用保存/发布。
- 现有 `GetProduct` 的名称补全仍是可选：普通错误可回退无名称；但当 `ctx.Err() != nil`（尤其等待该查询到 deadline）时，必须返回上下文错误，不得继续后续行/保存/发布。
- 在保存前检查一次 context；`drafts.Save` 失败立即返回，不发布；保存返回 nil 但 context 已过期时，仍不得发布或返回成功。没有 writer 的测试路径也执行同样检查。
- 只有 `drafts` 保存成功（若存在）且发布前 context 仍有效，才调用现有 `publishActionDraft` 并返回 `cartDraft`。发布是本次成功尝试的线性化点，发布后不再用 context 或后续错误把已经发布的成功草案改成失败结果。错误路径不改变 draft sink 的计数/内容。
- 不依赖“测试文件名为 TestAC…”或外部台账；测试直接调用 `newDraftCartTool` 并断言 handler 的结果、context deadline、错误和 draft sink 副作用。

### 3. 验证设计

- 正常成功：有效 SKU/库存/用户、带与不带可选名称、多行 1–10、draft sink 恰发布一次，现有校验错误仍即时返回。
- 新增超时：商品读取、库存读取、可选名称读取、草案保存各用 blocking context-aware fake，验证父上下文更短时在预算内失败、无成功草案、无 draft 发布、无部分结果。用 fake 在调用入口观察注入的 deadline，确认未依赖仅父 context。
- 并发/回归：同一 handler 的多行阻塞案例和 `-race`（若测试运行器可使用）不改变非 draft 工具的 timeout/行为；不新增真实 MySQL/NATS 需求，因为本 change 不改变这些依赖或网络协议。

### 4. Release 合入点（仅 human 批准后）

Release 时把 SPEC-0006 §3.1 的“`draft_cart` 未套用 toolTimeout”known gap 改为已受预算约束，并在 canonical AC 表新增 `AI-DCT-01..04`；不改既有 AC 行为、不迁移历史 Spec、不新增 ADR。若实现中发现 5 秒总预算不足以满足既有多行草案的合法行为，停止实现并回 Spec/plan 重新评审（不自行放宽预算或添加配置）。

## Complexity Tracking

无 Constitution 违反；无需加权复杂度项。

## 项目约束（仅列本变更实际受约束的项）

- **ADR/INV**：无新 ADR；`draft_cart` 继续只读、不写 Cart、不改变 `AI-TA-*` 对 owner/turn/action 的绑定；不改 `SPEC-0006`/`SPEC-0007` 的既有领域不变量。
- **状态所有权 / 异常恢复**：草稿仍是 `CartDraftWriter`/Redis 的既有短期状态，Owner 不变；错误返回不发布动作，草案事件只由成功路径发布；无新增事务/消息/补偿。
- **测试**：所有外部等待点以 blocking fakes 验证 5 秒上下文和失败关闭；正常成功与非 draft 工具回归；不把 timeout 存在或 helper 测试当作证明。
- **范围**：只改 `cart_draft_tool.go` 与其测试；不改 Chat 总超时、其他工具、BFF、前端、schema/proto/迁移或草案业务语义。
- 尽量用上游标准结构；本 change 不需要的 research/data-model/contracts/quickstart 不硬造。
