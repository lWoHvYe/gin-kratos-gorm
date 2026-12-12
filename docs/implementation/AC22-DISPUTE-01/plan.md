# AC22-DISPUTE-01 plan（一页，R3；contract reopen after human ruling）

| 项 | 值 |
|---|---|
| change_id | `AC22-DISPUTE-01` |
| 级别 | 契约 + 实现（proto 只增字段；新增网关/Admin 路由） |
| 风险层 | R3（用户/客服入口 + 跨服务读写 + 权限；不涉资金/库存/迁移） |
| Spec | SPEC-0001 AC-22（historical；SPEC-0002 §15.2 为当前值）；AC-23/AC-36 不改变 |
| ADR | 无 ADR + 理由：复用 `OpenReceiptDispute`/`ResolveReceiptDispute` 与 `delivery_disputes`；不新增状态机/资金动作；只增加只读投影与两个入口 |
| base | `a85d030` |
| deadline | **2026-12-15**（与 SPEC-0002 §15.3 AC-22 expiry 一致；人工确认“半天”不是 deadline，不足就一天；S1 主链、S2 收口） |
| human_decision | 2026-12-12：继续 + 缩范围；**no-reopen**（一 shipment 一争议）；按 R3 高风险做 A-Preflight（正好补 R3 pilot） |
| outcome | 用户能对已送达/已确认包裹发起“未收到”争议，订单详情持续显示争议状态、截止与结论；客服经 Admin 给出 UPHELD/REJECTED 并留痕；超期未处置有 metric/alert |

## done_when

1. `Shipment` proto 只增 `dispute_id`(17)、`dispute_status`(18)、`dispute_deadline_at_unix`(19)、`dispute_reason`(20)；生成物与 `frontend/packages/api/src/types.ts` 同步；无争议为空。
2. Fulfillment `loadShipment` 左连该 shipment 最近一条 `delivery_disputes`，只读投影；Fulfillment 仍是唯一写者。
3. 网关 `POST /orders/:orderNo/receipt-disputes`（body `shipment_no/reason`）：校验订单归属 + `shipment.order_no == :orderNo`，用登录 uid 调 `OpenReceiptDispute`；重复 OPEN 幂等返回既有争议。
4. Admin `POST /admin/receipt-disputes/:id/resolve`（body `resolution/reason`）：**operator 由 Admin 登录态派生**（`admin:<id>`），不接受请求体 operator；重复/已终态 resolve 返回 422；UPHELD 不写 receipt、不自动退款。
5. C 端入口规则：**仅当 `dispute_status == ""`** 且（`delivered_at_unix > 0 || receipt_state = CONFIRMED`）才显示“未收到？提交争议”；OPEN/终态一律隐藏入口。OPEN 显示“争议处理中，客服将在 {deadline} 前答复”；`RESOLVED_UPHELD`：未确认时显示“未收到 · 争议成立”；`receipt_state=CONFIRMED`（AC-36）时保留“已确认收货/已自动确认收货（无物流轨迹） · 争议成立（未收到）”痕迹，**任何情况都不渲染“已签收”**；`RESOLVED_REJECTED` 显示 `{base} · 争议未成立`。
6. Admin Shipments 视图显示争议 reason/status/deadline，并可提交结论；Admin 路由/UI 同批。
7. Fulfillment 超期扫描 worker + `mall_receipt_dispute_overdue` gauge + `MallReceiptDisputeOverdue` 告警；promtool/`check-alerts.sh` 通过；worker 只读，不自动关闭/不写 receipt。
8. 测试：gateway/admin handler（归属/越权/窗口/幂等/终态；**同用户另一 order 的 shipment 负例**）、loadShipment join、worker 超期、C 端 open + Admin resolve E2E（含 open 后无按钮、resolved 后无按钮、carrier-delivered+UPHELD 不出现“已签收”）。
9. AC-22 交独立 code B；作者只提交 check refs，AC 状态由 code B 写入 SPEC-0002 §15.2（C5）。

## 入口与终态语义（修正 contract B1–B3/B6）

- **可发起**：有 `delivered_at`（承运商 DELIVERED）或已有 `receipt`（含 AUTO_T1/T7、用户确认、争议裁决）；**不**以 `delivery_source` 是否为空作判据（该字段只在承运商 DELIVERED 时写）。AC-36 的 post-receipt 15 天窗口由服务端 `OpenReceiptDispute` 判定，C 端不自行截断。
- **一 shipment 一个 OPEN**：重复 open 返回既有 OPEN（幂等）。
- **终态（人类 2026-12-12 批准 no-reopen）**：`RESOLVED_UPHELD`/`RESOLVED_REJECTED` 是终态；用户后续诉求走售后/AC-36，不再建第二个争议。`OpenReceiptDispute` 增加终态检查并返回 422。AC-58 的 consumer reopen 语义不变；producer 不再发第二个争议。
- **展示优先级**：dispute status > receipt/delivery label；OPEN 隐藏入口且不显示“已签收”；RESOLVED 必须带“争议成立/未成立”痕迹；UPHELD 固定“未收到 · 争议成立”，不得渲染“已签收”（carrier-delivered + UPHELD 同断言）。
- **入口可见性**：`dispute_status != ""`（OPEN 或终态）时不显示“提交争议”按钮；终态点击必 422，因此前端必须隐藏。
- **Admin**：只有 Admin BFF 可 resolve；operator 服务端派生；`resolved_by` 不可由请求体伪造。

