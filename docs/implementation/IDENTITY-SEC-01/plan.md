# IDENTITY-SEC-01 plan（R3）

> 人类 2026-12-13 选择“先修安全再批准 identity backfill”。本 change 不改 backfill Spec 状态；identity 仍 draft。

| 项 | 值 |
|---|---|
| change_id | `IDENTITY-SEC-01` |
| 级别 | R3（认证/权限安全） |
| Spec | SPEC-0019 draft；ADR-0001 amendment |
| base | `425898a` |
| outcome | 关闭 identity 的 trust boundary/admin authz/last-admin race/logout scope 四个安全缺口；再加 identity backfill B |

## Clarify（open）

| ID | 决策 | 选项 |
|---|---|---|
| C1 | gRPC trust | **B 选定 2026-12-13：service auth interceptor + JWT metadata propagation；ADR-0035 draft** |
| C2 | admin authz | **选定 2026-12-13：BFF + Identity 双层（B）** |
| C3 | last-admin | **选定 2026-12-13：admin role 行互斥 + active admin 行锁 + role_id 索引** |
| C4 | logout | **选定 2026-12-13：撤全部 refresh + bump token_version** |

## Tasks

| # | task | AC→check | 状态 |
|---|---|---|---|
| T1 | ADR-0035 identity service auth（JWT metadata/interceptor/flag） | R3 | draft |
| T2 | Identity service auth/admin authz（按 C1/C2） | security tests | code done；policy + integration tests added；B pending |
| T3 | last-admin 并发保护 + race test | security tests | code + two-admin test done；CI wiring added |
| T4 | logout scope 按 C4 + test | security tests | code + logout-all/old/expired tests done |
| T5 | token_version/cache TTL/negative tests | gateway/identity | partial；middleware negative/cache test pending |
| T6 | identity backfill B | SPEC-0019 | blocked |

## 非目标

- 不做 MFA/SMS/password reset；不改密码/JWT 算法；不做 BFF/UI。
