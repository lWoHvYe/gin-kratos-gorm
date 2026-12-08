# ORDER-SPEC-018-T4 plan（R2；A2 全链路并发）

| 项 | 值 |
|---|---|
| change_id | `ORDER-SPEC-018-T4` |
| 级别 / 风险层 | 测试/证据（R2；无生产代码） |
| base | `062cef7` |
| outcome | 两个并发 `CreateOrder` 同 `(user_id, client_request_id)`：都走到 DTM Submit（fake 模拟 Inner 插入），DB 唯一键只允许一单；输家返回赢家订单，不重复建单 |
| scope | 新增 `order/create_idempotency_race_test.go`；SPEC-0018 A2 ref / gap #1；无生产代码 |
| verification | `-race -count=5`；反证：去唯一键 → 两单；去赢家查询 → 输家报错而非赢家 |
| deadline | 2026-12-12 |
| blockers | 无 |
| follow_ups | B1 排序/LIMIT/每分钟、B2 瞬时失败仍留 gap #4 |

## 方案

- fake `dtmgimp.Dtm/Submit` 成功时按 `CreateOrderInnerRequest` 插入订单（模拟 Inner branch），用生产同款 `uk_orders_user_client_request` 让第二个插入失败；失败方 `CreateOrder` 走赢家查询返回首单。
- `GetQuote` 故意延迟，确保两个请求都先通过幂等查询、都提交 DTM，制造真实竞态。
