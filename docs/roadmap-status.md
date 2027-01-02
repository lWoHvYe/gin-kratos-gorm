# P0-P3 roadmap status

Audit date: 2026-11-22. This is an honest status snapshot, not a claim that every
P0-P3 item is done.

**Objective status: P3-0 prerequisites are complete; P3-1 AI Turn/turn-scoped Action v1 is released 2026-12-20 via SPEC-0032 / ADR-0050.** Remaining P3 items are still gated by product/AI Spec+ADR; see [ADR 0004](adr/0004-p3-0-contract-and-production-scope.md).

## P0: C production gate

| Item | Status | Evidence / gap |
|---|---|---|
| P0.1 migration/rollback ADR + rehearsal | done | [ADR 0003](adr/0003-c-production-rollout.md), [runbook](runbooks/c-migration-rollback.md), `scripts/rehearse-c-migration.sh`; six C ledger entries and pre-C restore passed on disposable MySQL |
| P0.1b migration runner hardening | done | lease + attempt ledger + failure refusal in `deploy/k8s/images/migrate/run.sh`; `scripts/test-migrate-runner.sh` covers failure, repair, replay, concurrency, stale lease |
| P0.2 split concurrency / fault injection | done | `check-split-concurrency.sh` covers duplicate payment, concurrent G1/G2 ship, draft cancellation, refund/ship race. `fault-split-uat.sh` covers Order outage fail-closed, NATS/Fulfillment outage recovery. `fault-split-worker-uat.sh` stops the after-sales worker with a PROCESSING restock task, restarts it, and verifies restock/refund/group state |
| P0.3 admin group shipment Playwright | done | [admin-split.spec.ts](../frontend/e2e/admin-split.spec.ts) creates a G2 shipment through the admin UI |
| P0.4 group/permit/restock metrics and alerts | done | backlog/oldest gauges exist; four alert rules pass structural + `promtool test rules` firing tests via `make alerts-check` |
| P0.5 production split gate | done (guard) | production values keep split off; dev/UAT use `WAREHOUSE_MODE=split` |

## P1: fulfillment state/action consolidation

| Item | Status | Evidence / gap |
|---|---|---|
| P1.1 `GroupFulfillmentView` | done | `Order.group_actions`, effective `CANCELLED` group status and closed-group projection are the read model; `orderActionPolicy` is the single action path |
| P1.2 typed action policy | done | proto `OrderGroupAction`; `orderActionPolicy.groupActions/legacyActions` replaces the duplicated action functions; UI reads `group_actions` |
| P1.3 explicit group refund state | done | `order_fulfillment_groups.refund_state` is projected from `BlockShipmentForRefund` (`REFUNDING`) and `aftersale.completed.v1` (`REFUNDED`); permit remains the shipping authority and `orders.refund_state` remains the aggregate projection |
| P1.4 shipment void + draft cleanup | done | `CancelCreatedShipment`, `shop.aftersale.refund_requested.v1` consumer, `CREATED -> CANCELLED`, auto-shipment action guard |
| P1.5 `WAREHOUSE_MODE` | done | config + chart single switch; legacy booleans remain compatible; conflicts fail closed |
| P1.6 test DB isolation + split fixture | done | `scripts/test-dsn.sh` gives each integration package its own DB; `scripts/create-split-fixture.sh` creates and publishes two fresh SKUs stocked in different warehouses |

## P2: production/contracts

| Item | Status | Evidence / gap |
|---|---|---|
| Production backup/restore, A/B/C rollback | deferred | C fixture/UAT migration and restore rehearsed; no production-sized backup or A/B production rollback because there is no large-scale production |
| Multi payment intent captured aggregation | done | `GetPaymentByOrder` sums settled intents; `RefundOrder` allocates across captured intents with order-level idempotency; `order_refunded_cent` keeps the Order projection correct; integration tests cover aggregation and retry |
| B inventory replay gRPC/BFF | done | CLI plus `ReplayInventoryOperation` gRPC and admin `POST /inventory/operations/:id/replay`; integration test and live 404 route check |
| #38 AI mesh live 403 | done | live UAT check: AI-sa ListProducts succeeds, CreateProduct returns PermissionDenied; mall-ai 仓 `scripts/check-ai-mesh.sh`（2027-01-01 迁移） |
| Typed outbox event schema | done | every current core outbox event type has a typed schema in `internal/platform/events`; `outbox.Append` validates payloads and rejects unknown event types; registry-completeness test included |
| OpenAPI/proto/TS consistency | done | `make contract-check` runs proto guard, typed event tests, bidirectional admin/gateway route parity and regenerates TS with a clean-diff check |
| Migration runner lock/failure marking | done | see P0.1b |

## P3-0: prerequisites

