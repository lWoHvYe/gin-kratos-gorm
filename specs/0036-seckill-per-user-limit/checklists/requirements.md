# Specification Quality Checklist: Seckill per_user_limit 单件合同

**Purpose**: Validate specification completeness and quality before planning
**Created**: 2026-12-30
**Feature**: [spec.md](../spec.md)

## Content Quality

- [x] Implementation mechanisms are limited to acceptance-visible contract terms (seckill activity `per_user_limit`, validation rejection, admin form behavior, legacy audit). Internal code structure remains in plan.
- [x] Focused on user/business outcomes: no false multi-item promise, no accidental multi-qualification, explicit legacy handling.
- [x] Written for the contract audience (service owner, admin/operator, reviewer); technical terms are defined by the canonical seckill contract.
- [x] All mandatory sections completed.
- [x] Change delta names the affected canonical sections/ACs and the admin UI change record.

## Requirement Completeness

- [x] No [NEEDS CLARIFICATION] markers remain; each scope decision is stated in Clarifications for the human gate.
- [x] Requirements are testable and unambiguous, including exact accepted/rejected values and zero-side-effect assertions.
- [x] Success criteria are measurable (100% rejection, zero version/outbox change, one qualification per user/activity).
- [x] Success criteria identify the real verification seams for this change (seckill API/MySQL/Redis, pricing real MySQL and admin UI) without claiming technology-agnostic wording.
- [x] Acceptance scenarios and edge cases cover invalid values, stale form values, legacy DRAFT/ACTIVE rows, client bypass and promotion isolation.
- [x] Scope is bounded: seckill activity only; no `per_user_limit>1`, no schema/proto migration, promotion semantics unchanged.
- [x] Dependencies/assumptions identified (existing single-item admission and unique constraints; no auto data rewrite).
- [x] No unsupported multi-item behavior is implied.

## Feature Readiness

- [x] All functional requirements have clear acceptance criteria.
- [x] User scenarios cover admin write contract, customer single-qualification behavior and legacy audit.
- [x] Feature meets measurable outcomes in Success Criteria.
- [x] Mechanism detail is limited to acceptance-visible behavior; low-level implementation remains for plan/ADR.

## Notes

- 本 change 不实现 `per_user_limit>1`；历史非 1 值不自动迁移，DRAFT 非 1 发布阻断、DRAFT 只能经正常更新到 1，ACTIVE/READY 历史行不额外授权、只接受 audit disposition（不做原地 repair）。
- 价值判断：把未实现的多件承诺收敛为明确的单件合同，避免运营误配和购买预期错误。
- promotion campaign/rule 的同名字段不受影响，新增独立真实 MySQL 回归证明；无新表/列/proto/event。
- 不提供 READY/ACTIVE 原地 repair/SQL/warmup：`version` 参与准入 token HMAC，warmup 会重写 Redis stock；非 DRAFT repair 需另开 change。
- 新 AC 均为 `未验证`；状态只由独立审查者填写。
