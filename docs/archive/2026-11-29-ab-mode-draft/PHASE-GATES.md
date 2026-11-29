# PHASE GATES — 阶段出口检查（最小）

> **DRAFT / NOT EFFECTIVE。** Gate 是作者侧 exit checklist，不是批准点/证据/新状态；B 不按 gate 判 PASS。
> **Gate 是试点建议；mode card 是可选扩展。** R0 无 gate；R1 一个 Reference gate；R2 两个；R3 按类型。

## 1. Gate vs Mode Card

| | Phase gate | Mode card |
|---|---|---|
| 回答 | "这个阶段做完了吗？" | "在这个阶段怎么做事？" |
| 形态 | 5–8 条 exit checklist | goal/inputs/forbidden/stop/output |
| 必要性 | **试点中 R2/R3 建议使用** | 可选；R3 契约或 phase bleed 时用 |
| 是否新批准点 | 否 | 否 |
| B 是否检查 | 不作为 PASS 条件；只审 artifacts | 不检查 |
| 记录 | plan/tasks 或试点记录 | 不写台账状态 |

## 2. Gate 定义

### G1. Reference gate（R1）

- [ ] diff 只含引用/版本/链接/非规范措辞；
- [ ] 不含 AC/INV/行为/状态/契约变更；
- [ ] 核对表能证明“无规范变更”；
- [ ] 若触及规范语义 → 停，升级 R3。

### G2. Plan gate（R2/R3）

- [ ] 目标/范围/非目标；
- [ ] 每个 AC 有检查（测试/契约检查/可观测指标）；
- [ ] `baseline_impact`、`stop_conditions`、allowed/forbidden paths；
- [ ] 实现按阶段分批，批后停下交证据；
- [ ] 若发现行为/AC/ADR/迁移变更 → 停，重分类 R3。

### G3. Implement gate（R2/R3）

- [ ] 实际测试/静态检查/手动演练日志绑定 HEAD（runbook 用 dry-run）；
- [ ] 受影响 AC 有对应检查/证据；
- [ ] 非回归证据（跨服务/既有 AC）；
- [ ] 已知限制有 owner/expiry/范围/INV；
- [ ] 未改 Spec/ADR；无越界；
- [ ] hardening backlog 已记（不阻断）；
- [ ] 没有用局部锁/if/默认 false 掩盖协议问题。

### G4. Spec gate（R3 契约）

- [ ] 目标/非目标；
- [ ] AC 可判定（EARS 或现行 Spec 允许的 GWT/FR/SC 语法）、能落到检查；
- [ ] 状态所有权唯一；
- [ ] 契约/异常恢复/5 窗口；
- [ ] `[NEEDS CLARIFICATION]` 清零或转裁决题；
- [ ] 验收状态表/延期清单（owner/expiry）。

### G5. ADR gate（R3 契约）

- [ ] Decision + 不变量；
- [ ] 状态机/非法迁移/终态；
- [ ] 5 崩溃窗口 + 恢复所有者；
- [ ] 备选与否决理由；
- [ ] 假设/不确定性；
- [ ] 取代哪条 ADR（没有写“无”）；
- [ ] 每条决策由 AC/INV/测试核对。

### G6. Governance gate（R3 治理）

- [ ] invariant map：保留/替换/退役/延后；
- [ ] 每条旧规则有处置；
- [ ] 不含业务/AC/代码；
- [ ] 旧/新文本可 diff；
- [ ] 走 R3 审查。

## 3. 使用

- 作者在切阶段前自查；gate 不过 → 修 artifact，不进入下一阶段。
- 记录：plan/tasks 里勾选，或试点 `docs/implementation/ab-mode-observation.md`；**不写台账状态字段**。
- B 只审 artifacts/evidence；gate 不是 PASS 条件，缺 artifact 才按原规则阻断。
- R0 不需要 gate；R1 只 G1；R2 用 G2/G3；R3 契约 G4/G5/G2/G3；R3 code-only G2/G3；R3 治理 G6。
