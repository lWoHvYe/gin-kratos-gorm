# REFUND-IMPLEMENT-01 cutover plan（R3，一页）

| 项 | 值 |
|---|---|
| change_id | `REFUND-IMPLEMENT-01` |
| outcome | flag on 时 AfterSales/TCC/legacy 全走 RefundCase；旧直退/旧 consumer 不可达；回填对平；E2E；可回滚 |
| deadline | T0 zero/shortage 已完成；T1 TCC；T2 legacy+Payment；T3 cutover/backfill/E2E+AC |
| done_when | ① 旧 `RefundOrder/RefundBatch/Refund` 调用 0；② TCC 父+子/AC-65 门禁；③ legacy LEGACY/Resolve；④ 旧 consumer/`refundNonEffective` 停；⑤ 回填双读对平、旧表只读；⑥ E2E 三 caller；⑦ rollback flag off |
| blockers | TCC 既有 batch 账本迁移；legacy 解析/Resolve；旧表→新账本映射；AC-F1..F27 证据 |
| T0 | AfterSales zero/shortage：zero 走 ZERO case+ConfirmZero；positive shortage 走正常 case；zero shortage 走 zero 路径；测试通过 |
| follow_ups | 无；本 outcome 完成前不做索引/格式/边角 |
| 治理 | 不再 amend；按 v7.0.0/AGENTS v6.0.0/review-task v3.0.0 |

## Model

| 对象 | 状态/所有者 | 触发/后置 | AC |
|---|---|---|---|
| refund_cases | REQUESTED→…→SUCCEEDED/FAILED；Order | Submit/Admission/Execute/Executed；CAS | F1–F14 |
| allocations/items | PLANNED→SUCCEEDED/FAILED；Order | planner/executor；sum=amount | F7–F9 |
| review/claim | Order | Create/Approve/Second/Execute/Claim | F18 |
| payment executions/refunds | Payment | refund.execute；同 case+command 唯一 | F10–F11 |
| after_sale_refund_cases/tasks | AfterSales | pending→APPLIED/FAILED；task DONE | F2 |
| old ledgers | 回填后只读 | cutover | F20 |

## Old Paths（必须全退役）

| 旧路径 | 位置 | 动作 |
|---|---|---|
| RefundOrder | `aftersales/workers.go` / `responsibility.go` | flag on 不可达（AfterSales 已做） |
| RefundBatch | `order/tcc_payment.go:314` | 换 CreateTCCBatch/组子；guard |
| Refund | `order/legacy_resolution.go:308` / worker:387 | LEGACY case/Resolve；guard |
| RunRefundConsumer | `payment/consumer.go:54` | 停订阅 |
| refundNonEffective | `payment/settlement.go:228` / `tcc.go` | 只发 fact→Order correction |

## Migration

- 已存在：order 0027/0028；payment 0013；aftersales 0011。
- 本 cutover 只新增 backfill/双读脚本；不改已应用 migration；编号唯一。
- 回滚：flag off；forward-only，数据保留/人工回填。

## E2E

- `go test -p 1 ./internal/services/order ./internal/services/payment ./internal/services/aftersales -run 'Refund|TCC|Legacy' -count=1`
- flag on：三 caller 各一次；旧直退调用 0；case 终态与 Payment facts 对平；旧表双读一致；flag off 回滚。
