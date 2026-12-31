---
id: SPEC-0038
title: AI draft_cart 工具的执行时限与失败关闭
status: approved
version: 1.0.0
updated_at: 2026-12-31
owner: lead
approved_by: human
approved_at: 2026-12-31
change_id: AI-DRAFT-CART-TIMEOUT-01
domain: ai
supersedes: []
superseded_by: null
adr: []
---

# Feature Specification: AI draft_cart 工具的执行时限与失败关闭

**Feature Branch**: `0038-ai-draft-cart-timeout`
**Created**: 2026-12-31
**Status**: Released 1.0.0（human 2026-12-31 批准并指定 Release；Release `AI-DRAFT-CART-TIMEOUT-01-R1`）
**Input**: 2026-12-31 human 选定 AI 相关的真实变更作为 AC 治理新流程试点。起点是 [SPEC-0006](../../specs/0006-ai-tools-hitl/spec.md) §3.1 的已知缺口：读取工具有 5 秒工具时限，而 `draft_cart` 未套用 `toolTimeout`。本 change 只补齐这一时限与失败关闭边界，不增加新工具或改变购物车草案的业务语义。

## Change delta

| operation | canonical reference | 变化 | 结果 |
|---|---|---|---|
| MODIFIED | [SPEC-0006](../0006-ai-tools-hitl/spec.md) §3.1 | `draft_cart` 纳入既有 AI 工具执行时限；超时或依赖失败不得产生成功草案或可确认草案事件 | merged 2026-12-31 in Release `AI-DRAFT-CART-TIMEOUT-01-R1`; SPEC-0006 v1.2.0 §3.1/§4 |
| ADDED | [SPEC-0006](../0006-ai-tools-hitl/spec.md) §4 AC | 新增 `AI-DCT-01..04`：正常草案保持、慢依赖在工具预算内失败关闭、不得返回部分成功、失败可重试 | merged 2026-12-31 in Release `AI-DRAFT-CART-TIMEOUT-01-R1`; SPEC-0006 v1.2.0 §4 |
| REMOVED | [SPEC-0006](../0006-ai-tools-hitl/spec.md) §3.1 / §9 | Release 合入后移除“`draft_cart` 未套用 toolTimeout”缺口与相关旧说明 | merged 2026-12-31 in Release `AI-DRAFT-CART-TIMEOUT-01-R1`; 其他工具缺口见 SPEC-0006 §9 |

本 change 不新增独立 canonical；SPEC-0006 仍是 AI tools/HITL 的长期权威。`supersedes` 为空：本 change 新增的是行为约束，不替代既有 `AC-AIH-*`。

## User Scenarios & Testing *(mandatory)*

### User Story 1 - 正常购物车草案保持可用 (Priority: P1)

客户在 AI 对话中请求把明确的 SKU 与数量加入购物车草案。依赖正常时，AI 在既有工具预算内生成只读草案，前端收到可确认的草案提案；用户仍须在界面确认，草案不会直接写购物车。

**Why this priority**: 本次只是补齐时限，不得改变既有草案生成、确认和只读边界；否则会破坏客户正常购物路径。

**Independent Test**: 使用有效的 1–10 行商品、可用库存和正常草案写入器，请求 `draft_cart`，验证返回内容、用户绑定、价格/库存校验、只读标记、草案有效期与唯一一次草案发布保持原有行为。

**Acceptance Scenarios**:

1. **Given** 已认证用户提出包含有效 SKU 和数量的草案请求，且商品/库存/草案存储均正常，**When** 请求在工具时限内完成，**Then** 系统返回一个只读、绑定该用户、10 分钟有效的草案，并仅发布一次可供界面确认的草案提案；购物车未被写入。
2. **Given** 请求包含 0 行、超过 10 行、非正数量、超量、未上架/零价格或库存不足商品，**When** 请求即时被校验拒绝，**Then** 仍返回原输入校验失败，不因为新增时限而变成等待或部分成功。
3. **Given** 可选商品名称查询在时限内普通失败，**When** 其他必需查询成功，**Then** 草案仍可按既有行为使用不带名称的商品项返回；该可选查询失败不能在时限已过期后把整体失败伪装成成功。

---

### User Story 2 - 慢依赖不会让草案请求无限等待 (Priority: P1)

商品读取、库存读取或草案保存发生阻塞、超时或不可用时，用户不能一直等待一个永不结束的草案请求。工具体系应在既有 5 秒工具预算内结束本次尝试并返回失败；不得返回成功草案，也不得发布可确认的草案提案。

**Why this priority**: 当前缺口会让慢依赖占住整个对话请求。只补代码而不保证失败关闭，会把可靠性问题变成超时后的假成功或部分草案。

**Independent Test**: 分别让商品读取、库存读取、可选商品名称读取和草案保存阻塞到超过预算，验证每次调用在 5 秒工具预算内结束、返回错误，且没有成功输出、草案事件或动作提案；并发/多行场景同样如此。