## 接口/错误语义

- `OpenReceiptDispute`：无 delivery/receipt 证据 → 422；窗口外 → 422；终态已存在 → 422；重复 OPEN → 200 既有。
- 网关：非本人订单/`shipment.order_no` 不匹配 → 403；缺参 → 400。
- Admin resolve：非 Admin → 403；非法 resolution/缺 reason → 400；已终态/重复 → 422；不存在 → 404。
- 不使用 409；`apperr.Failed` 映射为 422（已确认）。

## Fixtures / E2E（修正 B7）

- `scripts/seed-receipt-dispute-fixture.sh`（**code 同批新增**）：通过 `kubectl -n mall-uat-data exec mysql-0` 选一个 demo 已支付、有 `fulfillment_groups` 的订单/运单，清旧争议，置 `status=SHIPPED, track_status=DELIVERED, delivered_at=NOW()-INTERVAL 1 HOUR, delivery_source='CARRIER_DELIVERED'`；输出 `DISPUTE_ORDER_NO`。不改其它 E2E 共用 demo 订单。
- 窗口外 fixture：同脚本输出 `DISPUTE_WINDOW_ORDER_NO`（`delivered_at=NOW()-INTERVAL 25 HOUR`，无 receipt）；open 必须 422。
- E2E：open（UI）→ 订单详情显示“争议处理中”+截止，且无“提交争议”按钮 → Admin resolve（API/最小 UI）→ 详情显示“未收到 · 争议成立/未成立”且无按钮；负例：他人 shipment 403、同用户另一 order 的 shipment 403、窗口外 422、重复 resolve 422。
- carrier-delivered + UPHELD 专项：seed 同一 fixture 后 Admin UPHELD，断言页面不出现“已签收”。
- post-receipt + UPHELD 专项（K1）：seed 一个 `receipt_state=CONFIRMED` 的 fixture，UPHELD 后页面保留“已确认收货/已自动确认”痕迹且不出现“已签收”。
- 所有 fixture 显式、可重跑；不依赖公共 DELIVERED 路由（该路由不在本 change）。

## baseline_impact / stop_conditions / AC→check

- baseline：AC-23（客服不得直接改 receipt）不变；AC-36（确认后 15 天争议、receipt 不回滚）不变；`ConfirmReceipt` 的 open-dispute 门禁不变；AC-58 consumer reopen 不变（producer 不再发第二争议；人类已批准 no-reopen）。
- AC→check：AC-22 open/窗口/终态 → `gateway receipt_dispute_handlers_test.go` + `delivery_integration_test.go`（窗口/终态）；状态投影 → `loadShipment` 测试 + C 端 E2E；resolve/留痕 → admin handler 测试 + Admin E2E；SLA → worker 测试 + promtool。
- **A-Preflight（必做，R3 高风险）**：public 入口 early-return（非本人/订单不匹配/窗口外）、核心不变量反向变异（UPHELD 不写 receipt、OPEN/UPHELD 不渲染“已签收”）、授权三角（user/admin/operator 分离）。底稿放 `.tmp`，不提交；不是 gate/PASS。
- code B：高风险要求不同模型；当前无第二模型 → 记 `reviewer_model`/`human_spot_check`，人类全量读关键 diff + 抽查。
- 停止：需要新增状态/权限模型；或要求 reopen/多争议；或 Admin 需要新 RBAC 设计 → 回 Spec/ADR。
- 范围限定：只覆盖有 `fulfillment_groups` 的订单；legacy 无组订单入口为 follow-up（C4）。

## blockers

- 契约 B 通过 + 人类批准。
- UAT 需重启 fulfillment/gateway/admin/storefront；E2E fixture 需 DB 权限。
- `delivery_disputes` 的 `(status, deadline_at)` 索引未建；worker 当前小表可全扫，索引作为 follow-up（N8），不阻塞本批。

## follow_ups（记录，不做）

- `(status, deadline_at)` 索引迁移。
- `docs/ops.md` 争议处置 runbook（可随 Admin UI 一起补）。
- legacy 无 `fulfillment_groups` 订单的展示兜底；争议工单分配/值班；UPHELD 后自动售后/退款（仍走 AC-58 链路）。
