# R3 高风险最小 A-Preflight（规范性引用）

> 由 AGENTS §5 引入；不是 gate/PASS，不替代 B、不写 AC。完整四层见 `author-verification.md` §4.1。

- 适用：R3 高风险（定义见 `r3-flow.md`）。
- 范围：本次 diff / 受影响 AC；public 入口所有 early-return 的 commit/log 副作用。
- 反向变异：至少 1 个核心不变量，删/改核心分支后测试必须 FAIL。
- 红 seam / 测试真实性：核心 seam 测试先红后绿；负例断言错误分类、状态未变和执行器调用数 0；多 item/batch 负例覆盖非首项；确认命中目标分支而不是被更早 quota/guard 拒绝的假绿；反向变异不能替代红先行。
- 授权/审批三角：operator/authorizer/reviewer 两两互异；金额取权威行；双人复核按阈值。
- 证据底稿：`.tmp/review/<change_id>/A-VERIFY.md`，不提交。
- 输出：实际命令/退出码、未覆盖、残留；不写 PASS/AC 状态。
- 不适用项写 `N/A + 理由`；不得省略。
