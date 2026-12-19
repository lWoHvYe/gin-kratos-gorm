# 0010 ai-ops-brief — discovery（不是契约）

> 状态：discovery；未批准。边界：`internal/services/ai/{ops_brief,ops_brief_scheduler}.go`；不覆盖 chat/tools/RAG/provider。

## 1. 边界/角色

- `OpsBrief`：确定性聚合订单/售后/低库存；不使用模型；summary/links。
- `LatestOpsBrief`：Redis `ai:ops:latest`；无 -> NotFound。
- `OpsFeedback`：rating±1、day、comment≤500；LPUSH/LTRIM 1000/180d。
- Scheduler：每日一次；done/lock；webhook HMAC；成功后写 latest/done 48h。
- 不负责：chat/工具；不写业务数据。

## 2. 状态/所有权

| 数据 | 所有者 | 说明 |
|---|---|---|
| `ai:ops:latest` | scheduler | 48h |
| `ai:ops:brief:<day>` | scheduler | done 48h |
| `ai:ops:brief:lock:<day>` | scheduler | 30m |
| `ai:ops:feedback:<day>` | OpsFeedback | 180d/1000 |

## 3. 候选 AC

| ID | 行为 | 检查引用 | 状态 |
|---|---|---|---|
| AIO-01 | days 默认1/上限30；聚合订单/售后/低库存；summary/links | `ops_brief.go`；**无直接测试** | 未验证 |
| AIO-02 | 聚合 RPC 失败 -> Unavailable；不写 latest | `ops_brief.go`；**无直接测试** | 未验证 |
| AIO-03 | Latest：无 -> NotFound；有 -> 解码 | `ops_brief.go`；**无直接测试** | 未验证 |
| AIO-04 | OpsFeedback rating±1/comment≤500/day/LTRIM 1000/180d | `ops_brief.go`；**无直接测试** | 未验证 |
| AIO-05 | scheduler 每日一次；done/lock；失败释放 lock | `ops_brief_scheduler.go`；**无直接测试** | 未验证 |
| AIO-06 | webhook HMAC timestamp/body；secret≥16；2xx | `ops_brief_scheduler_test.go` | 有引用 |
| AIO-07 | webhook 失败不写 latest/done；成功后 48h | `ops_brief_scheduler.go`；**无直接测试** | 未验证 |
| AIO-08 | AI/ops brief 失败不影响主链路 | 架构不变量；**无测试** | 未验证 |

## 4. 未知/待裁决

- `OpsBrief(ctx,nil)` 的 nil req 是否安全？代码 req.GetDays() 在 nil proto 上安全；契约写清。
- 低库存 threshold=10/limit=5 是否固定。
- webhook 重试/DLQ；scheduler 多副本锁。
- OpsFeedback 权限/admin_user_id 来源。
- latest/done 48h 过期后的读行为。

## 5. ADR 触发

- 确定性 brief/无模型、webhook 签名、scheduler 单日锁。
- 若改为模型生成/多副本调度，另立 ADR。

## 6. 下一步

1. 确认 unknown。
2. 写 `specs/0010-ai-ops-brief/spec.md`；契约 B。
