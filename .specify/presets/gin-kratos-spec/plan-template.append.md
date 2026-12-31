## 项目约束（仅列本变更实际受约束的项）

- **ADR/INV**：链接相关 ADR（版本/条款）与领域不变量；写清 MUST / MUST NOT。若无 ADR，写“无 + 理由”。机制、状态机、并发、迁移以 ADR 为准。
- **状态所有权 / 异常恢复**：核心状态只能有一个写入方；写清幂等、重试、超时、崩溃恢复、部分成功和兼容/回滚。不能达到可判定时回 Spec/ADR，不用 plan 猜。
- **测试**：行为变更必须有测试；高风险按 [high-risk-review.md](../../docs/guides/high-risk-review.md) 做红 seam、负例、并发/race 和真实 seam E2E。不要用 unit/precheck-only 代替 outcome。必要时说明关键行为如何验证、需要哪些真实依赖/条件及限制；不要求逐 AC 建立验证矩阵，也不要求把运行证据复制进 plan。
- **范围**：只写实现所需的改动路径和约束；不做无关重构/目录整理/扩 ignore。WIP、时间盒、deadline、allowed_paths 不是 plan 字段，团队节奏见 [delivery-contract.md](../../docs/guides/delivery-contract.md)。
- 尽量用上游标准结构；`research.md`、`data-model.md`、`contracts/`、`quickstart.md` 按设计需要生成，不硬造空文件。
