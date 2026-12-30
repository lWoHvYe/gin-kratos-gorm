# Quickstart: 支付生产启动门禁 validation

Date: 2026-12-30
Change: `PAYMENT-CHANNEL-PROD-VALIDATION-01`

This is a validation guide, not a second specification. The behavioral contract
is [contracts/production-payment-gate.md](./contracts/production-payment-gate.md).

## Prerequisites

- Go 1.27.x and repository modules.
- A local disposable environment for the retained dev payment/gateway/seckill
  tests where those tests need MySQL/Redis/NATS; follow the existing service
  test harnesses/Makefile targets.
- No real payment provider, credentials or SDK are required for the new guard
  checks.

## Configuration and process checks

```bash
# Config matrix: non-dev fail-fast for payment/gateway/seckill; existing errors;
# etcd/overlay service-label cannot bypass
go test ./internal/platform/config -run 'Payment|Production' -count=1

# Real binaries: production/non-dev startup must fail before resource init
./scripts/payment-production-guard-smoke.sh
# or, once the Makefile target is added:
make test-payment-production-guard
```

Expected:

- production/non-dev `payment`, `gateway` and `seckill` fail with a clear
  “no production payment provider” error and non-zero exit;
- existing mock-flag and payment-secret rejections still occur where their
  conditions apply;
- an overlay/config `service` label set to another service does not change the
  startup identity, gate outcome, error's entrypoint name, or secret checks;
- no listeners, DB/Redis/NATS clients, or payment-intent rows are created by
  these failing starts.

## Retained dev regression

```bash
go test ./internal/services/payment ./internal/services/gateway -count=1
go test ./internal/services/seckill -count=1   # with existing real-dep env when running integration suites
```

The existing mock-pay/checkout/worker/payment callback/refund/settlement/
recovery tests must remain green in dev. Do not change their expected behavior
to satisfy the production gate.

## Manual operator check

Read `docs/runbooks/payment-production-validation.md`. Confirm that deployment
material does not advertise production payment as available, and that the
runbook states enabling `PAYMENT_MOCK_ENABLED`, supplying a placeholder
non-mock channel, a `PAYMENT_PROVIDER`/`PAYMENT_CHANNEL` override or an etcd
overlay `service` label does not bypass the gate. Confirm it also states that
production must set `APP_ENV` explicitly: `APP_ENV=dev` (and the default when
unset/empty) selects the dev/mock path by design, so mislabeling production as
`dev` is an operator/configuration error and not a production authorization.
Confirm the runbook requires stopping, draining and removing already-running
pre-change non-dev `payment`/`gateway`/`seckill` instances before/with rollout
and states that the startup gate does not stop those old instances; rolling
back restores old mock-capable startup only under approved operational control.

## Evidence to attach at handoff

- exact base/head and config/process smoke outputs;
- updated production config tests and their red-first/pass results;
- the etcd/overlay service-label negative test result;
- retained dev payment/gateway/seckill regression outputs;
- `go vet`, `gofmt`, `git diff --check`, governance check;
- confirmation of no schema/proto/event/migration changes and no real
  provider/SDK introduced;
- runbook/Release statement that production payment is unavailable until a
  separate real-provider change, including the old-instance rollout limitation.
