# Research: 支付通道生产校验

Date: 2026-12-30
Change: `PAYMENT-CHANNEL-PROD-VALIDATION-01`

## R1. Where the production gate belongs

**Decision**: Add the fail-fast gate in the shared configuration loading path
(`internal/platform/config`), after the existing `validateSecrets` checks and
before any service-level resource initialization. The three command entrypoints
(`cmd/payment`, `cmd/gateway`, `cmd/seckill`) already call `config.Load` before
`initialize`/`NewApp`; failing there guarantees no listener, DB/Redis/NATS
client, worker, or payment-intent write. If `CONFIG_ETCD_PATH` is set, the
existing etcd overlay read may precede the gate; it does not initialize
service resources. Both `validateSecrets` and the new gate must use the
immutable `Load(service)` argument as the startup identity, not the
etcd/env-overwritable `Config.Service` label; otherwise an overlay
`service: order` could bypass the gate and the existing payment/seckill
secret scope checks.

**Rationale**: A payment-intent or mock-route handler guard would allow the
services to listen and serve other endpoints, which contradicts the human
choice of startup fail-fast and would require resource initialization. A
shared config guard also prevents three command implementations drifting.
Existing security errors must keep their precedence: a non-dev environment
with `PAYMENT_MOCK_ENABLED=true` must still report the mock-flag rejection;
the payment service with mock disabled and no `PAYMENT_SECRET` must still
report the missing-secret error. The new provider error is reached only after
those checks pass and still never opens service resources. The etcd overlay
may change `Config.Service` for logging/display, so keying security decisions
on that mutable field would be a configuration-defined bypass.

**Alternatives rejected**: per-command checks (easy to miss/bypass and three
copies); only hiding the mock-pay route (gateway checkout and the seckill
worker still create mock intents); only checking inside
`Payment.CreateIntent` (services would start and expose listeners/other APIs;
human selected startup fail-fast); checking `PaymentMockEnabled` alone (it is
already false in non-dev but there is no real provider).

**Evidence**: `cmd/payment/main.go`, `cmd/gateway/main.go`,
`cmd/seckill/main.go` call `config.Load` before their resource initializers;
`internal/platform/config/config.go` already owns `Env`, `PaymentMockEnabled`,
`PaymentSecret`, and `validateSecrets`; its `etcdFile.Service`/`applyEtcd`
can overwrite `Config.Service`; the K8s chart wires `CONFIG_ETCD_PATH` for
every service; `config_ha_test.go` covers current production secret/mock
rules.

## R2. Services in scope and current payment entrypoints

**Decision**: Gate `payment`, `gateway`, and `seckill` in non-dev by their
immutable startup identity (`Load(service)` argument/binary entrypoint);
the overlay `Config.Service` label is not authority.

**Rationale**: Current production `Payment.CreateIntent` callers are
`internal/services/gateway/checkout_handlers.go` and
`internal/services/seckill/worker.go`; `internal/services/payment` is the
intent/callback service; `internal/services/gateway` also exposes the opt-in
mock-pay route. These are the current services that create, present, or accept
payment intent capability. Other services are not payment-intent creators in
the current tree and must not gain mock payment capability through this change.
Current commands pass the binary's service name into `config.Load`; an
overlay service label is therefore not the process identity.

**Residual**: If a future code change adds another payment-intent creator, it
must be added to the same provider gate in that change; this ADR/spec does not
create a general provider registry. The runbook states this.

## R3. No real provider and no non-dev placeholder

**Decision**: This build implements no real payment provider/SDK. Non-dev
payment capability always fails while the only provider is dev-only mock. Do
not add a `PAYMENT_PROVIDER`/`PAYMENT_CHANNEL` user setting that pretends to
enable production, and do not allow a non-mock placeholder channel.

**Rationale**: There is no production provider to call, no real pay URL, no
provider callback signature/verification contract, and no refund/settlement
integration for one. Allowing a non-mock string would let services start while
the system still returns `mock://` pay URLs and cannot collect money. Human
chose startup fail-fast and accepted that production payment is unavailable
until a real provider change.

