# PAY-AC58-CHAIN-02 plan（R3 code-only；争议成立 → 售后流程）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-CHAIN-02` |
| 级别 | 实现变更（AfterSales 新消费者；无新契约） |
| 风险层 | R3 code-only（事件契约已存在；AC-58 已批准） |
| base | `3a2f774` |
| 依据 | SPEC-0002 AC-58；`shipment.dispute_resolved` 事件（registry；payload 含 `source`）；`docs/implementation/PAY-AC58-CHAIN-01/`（半段 harness） |
| 决策 | 人类 2026-11-29：争议成立 → 建"仅退款、待审"售后单（不自动打款） |

## 目标

AfterSales 订阅 `shop.shipment.dispute.resolved.v1`；`source=RESOLVED_UPHELD` 时按订单已支付金额创建一张 **REFUND_ONLY、待审** 售后单（幂等：`client_request_id=DISPUTE:<order>:<shipment>`）。`RESOLVED_REJECTED` 无操作。不回滚 Fulfillment 的 receipt/shipment 事实。

## 非目标（修订）

- 事件字段按 ADR-0005 §18.8 补齐（`dispute_id/status/resolved_at_unix`），属对齐已批准契约，不是新契约。


- 不自动审批/退款（由运营走正常流程）。
- 不改 Fulfillment 的事实；不扩 harness（`PAY-AC58-CHAIN-03`）。
- 零元单不走本消费者（AC-67 所有）。

## 模型表

| 事实 | 所有者 | 后置 | 触发 | 权威 |
|---|---|---|---|---|
| `after_sales` 行 | AfterSales | 1 张 REFUND_ONLY、待审、金额=已支付 | dispute_resolved(UPHELD) | AC-58 |
| `client_request_id` | AfterSales | `DISPUTE:<order>:<shipment>` 唯一 | 同上 | 幂等 |
| receipt/shipment | Fulfillment | 不变 | — | AC-58 |

## AC→检查

| 检查 | 期望 |
|---|---|
| UPHELD | 建 1 张待审 REFUND_ONLY，金额=order.paid_cent |
| 重复投递 | 仍 1 张（client_request_id 幂等） |
| REJECTED | 无操作 |
| 零元/非 PAID 后状态 | 零元跳过；状态校验由 CreateAfterSale 负责 |

## baseline_impact

- 新增 `internal/services/aftersales/dispute_consumer.go` + `cmd/aftersales/main.go` 一行 wiring + 测试；无迁移/Spec/ADR/proto。

## stop_conditions

- 需要事件 payload 增字段/新契约 → 停，升级 R3 契约。
- 需要自动退款政策 → 停，回人类（已选 A：待审）。

## 允许/禁止路径

- 允许：`internal/services/aftersales/`、`cmd/aftersales/`、`docs/**`。
- 禁止：其他服务、`migrations/**`、`api/**`、Spec/ADR。

## 已知限制（owner/expiry）

- 多组订单若事件无 group_no，REFUND_ONLY 无 items 会被 `CreateAfterSale` 拒（`split orders require items`）；本 change 只覆盖单组/无组约束，拆单需 payload 扩展或 items 推导。owner `lead`；expiry 2026-12-31。
- 消费者只建单，不自动审批/退款；端到端由 CHAIN-03 harness 驱动。owner `lead`；expiry 2026-12-31。
