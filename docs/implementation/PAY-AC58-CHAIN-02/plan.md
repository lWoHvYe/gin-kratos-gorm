# PAY-AC58-CHAIN-02 plan（按 ADR-0014 重置；R3 契约 + 实现）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-CHAIN-02` |
| 级别 | **契约 + 实现变更**（事件增组字段；AfterSales 按组/剩余建单） |
| 风险层 | R3（契约 + 资金） |
| base | `a2a77dd`（重置点） |
| 契约 | `docs/adr/0014-dispute-resolved-group-scope.md`（Proposed；人类批准后 Accepted） |
| 阶段 | 契约 Accepted（2026-11-30）；实现完成待 R3 |

## 目标（按 ADR-0014）

1. Fulfillment 的 `shipment.dispute_resolved` 带 `fulfillment_group_no`（+ `dispute_id/status/resolved_at_unix`）。
2. AfterSales 按组取订单行，按 **INV-47/AC-64 行剩余**建 `REFUND_ONLY`/`REQUESTED` 售后单；剩余为 0 不建单+告警。
3. 多组订单两组各一张单、额度互不侵占；缺组 fail-closed；reopen 不重复退。

## 非目标

- 不自动审批/打款；不改 receipt/shipment 事实；不新增金额/运费公式（沿用 INV-47/AC-64 与既有 responsibility 规则）。
- 不做 CHAIN-03 四服务 harness（独立 change）。

## 实现步骤（契约批准后）

1. producer：resolve 时读 `shipments.fulfillment_group_no` 写入 payload；
2. registry：`shipmentEvent` 增 `dispute_id/resolved_at_unix`（不新增必填）；
3. consumer：按组过滤订单行；用 `after_sale_items` 历史汇总计算行剩余；剩余 0 跳过+告警；缺组多组 fail-closed；
4. 测试：多组两组各一张（金额=组行剩余）、缺组 fail-closed、reopen 用剩余、key 长度；
5. 证据 + 独立 R3（契约与实现同一 reviewer）。

## stop_conditions

- 契约未批准 → 不实现。
- 行剩余口径与 `validateAgainstOrder` 无法一致 → 停，回 ADR。

## 允许/禁止路径

- 允许：`internal/services/{fulfillment,aftersales}`、`internal/platform/events`、`internal/platform/inventoryfail`?（不需要）、对应测试、`docs/**`。
- 禁止：其他服务、`migrations/**`、`api/**`、Spec/ADR 正文（ADR 由本 change 修订）。

## 已知限制（owner/expiry）

- 历史无组事件：单组按整单剩余；多组 fail-closed。owner `lead`；2026-12-31。
- registry 必填收口延后。owner `lead`；2026-12-31。
