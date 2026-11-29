# PAY-T5-01 plan（R2；T5 证据矩阵，test-only）

| 项 | 值 |
|---|---|
| change_id | `PAY-T5-01` |
| 级别 | 实现变更（test-only；只补证据，不改生产代码/迁移/proto） |
| 风险层 | R2（资金/退款路径的断言） |
| base | `7cae2c5`（`SPEC0002-CUT-01` 后） |
| 依据 | `specs/0002-payment-settlement-admission/scope-cut.md`；[T5 audit](audit.md)；SPEC-0002 v1.13 §9/§14/§15；`docs/ai-...` 不适用 |
| 范围 | **仅 `EVIDENCE-READY`(7) + `TEST-GAP`(11)**；`FEATURE-GAP`(9)/`BLOCKED`(3) 见 §已知限制，不进本 change |

## 目标

1. 为 E 类 AC 绑定 `evidence_path` + 当前 HEAD 的执行日志（不新增测试）。
2. 为 T 类 AC 补最小可验证断言（新增测试文件，不碰生产代码）。
3. 产出一份可交给 Review 的 T5 矩阵；AC 状态仍由 Review/§15 更新，本 change 不声称 AC-VERIFIED。

## 非目标

- 不修 `FEATURE-GAP`（AC-39/41/44/45/47/49/56/59/64）。
- 不碰 `BLOCKED`（AC-42/61/66）。
- 不新增 AC/INV/addendum；不改 SPEC-0002 正文。

## 模型表

| 状态/事实 | 所有者 | 迁移/后置 | 触发 | 权威 | 检查 |
|---|---|---|---|---|---|
| AC 状态 | Review（§15） | 有证据也不得由作者标 VERIFIED | 本 change 证据 | SPEC-0002 §15 | `specs/.../spec.md` §15 |
| 测试库 | 测试自身 | 每轮建表；库名 `mall_<svc>_t5b<N>` | `TEST_MYSQL_DSN` | 现有 helper | 测试通过 |
| 证据绑定 | 作者 | HEAD + 命令 + 结果 | 每批提交 | 本 plan | `git rev-parse HEAD` |
| 错误码约定 | PO/Architect | 未决 | **待裁决** | AC 文本 vs 现有 generic code | 本 plan §已知限制 |

## 批次

| 批 | AC | 改动 | 命令 |
|---|---|---|---|
| B0 | 50、51、60、63、65、67、68（E） | 无新测试，复跑绑定 | 见 tasks T1 |
| B1 | 43、57 | `payment/t5_ac43_test.go`、`fulfillment/t5_ac57_test.go` | 见 tasks T2 |
| B2 | 46、48、52、54 | `order/t5_ac46_test.go`、`t5_ac48_test.go`、`t5_ac52_test.go`、`t5_ac54_test.go` | 见 tasks T3a/T3b |
| B3 | 40、53、55 | `order/t5_ac40_53_55_test.go` | 见 tasks T4 |
| B4 | 58、62 | `fulfillment/t5_ac58_test.go`、`order/t5_ac62_test.go`（普通售后路径，KL 保留） | 见 tasks T5 |

## AC→检查（本 change 覆盖的部分）

| AC | 断言（最小） | 类型 |
|---|---|---|
| 43 | 捕获后结算任务崩溃→新 worker 续跑→`DONE`；`MarkPaid` 不重复；`CANCELLED` 时退款而非标记已付 | 测试 |
| 57 | `CREATED`/`CANCELLED` 拒绝且无副作用；重复收货幂等一条事实；未决争议拒绝 | 测试（**错误码待 PO**） |
| 50/51/60/63/65/67/68 | 现有测试复跑 + `evidence_path` | 证据 |

## baseline_impact

- 无生产代码/迁移/proto 变更；不影响运行服务。
- 仅新增 `_test.go` 与 docs；测试库为 disposable。

## stop_conditions

- 测试失败且是**实现缺陷**（非断言问题）→ 停，记 `FEATURE-GAP` 回 backlog，不在本 change 修。
- 需要新契约/新 proto 字段才能断言 → 停，记 PO 问题，不伪造通过。
- `TEST_MYSQL_DSN`/DB 不可用 → 停，记录未覆盖。
- 任何断言要求把 FEATURE-GAP 写成通过 → 停。

## 允许/禁止路径

- 允许：`internal/services/{order,payment,fulfillment}/t5_*_test.go`、`docs/**`。
- 禁止：生产代码、`migrations/**`、`api/**`、SPEC/ADR 正文、其他服务的测试。

## 已知限制（owner/expiry）

- **AC-43 CANCELLED 分支（FEATURE-GAP）**：`non_effective_capture`/`refund_id` 身份不符 ADR-0007 Amd1 §4.5/§4.8；当前 `auto-not-payable` 路径不满足，需独立 change。owner `Developer`；expiry 2026-12-31。
- **错误码约定未决（系统性）**：AC 文本点名的 `SHIPMENT_NOT_SHIPPED`/`RECEIPT_DISPUTE_OPEN`/`PAYMENT_AMOUNT_MISMATCH`/`DUPLICATE_PAYMENT`/`INVENTORY_NOT_READY` 全仓不存在；现有实现用 generic code + message。影响 AC-39/41/42/44/45/47/49/57/59/64。**需 PO 一次裁决**（"message 承载" 还是 "新增 code enum"）。owner `PO`；expiry 2026-12-31。
- FEATURE-GAP 10 条（含 AC-43 CANCELLED 分支）+ BLOCKED 3 条不在本 change：AC-39/41/44/45/47/49/56/59/64、AC-42/61/66；owner `Developer`/`PO`；expiry 2026-12-31。
- AC-62 普通售后 release 的跨服务 task 校验是既有 known limitation；本 change 只能补"已覆盖路径"证据。
- AC-51/65/67 即使证据充分，也仍可能保持"有引用"（Release 口径由人类）。
