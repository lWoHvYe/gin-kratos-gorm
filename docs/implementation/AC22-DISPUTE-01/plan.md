# AC22-DISPUTE-01 plan（一页，R3）

| 项 | 值 |
|---|---|
| change_id | `AC22-DISPUTE-01` |
| 级别 | 契约 + 实现（proto 只增字段；新增网关/Admin 路由） |
| 风险层 | R3（跨服务读写 + 用户/客服入口；不涉资金/库存/迁移） |
| Spec | SPEC-0001 AC-22（historical，但 SPEC-0002 §15.2 为其当前值）；SPEC-0001 AC-23/36 不改变 |
| ADR | 无 ADR + 理由：复用既有 `OpenReceiptDispute`/`ResolveReceiptDispute` 与 `delivery_disputes`，不新增状态机/权限模型/资金动作；只增加只读投影字段与两个入口 |
| base | `0456129` |
| deadline | 2026-12-31（D3 约定，不再后延） |
| outcome | 用户能在订单详情对已送达包裹发起"未收到"争议，页面持续显示争议状态与 3 个工作日截止；客服/运营能在 Admin 给出 UPHELD/REJECTED 结论并留痕；超期未处置有 metric/alert |

## done_when

1. `Shipment` proto 只增 `dispute_id`(17)/`dispute_status`(18)/`dispute_deadline_at_unix`(19)，生成物与 TS 同步；未知/无争议为空。
2. Fulfillment `loadShipment` 左连最近一条 `delivery_disputes`，返回只读投影；不改变 receipt/AC-36 语义。
3. 网关 `POST /orders/:orderNo/receipt-disputes`（body `shipment_no/reason`）校验订单归属后调用 `OpenReceiptDispute`；越权/窗口外/已确认分别返回稳定错误。
4. Admin `POST /admin/receipt-disputes/:id/resolve`（body `resolution/reason/operator`）调用 `ResolveReceiptDispute`；Admin UI 的 Shipments 视图可看到争议并提交结论。
5. C 端订单详情：`delivery_source` 为空且未确认时显示"未收到？提交争议"；`dispute_status=OPEN` 时显示"争议处理中，客服将在 {deadline} 前答复"，不显示"已签收"；`RESOLVED_*` 显示结论痕迹。
6. Fulfillment 增加超期扫描 worker + `mall_receipt_dispute_overdue` gauge（或 counter）+ 告警规则 `MallReceiptDisputeOverdue`；promtool 用例通过。
7. 测试：gateway/admin handler（归属/越权/窗口/幂等）、fulfillment join、worker 超期、C 端 open + Admin resolve 一条 E2E（含负例：他人 shipment 403、窗口外 409/400）。
8. AC-22 交独立 R3 code B；`AC22-DISPUTE-01` 的 check refs 写入 SPEC-0002 §15.2。

## Scope / 非目标

- 做：上述 1–7；`proto` 由 `make proto` 生成；`docs/openapi` 与 `frontend/packages/api` 同步。
- 不做：UPHELD 后自动退款（仍走既有售后/AC-58 链路）；争议工单分配/排班系统；行级审计表（`REVIEW-AUDIT-01` 另立）；承运商签收争议的第三方举证。
- 不改变 `delivery_disputes` 表结构、receipt 写入、AC-36 的 15 天窗口。

## Verification

- `go test ./internal/services/{fulfillment,gateway,admin}/...`（含新增 handler/worker；`TEST_MYSQL_DSN` 跑 fulfillment）。
- `scripts/check-alerts.sh` + `promtool test rules`：新规则 firing + 非 firing。
- UAT Playwright：`e2e/receipt-dispute.spec.ts` 一条（open→显示争议中→Admin resolve→显示结论）；负例：他人 shipment、窗口外。
- `make proto` 后 `git diff --exit-code`（生成物已提交）；`pnpm typecheck`。

## baseline_impact / stop_conditions

- baseline：AC-23（客服不可直接改签收）不变；AC-36（确认后 15 天争议、不回滚 receipt）不变；AC-57 `ConfirmReceipt` 的 dispute 门禁不变。
- 停止：契约 B 要求新增状态/权限模型；或 Admin 入口需要新的 RBAC 设计；或 `dispute_status` 与 `receipt_state` 语义冲突。任一条触发 → 回 Spec/ADR，不硬塞。

## blockers

- 契约 B 通过 + 人类批准（proto 字段/路由）；Admin UI 需在 `frontend/apps/admin-web` 增加最小视图。
- UAT 需重启 fulfillment/gateway/admin 镜像；e2e fixture 需要一个 DELIVERED、`delivery_source='CARRIER_DELIVERED'` 的订单。

## follow_ups（记录，不做）

- UPHELD 后自动创建售后/退款（与 AC-58 的 dispute→refund 链路合并）。
- 争议 SLA 的分级/值班路由（`REVIEW-REQUIRED-ALERTS-01` 同类）。
- 承运商侧举证附件/对象存储。
