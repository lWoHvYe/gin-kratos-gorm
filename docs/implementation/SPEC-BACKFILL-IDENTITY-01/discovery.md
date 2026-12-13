# Identity as-is discovery — 2026-12-13

## Boundary

Identity owns users/roles/refresh tokens/addresses, password verification, JWT issuance, token-version invalidation, login rate limiting, admin user status. 3 prod files, 1 test file (`limiter_test.go`). High security risk; most ACs have no executable ref.

## Tables

`users(id, username unique, password_hash, nickname, phone, status ACTIVE/DISABLED, token_version)`, `roles(code unique)`, `user_roles(user_id,role_id)`, `refresh_tokens(token_hash unique, expires_at, revoked_at)`, `user_addresses(user_id, is_default, version)`.

## State ownership

| State | Writer | Read-only |
|---|---|---|
| `users.status` | Identity admin SetUserStatus | gateway/admin BFF |
| `users.token_version` | Identity status change | JWT claims / gateway |
| `refresh_tokens.revoked_at` | Identity refresh/logout/disable | none |
| `user_addresses.is_default` | Identity address tx | Order/BFF |
| roles | Identity seed/admin | gateway |

## APIs/errors

Register/Login/Refresh/Logout/GetUser/address CRUD/ListUsers/SetUserStatus.
Errors: invalid username/password, username exists, account disabled, rate limited, invalid/expired/already-used refresh, address not found, last active admin conflict, forbidden.

## Security invariants (as-is)

1. Password: bcrypt, 8–72 chars; hash never returned/logged.
2. Access JWT HS256, issuer + expiry required; refresh 32 random bytes, stored only as hash, one-time rotate.
3. Refresh reuse returns invalid/already used; logout/disable revokes all refresh tokens.
4. Disable increments `token_version`; gateway revalidates status/version on high-risk writes (cache bounded).
5. Last active admin cannot be disabled.
6. Address mutations lock user row; at most one default; delete default promotes earliest remaining.
7. Login rate limiter fail-open on Redis error (known risk).
8. Register assigns role `user`; admin role not self-assigned.

## Gaps

| Gap | owner/expiry |
|---|---|
| Only limiter test; no service integration for register/login/refresh/address/admin | Identity, 2026-12-31 |
| Rate limiter fail-open; no alert/metric for Redis outage | Identity/ops, 2026-12-31 |
| No password reset/MFA/phone verification (non-goal) | Product, 2026-12-31 |
| `phone` not unique/verified | Identity, 2026-12-31 |
| Token version cache TTL/staleness not specified in code/ops | gateway, 2026-12-31 |
