# Identity — as-is module contract（draft，R3 backfill）

| 项 | 值 |
|---|---|
| status | **approved 1.0.0（backfill；human 2026-12-13；AC 状态保守）** |
| owner | lead |
| approved_by | human 2026-12-13 |
| version/base | 1.0.0 / `c9d02e5`（含 IDENTITY-SEC-01 `425898a..c9d02e5`） |
| scope | users/roles/refresh_tokens/addresses; password/JWT/token_version; admin user status; login limiter |
| non-goals | password reset/MFA/SMS/email; BFF/UI; payment/order AC |
| ADR | ADR-0001（BFF→gRPC trust）+ ADR-0035（Identity service auth，implemented） |

## 0. Clarify decisions

| ID | decision | status/date |
|---|---|---|
| C1 | Identity service auth via JWT metadata + interceptor | accepted 2026-12-13 |
| C2 | BFF + Identity double-layer admin/self checks | accepted 2026-12-13 |
| C3 | admin role row mutex + active admin row locks + role_id index | accepted 2026-12-13 |
| C4 | logout-all + token_version bump (valid token only) | accepted 2026-12-13 |

## 1. Trust boundary（must be explicit）

- Identity gRPC runs AuthMiddleware on protected methods; `IDENTITY_AUTH_REQUIRED` defaults true. Gateway/admin BFF propagate the user JWT in outgoing metadata. Public Register/Login/Refresh/Logout remain unauthenticated.
- Identity also checks admin role on `ListUsers/SetUserStatus` and self/admin on user methods; BFF remains the public role gate.
- Consequence: direct protected gRPC without a valid JWT/token_version is rejected; NetworkPolicy remains defense-in-depth.
- **C1 已实现 2026-12-13**：JWT metadata + Identity interceptor + `IDENTITY_AUTH_REQUIRED`（chart/compose 默认 true）；安全集成测试已补；B 未完成，故仍 draft。

## 2. Security invariants

- Password hash: bcrypt; length check is **bytes** (8–72), not Unicode chars; hash never returned/logged.
- Access JWT: HS256, issuer + expiry required; refresh: 32 random bytes, stored as hash, one-time rotation.
- Refresh reuse: serial reuse returns `invalid or expired refresh token`; concurrent update loser may return `refresh token already used` or invalid/expired (timing-dependent).
- Logout requires a currently valid refresh token; then revokes **all** refresh tokens for the owner and bumps `token_version`. Invalid/expired/revoked tokens are no-op. Access tokens are rejected by gateway/interceptor.
- Disable revokes all user refresh tokens and increments `token_version`; every `SetUserStatus` (ACTIVE or DISABLED) increments `token_version`.
- Gateway runs `requireActive` on all authed routes; strict revalidation on high-risk/admin routes; active cache TTL 5s.
- Last active admin guard locks the admin role row, then active admin users; concurrent disables serialize via the role row.
- Register assigns hardcoded `role_id=2` (`user`), relying on seed order; no runtime role admin path.
- Address mutation locks user row; at most one default; delete default promotes earliest remaining.
- Login limiter fail-open on Redis error; no outage metric/alert (known gap).

## 3. Ownership

| State | Writer | Read-only |
|---|---|---|
| users.status/token_version | Identity SetUserStatus | gateway/admin BFF |
| refresh_tokens.revoked_at | Identity login/refresh/logout/disable | none |
| users.token_version | Identity disable **and logout-all** | gateway/interceptor |
| user_addresses.is_default/version | Identity address tx | Order/BFF |
| roles/user_roles | Identity seed (role_id=2) | gateway |
| phone | no unique/verified writer | Order/BFF |

## 4. APIs/errors

Register/Login/Refresh/Logout/GetUser/address CRUD/ListUsers/SetUserStatus.
Errors: `authentication is required`, `insufficient role`, `identity does not match`, `username already exists`, `invalid username or password`, `account disabled`, `too many login attempts`, `invalid or expired refresh token`, `refresh token already used`, `refresh token is required`, `account is not active`, `address not found`, `cannot disable the last active admin`, validation messages; BFF: role/self-disable.

## 5. AC