**Acceptance Scenarios**:

1. **Given** 任一必需的商品或库存读取无法在预算内返回，**When** 请求生成草案，**Then** 整个工具在 5 秒预算内以失败结束；不返回成功草案、不发布草案提案、不写购物车。
2. **Given** 草案保存阻塞或超过预算，**When** 请求到达保存阶段，**Then** 本次工具必须失败结束，不把已生成的内存结果报告为成功，也不发布可确认的草案提案。
3. **Given** 请求包含多个商品，前几项已成功读取、后续某项阻塞，**When** 预算到期，**Then** 整个请求失败，不返回包含前几项的部分成功草案。

---

### User Story 3 - 失败尝试不会被误认为可确认草案 (Priority: P2)

一次草案请求因超时或依赖故障失败后，用户或 AI 不能确认该失败尝试的任何“草案”；依赖恢复后重新发起请求可以正常成功，且不会复用一个失败尝试的草案提案。

**Why this priority**: 只返回错误但已经发布了草案事件或保存了可确认 ID，会让用户确认一个并未成功生成的草案。恢复后的正常路径也必须保持可用。

**Independent Test**: 制造一次超时失败，检查没有可确认的草案提案；恢复正常依赖后重新请求，验证新请求在预算内成功并产生新的有效草案；失败尝试不产生可重放的草案事件。

**Acceptance Scenarios**:

1. **Given** 一次请求已超时失败，**When** 客户端检查本轮事件/动作或再次尝试确认，**Then** 不存在该失败尝试产生的成功草案或可确认动作。
2. **Given** 超时后商品/库存/草案存储恢复，**When** 用户重新发起请求，**Then** 新请求在预算内正常完成，返回新的有效草案；不要求复用失败尝试的草案 ID。
3. **Given** 父级请求上下文剩余时间短于 5 秒，**When** `draft_cart` 执行，**Then** 使用更早的截止时间并在到期后失败，不延长父请求的生命周期。

### Edge Cases

- 多行请求中任意一行阻塞，即使其余行和可选名称查询已经成功，整个工具仍失败，不输出部分结果。
- 超时发生在可选商品名称查询、最后一行查询或保存完成前后：只要预算已过期，整体不得返回成功或发布草案提案。
- 超时前保存操作可能已由下游接受时，本次调用不得返回草案 ID/成功结果或发布草案事件；该未暴露的短暂数据按既有 TTL 过期，不能被用户当作已确认草案。
- 父上下文已经取消或比 5 秒更早到期时，工具立即遵循更早截止时间。
- 没有草案写入器的内部调用路径同样受预算约束，不能绕开超时。
- 超时后依赖恢复，用户重试可成功；自动重试不属于本 change。

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: `draft_cart` MUST 在既有 AI 工具预算（5 秒）内完成或失败；时限覆盖本次调用的参数校验、全部商品/库存读取、可选商品名称查询和草案保存；预算过期后不得再发布成功结果或草案提案，不按每个商品行单独延长。该预算是工具级上限，不是整个 Chat 请求的时限；父上下文更早到期时 MUST 使用更早截止时间。
- **FR-002**: 超过预算时 MUST 返回工具失败，不得返回成功草案；不得发布 `draft` 事件、写入动作提案，或让用户确认一个来自失败尝试的草案。部分商品行已经读取或保存操作可能已被下游接受，均不得被报告为整体成功。
- **FR-003**: 当任一必需的商品/库存读取或草案保存阻塞/超时/不可用时，本次工具 MUST 在预算内失败关闭；不得无限等待，也不得把后续超时误报为成功。
- **FR-004**: 可选商品名称查询在预算内普通失败时 MAY 保持既有无名称回退；但一旦整体预算已过期，MUST NOT 忽略该错误继续返回成功。
- **FR-005**: 正常路径的既有行为 MUST 保持：1–10 行、正数数量与数量上限、SKU 已上架且价格为正、库存足够、用户身份绑定、草案只读、10 分钟有效、确认前不写购物车；草案保存与发布仍只发生一次。
- **FR-006**: 失败后用户/模型可重新发起请求；本 change 不新增自动重试、退避或持久重试调度。成功重试产生新的草案 ID。
- **FR-007**: 本 change MUST NOT 新增或修改 AI 工具集合、proto/OpenAPI/schema/migration、业务状态、新配置开关或跨服务写路径；其他 AI 工具的既有 5 秒边界与整个 Chat 的 120 秒请求时限不变。
- **FR-008**: 实现与验证 MUST 覆盖每个外部等待点（商品、库存、可选名称、草案保存）以及多行请求；只验证一个 helper 或只验证正常成功路径不足以证明失败关闭。

### Key Entities

