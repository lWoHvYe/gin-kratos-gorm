# Modes & Phase Gates（按需读，非规范）

> 配合 `AGENTS.md` v4.2.0 §2.5 使用；非规范操作指南，冲突以宪法/AGENTS/review-task 为准。
> **Gate/card 都是作者侧工具**：不是批准点、不是证据、不是状态；B 不按它们判 PASS，缺 artifacts/evidence 才按原规则阻断。

## 1. R0–R3 矩阵

| 风险层 | 变更类型 | A 的 mode | phase gates | B 的审查 | mode cards |
|---|---|---|---|---|---|
| **R0** | 文档/索引/台账/非规范文本 | **Direct** | 无 | R0（1 轮） | 不用 |
| **R1** | 非行为性 Spec/ADR：引用/版本/链接/非规范措辞 | **Reference** | G1 | R1（1 轮） | 不用 |
| **R2** | plan/tasks、runbook procedure、非关键实现/测试 | **Plan → Implement（→ Review-fix）** | G2 + G3 | R2（2 轮） | 可选；不强制 |
| **R3 契约** | 行为/AC/ADR/迁移/状态机/跨服务/资金/库存/权限 | **PO → Architect → Plan → Implement → Review-fix** | G4 + G5 + G2 + G3 | R3（2 轮，2-FAIL 停） | 建议用 |
| **R3 code-only** | 已有批准 Spec/ADR，只改实现/测试 | **Implement → Review-fix** | G2 + G3 | R3 | 可选；跳过 PO/Architect |
| **R3 治理** | 宪法/AGENTS/review-task/流程/状态机文本 | **Governance → Review-fix** | G6 | R3 | 可选 |

规则：
- R0/R1 不建 Spec/ADR/plan，不套 cards（R1 只 G1）。
- R2 不启用 PO/Architect；发现行为/AC/ADR/迁移变更 → 停，重分类 R3。
- R3 契约走 PO→Architect；R3 code-only 跳过 PO/Architect；设计缺口回 Architect。
- R3 治理不夹带业务/代码/契约。
- Gate/card 不是证据；B 只审 artifacts/evidence。

## 2. Gate vs Card

| | Phase gate | Mode card |
|---|---|---|
| 回答 | 这个阶段做完了吗 | 这个阶段怎么做事 |
| 形态 | 5–8 条 exit checklist | goal/inputs/forbidden/stop/output |
| 必要性 | R2/R3 建议用；R0 无/R1 只 G1 | 可选；R3 契约建议；R2 不强制 |
| 新批准点 | 否 | 否 |
| B 检查 | 不按 gate 判 PASS | 不检查 |
| 记录 | plan/tasks 或试点记录 | 不写台账状态 |

## 3. Phase gates

### G1 Reference（R1）

- [ ] diff 只含引用/版本/链接/非规范措辞；
- [ ] 不含 AC/INV/行为/状态/契约变更；
- [ ] 核对表能证明“无规范变更”；
- [ ] 触及规范语义 → 停，升级 R3。

### G2 Plan（R2/R3）

- [ ] 目标/范围/非目标；
- [ ] 每个 AC 有检查（测试/契约检查/可观测指标）；
- [ ] `baseline_impact`、`stop_conditions`、allowed/forbidden paths；
- [ ] 实现按阶段分批，批后停下交证据；
- [ ] 发现行为/AC/ADR/迁移变更 → 停，重分类 R3。

### G3 Implement（R2/R3）

- [ ] 测试/静态检查/手动演练日志绑定 HEAD（runbook 用 dry-run）；
- [ ] 受影响 AC 有对应检查/证据；
- [ ] 非回归证据（跨服务/既有 AC）；
- [ ] 已知限制有 owner/expiry/范围/INV；
- [ ] 未改 Spec/ADR；无越界；
- [ ] hardening backlog 已记（不阻断）；
- [ ] 没有用局部锁/if/默认 false 掩盖协议问题。

### G4 Spec（R3 契约）

- [ ] 目标/非目标；
- [ ] AC 可判定（EARS 或现行 Spec 允许的 GWT/FR/SC）、能落到检查；
- [ ] 状态所有权唯一；
- [ ] 契约/异常恢复/5 窗口；
- [ ] `[NEEDS CLARIFICATION]` 清零或转裁决题；
- [ ] 验收状态表/延期清单（owner/expiry）。

### G5 ADR（R3 契约）

