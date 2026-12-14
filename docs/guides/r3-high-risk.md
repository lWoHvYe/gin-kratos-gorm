# R3 高风险细则（规范性引用）

> 由 `r3-flow`/AGENTS 引入；冲突以宪法/AGENTS 为准。

- R3 高风险定义（canonical）：资金、库存、权限、跨服务状态机、迁移，以及相关安全/审批入口；普通 R3 不含这些风险。
- Clarify 记录：`question/decision/owner/status(open|closed)/approved_by/date`；author 清、human 确认；open 不进契约 B。
- plan/tasks：R3 高风险必须有 tasks；每条 `AC→check/依赖/红 seam/负例/退出`；`baseline_impact/stop_conditions/AC→check`。
- 核心 seam 测试先写红再实现；不生成 Phase 0/1 研究/数据模型/契约/quickstart（R3 按需）。
- 高风险验证：真实 seam E2E 同一环境、同一 head 连续运行两次均 PASS（不改代码），加负例/并发/race；unit/precheck-only 不作为 outcome 证据，除非人类 waiver。
- design FAIL 冻结：代码 B 首个 `design` blocker → 停代码；tasks/plan-only 同轮修正；改 ADR/AC/状态所有权回契约 B + 人类；拆 change 需非作者批准；不逐条补丁。
- A-Preflight：见 `preflight-r3-high-risk.md`（最小）；完整方法见 `author-verification.md` §4.1。
