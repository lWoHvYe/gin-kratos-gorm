# Payment production startup validation (fail-fast)

This runbook records the production payment boundary introduced by
[SPEC-0037](../../specs/0037-payment-channel-production-validation/spec.md) /
[ADR-0054](../adr/0054-payment-production-provider-gate.md) on 2026-12-30.
It is an operator procedure, not a second specification.

## Current fact: there is no real payment provider

The payment implementation in this repository is mock-only. It has no real
payment SDK/provider, no real pay URL and no real callback/refund integration;
`pay_url` is `mock://...`. Therefore this build refuses to start the payment
capability in any non-`dev` environment:

- `payment`, `gateway` and `seckill` (the current payment-intent entrypoints
  and payment service) must fail at `config.Load`;
- the failure happens before listeners, DB/Redis/NATS clients, workers or any
  payment-intent write;
- production payment is **unavailable** until a separate, approved real-provider
  Spec/ADR implements and verifies it.

This is intentional. Do not treat the error as a transient outage and do not
retry it into a mock-only success.

## What you will see

The provider gate runs after the existing security validation, so existing
errors keep their meaning and precedence. In order, the relevant checks are:

1. `PAYMENT_SECRET` is required when the payment service has mock payments
   disabled;
2. a non-dev environment rejects `PAYMENT_MOCK_ENABLED=true`;
3. non-dev requires a real `JWT_SECRET`, and `seckill` requires its own
   distinct `SECKILL_TOKEN_SECRET`;
4. when those checks pass, the provider gate emits:

```text
no production payment provider is available for <service> in APP_ENV=<env>; mock payments are dev-only
```

`<service>` is the binary/startup entrypoint (`payment`, `gateway` or
`seckill`), and `<env>` is the configured non-`dev` value. The process exits
non-zero (the command entrypoints panic/exit on the configuration error).

If you see `PAYMENT_SECRET`, `PAYMENT_MOCK_ENABLED` or `SECKILL_TOKEN_SECRET`
instead, fix that configuration error per the existing security contract; the
provider gate will still reject an otherwise-valid non-dev start. Setting
`PAYMENT_MOCK_ENABLED=false` or supplying a secret does not make production
payment available.

If `CONFIG_ETCD_PATH` is set, the existing etcd overlay read may occur before
the gate and can itself fail if etcd is unavailable. That is still a failed
startup, not a production-payment authorization. Clear etcd variables when
reproducing the guard.

## Startup identity and config overrides

The startup security identity is the immutable command entrypoint passed to
`config.Load(service)`; errors use that identity. The `service` field in an
etcd/config overlay, and the resulting `Config.Service` value, are only
labels for logs/display. Setting an overlay such as `service: order` on a
non-dev `payment`, `gateway` or `seckill` process does **not** bypass the gate,
change the error's entrypoint name, or skip the existing payment/seckill secret
scope checks.

There is no `PAYMENT_PROVIDER`, `PAYMENT_CHANNEL`, non-mock placeholder, hidden
override or runtime switch in this change. `APP_ENV=dev` is the only mock
environment; it is not a production authorization. An unset or empty
`APP_ENV` retains the existing default `dev`, so production deployments must
set `APP_ENV` explicitly. Mislabeling a shared environment as `dev` is an
operator/configuration error and must not be used as a workaround.

## Dev and UAT behavior

`dev` (and the existing UAT deployment, which uses `APP_ENV=dev`) keeps the
mock payment path: mock-pay route remains opt-in, payment callbacks/refunds/
settlement and seckill worker mock/recovery behavior are unchanged. No real
provider or SDK is required for dev tests.

Useful checks:

```bash
go test ./internal/platform/config -run 'Payment|Production' -count=1
make test-payment-production-guard
```

The smoke target builds the three real binaries and runs them with a clean
non-dev environment, etcd variables cleared, valid test secrets and
intentionally unreachable DB/Redis/NATS endpoints. It asserts each exits with
the provider error, not a connection error.

## Non-dev rollout: old instances must be stopped

The startup gate only affects processes started from this build. A
`payment`, `gateway` or `seckill` process from the pre-change build that is
**already running** in non-dev is not stopped, drained, fenced or
instrumented by this change. Such an old instance can still accept/create
mock intents and expose the old payment routes.

In a non-dev rolling update, new pods fail at `config.Load` and cannot become
ready. A standard rollout that waits for new readiness can therefore leave the
old mock-capable instances serving indefinitely. Before or with the rollout:

1. under the approved change window, stop, drain and remove the pre-change
   non-dev `payment`, `gateway` and `seckill` instances (for example, scale the
   old workloads to zero and confirm no old pods remain) so they can no longer
   serve;
2. expect payment unavailability during the transition;
3. do not claim zero mock intents until the old instances are confirmed gone.

This change does not automate pod stop/drain/removal and does not provide a
runtime switch for old instances. Other services (order, admin, etc.) are not
in this startup gate; their continuing to start does not make payment
available. No direct gRPC/HTTP mock payment path exists because the three
payment-capable processes are not running.

## Rollback

Rolling back the code/image restores the old mock-capable startup behavior.
That is permitted only under approved operational control; do not use rollback
to re-expose mock payments outside `dev`. Record the rollback decision and keep
the affected non-dev instances stopped/drained as required by the approved
operation. Database/data rollback is not required or automatic: this change
adds no schema, migration, event or payment-state change.

## Future real provider

A real payment provider requires a new approved Spec/ADR (and its own
high-risk review) covering provider selection/configuration, channel identity,
pay URL/checkout flow, callback authentication, refunds, settlement, failure
handling and real tests. It must explicitly replace or revise this gate and
ADR-0054; a single flag that disables the failure is not acceptable. The
production HA profile is not payment-ready while this gate is the build's
capability fact.

## Related

- [SPEC-0037](../../specs/0037-payment-channel-production-validation/spec.md)
- [Production payment gate contract](../../specs/0037-payment-channel-production-validation/contracts/production-payment-gate.md)
- [ADR-0054](../adr/0054-payment-production-provider-gate.md)
- [Payment service](../services/payment.md)
- [Production HA profile](../production-ha.md)
