# Specification Quality Checklist: Seckill 资格与订单归属恢复协议

**Purpose**: Validate specification completeness and quality before proceeding to planning
**Created**: 2026-12-29
**Feature**: [spec.md](../spec.md)

## Content Quality

- [x] Acceptance-visible contract terms are explicit; internal implementation choices stay in plan/ADR. This spec necessarily names state values, gRPC result codes, existing RPC/event contracts, 60s/20s limits and metric labels because they are what a reviewer, operator or test can observe and assert.
- [x] Focused on user/operator outcomes: no wrong expiry, no lost order ownership, no duplicate stock release, safe replay and detectable legacy damage.
- [x] Written for the contract audience (service owners, independent reviewers, operators), not general marketing readers; technical terms are used precisely rather than hidden.
- [x] All mandatory sections completed.
- [x] Change delta explicitly names canonical deltas (SPEC-0004 and SPEC-0028) and does not create a second long-term authority.

## Requirement Completeness

- [x] No [NEEDS CLARIFICATION] markers remain; the author proposals are in Clarifications for the human gate.
- [x] Requirements are testable and unambiguous, including the exact Order failure classification and terminal-state boundaries.
- [x] Success criteria are measurable (states, counts, release once, same-head twice, audit decisions).
- [x] Success criteria identify the required real verification seams (MySQL/Redis/JetStream/real gRPC Order and Inventory; payment failure may be injected at a real gRPC boundary). Technology-neutral wording is not claimed for this cross-service state contract.
- [x] All acceptance scenarios are defined.
- [x] Edge cases and legacy/torn-data dispositions are identified.
- [x] Scope is bounded: no new table/column/proto/event; only the Inventory `ReleaseSeckillHold` disposition is modified.
- [x] Dependencies and assumptions are identified, including the current Order `InvalidArgument` contract and deployment order.
- [x] The previously contradictory "raced FAILED repair"/"EXPIRED repair" requirements are removed: new-code `FAILED` is deterministic-only; `EXPIRED` is terminal and audit-only.

## Feature Readiness

- [x] All functional requirements have clear acceptance criteria.
- [x] User scenarios cover primary flows, replay, legacy data and defensive repair.
- [x] Feature meets measurable outcomes defined in Success Criteria.
- [x] Mechanism detail is limited to acceptance-visible contract: conditional state ownership, claim/version fencing, Inventory mapping disposition and test seams are specified because they prevent double release or false expiry; SQL shapes and internal helper design remain in plan/ADR.

## Notes

- 这是跨服务状态机/恢复协议变更；状态名、gRPC 错误码、Order 事件、`GetOrder`/`ReplayDLQ`/Inventory RPC disposition 和阈值是验收可见契约，不是可省略的实现提示。作者不再声明“无实现细节”或“面向非技术读者”。
- 作者建议已写入 Clarifications，随 Draft 交 human 批准；本 change 没有 `[NEEDS CLARIFICATION]`。
- 已明确非目标：已 `EXPIRED` 历史记录的自动复活、`per_user_limit`、真实支付通道、Redis 对账策略变更、新 schema/proto。
- 本次修订明确：`FAILED` 仅由 Order 创建阶段 gRPC `InvalidArgument` + 成功 `GetOrder` NotFound + 空 `order_no` + 证据 version 产生；其他创建错误保持 `ORDERING`。`EXPIRED` 不自动修复，legacy `FAILED`+Order 只作防御性修复。
- Inventory `ReleaseSeckillHold` 是现有 RPC 的 disposition 变更，按 SPEC-0028 pending delta 处理；部署顺序与回滚条件已在 spec/plan/ADR 中写明。
- `ReleaseSeckillHold` 在 stock-row lock 下读取全部 ref mappings，不依赖可能被历史重复跳过的 `uk_seckill_order_ref`；active/unknown/重复 mapping 都 fail closed。Release 审计覆盖重复 ref、未知状态和唯一索引是否存在。
- 同 token 命令不可变性的系统内证明是 DRAFT-only activity update 与 stored-command replay/requeue；直接 NATS/DB/DLQ payload 修改属于 trusted-operator boundary 之外，runbook 规定只能 requeue 原始命令，不宣称 Worker 会自动审计篡改。
- 高风险：资金/库存/跨服务状态机；需要在 plan/tasks/analyze 后做独立 PRE-REVIEW，实现后做独立 CODE-REVIEW。
- 新 AC 均为 `未验证`，没有 check ref；审查者不得在实现和独立审查前升级。
