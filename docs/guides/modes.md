# Modes & Phase Gates（按需读，非规范）

> 配合 `AGENTS.md` v4.4.0 §2.5 使用；非规范操作指南，冲突以宪法 v5.0.0 / AGENTS v4.4.0 / review-task v1.6.0 为准。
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
- [ ] 规范措辞 → R2；行为/AC/状态/契约变更 → R3。

### G2 Plan（R2/R3）

- [ ] 目标/范围/非目标；
- [ ] 模型表（状态/所有者/迁移/触发/后置/权威/AC；runbook 可用步骤/回滚表）；
- [ ] ADR Constraints 表（ADR/Revision/条款/不变量/MUST/MUST NOT/验证；无 ADR 写“无”并说明未命中附录 B）；
- [ ] 每个 AC 有检查（测试/契约检查/可观测指标）；
- [ ] `baseline_impact`、`stop_conditions`、allowed/forbidden paths；
- [ ] tasks：每条有 ID、精确文件路径、AC 映射（无则“无”）、ADR 追溯（`§X` 或“无”）、依赖/顺序、DoD/证据；第一条任务读 linked Spec/ADR 并列出受约束项；
- [ ] tasks 分批：按阶段/故事先关键路径/MVP；每批可停/验证；行为变更含测试任务（负例/边界）；纯文档/治理写 no-test 理由；迁移/回滚/兼容切换/清理/文档/quickstart 如适用；
- [ ] 每条任务可执行、可验证；禁止“实现 X”这种不可验收描述；完成前逐条核对 ADR MUST/MUST NOT/验证，无法核对则停；
- [ ] 用 tasks-template 时保留 `[ID] [P?] [Story]`、checkbox/status、Dependencies/Execution Order、每 story 测试；测试先失败再实现；
- [ ] tasks 落在 `specs/<feature>/tasks.md` 或 `docs/implementation/<change_id>/tasks.md`，不维护两份；
- [ ] 已知限制 owner/expiry/范围/INV；
- [ ] 测试/证据计划 + 迁移/回滚（如适用）；
- [ ] plan header：change_id/级别/风险层/base/依据/模式；用 plan-template 时 Branch/Date/Spec/Input；
- [ ] 用 plan-template 时保留 Summary/Technical Context/Constitution Check/Project Structure；Complexity Tracking 如适用；research/data-model/contracts/quickstart 如适用，不省略；
- [ ] 发现行为/AC/ADR/迁移变更 → 停，重分类 R3。

### G3 Implement（R2/R3）

- [ ] evidence 头表（change_id/级别/风险层/依据/base/head/结论）；
- [ ] 测试/静态检查/手动演练日志绑定 HEAD（runbook 用 dry-run）；
- [ ] 命令/结果/日志路径绑定 HEAD；
- [ ] 【测试范围】【未覆盖范围】【取舍】三节；未覆盖有原因/owner/expiry/豁免；
- [ ] 受影响 AC 有对应检查/证据；
- [ ] 非回归证据（跨服务/既有 AC）；
- [ ] 已知限制有 owner/expiry/范围/INV；
- [ ] 未改 Spec/ADR；无越界；
- [ ] hardening backlog 已记（不阻断）；
- [ ] 没有用局部锁/if/默认 false 掩盖协议问题。

### G4 Spec（R3 契约）

- [ ] 目标/非目标/边界；
- [ ] AC 可判定（EARS 或 GWT；FR/SC 需映射到 AC/scenario，不能替代）；
- [ ] 状态所有权唯一；
- [ ] 契约/异常恢复/5 窗口（预期行为 + 恢复所有者，不写机制）；链接已有 ADR，无则标记待 Architect 产出；
- [ ] 可达性：每条 AC 的现有触发态 `文件:行号`；不可达标 `[不确定]`；
- [ ] 假设与不确定性；
- [ ] 业务裁决题（带编号选项，没有写“无”）；每处歧义 `[NEEDS CLARIFICATION]` 清零或转裁决题；
- [ ] 验收状态表（AC/状态/检查类型/证据路径/审查者）+ 延期清单（owner/expiry/reason）；
- [ ] 用 spec-template 时保留 User Scenarios & Testing/Edge Cases/Requirements/Success Criteria/Assumptions，并加“附录 A 对照”；Key Entities 若涉及数据；FR/SC 不替代 AC；
- [ ] Spec frontmatter：id/title/status/version/updated_at/owner/change_id/parent_change_id/approved_by/approved_at/domain/supersedes/superseded_by/adr；头部统一用 `---` frontmatter（不用 YAML 围栏）。

### G5 ADR（R3 契约）