| Item | Status | Evidence |
|---|---|---|
| Full core outbox event typed registry | done | `internal/platform/events/registry.go`; `outbox.Append` validates every payload; unknown event types fail closed |
| OpenAPI/proto/TS contract gate | done | `make contract-check` runs proto guard, event schema tests, admin/gateway route parity and generated TS freshness |
| Production backup/rollback scope | decided | [ADR 0004](adr/0004-p3-0-contract-and-production-scope.md): production backup/rollback is a gate for production enablement, not for P3 design/UAT; split stays off |
| P3 implementation | P3-1 released 2026-12-20; remaining gated by Spec/ADR | SPEC-0032 / ADR-0050 AI Turn/turn-scoped Action v1 released (`AI-TURN-ACTION-01-R1`); quantity split/cost, carrier provider, multi-warehouse seckill remain gated |

## P3: deferred product/AI work

Released 2026-12-20:

- AI Turn/Action protocol v1 — [SPEC-0032](../specs/0032-ai-turn-action-protocol/spec.md) / [ADR-0050](adr/0050-ai-turn-action-protocol.md), release `AI-TURN-ACTION-01-R1`; canonical merged into SPEC-0007 v1.1.0 and SPEC-0006 v1.1.0.

Not started:

- RAG versioned release/recovery work beyond the existing dev RAG
- quantity-level warehouse split
- warehouse cost/optimization allocator
- carrier integration
- multi-warehouse seckill

## Strict definition of done (for reopening)

A task may be marked done only when all of the following hold:

1. The invariant is stated and tested for success, failure, retry, duplicate and
   restart paths; a happy-path E2E is not enough.
2. The code has one authoritative state/action path; compatibility shims are
   explicitly temporary and have removal criteria.
3. Recovery is durable and observable: metrics, alerts, replay/repair procedure.
4. Migration/rollback is rehearsed on a production-like profile, or the item is
   explicitly labelled "not production-ready" and cannot be counted as done.
5. UAT with dev secrets/mock payment is labelled UAT, never production.

Under this definition P3-0 is complete: core events are schema-validated, the
contract gate is enforced, and production backup/rollback scope is explicitly
decided in ADR 0004. P3 implementation remains blocked by the product/AI
Spec+ADR gates, not by contract or code prerequisites.

## Verification snapshot

```text
make verify                 OK, proto baseline 744
make test-integration       per-package DBs, all listed suites ok
go test -race -p 1          order/fulfillment/aftersales/admin ok
dev Playwright              9 passed
UAT                         single E2E, split E2E, split UI, admin split,
                            concurrency and group refund passed
C                           functional dev+UAT; production split off
```

## Recommended next order

1. Migrate remaining legacy outbox events to typed structs and add a complete
   proto/OpenAPI/TS conformance gate.
2. P3 only after those contract/governance items close.

P3-8 live Prometheus firing coverage completed 2026-12-20: SPEC-0027 / `ALERT-COVERAGE-01-R1` (23/23 firing tests + registry guard).


## 2027-01-01 AI Runtime v2 / 2A note

- SPEC-0039（AI Chat 上下文会话绑定）已停止并按 [mall-governance pilot](https://github.com/lWoHvYe/mall-governance/blob/main/pilots/ai-2a/ai-2a-pilot-plan.md) / mall-ai ADR-0002 supersede；AI 域 canonical specs 已迁入 mall-ai 仓；AI Runtime v2 阶段 1–4 + 前置闸已 Release（2027-01-02）：`AI-RUNTIME-V2-01-R1`（SPEC-0040）、`AI-STREAM-V2-01-R1`（SPEC-0041，C-B `contracts/ai v1.1.0`）、`AI-SESSION-V2-01-R1`（SPEC-0043，C-A v1.2.0）、`AI-HITL-V2-01-R1`（SPEC-0045，C-B v1.3.0）、B4 `AI-GUARDRAILS-01-R1`（SPEC-0044）与阶段 5 前置两闸（pilot §10.29/§10.30）；本仓仅汇总/指针。**本仓 cross-repo brief 接收**：BFF 客户端超时对齐 + Start 竞态已于 2027-01-02 经本仓 bug extension `bff-ai-timeout` 代码与本地验证闭环（真栈 UAT 验收待补）（HITL unary 30s `WithoutCancel`；UI 仅 done 后启用发起审核；SPEC-0022 §3 已同步；brief：mall-ai `specs/0045-hitl-v2/cross-repo/bff-ai-timeout.md`；真栈 UAT E2E 同 head×2 留阶段 5 联合阶段环境可用时执行）；storefront-ai-context SSR route-mock 绕过测试债仍在册。下一候选：阶段 5 `AI-AGENT-SPLIT-01`（SPEC-0046，mall-ai 主体；human 决定）。
