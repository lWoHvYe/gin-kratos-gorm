# Identity — as-is module contract（draft，R3 backfill）

| 项 | 值 |
|---|---|
| status | draft（R3；**IDENTITY-SEC-01 code/chart implemented**；待安全测试/B/人类批准） |
| owner | lead |
| version/base | 0.2 / `fb14195` |
| scope | users/roles/refresh_tokens/addresses; password/JWT/token_version; admin user status; login limiter |
| non-goals | password reset/MFA/SMS/email; BFF/UI; payment/order AC |
| ADR | ADR-0001（BFF→gRPC trust）；无新 ADR |

## 1. Trust boundary（must be explicit）

- Identity gRPC runs AuthMiddleware on protected methods; `IDENTITY_AUTH_REQUIRED` defaults true. Gateway/admin BFF propagate the user JWT in outgoing metadata. Public Register/Login/Refresh/Logout remain unauthenticated.
- Identity also checks admin role on `ListUsers/SetUserStatus` and self/admin on user methods; BFF remains the public role gate.
- Consequence: direct protected gRPC without a valid JWT/token_version is rejected; NetworkPolicy remains defense-in-depth.
- **C1 已实现 2026-12-13**：JWT metadata + Identity interceptor + `IDENTITY_AUTH_REQUIRED`（chart/compose 默认 true）；安全测试/B 未完成，故仍 draft。

## 2. Security invariants

- Password hash: bcrypt; length check is **bytes** (8–72), not Unicode chars; hash never returned/logged.
- Access JWT: HS256, issuer + expiry required; refresh: 32 random bytes, stored as hash, one-time rotation.
- Refresh reuse: serial reuse returns `invalid or expired refresh token`; concurrent update loser returns `refresh token already used`.
- Logout revokes **all** refresh tokens for the token owner and bumps `token_version`; access tokens are rejected by gateway/interceptor.
- Disable revokes all user refresh tokens and increments `token_version`; every `SetUserStatus` (ACTIVE or DISABLED) increments `token_version`.
- Gateway runs `requireActive` on all authed routes; strict revalidation on high-risk/admin routes; active cache TTL 5s.
- Last active admin guard locks all active admin rows in id order before counting; concurrent disables serialize.
- Register assigns hardcoded `role_id=2` (`user`), relying on seed order; no runtime role admin path.
- Address mutation locks user row; at most one default; delete default promotes earliest remaining.
- Login limiter fail-open on Redis error; no outage metric/alert (known gap).

## 3. Ownership

| State | Writer | Read-only |
|---|---|---|
| users.status/token_version | Identity SetUserStatus | gateway/admin BFF |
| refresh_tokens.revoked_at | Identity login/refresh/logout/disable | none |
| user_addresses.is_default/version | Identity address tx | Order/BFF |
| roles/user_roles | Identity seed (role_id=2) | gateway |
| phone | no unique/verified writer | Order/BFF |

## 4. APIs/errors

Register/Login/Refresh/Logout/GetUser/address CRUD/ListUsers/SetUserStatus.
Errors: `username already exists`, `invalid username or password`, `account disabled`, `too many login attempts`, `invalid or expired refresh token`, `refresh token already used`, `refresh token is required`, `account is not active`, `address not found`, `cannot disable the last active admin`, validation messages; BFF: role/self-disable.

## 5. AC

| AC | behavior | check ref | status |
|---|---|---|---|
| I1 | password byte length 8–72 / bcrypt / check | `platform/auth/auth_test.go` | 有引用（仅 helper；未覆盖 72/never-plaintext；Identity/2026-12-31） |
| I2 | register unique username + user role_id=2 | no service test | 未验证（Identity/2026-12-31） |
| I3 | login ACTIVE only; same invalid error; limiter | `identity/limiter_test.go`; no login service test | 有引用（仅 limiter；Identity/2026-12-31） |
| I4 | refresh one-time rotation/reuse/expiry | no service test | 未验证（Identity/2026-12-31） |
| I5 | logout revokes all refresh + bumps token_version | no service test | 未验证（Identity/2026-12-31） |
| I6 | disable revokes all/bumps version; last-admin serialized by active-admin row locks | no service test | 未验证（Identity/2026-12-31） |
| I7 | JWT HS256/issuer/expiry/type | `platform/auth/auth_test.go` | 有引用（Identity/2026-12-31） |
| I8 | gateway requireActive/cache 5s/strict high-risk | no dedicated test | 未验证（gateway/2026-12-31） |
| I9 | address ownership/default/delete promote | no service test | 未验证（Identity/2026-12-31） |
| I10 | BFF admin role/self-disable; direct protected gRPC requires JWT/admin/self | admin tests/BFF only；identity auth policy tests | 未验证（BFF/Identity/2026-12-31） |

## 6. Known gaps

| Gap | owner/expiry |
|---|---|
| Only limiter test; no register/login/refresh/address/admin integration/race | Identity, 2026-12-31 |
| Protected gRPC auth implemented; no service integration/race tests | Identity, 2026-12-31 |
| Last-admin row-lock fix needs race test | Identity, 2026-12-31 |
| Logout all-refresh behavior needs integration test | Identity, 2026-12-31 |
| role_id=2 hardcoded/seed-order dependent; no FK | Identity, 2026-12-31 |
| limiter fail-open; no metric/alert | Identity/ops, 2026-12-31 |
| phone not unique/verified | Product/Identity, 2026-12-31 |

## 7. Exceptions/recovery

- Redis limiter down: fail-open + warn; no block; alert gap.
- Identity DB down: login/refresh/address fail with internal/unauthenticated; no fallback.
- Refresh race: one winner; loser gets already-used.
- Disable/logout: eventual access-token validity until expiry (cache 5s); no immediate JWT revocation.
- Last-admin race: no DB guarantee; ops must audit active admins.

## 8. Compatibility/rollback

- As-is spec; no schema/code change.
- Rollback: none; changes to trust/auth need new ADR.

## 9. Backfill confidence

- High: password helper, JWT parse, address SQL, limiter.
- Medium: gateway cache/strict wiring.
- Low/unverified: refresh rotation race, last-admin concurrency, direct gRPC authz, logout scope, role seed dependency.