| AC | behavior | check ref | status |
|---|---|---|---|
| I1 | password byte length 8–72 / bcrypt / check | `platform/auth/auth_test.go` `TestPassword` | 有引用（helper only；Identity/2026-12-31） |
| I2 | register unique username + user role_id=2 | no service test | 未验证（Identity/2026-12-31） |
| I3 | login ACTIVE only; same invalid error; limiter | `identity/limiter_test.go`; no login service test | 有引用（仅 limiter；Identity/2026-12-31） |
| I4 | refresh one-time rotation/reuse/expiry; logout/refresh race no survivor | `identity/security_integration_test.go` `TestRefreshRotationAndLogoutAll`/`TestRefreshLogoutConcurrentNoSessionSurvives`（捕获并验证 rotated token） | 有引用（rotated token 捕获；race 顺序未强制；CI 已接入；Identity/2026-12-31） |
| I5 | logout revokes all refresh + bumps token_version; old/expired no-op; DB errors fail | `identity/security_integration_test.go` `TestLogoutOneSessionRevokesAllAndBumpsVersion`/`TestOldRefreshLogoutDoesNotKillNewSession`/`TestExpiredRefreshLogoutIsNoop` | 有引用（测试存在；logout-all/expired 未接入 CI；Identity/2026-12-31） |
| I6 | disable revokes all/bumps version; last-admin serialized by role-row mutex | `identity/security_integration_test.go` `TestLastAdminConcurrentDisableKeepsOne` | 有引用（last-admin race test；CI 已接入；Identity/2026-12-31） |
| I7 | JWT HS256/issuer/expiry/type | `platform/auth/auth_test.go` `TestJWTRejectsIssuerExpiryTypeAndAlg` | 有引用（manager Parse 负例；nbf/alg none 未测；本地未复跑；Identity/2026-12-31） |
| I8 | gateway requireActive/cache 5s/strict high-risk | `gateway/core_test.go` `TestActiveCacheAndStrictBypass`/`TestGatewayActiveCheckFailsClosedWithoutIdentity` | 有引用（gateway cache hit/strict bypass/fail-closed；5s TTL 未直接断言；gateway/2026-12-31） |
| I9 | address ownership/default/delete promote | `identity/address_integration_test.go` `TestAddressOwnershipAndDefaultPromotion` | 有引用（CI 已接入；promotion 仅单剩余地址；Identity/2026-12-31） |
| I10 | BFF admin role/self-disable; direct protected gRPC requires JWT/admin/self/version | `identity/auth_policy_test.go`/`auth_middleware_test.go`/`TestAuthMiddlewareRejectsStaleTokenVersion` | 有引用（auth policy/middleware tests；stale-version 未接入 CI；BFF self-disable 未测；Identity/2026-12-31） |

## 6. Known gaps

| Gap | owner/expiry |
|---|---|
| Address/admin-list tests absent；middleware negative tests exist | Identity, 2026-12-31 |
| Refresh/logout race test does not capture rotated token (no-survivor proof incomplete) | Identity, 2026-12-31 |
| Protected gRPC auth implemented; middleware no-token/version-mismatch test still missing | Identity, 2026-12-31 |
| Last-admin race test added; production-like deadlock/lock-range evidence missing | Identity, 2026-12-31 |
| Logout rotation/old-token bomb tests added; logout+refresh concurrent race still missing | Identity, 2026-12-31 |
| role_id=2 hardcoded/seed-order dependent; no FK | Identity, 2026-12-31 |
| limiter fail-open; no metric/alert | Identity/ops, 2026-12-31 |
| phone not unique/verified | Product/Identity, 2026-12-31 |

## 7. Exceptions/recovery

- Redis limiter down: fail-open + warn; no block; alert gap.
- Identity DB down: login/refresh/address fail with internal/unauthenticated; no fallback.
- Refresh race: one winner; loser gets already-used.
- Disable/logout: token_version bump + gateway/interceptor DB check rejects access tokens; cache may delay up to 5s on cached routes.
- Last-admin race: serialized by admin role row + active user row locks; ops still audits.

## 8. Compatibility/rollback

- IDENTITY-SEC-01 adds code/chart/migration 0006; rollback: disable `IDENTITY_AUTH_REQUIRED` or roll back the identity change; schema index is additive.
- Trust/auth semantics need ADR-0035.

## 9. Backfill confidence

- High: password helper, JWT parse, address SQL, limiter.
- Medium: gateway cache/strict wiring.
- Medium: refresh rotation, logout-all, last-admin race now have integration tests; direct gRPC middleware negative tests and refresh/logout concurrent race remain unverified.
- Low: role seed dependency, phone uniqueness, limiter fail-open.