- [ ] Decision + 不变量；
- [ ] 状态机/非法迁移/终态；
- [ ] 5 崩溃窗口 + 恢复所有者；
- [ ] 备选与否决理由；
- [ ] 假设/不确定性；
- [ ] 取代哪条 ADR（没有写“无”）；
- [ ] 每条决策由 AC/INV/测试核对。

### G6 Governance（R3 治理）

- [ ] invariant map：保留/替换/退役/延后；
- [ ] 每条旧规则有处置；
- [ ] 不含业务/AC/代码；
- [ ] 旧/新文本可 diff；
- [ ] 走 R3 审查。

## 4. Mode cards（按需）

### Direct（R0）

- Goal：直接改文档/索引/台账/非规范文本。
- Allowed：指定文档/索引；格式/链接/措辞。
- Forbidden：Spec/ADR/代码；行为/状态/契约变更。
- Stop：发现行为/契约变更 → 改 R1/R2/R3。
- Output：diff；台账（如状态变化）。

### Reference（R1）

- Goal：只改引用/版本/链接/非规范 Spec/ADR 措辞。
- Forbidden：AC/INV/行为/状态/契约语义。
- Stop：diff 触及规范语义 → 升级 R3。
- Output：diff + 核对表。

### Plan（R2/R3）

- Goal：写 plan/tasks。
- Allowed：plan/tasks；证据计划。
- Forbidden：改 Spec/ADR；写代码。
- Stop：发现契约变更 → 升级 R3。
- Output：plan/tasks。

### PO（R3 契约）

- Goal：目标/非目标、AC、状态所有权、裁决题、未决。
- Forbidden：技术实现/ADR/代码。
- Stop：业务 Trade-off/AC 不可判定/契约缺口 → 人类。
- Output：Spec 草案 + 未决清单。

### Architect（R3 契约）

- Goal：ADR/状态机/5 窗口/备选/假设/迁移。
- Forbidden：业务/AC/代码；plan 代替 ADR。
- Stop：跨服务/契约缺口/未知依赖 → 人类/回 Spec。
- Output：ADR。

### Implement（R2/R3）

- Goal：按已批准 Spec/ADR/plan 写代码/测试/证据。
- Forbidden：改契约；越界；局部锁/if 绕过协议。
- Stop：契约不符/设计缺陷/测试无法证明 → 回 Spec/ADR。
- Output：代码/测试/日志/证据/反妥协自检。

### Review-fix（R2/R3）

- Goal：只修 B 的 blockers。
- Forbidden：扩范围、改设计。
- Stop：设计缺口/同一问题 2 次 FAIL → 回 Spec/ADR/人类。
- Output：修复 diff + 复跑证据 + 模型表。

### Governance（R3 治理）

- Goal：改治理文本/流程/状态机文本。
- Forbidden：业务/AC/代码；夹带契约。
- Stop：无法映射的旧规则/冲突 → 人类。
- Output：diff + invariant map + 台账。

### B Reviewer

- 按 `.specify/memory/review-task.md` 执行；只拿 artifacts/diff/plan/测试/台账；不拿 A 的推理链；不检查 mode/gate。

## 5. Handoff / compact（R2/R3）

- 切换前写 artifact；状态变化才更新台账；mode 本身不是状态。
- Context packet：mode、change_id、risk_layer、state、contracts（Spec/ADR/版本/章节）、plan/tasks、diff/evidence、known limitations、allowed/forbidden、stop、output。
- Pointer-first；需要引用时 ≤10 行；不复制聊天。
- Compact：只压噪声/重复解释/工具输出；**契约/证据不压**；B 要原文。
- R0/R1 不需要 packet/compact。
- 发现 role bleed（PO 写实现/Dev 改契约/Architect 写代码）→ 停，回上一个 mode/人类。

## 6. 反模式

- R0 文档改个链接却写 mode card/plan → over-process；
- R2 runbook 改动却启用 PO/Architect → 多一层；
- R3 code-only 重新写 Spec/ADR → 重复；
- R3 治理夹带业务变更 → 违反一个 change 一个问题；
- B 检查“有没有用 mode card/gate” → 把非规范工具变成门禁；
- 同一会话 PO 谈实现、Dev 改契约 → role bleed，停。

## 7. Prompts

可直接粘贴的 mode prompts 见 `docs/guides/mode-prompts.md`；不要求每次加载，按 mode 取用。
