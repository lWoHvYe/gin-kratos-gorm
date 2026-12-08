# ORDER-SPEC-018-T3 plan（R2；A3/A4/A5 DTM harness）

| 项 | 值 |
|---|---|
| change_id | `ORDER-SPEC-018-T3` |
| 级别 / 风险层 | 测试/证据（R2；无生产代码/接口/schema） |
| base | `cc974fb`（T2 之后） |
| outcome | A3 saga 提交内容（branch/header/TTL/失败释放）有直接断言；A4 CancelInner 补偿（PENDING 取消/已 PAID 拒绝/幂等）与 A5 Inner（branch-only/幂等/同 tx 写/outbox）用真实 DTM barrier context 断言 |
| scope | 新增 `order/create_saga_test.go`、`order/dtm_branch_test.go`；SPEC-0018 A3/A4/A5 引用；无生产代码 |
| verification | focused tests + `-race` + lint；反证：去 branch header / 去 PAID 守卫 / 去 branch 业务写 |
| deadline | 2026-12-12 |
| blockers | 无 |
| follow_ups | 真实 DTM 服务端全链路仍由 `scripts/e2e-phase15.sh` 覆盖；A2 全链路并发、B1 排序/LIMIT 仍留 gap |

## 方案

- **A3**：fake `dtmgimp.Dtm/Submit` gRPC server 捕获 `dtmgpb.DtmRequest`，断言 saga steps/bin payloads/TTL/header/30s/3 retry；失败返回 Unavailable，断言 coupon unlock 与错误。
- **A4/A5**：用 `dtmgrpc` 的 gRPC metadata（`dtm-gid/trans_type/branch_id/op`）+ 真实 `dtm_barrier.barrier` 表构造 branch ctx，直接调用 `CreateOrderInner`/`CancelOrderInner`；断言 branch-only、同 tx 写入、幂等重放、PAID 拒绝。
- 测试内创建 `dtm_barrier` 库表（与 `migrations/order/0001_init.sql` 一致），唯一 gid 隔离。

## 非目标

- 不启动真实 DTM 服务端；不验证 DTM 的 TimeoutToFail/分支重试调度；不改生产代码；不覆盖 A2/B1 剩余 gap。
