# MODE MATRIX — R0–R3 × 变更类型 × 执行模式

> **DRAFT / NOT EFFECTIVE。** Mode 是作者侧执行方式，不是角色/状态/证据；B 仍独立审查。
> 原则：**最小够用**——R0/R1 不套流程；R2 只 Plan/Implement；R3 才按变更类型启用 PO/Architect。

## 1. 矩阵

| 风险层 | 变更类型 | A 的 mode 顺序 | phase gates | B 的审查 | mode cards |
|---|---|---|---|---|---|
| **R0** | 文档/索引/台账/非规范文本 | **Direct** | 无 | R0（1 轮） | 不用 |
| **R1** | 非行为性 Spec/ADR：引用/版本/链接/非规范措辞 | **Reference** | G1 | R1（1 轮） | 不用 |
| **R2** | plan/tasks、runbook procedure、非关键实现/测试 | **Plan → Implement（→ Review-fix）** | G2 + G3 | R2（2 轮） | 可选；不强制 |
| **R3 契约** | 行为/AC/ADR/迁移/状态机/跨服务/资金/库存/权限 | **PO → Architect → Plan → Implement → Review-fix** | G4 + G5 + G2 + G3 | R3（2 轮，2-FAIL 停） | 建议用（PO/Architect/Plan/Implement/Review-fix） |
| **R3 code-only** | 已有批准 Spec/ADR，只改实现/测试 | **Implement → Review-fix** | G2 + G3 | R3 | 可选；跳过 PO/Architect |
| **R3 治理** | 宪法/AGENTS/review-task/流程/状态机文本 | **Governance → Review-fix** | G6 | R3 | 可选 |

## 2. 模式定义（只列差异）

| mode | 做什么 | 不做什么 | card |
|---|---|---|---|
| **Direct** | 直接改文档/索引/台账；读必要文件 | 不建 Spec/ADR/plan；不套模板 | 不用 |
| **Reference** | 只改引用/版本/链接/非规范措辞；证明无规范变更 | 不改 AC/INV/行为/状态/契约 | 不用 |
| **Plan** | 写 plan/tasks：目标、AC→检查、allowed/forbidden、stop、baseline_impact | 不改 Spec/ADR；不写代码 | 轻量 card |
| **Implement** | 按已批准 Spec/ADR/plan 写代码/测试/证据 | 不改契约；不越界 | Developer card |
| **PO** | 目标/非目标、AC、状态所有权、裁决题、未决 | 不写实现/ADR | 完整 card |
| **Architect** | ADR/状态机/5 窗口/备选/假设/迁移 | 不写业务/AC/代码 | 完整 card |
| **Governance** | 改治理文本；写 invariant map（保留/替换/退役/延后） | 不改业务/代码；不夹带契约 | 轻量 card |
| **Review-fix** | 只修 B 的 blockers；重跑失败项+diff | 不扩范围、不改设计 | 完整 card |
| **B Reviewer** | 独立 PASS/SCOPED-PASS/FAIL | 不改代码/正文；不给补丁 | review-task |

## 2.1 Gate vs Card

- **Gate 是试点中 R2/R3 的建议最低实践**；R0 无 gate，R1 只 G1。
- **Mode card 是可选扩展**：R3 契约建议用；R2/其他层出现 phase bleed 才用；不强制。
- **R2 runbook procedure 的 G3**：用 dry-run/手动演练日志作为证据，不要求代码测试；其余 R2 实现仍按 G3。
- Gate/card 都不是批准点/证据；B 不按它们判 PASS。详见 `PHASE-GATES.md`。

## 3. 选择规则

1. **R0/R1 不得套 mode cards/gates**（R1 只 G1）；Direct/Reference 即可，否则就是 over-process。
2. **R2 不启用 PO/Architect**；如果发现行为/AC/ADR/迁移变更 → **立即停，重分类 R3**，走 PO/Architect。
3. **R3 契约**才走 PO→Architect；**R3 code-only** 跳过 PO/Architect；**R3 治理** 走 Governance。
4. **R3 code-only 发现设计缺口** → 停，回 Architect；不得在 Implement 里硬改设计。
5. **Review-fix 不是计划 mode**：只在 B FAIL 后进入；只修 blockers。
6. **gate/card 不是证据**：B 只审 artifacts/evidence，不因“没用 mode card/没勾 gate”判 FAIL；缺 Spec/ADR/plan/证据才按原规则阻断。
7. **一个 change 一个 mode 序列**；不并行演两个 mode。
8. **mode 不写台账状态字段**；试点记录写 `docs/implementation/ab-mode-observation.md`。

## 4. 最小 artifacts（按层）

| 层 | 最小 artifacts | 不要求 |
|---|---|---|
| R0 | diff、台账（如状态） | Spec/ADR/plan/mode card |
| R1 | diff、核对表 | plan/mode card |
| R2 | plan/tasks、evidence | Spec/ADR（除非升级 R3） |
| R3 契约 | Spec、ADR、plan/tasks、evidence | 无 |
| R3 code-only | 已批准 Spec/ADR、plan/tasks、evidence | 新 PO/Architect |
| R3 治理 | diff、台账、invariant map | Spec/ADR/代码 |

## 5. 反模式

- R0 文档改个链接，却写 mode card/plan → over-process；
- R2 runbook 改动却启用 PO/Architect → 多一层；
- R3 code-only 重新写 Spec/ADR → 重复；
- R3 治理夹带业务变更 → 违反“一个 change 一个问题”；
- B 检查“有没有用 mode card” → 把非规范工具变成门禁；
- 同一会话里 PO 谈实现、Dev 改契约 → role bleed，停。
