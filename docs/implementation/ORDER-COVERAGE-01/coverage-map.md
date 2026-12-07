# ORDER-COVERAGE-01 — order 行为覆盖图（discovery，非规范）

| 项 | 值 |
|---|---|
| 日期 | 2026-12-07 |
| base | 当前 HEAD（`425345c` 之后） |
| 范围 | `internal/services/order/**` 的对外 RPC、worker、事件、状态；只做覆盖判定，不写 AC/代码 |
| 非目标 | 不重写 SPEC-0002/0001/0016；不把“覆盖”当“已验证”；不覆盖 gateway/admin BFF 内部 |
| 结论 | 订单主链路已被 0001/0002/0016 覆盖；**4 个切片无权威 AC**：下单 saga、过期扫描、action policy、pricing 确认 worker；reconciliation 属 ADR-0005 §11 的独立域 |

## 1. 行为覆盖表

| # | order 行为 | 入口（代码/事件） | 现有权威 | 覆盖 | 缺口/备注 |
|---|---|---|---|---|---|
| 1 | 下单校验/拆量/选仓/quote 绑定 | `CreateOrder`、`CreateOrderInner`、`checkout` 预览 | SPEC-0001 §6.1–6.3/§9；ADR-0027/SPEC-0017（quote 权威） | 行为覆盖 | 无 order 侧 AC 归属；quote 失败/重算由 0001/0017 约束 |
| 2 | **下单 DTM saga/幂等/补偿** | `CreateOrder`→`submitCreateSaga`；inventory reserve + order inner | ADR-0005（设计）；无 Spec AC | **gap** | 需要 AC：同 client_request_id 幂等、branch 失败补偿、部分成功、崩溃恢复 |
| 3 | 订单生命周期/状态迁移 | `orders.status`、`CancelOrder`、`MarkPaid`、shipment consumer | SPEC-0002 §5.1；SPEC-0001 §7.1 | 覆盖 | 状态机有定义；取消竞态见 #4 |
| 4 | 取消（PENDING_PAYMENT 唯一胜者） | `CancelOrder`/`CancelOrderInner` | SPEC-0002 AC-46 | 覆盖 | — |
| 5 | **过期扫描** | `RunExpiry`/`expire` | SPEC-0002 仅一句“过期扫描按现有规则取消” | **gap** | 无 AC：扫描条件、批量、CAS、释放预留、失败重试 |
| 6 | 支付确认/结算/TCC/零元 | `MarkPaid`、`Tcc*`、`SettleZero` | SPEC-0002 AC-39–45/47/51/65/67/68；ADR-0007 | 覆盖 | AC-62/69/71 仍 `有引用`（状态债，非覆盖缺口） |
| 7 | 发货许可/BlockShipment | `AuthorizeShipment`、`BlockShipmentForRefund`、permit 表 | SPEC-0002 §4.4/§5.2；SPEC-0001 §7.2/§7.4 | 覆盖 | — |
| 8 | 收货/自动确认 | shipment received consumer、`ConfirmReceipt` 投影 | SPEC-0002 §4.7；SPEC-0001 §6.8 | 覆盖 | — |
| 9 | 缺货 4h/48h/二选一 | `RunShortageWorker`、`ReportGroupShortage`、`ChooseShortageResolution` | SPEC-0002 §4.6/§5.4 | 覆盖 | D-01 C 端已接线；AC 状态见 0002 |
| 10 | 退款准入/承诺/释放 | `AdmitRefund`、`refund_admission.go`、`refund_commitment_release.go` | SPEC-0002 §4.5/§4.9/§5.7/§5.10；AC-50/62/69/71/72 | 覆盖 | AC-62/69/71 仍 `有引用` |
| 11 | 退款 case/执行/复核/correction | `RefundCase*`、`refund_*consumer` | SPEC-0016 AC-F1..F31；SPEC-0013/0015 | 覆盖 | F 全 `有引用`（SCOPED-PASS），非覆盖缺口 |
| 12 | **order action policy（服务端 action 列表）** | `settlement.go` 的 `availableActions`/`groupActions`；BFF/前端消费 | SPEC-0001 §7.5 只定义投影，未见 action 列表 AC | **gap** | 需要 AC：action 推导单一来源、状态/退款/组维度、旧客户端兼容 |
| 13 | 订单读模型/统计 | `GetOrder`/`ListOrders`/`GetOrderStats`、`shipment_status` | SPEC-0001 §7.5/AC-25/27/27A；0002 状态投影 | 覆盖（部分） | `GetOrderStats`/admin 聚合无 AC；读模型细节需 discovery |
| 14 | **pricing 确认 worker/task** | `RunPricingConfirmationWorker`、`pricing_confirmation_tasks` | SPEC-0017（quote）；order worker 无 AC | **gap** | 需要 AC：task 创建、lease/重试、失败可见性、与 quote 的关系 |
| 15 | 日终对账 | `RunReconciliation`、`GetReconciliation` | ADR-0005 §11（实现见 RECON-01..09）；无 Spec AC | 域外/后续 | 不属 order lifecycle；建议独立 `SPEC-00xx-reconciliation` 或挂 ADR-0005 |
| 16 | legacy 解析/ops replay | `Get/Resolve/ResumeLegacyResolution`、ops RPC | SPEC-0002 AC-63/§5.8 | 覆盖 | — |
| 17 | AfterSale 投影/事件 | `RunAfterSaleConsumer`/`RunAfterSaleCreatedConsumer` | SPEC-0002 §5.3/§5.4；SPEC-0016 | 覆盖（部分） | created 投影是新行为（RECON-04），0002/0016 未写；可并入 #12/#13 或 0018 |

