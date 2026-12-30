# Contract: 支付生产启动门禁

Date: 2026-12-30
Change: `PAYMENT-CHANNEL-PROD-VALIDATION-01`
Spec: [../spec.md](../spec.md)

## Startup/configuration contract

For `payment`, `gateway`, and `seckill`:

| Condition | Required behavior |
|---|---|
| `APP_ENV=dev` | existing startup succeeds under existing dev requirements; mock behavior retained. If `APP_ENV` is unset/empty, the existing default is `dev`; production must set `APP_ENV` explicitly (trusted deployment configuration). |
| `APP_ENV` is anything other than `dev`, otherwise valid configuration, `PAYMENT_MOCK_ENABLED=false`, `PAYMENT_SECRET` set where required, existing security checks pass | fail-fast before listeners/DB/Redis/NATS/worker/payment-intent creation; error contains `no production payment provider`, the immutable binary/entrypoint service identity and the environment, and indicates mock is dev-only |
| non-dev with `PAYMENT_MOCK_ENABLED=true` | existing mock-flag rejection remains and keeps its precedence over the provider error; does not become allowed |
| non-dev payment service with mock disabled and missing `PAYMENT_SECRET` | existing secret requirement error remains and keeps its precedence; `Load` is gated by the binary identity, not by an overlay label |
| non-dev with a non-mock placeholder channel, `PAYMENT_PROVIDER`/`PAYMENT_CHANNEL` variable, or any other config override | still fail-fast; this change provides no production provider/channel override or bypass |
| etcd/config overlay sets `service` to another value (e.g. `order`) while the process entrypoint is `payment`, `gateway` or `seckill` | the overlay label does not change startup identity, the gate outcome, the error's entrypoint name, or the existing payment/seckill secret scope checks; startup still fails with the provider error |

The immutable entrypoint/binary service name and the `APP_ENV` value must be
identifiable from the provider error. The error is a startup/config error
(command exits non-zero); it is not a successful health/readiness response.
Existing `PAYMENT_MOCK_ENABLED`/`PAYMENT_SECRET` errors retain their existing
semantics and precedence; the provider error is reached only after those checks
pass an otherwise-valid non-dev configuration.

## Startup identity and config overlays

- Startup service scope MUST be derived from the immutable command
  entrypoint/`Load(service)` argument, and errors MUST name that identity.
- `Config.Service` may be overwritten by the supported etcd/config overlay and
  is only a label for logs/display. It MUST NOT be used for the startup gate or
  for the existing payment/seckill service-scoped secret checks.
- A non-dev process whose entrypoint is `payment`, `gateway` or `seckill` can
  never use an overlay `service: order` (or similar) to pass the gate. A
  negative test MUST exercise the real overlay/validation seam without a live
  etcd service.

## Provider/channel contract

- No real payment SDK/provider is implemented in this change.
- No user-facing `PAYMENT_PROVIDER`/`PAYMENT_CHANNEL` setting or non-mock
  placeholder is added.
- No mock fallback, silent downgrade, warnings-only bypass, or non-dev opt-in
  is allowed.
- The fixed dev mock path remains available only under `APP_ENV=dev`; the
  mock-pay route remains opt-in for dev.
- A future real provider must be introduced by an approved Spec/ADR with real
  provider/channel/callback/refund/settlement behavior and tests, and must
  explicitly replace or revise this gate.

## Service/resource contract

- `config.Load` completes the gate after existing security validation and
  before any command-level service resource initialization. Failing binaries
  must not create listeners, workers, DB, Redis, or NATS clients or write
  payment intents. If `CONFIG_ETCD_PATH` is set, the existing etcd overlay
  client read may occur before the gate; it cannot bypass the gate and is not
  a service resource. The process smoke clears etcd/config-ambient variables
  and uses unreachable service endpoints to prove the provider error, not a
  connection error, causes the exit.
- Non-payment services remain under their existing startup rules; they do not
  become authorized to create mock payment intents.

## Rolling update, old instances and rollback

- The startup gate only affects processes started from this build. Non-dev
  `payment`/`gateway`/`seckill` instances from the pre-change build that are
  already running are not stopped, drained, fenced or instrumented by this
  change and may still accept/create mock intents.
- In a non-dev rolling update, new pods fail at `config.Load` and cannot
  become ready; a standard rollout can therefore leave the old mock-capable
  instances serving indefinitely. The operator MUST stop, drain and remove
  the old non-dev instances before or with the rollout (or otherwise prevent
  them from serving). Payment unavailability during that transition is the
  expected consequence; zero mock intents must not be claimed before the old
  instances are gone.
- Rolling back the code restores the old mock-capable startup. Rollback is
  permitted only under approved operational control; it must not be used to
  re-expose mock payments in non-dev. There is no runtime disable switch in
  this change for old instances.
- The runbook, deployment docs and Release record MUST state this limitation
  and the operator procedure; this change does not automate pod
  stop/drain/removal.

## Unchanged payment contracts

- No proto/API route/field changes; no new gRPC or HTTP handler semantics.
- Payment intent amount/channel/idempotency, callback signature/amount/status,
  callbacks uniqueness, refunds, settlement tasks, and outbox ownership are
  unchanged.
- No schema/migration/event/consumer changes.
