# PAY-AC58-CLEANUP-01 — 独立 R2 审查（消费者 seam 复用 + N+1）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-CLEANUP-01` |
| 级别 / 阶段 / 风险层 | 实现变更（纯重构）/ **代码** / **R2** |
| 任务书 base..head | `c0f6449..6c9cf1b`（代码 `6b63975`；`6b63975..6c9cf1b` docs） |
| 审查时仓库 HEAD | `6c9cf1b` |
| 审查者 | `reviewer-pay-ac41-01`（同域复用；只读；只新增本报告并更新台账） |
| 裁决 | **SCOPED-PASS（0 blocker；1 非阻断正确性注记：`rows.Err()` 未检查、`Scan/Close` 错误未包 `apperr.Internal`）** |
| 未覆盖 | `disputeItems` 的 `rows.Next` 迭代错误路径；`Scan/Close` 的错误码回归；AC-58 语义不变 |
| release_status | **NOT RELEASE** |

## 0. 结论摘要

- **seam 复用等价**：`RunDisputeConsumer` 改为 `HandleDisputeResolvedJSON`、`RunRefundConsumer` 改为 `HandlePaymentRefundedJSON`；两者都是 decode → 空/负值/状态校验 → 原 `apply*`，JSON 错误 `consumer.Permanent`、`RunDisputeConsumer` 的 `apperr.IsCode(FailedPrecondition/InvalidArgument)` 分类保留。空 order/负值 no-op 与原行为一致。
- **GROUP BY 语义等价（happy path）**：新查询 `SELECT i.line_no, SUM(i.quantity) ... WHERE a.order_no=? AND a.status <> 'REJECTED' GROUP BY i.line_no` 与逐行 SUM 使用同一谓词；空结果时 map 取 0（原 `COALESCE` 0）；重复行按 `line_no` 汇总（原逐行 SUM 同值）。`usedByLine[line.GetLineNo()]` 的缺省 0 与逐行查询一致。
- **1 个非阻断正确性注记**：新循环没有 `rows.Err()` 检查；`rows.Next()` 中途的驱动/网络错误会被静默忽略（原 `QueryRow.Scan` 会返回）。同时 `rows.Scan` 与 `rows.Close` 的错误直接返回 raw error，而原实现包了 `apperr.Internal`；`RunDisputeConsumer` 对两者都走非 Permanent/重试，重试分类不变，但错误码语义变化（非阻断，建议修）。
- 独立复跑：aftersales `TestAC58` **6/6 PASS（4.385s）**、`internal/integration` **2/2 PASS（15.128s）**；作者证据 `order 全包 -race PASS（415.701s）`。

## 1. 等价性核验

**消费者 seam**

```go
// RunDisputeConsumer（保留 Permanent 分类）
if err := HandleDisputeResolvedJSON(hctx, svc, msg.Data); err != nil {
    if apperr.IsCode(err, apperr.CodeFailedPrecondition) || apperr.IsCode(err, apperr.CodeInvalidArgument) {
        return consumer.Permanent(err)
    }
    return err
}
// HandleDisputeResolvedJSON
json.Unmarshal → (失败 consumer.Permanent)
→ HandleDisputeResolved → (missing order/shipment consumer.Permanent)
// RunRefundConsumer
return HandlePaymentRefundedJSON(hctx, svc, msg.Data)
```

- JSON 错误：seam 返回 `consumer.Permanent`；`RunDisputeConsumer` 的 `apperr.IsCode` 对非 apperr 为 false，原样返回 `consumer.Permanent`；与原 `return consumer.Permanent(err)` 一致。
- 空 order/负值：seam 与原 `RunRefundConsumer` 都是 `if OrderNo=="" || RefundedCent<0 → nil`；`RunDisputeConsumer` 的 missing order/shipment 仍是 `consumer.Permanent`。
- 状态/REJECTED/UPHELD、`applyPaymentRefunded`、`apply*` 逻辑未变；`RunDisputeConsumer` 只删除重复 decode，保留 `apperr.IsCode`。

**`disputeItems` GROUP BY**

| 场景 | 原逐行 SUM | 新 GROUP BY | 结论 |
|---|---|---|---|
| 无 after_sale_items | `COALESCE(SUM,0)=0` | map 缺省 0 | 等价 |
| 同一 line 多行 | SUM 汇总 | GROUP BY 汇总 | 等价 |
| 同一 line 既有 REJECTED 与非 REJECTED | 仅非 REJECTED 参与 | 同一 `a.status <> 'REJECTED'` | 等价 |
| 订单行不在 map | `used=0` | `usedByLine[line]=0` | 等价 |
| `rows.Next` 中途出错 | `QueryRow.Scan` 返回 | **无 `rows.Err()`，可能静默** | **不等价（错误路径）** |

## 2. 错误处理核验

- **`rows.Close()`**：循环后显式 `Close` 并检查错误；`Scan` 失败时也 `_ = rows.Close()` 后返回；**保留**。
- **`Scan` 错误**：返回 raw error；原实现 `apperr.Internal`；**错误码语义变化**（非阻断，因 `RunDisputeConsumer` 对 raw/Internal 都重试）。
- **`rows.Err()`**：**缺失**。标准 `database/sql` 用法应在 `for rows.Next()` 结束后检查 `rows.Err()`；当前 `Close()` 成功时不会暴露迭代中途错误。这是本重构唯一实质注记。
- **`GROUP BY` 无 `FOR UPDATE`**：与原来逐行读一致，不新增行锁；`disputeItems` 仍在 `s.db` 只读，随后 `CreateAfterSale` 自己加锁/重算，锁行为不变。

## 3. 性能 / 锁

- 逐行 N+1 → 单次 `GROUP BY i.line_no`；扫描量从 O(订单行) 次往返降为 1 次。
- `after_sales(order_no, status)`/`after_sale_items(after_sale_id, line_no)` 是既有索引方向；`GROUP BY` 可能用临时表，但集合是**单订单**的 after-sale 行，规模小；没有新增锁（无 `FOR UPDATE`）。
- 未发现性能/锁回退；`rows.Err()` 是错误路径问题，不影响正常查询计划。

## 4. 范围 / 证据

- `c0f6449..6c9cf1b` 只含 `internal/services/aftersales/dispute_consumer.go`、`internal/services/order/refund_consumer.go` + docs；无迁移/proto/Spec。
- 独立复跑 aftersales `TestAC58` 6/6、`internal/integration` 2/2；作者 order 全包 415.701s PASS 采纳（未复跑 415s）。
- `rows.Err()` 未覆盖，属错误路径；不影响本轮 AC-58 语义（纯重构，AC-58 状态不变）。

## 5. 结论

**SCOPED-PASS（0 blocker；1 非阻断正确性注记）。** seam 复用与 GROUP BY 在正常/空/重复/REJECTED 过滤路径上等价；`rows.Close`/`Scan` 错误处理保留，`RunDisputeConsumer` 的 Permanent 分类保留；唯一实质注记是缺少 `rows.Err()`（以及 `Scan/Close` raw error 未包 `apperr.Internal`），属错误路径，建议后续硬化补齐。

**release_status: NOT RELEASE；AC-58 状态不变（有引用）；合入/Release 由人类决定。**
