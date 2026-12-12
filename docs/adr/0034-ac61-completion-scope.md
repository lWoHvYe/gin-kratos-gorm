# ADR-0034: AC-61 completion scope

- Status: accepted（2026-12-12 human；TCC spike + UAT replay）
- Date: 2026-12-12
- Deciders: human（approved 2026-12-12）；payments/ops owners
- Related Spec: SPEC-0002 AC-61（四段）
- Integration owner: payment（settlement/replay）；order/aftersales（refund task）；ops（alert/runbook）

## 契约 B 记录（人类 2026-12-12）

- 人类书面把 ADR-0034 的 acceptance 记为 `PAY-AC61-TCC-REPLAY` 的 contract B；覆盖 AC-61、状态所有权（Payment task/Order/Inventory/Pricing）、兼容/回滚、未决。
- 不再单独送契约 B；代码 B `reviewer-ac61-tcc-replay-01` SCOPED-PASS（2026-12-12）。
- 该记录不改变 AC-61 状态；TCC batch/capture/AC-72/legacy 仍是残余。

## AC-61 waiver（人类 2026-12-12）

人类接受 AC-61 以普通路径 + TCC `payment_no` 为已验证范围；以下残余由 waiver 覆盖：

| 残余 | 替代路径 | owner / expiry |
|---|---|---|
| TCC batch-only `batch_id` 同任务 replay | AC-62 `RELEASE` + 新 `refund_id`；ops 授权/审计，不自动重试 | payments/ops，2026-12-31 |
| capture-time 文案 / 30m 精确时间 | 继续 `order.created_at` 近似；文案不声称已支付 | payments，2026-12-31 |
| legacy `payment_no` 409 | ops 人工核对/新退款单 | payments/ops，2026-12-31 |
| REVIEW abandoned 双计 | 日切告警接受噪声，owner 后续校准 | ops，2026-12-31 |
| 完整 Admin→Payment→worker→DTM production E2E | UAT direct DTM + worker 新 gid 单测；Release 前 UAT 再跑一次 | payments，2026-12-31 |
| Inventory reservation-release `FAILED` 人工重放 | 新增 `MallRefundReleaseFailed` 告警；人工按 Inventory release runbook 处理（无同 task API） | ops/inventory，2026-12-31 |
| AfterSales task 日切 / Payment-Order 投影跨服务对平 | Order 侧写 `refund_applications`、AfterSales 侧 metric/告警；跨服务视图另立 | ops/order，2026-12-31 |

**不 waiver**：AC-72 告警投递/值班、AC-72 用户入口、AC-27/27A、Release record。它们仍是独立 Release gate。
AC-61 的 `已验证` 只能由 reviewer 写，且必须记录本 waiver；不把 AC-72 当作 AC-61 已验证。

## 背景

AC-61 的四段中，普通路径已有证据：30m gauge/alert/文案、`payment_no` direct settlement replay、ordinary refund task `REPLAY`（真实 Order→AfterSales E2E）、permit/release 走 `refund-ops RELEASE`、review 后端队列、日切方程。

仍未闭合的是四类边界：

1. TCC settlement `payment_no` replay：现有 409，因旧/新 DTM gid 的幂等安全性未在真实 DTM 上证明。
2. TCC batch-only `batch_id` replay：现有 `REPLAY` 只接受 ordinary `after_sale_no`。
3. 历史 `FAILED_PERMANENT` settlement task：迁移 0014 标记 `legacy-unknown`，409。
4. capture-time 文案：仍以 `order.created_at` 近似；AC-72 用户入口/告警投递另属两个工作项。

这些不是测试补口；是 AC-61 的完成范围选择。按 GOV-SDD-02，先 Clarify，再决定是否进入契约 B/实现。

## 决策

