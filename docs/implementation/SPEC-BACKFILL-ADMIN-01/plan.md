# SPEC-BACKFILL-ADMIN-01 plan（approved 2026-12-13）

| 项 | 值 |
|---|---|
| change_id | `SPEC-BACKFILL-ADMIN-01` |
| 级别 | 治理/回填（R2；admin BFF 权限/审计） |
| Spec | 新 `specs/0022-admin/spec.md`（as-is） |
| base | `735b227` |
| outcome | admin BFF as-is 契约：admin JWT/role/strict active、operator 派生、audit、下游错误、replay/AI HITL 边界；不复制领域 AC |
| done_when | ① route/auth matrix；② operator/audit；③ error/timeout；④ AC/check ref；⑤ 契约 B |

## 非目标

- 不改 admin UI；不复制 order/payment/cart 领域 AC；不做新审批模型。
- 不声称 AC 已验证；admin 测试覆盖偏少。