- [ ] 元数据：Status（作者写 proposed，accepted 由人类批准）/Date/Deciders/Related Spec/Integration owner；
- [ ] 背景：问题/约束/当前行为/为什么现在；
- [ ] Decision + 不变量；
- [ ] 状态机/非法迁移/终态；
- [ ] 5 崩溃窗口 + 恢复所有者 + 幂等/证据；
- [ ] 备选与否决 + 为什么不用局部锁/if/flag；
- [ ] 反模式自省：多状态揉字段/同路径 2+ 分支/当前实现当设计/兼容切换收口移除回滚/永久 flag；
- [ ] 假设/不确定性；
- [ ] 兼容/回滚；取代哪条 ADR（没有写“无”）；
- [ ] 验证：AC/INV/测试/模型/可观测；高风险独立 oracle；无 oracle 不写“已验证”；
- [ ] 后果：运维/监控/人工队列/成本/清理。

### G6 Governance（R3 治理）

- [ ] 目标/非目标；可验证指标（baseline/口径/owner）；停止条件与回滚；
- [ ] 结构收益：缩短哪类失败或证伪时间；
- [ ] invariant map：保留/替换/退役/延后；
- [ ] 每条旧规则有处置；
- [ ] 不含业务/AC/代码；
- [ ] 旧/新文本可 diff；
- [ ] 走 R3 审查。

## 4. Mode cards（按需）

> Direct/Reference 只是定义；R0/R1 不要求加载 card，R2/R3 才按矩阵取用。

> 模板对齐：Spec 按宪法附录 A；ADR 按 `docs/adr/template.md`；plan 按 plan-template + 实际 plan 字段；Spec Kit 的 mandatory 章节不因精简而省略。

### Direct（R0）

- Goal：直接改文档/索引/台账/非规范文本。
- Allowed：指定文档/索引；格式/链接/措辞。
- Forbidden：Spec/ADR/代码；行为/状态/契约变更。
- Stop：发现行为/契约变更 → 改 R1/R2/R3。
- Output：diff；台账（如状态变化）。

### Reference（R1）

- Goal：只改引用/版本/链接/非规范 Spec/ADR 措辞。
- Forbidden：AC/INV/行为/状态/契约语义。
- Stop：规范措辞 → R2；行为/AC/状态/契约变更 → R3。
- Output：diff + 核对表。

### Plan（R2/R3）

- Goal：写 plan/tasks（header、非目标、模型表、ADR Constraints、tasks 追溯/DoD、分批、已知限制）。
- Allowed：plan/tasks；证据计划。
- Forbidden：改 Spec/ADR；写代码。
- Stop：发现契约变更 → 升级 R3。
- Output：plan/tasks（含 header、模型表、ADR Constraints、tasks 追溯/DoD、已知限制 owner/expiry）。

### PO（R3 契约）

- Goal：目标/非目标、AC、状态所有权、契约/异常恢复、可达性、假设、裁决题、未决。
- Forbidden：技术实现/ADR/代码。
- Stop：业务 Trade-off/AC 不可判定/契约缺口 → 人类。
- Output：Spec 草案（含附录 A/frontmatter）+ 验收表/延期清单 + 未决清单。

### Architect（R3 契约）

- Goal：ADR/背景/状态机/5 窗口/备选/反模式/假设/迁移/后果。
- Forbidden：业务/AC/代码；plan 代替 ADR。
- Stop：跨服务/契约缺口/未知依赖 → 人类/回 Spec。
- Output：ADR（含元数据/背景/反模式/验证/后果）。

### Implement（R2/R3）

- Goal：按已批准 Spec/ADR/plan 写代码/测试/证据。
- Forbidden：改契约；越界；局部锁/if 绕过协议。
- Stop：契约不符/设计缺陷/测试无法证明 → 回 Spec/ADR。
- Output：代码/测试/日志/证据（按 docs/guides/evidence.md 结构）/已知限制（owner/expiry）/反妥协自检。

### Review-fix（R2/R3）

- Goal：只修 B 的 blockers。
- Forbidden：扩范围、改设计。
- Stop：设计缺口/同一问题 2 次 FAIL → 回 Spec/ADR/人类。
- Output：修复 diff + 复跑证据 + 模型表。

### Governance（R3 治理）

- Goal：改治理文本/流程/状态机文本；目标/指标/停止/回滚。
- Forbidden：业务/AC/代码；夹带契约。
- Stop：无法映射的旧规则/冲突/无指标 → 停（无指标不落地）。
- Output：diff + invariant map + 指标/停止/回滚 + 台账。

### B Reviewer

- 按 `.specify/memory/review-task.md` 执行；只拿 artifacts/diff/plan/测试/台账；不拿 A 的推理链；不检查 mode/gate。
- 报告头：change_id/级别/阶段/风险层/base/head/审查者/裁决/轮次/未覆盖/release_status；blocker 带 `文件:行号`。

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
- R3 治理夹带业务变更 → 违反一个 change 一个交付目标或根因；
- B 检查“有没有用 mode card/gate” → 把非规范工具变成门禁；
- 同一会话 PO 谈实现、Dev 改契约 → role bleed，停。

## 7. Prompts

可直接粘贴的 mode prompts 见 `docs/guides/mode-prompts.md`；不要求每次加载，按 mode 取用。
