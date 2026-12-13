# SPEC-BACKFILL-IDENTITY-01 plan

| 项 | 值 |
|---|---|
| change_id | `SPEC-BACKFILL-IDENTITY-01` |
| 级别 | 治理/回填（**R3**：认证/权限安全高风险） |
| Spec | 新 `specs/0019-identity/spec.md`（as-is） |
| base | `fb14195` |
| outcome | identity as-is 契约：信任边界、用户/角色/地址/refresh token/token_version/限流/管理员的边界、所有权、接口、错误、安全不变量、AC/check ref；不复制 order/payment AC |
| done_when | ① trust boundary/clarify；② ownership/state；③ API/error；④ AC/check ref；⑤ 契约 B、人类批准 |

## Clarify（open，等人类确认）

| ID | 问题 | 现状/选项 | owner |
|---|---|---|---|
| C1 | 内部 gRPC 是否继续信任 BFF 传入 `user_id/admin`？ | ADR-0001 选择 BFF 验证、服务信任；替代是 mTLS/身份 interceptor | human/architect |
| C2 | admin 授权只在 BFF 是否可接受？ | `admin` role 在 admin BFF；Identity `SetUserStatus/ListUsers` 无服务端鉴权 | human |
| C3 | last active admin 并发保护？ | 当前只锁目标行，非锁定 count；需 advisory lock/Serializable/唯一约束 | human/identity |
| C4 | logout 是否应撤销全部 refresh/access？ | 当前只撤销传入 refresh hash；access 到过期仍有效；disable 才 bump token_version | human |
| C5 | token_version/cache 语义？ | gateway 所有 authed 路由 requireActive；cache 5s；strict high-risk | human/gateway |

## 非目标

- 不改认证协议/JWT/密码策略；不新增 MFA/短信/邮箱；不做 BFF。
- 不声称 AC 已验证；1 个测试文件不足以覆盖安全路径。
