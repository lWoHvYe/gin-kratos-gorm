# ADR-0035（draft）— Identity service authentication

- Status: accepted for implementation（human 2026-12-13）；code/chart implemented；contract B pending
- Context: ADR-0001 lets every gRPC service trust BFF `user_id/admin`. Identity is reachable directly (K8s Service, tests) and `ListUsers/SetUserStatus` trust fields; BFF-only admin check is insufficient.
- Decision:
  1. Gateway/admin BFF propagate the original user JWT in outgoing gRPC metadata (`authorization: Bearer ...`); no new internal secret.
  2. Identity server interceptor validates the JWT (issuer/expiry/HS256) for user/admin methods; public Register/Login/Refresh/Logout remain unauthenticated by design; Logout may validate refresh.
  3. User methods (`GetUser/address`) require `claims.UserID == req.user_id` or `admin` role; admin methods require `admin` role.
  4. Enforce only when `IDENTITY_AUTH_REQUIRED=true`; rollout BFF propagation first, then enable in UAT; rollback flag false.
  5. NetworkPolicy remains defense-in-depth.
- Consequences: direct gRPC without token fails for protected methods; health/readiness unaffected; tests need token/metadata; no change to JWT format.
- Residual: public Register/Login/Refresh/Logout unauthenticated; shared `JWT_SECRET` in every service means compromised pods can forge tokens; NetworkPolicy/mTLS remain primary controls; login limiter fail-open; phone/role seed gaps.
