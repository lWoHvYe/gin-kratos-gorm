# Data Model: 支付通道生产校验

Date: 2026-12-30
Change: `PAYMENT-CHANNEL-PROD-VALIDATION-01`

## No persistent-data or schema change

This change does not add, remove or alter tables, columns, indexes,
migrations, events, or persisted configuration. `payment_intents`,
`payment_callbacks`, refunds, settlement tasks, outbox rows and seckill
qualification data retain their existing owners and semantics.

## Startup/config entities

| Entity | Current source | Contract in this change |
|---|---|---|
| Startup service identity | immutable `Load(service)` argument / binary entrypoint | `payment`, `gateway`, `seckill` are the current payment-capable startup entrypoints; startup scope, error name and existing payment/seckill secret checks use this identity, never the overlay label |
| Config service label | `Config.Service` (may be overwritten by etcd overlay) | label for logs/display only; changing it via overlay (`service: order` etc.) MUST NOT change the gate outcome or startup scope |
| Environment | `APP_ENV` → `Config.Env` | only `dev` may use the mock provider; any other value is production-blocked for the three services. Unset/empty `APP_ENV` retains the existing default `dev`; production must set it explicitly (trusted deployment config). |
| Mock flag | `PAYMENT_MOCK_ENABLED` → `Config.PaymentMockEnabled` | existing non-dev rejection preserved; no non-dev bypass |
| Callback secret | `PAYMENT_SECRET` → `Config.PaymentSecret` | existing payment-service requirement when mock is disabled preserved |
| Production provider capability | code/build fact | no real provider exists in this change; the gate is intentionally fail-closed and not operator-configurable |

### Startup matrix

| Env | Service | Other required config | Result |
|---|---|---|---|
| non-dev | payment | valid JWT/secret, `PAYMENT_SECRET` set, mock disabled | fail-fast: no production payment provider |
| non-dev | gateway | valid JWT/secret, mock disabled | fail-fast: no production payment provider |
| non-dev | seckill | valid JWT + distinct seckill token secret, mock disabled | fail-fast: no production payment provider |
| `dev` | payment/gateway/seckill | existing dev config | existing mock behavior retained |
| non-dev | order/admin/catalog/etc. | their existing production config | not blocked by this gate; they are not current payment-intent creators and cannot gain mock payment |
| non-dev | payment/gateway/seckill with etcd overlay setting `service: order` | otherwise-valid config | fail-fast still applies using the binary/entrypoint identity; overlay label is not startup identity |
| any | payment/gateway/seckill old running instance | pre-change build already serving | not stopped by this startup gate; operator must stop/drain/remove old non-dev instances before/with rollout |

The production capability is not stored in DB/Redis and has no new runtime
state. It is a configuration/startup decision only.
