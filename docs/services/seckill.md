# Seckill service

Status: S3 plus S4 hardening (activity lifecycle, inventory bucket, Redis Lua
admission, durable holds/expiry, JetStream order worker, fixed-price order
creation and payment intent, cancellation projection, DLQ publish, report-only
reconciler). Production load/HA/WAF remain open.

> **Production payment startup (SPEC-0037, 2026-12-30):** this build has no
> real production payment provider. In non-`dev` environments the `seckill`
> process fails at `config.Load` with `no production payment provider ...`; its
> worker mock-payment path is therefore unreachable there. `dev` keeps mock
> behavior. An etcd/config `service` label cannot bypass the gate. See the
> [production startup runbook](../runbooks/payment-production-validation.md).

## Ports

- gRPC: `9010`
- health: `9110`
- database: `mall_seckill`
- Redis: shared Redis today; production should use a dedicated HA Redis
- inventory dependency: `inventory:9003`

## S1 API

Admin BFF routes:

```text
GET  /api/admin/v1/seckill/activities
POST /api/admin/v1/seckill/activities
GET  /api/admin/v1/seckill/activities/:id
PUT  /api/admin/v1/seckill/activities/:id
POST /api/admin/v1/seckill/activities/:id/publish
POST /api/admin/v1/seckill/activities/:id/pause
POST /api/admin/v1/seckill/activities/:id/warmup
GET  /api/admin/v1/seckill/activities/:id/stock
```

`publish` is deliberately idempotent:

1. allocate the DB bucket in inventory;
2. set status `READY` or `ACTIVE` depending on server time;
3. write `seckill:{id}:meta` and `seckill:{id}:stock` to Redis.

`pause` releases only the unsold (`available`) bucket. `held`/`sold` are not
silently returned; that policy belongs to the order/refund flow.

The scheduler activates `READY` activities at `start_at` and ends/releases
`READY`/`ACTIVE` activities at `end_at`. It runs in every replica; the status
update is a conditional compare-and-set, so duplicate work is harmless.

## S1 data

- `mall_seckill.seckill_activities`
- `mall_seckill.seckill_qualifications` (reserved for S2)
- `mall_inventory.seckill_stocks`
- `mall_inventory.seckill_stock_ledger`

Inventory allocation increments `inventory_stocks.reserved` so normal sales
cannot consume the seckill bucket. Release decrements only the unsold part.

## S2 admission

Customer routes (through gateway):

```text
GET  /api/v1/seckill/activities/:id
POST /api/v1/seckill/activities/:id/reserve
GET  /api/v1/seckill/qualifications/:token
```

- The Redis Lua script checks ACTIVE status, per-user marker and stock, then
  decrements stock once.
- The token is deterministic HMAC(activity,user,version), so an idempotent retry
  returns the same token without touching stock.
- After Redis admission, inventory `HoldSeckillStock` moves one unit from
  `available` to `held`; the qualification row is persisted in `mall_seckill`.
  If the DB step fails, the exact token's Redis stock and DB hold are released.
- `go-redis/redis_rate` limits attempts per user (10/min).
- A 30-second expiry worker releases `ISSUED` qualifications past
  `expires_at`, returning both the Redis unit and the DB held unit.
- S2 intentionally does not publish an order command yet. The qualification
  remains `ISSUED`; S3 adds JetStream and `CreateSeckillOrder`.

The public reserve endpoint returns `202 Accepted`; sold-out is `409`, rate
limit is `429`, and Redis/NATS unavailability is `503`.

## Implemented after S2

- JetStream command publishing and the durable order worker
  (`CreateSeckillOrder`).
- Payment intent creation and the C-end seckill page.
- Opt-in reconciliation repair (default off), DLQ publish/replay and sold-out short cache.

Remaining gaps are tracked in active Spec/ADR and [roadmap-status](../roadmap-status.md).

## Observability

Prometheus counters exposed on the seckill health/metrics port:

```text
mall_seckill_admissions_total{result=accepted|existing|sold_out|sold_out_cached|not_warm|not_active|rate_limited}
mall_seckill_order_commands_total{result=succeeded|dlq}
mall_seckill_reconcile_mismatch_total{reason=invariant|redis_db|redis_missing}
```

The S4 reconciler now has an opt-in repair path. `SECKILL_RECONCILE_REPAIR_ENABLED` defaults to `false`; off means report-only for every mismatch (including missing keys). When explicitly enabled, a MySQL named lock (`seckill:reconcile`) selects one reconciler per round and the service:

- scans READY/ACTIVE activities and reports inventory bucket invariants and Redis/DB differences;
- repairs only `Redis > DB available`, via a Redis Lua CAS that preserves the original TTL (PTTL must be positive; invalid TTL fails closed);
- rebuilds only a missing stock key (`redis.Nil`) with NX and the existing warmup TTL; it never recreates `meta`/`users`/`tokens` or qualifications;
- records a durable pending attempt before every Redis write in `mall_seckill.seckill_reconcile_attempts` and updates the same row to `SUCCEEDED`/`ABANDONED`/`FAILED` (unknown stays `PENDING`);
- never writes Inventory stock/ledger or calls Hold/Release; `Redis < DB available` is report-only.

Rollback is `SECKILL_RECONCILE_REPAIR_ENABLED=false` (report-only); additive migration `migrations/seckill/0005_reconcile_attempts.sql` is required before deployment. Alerts should page on `redis_db`, `redis_missing` and `invariant`; inspect the attempt table for repair outcomes.