- **Draft attempt（草案尝试）**：一次 `draft_cart` 工具调用，共享一个预算，最终状态必须是“成功草案”或“失败”；不能出现可确认的部分成功。
- **Cart draft（购物车草案）**：既有用户绑定、只读、10 分钟有效的短期草案；本 change 不改变其内容、存储、有效期或确认语义。
- **Draft proposal（草案提案）**：只有成功完成的尝试才可发布的界面确认动作；失败尝试不拥有可确认提案。

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 对所有在商品读取、库存读取、可选名称读取或草案保存处阻塞的受控场景，100% 的工具调用在 5 秒预算内以失败结束，且不产生成功草案/草案提案。
- **SC-002**: 有效草案请求在依赖正常时 100% 保持既有成功行为、只读语义、10 分钟有效期、用户绑定和确认前不写购物车；既有相关行为测试继续通过。
- **SC-003**: 所有多行场景中，只要任一行在预算内未完成，0 个部分草案返回、0 个草案提案发布；依赖恢复后重新请求可在预算内成功。
- **SC-004**: 失败尝试之后不存在可被确认的草案动作；父请求更早到期时工具遵循更早截止时间。
- **SC-005**: 其他 AI 工具、Chat 请求时限、工具集合、proto/schema/migration 和购物车写入路径均无变化。

## Assumptions

- “5 秒”沿用现有 AI 读取工具的 per-tool 超时预算，不新增可配置项；本 change 将它覆盖到整个 `draft_cart` 工具调用，而不是给每个商品行各 5 秒。
- 现有 Chat 请求仍有自己的总体时限；工具失败可能后接模型生成失败消息，但本 change 只约束工具执行预算及失败关闭，不承诺整轮对话在 5 秒内结束。
- 下游商品、库存和草案存储客户端尊重 Go context 的截止时间/取消；实现按现有 AI 工具的同一模式传播预算，不要求新建独立任务或后台取消机制。
- 草案保存失败后可能留下一个未被返回、未被发布且不可确认的短暂存储条目；它按既有 10 分钟 TTL 过期，不需要跨存储回滚或新事务。
- 认证、用户绑定、输入校验、价格/库存重验、草案存储 TTL 与确认语义沿用 SPEC-0006/SPEC-0007 的既有行为，不在本 change 中重定。
- 不新增自动重试或后台清理任务；用户/模型重新发起请求即可重试。

## 项目验收与契约约定

| AC | 验收标准 |
|---|---|
| AI-DCT-01 | 依赖正常时，合法的 `draft_cart` 请求在既有 5 秒工具预算内成功返回一个只读、用户绑定、10 分钟有效的草案，并仅发布一次可确认提案；既有输入、价格/库存、身份、草案存储与确认前不写购物车的语义保持 |
| AI-DCT-02 | 任一必需商品/库存读取或草案保存阻塞、超时或不可用时，整个工具在 5 秒预算内失败，不返回成功草案、不发布草案提案、不返回部分行结果，也不写购物车 |
| AI-DCT-03 | 预算覆盖整个多行请求；可选商品名称查询的非超时普通失败可按既有回退处理，但预算已过期后不得继续成功；父上下文更早到期时必须遵循更早截止时间 |
| AI-DCT-04 | 失败尝试没有可确认草案或不产生草案事件；依赖恢复后重新请求可在预算内成功并生成新的草案；其他 AI 工具时限、Chat 总时限、工具集合、proto/schema/migration 不变 |

## Release record

| 项 | 值 |
|---|---|
| release_id | `AI-DRAFT-CART-TIMEOUT-01-R1` |
| approved_by | human |
| approved_at | 2026-12-31 |
| scope | 为 AI `draft_cart` 工具补齐既有 5 秒工具预算与失败关闭；SPEC-0006 v1.2.0 §3.1/§4/§9；不新增工具、配置、schema、proto、迁移或其他工具时限变更 |
| verification | independent code/test review PASS at `1e73421`（`.tmp/review/AI-DRAFT-CART-TIMEOUT-01/CODE-REVIEW.md`，不提交）；`go vet ./internal/services/ai` PASS；`go test ./internal/services/ai -count=1` PASS；`go test -race ./internal/services/ai -count=1` PASS；`gofmt` clean；`governance_check --base origin/main` PASS；`make tmp-check` OK |
| known_limitation | 未执行真实 Redis/gRPC/SSE Chat 端到端；超时行为由 context-aware fakes 与 25–80ms 父 deadline 验证，同时检查了注入的 5 秒 child deadline，未等待完整 5 秒实际耗时；真实 Redis/gRPC、浏览器、SSE 和远端 CI 未验证；其他 AI 工具的超时/结果上限/失败隔离缺口仍见 SPEC-0006 §9 |
| rollback | 回退本 change 的代码/测试与 SPEC-0006 合入 commit；本变更无数据迁移。回退会重新打开 `draft_cart` 未纳入工具预算的缺口，属需要重新批准的行为回退 |
