# ORDER-SPEC-018-T1 plan（R2；SPEC-0018 批次 1 测试收口）

| 项 | 值 |
|---|---|
| change_id | `ORDER-SPEC-018-T1` |
| 级别 / 风险层 | 测试/证据（R2；无行为/接口/schema 变更） |
| base | `c832ef1`（SPEC-0018 approved 之后） |
| outcome | 关闭 SPEC-0018 批次 1 缺口：A1 receiver 上限、A6 Inner expire_at、C1 refund_state 矩阵、C2 ship 正例、C3 单/多组兼容矩阵均有可复跑断言 |
| scope | `internal/services/order/{service_test.go,action_policy_test.go}`；SPEC-0018 AC 引用/known gaps 更新；无生产代码 |
| verification | focused tests + `make lint-new BASE_SHA=c832ef1`；负例/边界覆盖；复核者独立复跑 |
| deadline | 2026-12-11 |
| blockers | 无 |
| follow_ups | A2/A3/A4/A5/B1/B2 仍 `未验证`（批次 2/3） |

## 变更

- `TestNormalizeCreateOrder`：增加 receiver name/phone/address 上限（65/33/256）负例。
- `TestRecordFromInnerExpireAt`：Inner `expire_at_unix` 覆盖 + 默认 now+15m。
- `TestAvailableActionsRefundStateMatrix`：status × refund_state 的代表性组合（含 COMPLETED×REFUNDING），断言 after-sale 去除、receive 保留。
- `TestGroupActionsRequireOpenPermitAndNoFullRefund`：开放 permit → ship；REVOKED/全退 → 无 ship；SHIPPED → receive（全退仍保留 receive、去 after-sale）。
- `TestActionCompatibilityProjection`：单组无后缀、多组组级 `*_group:<no>` + typed group_actions、不泄漏订单级 group action。
- SPEC-0018：AC-A1/A6/C1/C2/C3 补 check ref；known gaps #5–#8 关闭。

## 非目标

- 不改生产代码/接口/schema；不处理 A2/A3/A4/A5/B1/B2（批次 2/3）；不改 0001/0002/0016。

## stop_conditions

- 测试暴露与 SPEC-0018 行为不符 → 停，先改 Spec/裁决，不迁就实现。
- 需要新增生产行为 → 停，另立 change。

## 已知限制

- 仍为单元/纯函数级；A3/A4/A5 的 DTM/e2e 证据不在本批。
