# AI hardening review (2026-11-21)

> **2026-11-29 人类决定（AI-READY-UAT-01）：生产就绪 = UAT。** 本文的“production-ready”以此为口径；>500 docs、真实 embedding/全量真实模型、13/13 benchmark 等不再作为硬门槛；Phase 6/8/9 的 partial 与 ai-hardening #1-5 作为**观察项**，不阻断 UAT。指标按 UAT 适度，不设硬目标；不改变已批准 Spec 的 AC/Release。


This supersedes the earlier “done” wording where it overstated coverage.

| Area | What is actually implemented | Status / gap |
|---|---|---|
| RAG rebuild | build Job/CronJob with Redis lease + renewal; AI Pods are load-only followers of `ai:rag:current` with `RAG_ALIAS_REFRESH`; build-due freshness skip | Job deploy/crash-restart drill not run on the live cluster |
| RAG cache | version-bound exact/semantic cache; increment/delete invalidates version cache; rollback runbook flushes cache | implemented; cache/rerank A/B quality not measured |
| HITL | `INTERRUPTED -> CONFIRMING -> SAVED`; `FAILED` via Abort; admin UI shows checkpoint state and exposes abort; full draft hash; fail-closed meta; Lua CAS on every transition | no browser E2E for the save-failure/retry path (Redis + BFF tests exist) |
| ADK chat | non-streaming was replaced by a cumulative-chunk normalizer; tool-call fragments merge by Index; SSE deltas restored | eval 15/15 and 246 deltas; no multi-replica/provider-failure live soak |
| Cart assistant | draft tool, Redis draft, SSE draft, storefront confirm card, Cart transactional idempotent confirmation | expired/price/stock/unclosed handler tests added; no browser E2E for each branch |
| Context assistant | optional `AIChatContext` on customer chat; BFF shape validation; server ownership check through existing Order/AfterSale read clients; bounded PII-free record snapshot per request (not session); order/after-sale detail entries, context display/removal and episode/session isolation; Release `AI-CONTEXT-ASSIST-01-R1` / SPEC-0035 (2026-12-30) | real-model live context eval, real-model manual UAT and second-customer live check NOT RUN (UAT `AI_PROVIDER=mock`); F3 live eval assertion strength and session-reuse follow-ups accepted by human 2026-12-30 |
| Preferences | 180-day Redis profile, API/UI, system injection, A/B 3/3, per-session attribution record, Redis user-isolation test, `attribution` SSE event + storefront display; `cmd/ai-pref-eval` now reads YAML cases (`deploy/eval/pref-cases.yaml`) for 5 prompts across phone and laptop recommendation families, runs a no-memory baseline per prompt, and optionally checks a second customer while the primary preference is still saved (change `AI-PREF-EVAL-01`, tests/fake gateway pass) | live real-model multi-family run pending: UAT has `AI_PROVIDER=mock`; cross-user check is optional and has only been exercised against the fake gateway |
| Ops brief | deterministic daily Redis snapshot, atomic latest/done, signed webhook (HMAC-SHA256 over timestamp.body, mandatory secret, delivery id, only 2xx marks done), low-stock links, feedback; cancellation/after-sale summary and admin drill-down links added by SPEC-0034 (Release `AI-OPS-EXPLAIN-01-R1`, 2026-12-29; review PASS) | cause analysis and per-order anomaly narrative remain limited |
| Types/admin | generated-schema derivation for major read models; admin router 263 lines; ESLint real | Shipment/Refund/ListReply remain hand-written; further split optional |

## Remaining concrete work

1. RAG Job/CronJob rollout + crash/restart drill on the live cluster.
2. Browser E2E for HITL save-failure/retry and cart expiry/price-change/Complete-failure recovery (handler and Redis tests exist).
3. Phase 8 cross-user/no-memory eval across more than one prompt family: harness implemented (`AI-PREF-EVAL-01`, `cmd/ai-pref-eval` + `deploy/eval/pref-cases.yaml`) with phone and laptop recommendation families and an optional cross-user check; unit and fake-gateway tests pass; real-model live run still pending against a non-mock provider.
4. Real GitHub CI run.
5. SPEC-0035 context assistant live evidence: real-model `cmd/ai-eval -cases deploy/eval/context-cases.yaml`, real-model manual UAT and second-customer live ownership check (UAT still `AI_PROVIDER=mock`); accepted follow-ups are F3 live eval assertion hardening and server-side session/context binding.
