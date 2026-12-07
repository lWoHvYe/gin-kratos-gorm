# ORDER-SPEC-018-T2 plan（R2；SPEC-0018 批次 2：A2/B1/B2）

| 项 | 值 |
|---|---|
| change_id | `ORDER-SPEC-018-T2` |
| 级别 / 风险层 | 测试/证据（R2；无行为/接口/schema） |
| base | `1b75c05`（T1 之后） |
| outcome | A2 同 `(user_id, client_request_id)` 幂等有直接断言；B1/B2 过期扫描触发/不误伤/失败不阻塞有真实 worker 断言 |
| scope | `internal/services/order/{create_idempotency_test.go,expiry_worker_test.go}`（新增）；SPEC-0018 AC-A2/B1/B2 引用；无生产代码 |
| verification | focused tests + lint；反证（去幂等短路/改扫描条件/去掉失败容忍） |
| deadline | 2026-12-11 |
| blockers | 无 |
| follow_ups | A2 全链路并发、B1 LIMIT 100 精确断言、B2 瞬时失败注入仍缺；A3/A4/A5 批次 3 |

## 变更

- `TestCreateOrderReturnsExistingByClientRequest`：已有同键订单时 `CreateOrder` 短路返回，不依赖 pricing。
- `TestClientRequestIdIsUniqueAtRepo`：同 `(user_id, client_request_id)` 第二次插入被 DB 唯一键拒绝。
- `TestRunExpiryCancelsOnlyExpiredPendingOrders`：过期 PENDING 取消；未来 PENDING/已 PAID 不动（等完整 tick 后断言）；REFUNDING 过期单按 `expire_at` 排序在前，失败 warn 且同批后续单仍取消；断言状态/日志/outbox。
- SPEC-0018：AC-A2/B1/B2 补 ref（部分覆盖注明）；gap #1/#4 更新。

## 非目标

- 不做 A3/A4/A5 DTM 全链路；不做 B1 `ORDER BY`/LIMIT 100/每分钟精确断言、B2 瞬时失败/下一 tick 成功（留 gap #4）；不改生产代码。

## stop_conditions

- 测试暴露扫描误伤/幂等缺陷 → 停，先修 code/裁决；不为通过改测试。