| ID | 决策 | 理由 | 残余/owner |
|---|---|---|---|
| D1 | **TCC settlement replay 用新 gid，不复用旧 gid**：DTM 已证明 same gid 在 succeed/failed 后拒绝 prepare；UAT 新 gid 两次重放成功，Order/Inventory/Pricing 分支幂等已证（TccTry/Confirm、ALLOCATED、partial-confirm） | old gid 不复用；new gid 已由真实 DTM+UAT 证明 | owner payments；已实现 `PAY-AC61-TCC-REPLAY` |
| D2 | **TCC batch-only replay 不进 AC-61 v1**：`batch_id` 仅证据，普通 REPLAY 拒绝 | 需重开 `refund_batches/refund_applications` 状态机，属 AC-62/69 领域 | owner order/ops；expiry 2026-12-31 |
| D3 | **历史 `FAILED_PERMANENT` 保持 409**：迁移 0014 标记、ops 人工核对 | 空 gid 不能证明 direct；历史任务无可靠 TCC 标记 | owner payments/ops；expiry 2026-12-31 |
| D4 | **capture-time 继续用 `order.created_at` 近似**，不新增 Payment 时间列/BFF 路由 | 不影响“不重复支付”安全；精确 capture 时间是独立 UX/数据变更 | owner payments；expiry 2026-12-31 |
| D5 | **AC-72 用户入口/告警投递不并入 AC-61**；AC-61 只要求后端队列/re-arm/日切 | 两条是独立前端/部署工作，AC-72 已分段 | owner ops/BFF；expiry 2026-12-31 |
| D6 | **D2–D5 由人类书面 waiver 覆盖；D1 已实现并 UAT 验证**；AC-61 在普通路径 + TCC `payment_no` B closure 后由 reviewer 写状态 | D1 不再 waiver；TCC batch/capture/AC-72 仍残余 | human + reviewer |

## 备选（不推荐）

- **TCC spike 后再决定**：另立 `PAY-AC61-TCC-SPIKE`，真实 DTM 证明 gid 幂等；证明不了仍回 waiver。适合“必须无 waiver verified”。
- **实现 capture-time**：Payment 增加 `captured_at` + BFF + 前端；独立 R3/R2，不影响 D1–D3。
- **保持 AC-61 `有引用`**：Release record 写残余；不推荐用于“完成 AC-61”。

## TCC spike 结果（2026-12-12，DTM v1.19.0）

- 同一 gid：成功后 `current status 'succeed', cannot prepare`；abort 后 `current status 'failed', cannot prepare` → **旧 gid 不能重放**。
- 新 gid：Try/Confirm 会再次执行；因此 replay 安全 = 分支幂等（Order `TccTryMarkPaid/TccConfirmMarkPaid`、Inventory `TccTryConfirm/TccConfirm`、Pricing）。
- DTM gid 行为已证明；真实服务分支/partial-confirm 由 `PAY-AC61-TCC-IDEM-01`/UAT 补证。
- Service-level spike（`PAY-AC61-TCC-IDEM-01`）：Order 同 payment 二次 Confirm、Inventory 二次 Try/Confirm、Pricing 二次 Try/Confirm 在**已终态**下幂等；partial-confirm window 已由 `TestTccConfirmPartialWindowReplayConverges` 覆盖；真实 DTM+三服务 E2E 见 UAT 记录。

## 人类批准

- 2026-12-12 人类选择 TCC spike → UAT；TCC UAT 新 gid 两次重放成功，批准 D1 生产 replay；D2–D5 仍 waiver。
- 本 ADR 取代 ADR-0032 中“TCC 任务一律 409”的 scope-out，仅限 **new-gid replay**；old/legacy 仍 409。

## 不变量

- 不做自动 TCC replay；不自动重试/退款。
- 普通 `payment_no`/ordinary refund task replay 仍走现有 CAS/authorization/审计。
- AC-61 waiver 不改变 AC-62/69/71 的既有语义。
- Release record 必须列 D2–D5 与 owner/expiry；D1 已实现，capture-time 仍未实现。

## 验证

- Clarify：人类确认 D1–D6，记录 approved_by/date。
- 若进入 B closure：普通路径 E2E、负例、日切、review 后端、 TCC new-gid replay、waiver 文本；reviewer 写 AC-61 状态。
- TCC replay 已由 `PAY-AC61-TCC-REPLAY` 实现；本 ADR 的 D1 不再是“不批准生产 replay”。

## 后果

- 正面：AC-61 可在普通路径真实可用的前提下收口；不拿 DTM 资金风险换“全绿”。
- 负面：TCC/batch/historical/capture 仍是已知残余，需 ops 手动与后续 change。
- 回滚：拒绝 waiver 则 AC-61 保持 `有引用`；D1 的代码可单独回退，D2–D5 无代码/迁移。
