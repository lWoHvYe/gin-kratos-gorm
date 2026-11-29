# evidence — PAY-T5-01（T5 证据矩阵，test-only）

| 项 | 值 |
|---|---|
| change_id | `PAY-T5-01` |
| 级别 | 实现变更（test-only；无生产代码/迁移/proto） |
| 关联 | `specs/0002-payment-settlement-admission/scope-cut.md`（`SPEC0002-CUT-01`）；[audit](../audit.md)（HEAD `6896ced`）；SPEC-0002 v1.13 §9/§15 |
| base | `7cae2c5` |
| head | `8327849`（B1 测试提交；B0 为复跑证据，无代码 diff） |
| 阶段 | 代码 |
| 结论 | B0 + B1 完成，**待独立 R2 审查**；不声称 AC-VERIFIED、不是 Release |

## 1. 范围

按 `SPEC0002-CUT-01`：只覆盖审计的 `EVIDENCE-READY`(7) + `TEST-GAP`(11)；`FEATURE-GAP`(9) 与 `BLOCKED`(3) 不进本 change（§4）。

## 2. B0 — E 证据绑定（7 AC，无新测试）

环境：MySQL 8（`mysql-unicorn`，`mall_order_t5b0` / `mall_aftersales_t5b0`）、NATS 2.10（`nats://127.0.0.1:4222`）、HEAD `7cae2c5`。

| AC | 现有证据（测试） | 命令结果 |
|---|---|---|
| AC-50 | `ac50_review_integration_test.go`、`ac50_review_audit_fault_test.go`、`ac50_review_race_test.go` | order 子集 PASS（45.246s） |
| AC-51 | `t17_evidence_integration_test.go`、`tcc_review_integration_test.go` | 同上 |
| AC-60 | `t5_ac60_ac63_integration_test.go`、`t5_migration_integration_test.go` | 同上 |
| AC-63 | `t5_ac60_ac63_integration_test.go`（legacy 24h ack / Payment 最后） | 同上 |
| AC-65 | `t17_evidence_integration_test.go`、`tcc_*` | 同上 |
| AC-67 | `refund_admission_integration_test.go`、`zero_refund_integration_test.go` | order + aftersales PASS（5.791s） |
| AC-68 | `aftersales/zero_refund_integration_test.go` | aftersales PASS |

证据文件：`b0-order.txt`、`b0-aftersales.txt`、`head.txt`。

> AC-51/65/67 的矩阵状态仍按 §15 为"有引用"；本 change 只提供可复跑的绑定，不主张升级。

## 3. B1 — AC-43 + AC-57（新增测试）

| AC | 新增测试 | 断言 | 结果 |
|---|---|---|---|
| AC-43 | `internal/services/payment/t5_ac43_test.go`：`TestAC43CaptureSurvivesSettlementCrash` | 结算 transient 失败后任务非 `DONE`、`attempts=1`、capture 未丢；第二次 worker 续跑 → `DONE`；`MarkPaid` 只成功一次；已完成任务不被再次 claim | PASS（含 `-race`，1.449s） |
| AC-43 | `TestAC43CancelledOrderRefundsInsteadOfMarkingPaid` | 订单 `CANCELLED` → 捕获修正退款 1 条（reason `order not payable`）、intent `REFUNDED/refunded=1000`、任务 `DONE`、不标记已付 | PASS（含 `-race`） |
| AC-57 | `internal/services/fulfillment/t5_ac57_test.go`：`TestAC57ReceiptGates` | `CREATED`/`CANCELLED` 拒绝且无 receipt/状态副作用；重复收货幂等（1 条事实）；未决争议拒绝 | PASS（含 `-race`，1.529s） |

证据文件：`b1-ac43-race.txt`、`b1-ac57-race.txt`。

## 4. 未纳入（FEATURE-GAP 9 / BLOCKED 3，来自 audit）

| 类 | AC | 去向 |
|---|---|---|
| FEATURE-GAP | 39、41、44、45、47、56、59、64、49 | 独立小 change 或 `DEFERRED`（owner Developer/Architect，expiry 2026-12-31） |
| BLOCKED | 42、61、66 | `DEFERRED`（BFF/告警/运维入口/T4.4） |

## 5. 已知限制（owner/expiry）

- **错误码约定未决（系统性）**：AC 文本点名的 `SHIPMENT_NOT_SHIPPED`/`RECEIPT_DISPUTE_OPEN`/`PAYMENT_AMOUNT_MISMATCH`/`DUPLICATE_PAYMENT`/`INVENTORY_NOT_READY` 全仓不存在；实现用 generic code + message。影响 AC-39/41/42/44/45/47/49/57/59/64。**需 PO 一次裁决**。owner `PO`；expiry 2026-12-31。
- AC-57 的测试只断言行为契约；错误码子句未满足，不能据此标 AC-VERIFIED。
- AC-62 普通售后 release 的跨服务 task 校验是既有 known limitation；B4 只能补已覆盖路径。
- AC-51/65/67 即使证据充分，是否升级仍由 Review/人类判定。

## 6. 证据文件

`audit.md`、`b0-order.txt`、`b0-aftersales.txt`、`b1-ac43-race.txt`、`b1-ac57-race.txt`、`head.txt`。