## 2. 结论

- **已覆盖主干**：状态机（#3）、取消（#4）、支付/结算（#6）、许可（#7）、收货（#8）、缺货（#9）、退款准入（#10）、退款 case（#11）、legacy（#16）。
- **无权威 AC 的切片**：**#2 下单 saga、#5 过期、#12 action policy、#14 pricing 确认 worker**；#13 统计/读模型部分、#17 after-sale created 投影为次级未覆盖。
- **不建议回填 0002**（已冻结，规则 4：新范围进新 spec）；这些切片应进 **SPEC-0018-order-lifecycle**（delta），并显式“不复制 0001/0002/0016 的 AC”。

## 3. 建议的 SPEC-0018 范围（待人类批准）

| 组 | AC 候选 | 风险 | 说明 |
|---|---|---|---|
| A | 下单 saga：同 client_request_id 幂等、branch 失败补偿、部分成功/崩溃恢复 | 高（跨服务/资金前置） | 需 ADR-0005/0027 引用；不改 0001 拆量 AC |
| B | 过期扫描：扫描条件、批量上限、CAS 取消、预留释放、失败重试/告警 | 中高（库存） | 与 AC-46 边界写清 |
| C | action policy：唯一推导、状态/组/退款维度、兼容旧 action | 中（BFF/前端） | 引用 0001 §7.5 |
| D | pricing 确认 worker：task 幂等/lease/重试/失败可见性 | 中 | 引用 SPEC-0017 quote |
| E | 可选：after-sale created 投影、GetOrderStats | 低-中 | 若 discovery 确认 |

建议 **A+B+C** 作为 0018 首版（3 AC 组，R3 上限内）；D/E 视 discovery 结果并入或拆。

## 4. 未知/需 discovery 确认

- #1/#2 的 DTM 幂等/compensation 是否已有隐式契约（ADR-0005 某节）；
- #5 过期是否在 `RunExpiry` 之外还有 admin/ops 入口；
- #12 action 列表是否被 0002 §5.1 的状态迁移隐含覆盖；
- #14 pricing task 是否属于 SPEC-0017 的实现范围（0017 status：code pending）；
- #15 reconciliation 是否单独立 Spec（当前 ADR-0005 §11 + RECON plan）。
