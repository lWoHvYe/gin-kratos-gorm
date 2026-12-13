# SPEC-BACKFILL-IDENTITY-01 plan

| 项 | 值 |
|---|---|
| change_id | `SPEC-BACKFILL-IDENTITY-01` |
| 级别 | 治理/回填（R2；安全高风险） |
| Spec | 新 `specs/0019-identity/spec.md`（as-is） |
| base | `fb14195` |
| outcome | identity 模块 as-is 契约：用户/角色/地址/refresh token/token_version/限流/管理员的边界、所有权、接口、错误、安全不变量、AC/check ref；不复制 order/payment AC |
| done_when | ① security invariants；② ownership/state；③ API/error；④ AC/check ref（缺失标未验证）；⑤ 契约 B、人类批准 |

## 非目标

- 不改认证协议/JWT/密码策略；不新增 MFA/短信/邮箱；不做 BFF。
- 不声称 AC 已验证；1 个测试文件不足以覆盖安全路径。
