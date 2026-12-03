# AI-BACKFILL-01 — tasks

> 完成并批准（2026-12-03）。Plan: [plan.md](plan.md)

## T0 — 启动门

- [x] 现行 SPEC-0002 Release，或人类明确并行（2026-12-02 授权并行）。
- [x] 确认 ai-tools-hitl/ai-chat 边界（见 SPEC-0006 §1/§2）。

## T1 — ai-tools-hitl

- [x] discovery：工具注册/cart draft/HITL/写确认/身份/幂等。
- [x] `specs/0006-ai-tools-hitl/spec.md`；AC/ADR/known gaps。
- [x] 契约 B PASS；SPEC-0006 approved v1.0.0（2026-12-03）。
- [x] 补 cart draft/search 测试并跑通（2026-12-02）。

## T2 — ai-chat

- [x] discovery：Chat/SSE/session/context/token budget/agent 选择。
- [x] Spec（SPEC-0007 approved v1.0.0）；契约 B PASS。
- [x] 补 chat 长度/session key 测试并跑通（2026-12-02）。

## T3 — ai-rag

- [x] discovery：索引/检索/RRF/consumer/lease/reconcile。
- [x] Spec（SPEC-0008 approved v1.0.0）；契约 B PASS。
- [x] 补 lazyRAG fail-closed/delegate 测试并跑通（2026-12-02）。

## T4 — ai-provider

- [x] discovery：adapter/breaker/limiter/usage。
- [x] Spec（SPEC-0009 approved v1.0.0）；契约 B PASS。
- [x] limiter noop/usage key 测试并跑通。

## T4b — ai-knowledge

- [x] discovery：quality/policy/preferences/feedback。
- [x] Spec（SPEC-0011 approved v1.0.0）；契约 B PASS。
- [x] quality/feedback/preferences 测试并跑通。

## T5 — ai-ops-brief

- [x] discovery：scheduler/webhook 签名。
- [x] Spec（SPEC-0010 approved v1.0.0）；契约 B PASS。
- [x] 补 OpsBrief/OpsFeedback 测试并跑通（2026-12-02）。

## T6 — 复盘

- [x] 实际耗时/AC 覆盖/unknown；见 [RETRO.md](RETRO.md)。
- [x] 人类批准 6 份 Spec/ADR（2026-12-03）；见 [APPROVAL.md](APPROVAL.md)。
