# Identity — as-is module contract (draft, backfill)

| 项 | 值 |
|---|---|
| status | draft（backfill；待契约 B/人类批准） |
| owner | lead |
| version/base | 0.1 / `fb14195` |
| scope | users/roles/refresh_tokens/addresses; password/JWT/token_version; admin user status; login limiter |
| non-goals | password reset/MFA/SMS/email; BFF/UI; payment/order AC |
| ADR | none（as-is；认证协议沿用现有 auth 平台） |

## 1. Security invariants

- Passwords are bcrypt hashes; 8–72 chars; never returned/logged.
- Access token: HS256, issuer + expiry required; refresh token: 32 random bytes, hash stored, one-time rotation.
- Logout/disable revokes refresh tokens; disable increments `token_version`; gateway revalidates high-risk writes.
- Last active admin cannot be disabled; register always assigns `user`, never `admin`.
- Address mutations lock the user row; at most one default; delete default promotes earliest remaining.
- Login limiter fail-open on Redis error; this is a known risk, not a safety guarantee.

## 2. Ownership

| State | Writer | Read-only |
|---|---|---|
| users.status/token_version | Identity admin | gateway/order BFF |
| refresh_tokens | Identity login/refresh/logout | none |
| user_addresses/default | Identity address tx | Order/BFF |
| roles/user_roles | Identity seed/admin | gateway |

## 3. APIs/errors

Register/Login/Refresh/Logout/GetUser/address CRUD/ListUsers/SetUserStatus.
Errors: `username already exists`, `invalid username or password`, `account disabled`, `too many login attempts`, `invalid or expired refresh token`, `refresh token already used`, `address not found`, `cannot disable the last active admin`.

## 4. AC

| AC | behavior | check ref | status |
|---|---|---|---|
| I1 | password length/hash/check; never plaintext | `platform/auth/auth_test.go` | — |
| I2 | register unique username + user role | `identity/service_test.go` 不存在 | 未验证（Identity/2026-12-31） |
| I3 | login ACTIVE only; wrong password same error; limiter | `identity/limiter_test.go`；service path无测试 | 未验证（Identity/2026-12-31） |
| I4 | refresh one-time rotation/reuse/expiry; logout revoke | no service test | 未验证（Identity/2026-12-31） |
| I5 | disable increments token_version/revokes refresh; last admin guard | no service test | 未验证（Identity/2026-12-31） |
| I6 | address ownership/default uniqueness/delete promote | no service test | 未验证（Identity/2026-12-31） |

## 5. Known gaps

- 1 test file only; security paths lack integration/race tests.
- limiter fail-open and no outage metric.
- phone not unique/verified; no reset/MFA (non-goals).
- gateway token-version cache TTL/staleness not specified.