**Future provider boundary**: A real provider needs a new approved Spec/ADR
covering provider selection/configuration, channel identity, callback
authentication, URL/payment flow, refunds, settlement, failure handling and
real tests. That change must explicitly replace or revise this gate and the
ADR; merely adding a flag that turns off the failure is not acceptable.

**Alternatives rejected**: adding a dormant non-mock config (false production
readiness); enabling mock in non-dev (`PAYMENT_MOCK_ENABLED=true` already
forbidden); relying on a secret to imply safety (the code still defaults to
mock and callers still use `MOCK`); implementing a real provider now (out of
scope, no provider/SDK decision/credentials).

## R4. Dev behavior and channel constants

**Decision**: Keep the current dev mock path unchanged: `PaymentMockEnabled`
remains opt-in for the gateway mock-pay route; the payment default and
gateway/seckill mock channel code remain for dev; no payment/refund/settlement/
recovery protocol changes. In non-dev these mock constants are unreachable
because the three services do not start.

**Rationale**: The user explicitly selected dev retention. The hardcoded dev
channel values are a future-provider integration concern (a future provider
must supply its own channel and callback contract), not a reason to refactor
payment domain code in this production-blocking change. The guard prevents
them from becoming an executable non-dev path. `APP_ENV` unset/empty
retains the existing default `dev`; production deployments must set it
explicitly and must not rely on the default or mislabel the environment as
`dev`.

## R5. Errors, startup proof, and tests

**Decision**: Config returns a deterministic error that names the immutable
startup service identity and environment and states that no production payment
provider is available and mock payments are dev-only. Test the matrix at
`config.Load`, including a negative etcd overlay/`applyEtcd` test that sets
`Config.Service` to another value and exercises the same validation seam
without a live etcd, and add a real process smoke that builds the three
binaries and runs them in a non-dev environment with a clean environment
(etcd variables cleared), otherwise-valid secrets and intentionally unreachable
DB/Redis/NATS endpoints, asserting non-zero exit and the provider error rather
than a connection error. Update existing production-config tests that
previously expected gateway/seckill/payment to load successfully; preserve the
production mock-default-off assertion through a lower-level seam or a
non-gated production service load instead of deleting it. Keep a non-payment
production service test to show the gate is scoped.

**Rationale**: A config helper test alone could miss a command that changes
its startup order; a real binary smoke verifies the fail-fast promise. The
smoke needs no DB/NATS/Redis because the guard fails before initialization,
which also proves service resources were not reached. The etcd overlay read
can precede the gate, so the smoke clears it. Existing dev service tests use
real dependencies where needed and remain the retained-behavior evidence.

**Evidence to inspect/update**: `internal/platform/config/config_ha_test.go`
(existing production payment/seckill/gateway tests),
`internal/platform/config/seckill_reconcile_test.go`, command entrypoints, and
the `payment`/`gateway`/`seckill` service test suites.

## R6. Operator truthfulness and documentation

**Decision**: Add a dedicated runbook and update payment/HA/ops documentation
to state that this build intentionally refuses non-dev payment startup; it has
no real provider. Do not describe production HA as payment-ready while this
gate exists. `APP_ENV=dev` is not a production authorization; mislabeling it is
an operator/configuration error and must be called out, as must leaving
`APP_ENV` unset/empty (existing default `dev`). Document that the startup gate
does not stop pre-change non-dev instances that are already serving: in a
rolling update, new pods fail and cannot become ready, so operators must stop,
drain and remove old `payment`/`gateway`/`seckill` instances before/with the
rollout and expect payment unavailability. Rolling back restores old
mock-capable startup and is only allowed under approved operational control;
the Release record records this limitation, and no zero-mock-intent claim is
allowed before old instances are gone. Also point gateway/seckill service docs
to the runbook.

**Rationale**: A fail-fast guard that operators misdiagnose as a database or
network outage is an incident amplifier. The docs must distinguish expected
production unavailability from a broken deployment and must provide rollback
guidance that does not silently restore mock payments. Without an explicit
old-instance stop/drain procedure, a failed rollout could leave mock-capable
old pods serving while operators believe the new gate is active.

## R7. Risk tier

**Decision**: Author proposes high-risk: payment/security entrypoint and
production availability. The change must use full Spec Kit plus independent
PRE-REVIEW/CODE-REVIEW and human Release. No real provider/SDK may be claimed.
