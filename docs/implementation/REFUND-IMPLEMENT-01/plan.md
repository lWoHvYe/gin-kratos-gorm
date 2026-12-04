# REFUND-IMPLEMENT-01 cutover plan（R3，一页）

| 项 | 值 |
|---|---|
| outcome | flag on 时 AfterSales/TCC/legacy 全走 RefundCase；旧直退/旧 consumer 不可达；回填对平；E2E；可回滚 |
| 当前状态 | **T0 partial**：AfterSales positive/zero 有 fake 测试；shortage 未验证；无 review；TCC/legacy/cutover/AC 未做 |
| deadline | T1–T9（预计 8–9 个执行 turn；miss done_when 即 blocked，不切片） |
| done_when | ① 旧 `RefundOrder/RefundBatch/Refund` 调用 0；② TCC 父+子/AC-65；③ legacy LEGACY/Resolve；④ 旧 consumer/`refundNonEffective` 停；⑤ 回填双读对平、旧表只读；⑥ E2E 三 caller；⑦ rollback flag off；⑧ AC-F1..F27 + code B |

## Turn outcomes

| Turn | outcome | done_when（binary） |
|---|---|---|
| T1 | AfterSales 验证补齐 | positive/zero/shortage 三路径 flag-on 测试；直接 Payment 0；Order zero case DONE_ZERO；无 review 前只报 partial |
| T2 | TCC case 接线 | `CreateTCCBatch` 父+组子；组子 admission；`RefundBatch` guard；2 组测试 |
| T3 | TCC AC-65/收敛 | 全部子 ADMITTED 才执行；partial/PARTIAL；旧 batch/application 收敛；E2E |
| T4 | legacy case | LEGACY Submit/Resolve/AutoAdmit；`Refund` guard；测试 |
| T5 | legacy 收敛 | legacy worker/resolution 全走 case；零/过期/对平；E2E |
| T6 | Payment 旧路径退役 | flag on：`RunRefundConsumer`/`refundNonEffective`/`Refund`/`RefundBatch` 不可达；correction→Order |
| T7 | no-history cutover | 无历史数据，不做回填；旧 API/consumer 关闭；旧表 TRUNCATE；新路径 E2E；flag/rollback |
| T8 | E2E + AC | 三 caller E2E；AC-F1..F27 测试/负例；旧直退 0 |
| T9 | code B | 独立 code B；fix；AC 状态由 reviewer 写；Release 仍人类 |

## Blockers

- TCC 旧 batch/application 与新 case 的收敛桥；AC-65 部分成功。
- legacy 解析/Resolve 与 allocation 规划。
- 旧表回填映射（zero/shortage/legacy/TCC）。
- AC-F1..F27 证据；review 轮次。

## 纪律

- 每个 turn 只报 `done_when` 达成或 `blocked`；不得用“代码存在/自测通过”称完成。
- 不跨 turn 偷做下一 outcome；不新增治理 amend；follow-up 不做。
