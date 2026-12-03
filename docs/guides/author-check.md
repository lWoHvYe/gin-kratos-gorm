# Author Check（送审前作者门；不过不送审；不是 B/审批点）

本次 governance 只定**手工门 + 证据格式**；自动脚本另立 `AUTHOR-TOOL-01`，试点后再上。

| # | 检查 | 必须留下的证据 |
|---|---|---|
| 1 | 模型表：状态/所有者/迁移/触发/后置/权威/AC | `plan.md` 的 `## Model` 表；每条新句映射 |
| 2 | 矛盾/可达：状态机/迁移/事件/权限/双写 | `plan.md` 的 `## Contradictions` + 可达性结论 |
| 3 | `文件:行号` | `plan.md` 的 `## Citations`：逐条勾选/日期 |
| 4 | migration 不可变/编号 | plan `## Migration`：新增/修改清单；已应用文件 0 修改；ALTER/backfill 说明；新增编号唯一/无冲突（对照 migrations 目录） |
| 5 | check ref | AC 表：test/contract/metric/oracle；源码路径不算 test；planned 测试标注 |
| 6 | AC 状态 | 作者留空 `—`；不预填 |
| 7 | 旧路径 | plan `## Old Paths`：旧 caller/consumer/直退矩阵 + flag/退役计划 |
| 8 | 端到端 | 可复制命令 + 预期结果；不是只跑单测 |
| 9 | 自检结论 | `plan.md` 的 `## Author Sign-off`：签名/日期/未覆盖项；不过不送审 |

## 决策权

- 批准 Spec/ADR 内技术由作者；业务/契约/状态所有权/架构/不可逆交人类。
- 人类批准点：Spec+ADR、合入、Release、豁免/KL；技术实现不上交。

## DoD

- 端到端命令通过；旧路径退役/flag；AC ref 真实；R3 负例/并发/故障；迁移 forward-only + 回滚语义；无半接线。
- **迁移回滚语义**：migration 只前向、不改已应用文件；“回滚”=停 worker/代码回退 + 数据保留/人工回填，不提供 down migration，除非 ADR 明确。
- **半接线判据**：新路径未完成端到端/旧路径仍可写且无 flag → 不得合并。

## 2-FAIL 定义

- `1 B = 初次 + 一次修复验证`；same issue=同一关闭判据未满足。
- 2 次 FAIL：fact→修作者门+当前 change；design→Spec/ADR/人类；implementation→代码 B。
- `reset` 只用于 design；fact/implementation 在当前 change 修完并复审，不换 change。

## 指标

fact/design/implementation blocker 数及占比；review 轮次；半接线时长；技术问题上交数；端到端时间。分母=blocker 总数/change 数；owner=lead。
