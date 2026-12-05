# RECON-04 plan（R3 code-only；④ after-sale 创建投影）

| 项 | 值 |
|---|---|
| change_id | `RECON-04` |
| 级别 / 风险层 | 实现（R3 code-only；ADR-0005 §11.1 ④ + Amendment 1 已批；无迁移/proto/AC 变更） |
| base | `ae26d3f`（RECON-03 之后） |
| outcome | ④ 从“退款完成投影”改为“after-sale 创建投影”：Order 消费 `shop.aftersale.created.v1`，在缺货 `RESOLVED_REFUND` case 上尽早点写 `refund_after_sale_no`；24h 内仍为空才报差异，消除“退款未完成即误报” |
| deadline | 2026-12-15（D-02） |
| blockers | 无（事件 `aftersale.created` 已在 typed registry；`group_no` 在 shortage 系统退款事件中非空） |
| done_when | ① 新 consumer 单测：created → 写 after_sale_no；重复/异组/非 RESOLVED_REFUND 不写；② ④ 用例：created 投影存在时不报、缺失时按 24h 报；③ `go build`/`vet`/`lint-new` 0；④ 复核者独立复跑 |

## 范围

- `internal/services/order/aftersale_consumer.go`：新增 `RunAfterSaleCreatedConsumer` + `applyAfterSaleCreated`，订阅 `shop.aftersale.created.v1`，只更新 `status=RESOLVED_REFUND AND refund_after_sale_no=''` 的缺货 case；幂等（仅空值写一次）。
- `cmd/order/main.go` 接线。
- ④ 语义不变（仍以 `refund_after_sale_no=''` + `updated_at < 24h` 判缺失），但投影提前到创建，避免退款 pending 的假阳性。
- 测试：consumer 正/负例；RECON-01 ④ 用例保持（created 投影视为 after_sale_no 已置位）。

## 非目标

- 不改 AfterSales 事件/表；不做历史回填（部署前已创建但未完成的 case 仍走 completion 投影）。
- 不加迁移/列；不做 Admin/指标/告警（RECON-05/06）、超时注入（RECON-07）。

## stop_conditions

- `aftersale.created` 的 `group_no` 在 shortage 退款路径为空 → 停，需 AfterSales 补字段。
- 需要改 AfterSales 状态机/事件 → 停，回 ADR。

## 审阅（2026-12-05，reviewer-recon-04：PASS，0 blocker）

- N1：ADR §18.6/`docs/contracts.md` 仍写“completed 时更新 case”；created 投影使字段置位提前，需 Architect 补一句/addendum（owner Architect）。
- N2：已补 `TestAfterSaleCreatedRemovesEquationFourDiff` 联动用例（created → ④ 消失，且回拨 `updated_at` 排除时间戳因素）。
- N3：新 durable 默认 `DeliverAll`，会重放 7d 内 created；**>7d 的 pending case 才需一次性 SQL 回填**（plan 原表述已修正）。
- N4：D-02 行移除 RECON-04，剩余 RECON-05/06/07。
- N5：无真实 NATS 端到端/多副本/重启/跨日；RECON-02 N3 仍 open。
- N6：consumer 仅用 `group_no` 区分系统缺货退款；当前只有 shortage 路径写 group_no，若未来其他 producer 赋 group_no 需 `source` 强判别。
- N7：`createSystemRefund` 在空 items/非零 `effective<=0` 时 return nil 不发 created，④ 仍会报；非本 change 引入。

## follow_ups

- 历史 case 回填：created 消费者默认重放 7d；>7d 的 pending case 才需一次性 SQL；RECON-05/06/07。
