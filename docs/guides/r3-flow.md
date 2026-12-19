# R3 flow（规范性引用）

> 由 AGENTS §2/§2.1/§8 引入；最小 A-Preflight 见 §5/`preflight-r3-high-risk.md`；冲突以宪法/AGENTS 为准。

## 流程

- 顺序：Spec+ADR → Clarify（仅 R3 高风险）→ 人类确认 → 最终文本确认/摘要 → Author Pre-Contract Check → 契约 B → 人类批准 Spec+ADR → plan/tasks → 核心 seam 红测试 → 实现 → allowed_paths 检查 → A-Preflight（仅高风险）→ 代码 B → AC/Release。
- Clarify：仅 R3 高风险；`clarify_decisions` 写 Spec/ADR，open 不得进契约 B；author 清、human 确认（字段见下）。workflow 在 human 最终文本 gate 后把**整个 Clarifications 节**（表全部列+节内文字）的摘要记到 `.tmp/review/<change_id>/CLARIFY-APPROVED.json`；节内文本之后若实质改动必须重新 human 确认并重新 record（摘要不覆盖 Spec 其他章节）；`check_clarify_closed.py --approval` 在 contract B 前/plan 前重验，摘要不符即停。记录由 workflow 顺序生成，不是密码学身份凭证。
- Author Pre-Contract Check：R3 高风险在 contract B 前必须有 `.tmp/review/<change_id>/AUTHOR-PRECHECK.md`（模板 `docs/guides/author-precheck-template.md`），覆盖 scope matrix、幂等权威、validation/error、compatibility/rollback、baseline impact、stop conditions、AC→check、red seam；它是作者自检输入，不是 B。缺文件/缺章时 workflow 停。
- 契约 B：AC、状态所有权、兼容/回滚、未决、`clarify_decisions`、Spec/ADR outcome 可见性；code-only 且不改这些不重复。
- 人类门：Spec+ADR 批准一次（可含 Clarify）；合入/Release 人类；AC 只审查者写。
- R2：一页 plan profile，无契约 B；普通 R3 A-Preflight 按需。
- B 节点：`contract-b` 在人类批准 Spec+ADR 前、`code-b` 在实现+A-Preflight 后；由 workflow 的独立 prompt step 执行（新上下文，同模型可）；human gate 不得代替 B。

## R3 高风险

- 定义（canonical）：资金、库存、权限、跨服务状态机、迁移，以及相关安全/审批入口；普通 R3 不含这些风险。
- Clarify 记录：`question/decision/owner/status(open|closed)/approved_by/date`；author 清、human 确认；open 不进契约 B。
- plan/tasks：R3 高风险必须有 tasks；每条 `AC→check/依赖/红 seam/负例/退出`；`baseline_impact/stop_conditions/AC→check`。
- 核心 seam 测试先写红再实现；research/data-model/contracts/quickstart 按 R3 需要生成，可提交。
- 测试真实性：负例必须断言错误分类（如 permanent/DLQ）、状态不变和 0 次副作用/执行器调用，不能只写 `err != nil`；多 item/batch 负例覆盖非首项；必须证明命中目标分支（更早 quota/guard 拒绝的“err != nil”是假绿）。事后反向变异只能补充证明，不能冒充红先行。
- 改动范围：实现 diff 必须在 plan 的 `allowed_paths` 内且不在 `forbidden_paths`；`allowed_paths` 之外的看板/索引状态改动应另按 gate/批准处理，不得顺手改。
- allowed_paths 的基线是 implement 前自动捕获的 `IMPLEMENTATION-BASE`（当时的 `git rev-parse HEAD`）。`/speckit-plan`、`/speckit-tasks` 生成但未提交的 `specs/<id>/` 文件也在 base..worktree diff 中：要么在 capture 前提交它们，要么把 `specs/<id>/` 列入 `allowed_paths`；否则 gate 会把 workflow 自身产物判越界。
- 高风险验证：真实 seam E2E 同一环境、同一 head 连续运行两次均 PASS（不改代码），加负例/并发/race；unit/precheck-only 不作为 outcome 证据，除非人类 waiver；B 可同模型但需独立上下文，保留人类抽查关键 diff。
- design FAIL 冻结：代码 B 首个 `design` blocker → 停代码；tasks/plan-only 同轮修正；改 ADR/AC/状态所有权回契约 B + 人类；拆 change 需非作者批准；不逐条补丁。
- A-Preflight：见 `preflight-r3-high-risk.md`（最小）；完整方法见 `author-verification.md` §4.1。
