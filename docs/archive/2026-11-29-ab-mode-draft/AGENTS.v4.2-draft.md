# AGENTS.md v4.2.0-draft

> **DRAFT / NOT EFFECTIVE。** v4.2.0-draft：新增 §2.5 按 R0–R3 选执行模式；其余同 v4.1.0。只写操作细节，冲突以宪法 v4.1.0 为准。

## 0. 读取层级与上下文预算

- **每次变更必读**：本文件、宪法、目标 Spec、它链接的 ADR。
- **按阶段读**：plan/tasks、测试日志/证据、台账顶部、目标模块代码；代码阶段另读 `docs/development.md`；**审查者另读 `review-task.md`**（R0–R3 模板/DoD）。
- **按需读**：`docs/checklists/**`、`docs/guides/**`、`docs/adr/template.md`；非规范，不作为验收依据。
- **历史/参考**：`docs/archive/**`、`docs/specs/README.md`（重定向）、旧台账条目；不作为 current authority。
- **预算**：常驻上下文 = 宪法 + 本文件；review-task 只给审查者；checklists/guides 按需；不默认加载整个 `docs/`。常驻总量目标 ≤225 行（宪法 ≤100 + 本文件 ≤125）；review-task 仅审查者（≤105），不计常驻；超出时先移细节到引用，不加行。

## 1. 谁做什么

| 角色 | 是谁 | 做 | 不做 |
|---|---|---|---|
| 作者 | 主会话 | 写 Spec/ADR/plan/tasks；实现；交证据；记录人类决定；对复发约束做硬化 | 审自己；改写审查者裁决；合入 |
| 审查者 | 独立 subagent（代码阶段有运行时；不能复跑时写明原因/未覆盖并取得人类书面豁免） | 按 R0–R3 审 Spec/ADR/代码/文档；写裁决；更新验收表；检查硬化/未决 | 改代码；改 Spec/ADR 正文（验收表除外）；给补丁建议 |
| 人类 | 人 | 批准 Spec/ADR；合入；Release；回答业务裁决题；批准豁免/known limitation | 逐条核对文字/语法 |

- 作者和审查者都先读宪法；本文件只把原则落成操作。
- 作者可用 subagent 做机械子任务；审查者始终独立。
- 修改宪法/本文件仍按宪法 Governance：作者起草、审查者审查、人类批准。
- **R0–R3 是审查强度分类，不是角色/状态**；不新增角色或状态文件。

## 2. 流程

- 变更范围/停止：见宪法 20。一个 change 只解决一个问题（R2/R3）；R0/R1 可合并。
- 审查按 **R0–R3** 分层（白名单/模板见 `review-task.md`）：R0/R1 最多 1 轮，R2/R3 最多 2 轮；R2/R3 同一问题 2 次 FAIL 停止/分类/重置；R0/R1 不计数，1 轮后由人类裁决。
- **质量指标（台账记）**：分层轮次、返工率、误报阻断率、验证覆盖；逃逸率仅在有缺陷记录时可选。定义见 `docs/guides/metrics.md`。不用于个人绩效。
- **送审前作者自检（不过不送审）**：
  - R0：通读、每个 `文件:行号` 打开确认、引用/事实/token 检查；实际缺陷修完再送。
  - R1：引用/版本/事实核对，并证明 diff 不含 AC/INV/行为/状态/契约变更。
  - R2/R3：先写模型表（状态/所有者/迁移/触发/后置条件/权威/AC），每条新句映射到表行；附矛盾清单与可达性；能跑的测试/静态检查先跑。

### 2.1 契约变更

| 步 | 动作 | 谁 | 产物 |
|---|---|---|---|
| 1 | 写 Spec（附录 A：目标/非目标、AC、`[NEEDS CLARIFICATION]`）；命中附录 B 写 ADR 并链接 | 作者 | Spec、ADR |
| 2 | 契约审查（§3） | 审查者 | 台账 |
| 3 | 批准 Spec 和链接 ADR；回答业务裁决题；未决清零或转裁决题/known limitation | 人类 | 台账 |
| 4 | 写 plan/tasks：`baseline_impact`、`stop_conditions`、AC→检查、允许/禁止路径；实现按阶段分批，批后停下交证据 | 作者 | plan/tasks/代码/日志 |
| 5 | 代码审查（§3）；更新验收表；检查硬化 | 审查者 | 台账、Spec |
| 6 | 合入、Release | 人类 | 台账 |

- plan 不省略；金额、库存、权限、履约准入不得只写“不涉及”。
- 第 2 步 FAIL 回第 1 步。第 5 步 FAIL：代码不符 Spec/ADR 回第 4 步；架构/设计问题或 R3 同一问题第二次不过且判为设计问题，冻结回 Spec/ADR；越界按契约变更重走。
- **硬化（观察项，不阻断）**：R2/R3 的 blocker 修复后，若约束**可机械化且会复发**（金额/精度、权限/租户、状态迁移、字段兼容、迁移 CHECK、fail-closed），作者 SHOULD 在 plan/tasks 登记 hardening（test/lint/arch check/CI）；未做只记 backlog，不作为 PASS 条件；一次性问题不新增门禁。硬化结果记入台账待办（不单列字段），不新建状态文件。
- 紧急修复不设 hotpath：走最短 Spec/实现流程，当日取得人类批准（既有 Spec/实现批准，不是新增批准点）；不得用 hotfix/新 change_id 绕过 FAIL。
- R0/R1 走第 1 步的轻量版（只改引用/版本/非规范文本，不写 plan/tasks），只走 1 轮。

### 2.2 实现变更

- 行为已被批准 Spec 覆盖、且不触及契约主题：走 2.1 第 4–6 步；不新建 Spec/ADR。
- 无法归入或触及契约主题：按契约变更。
- **bugfix 不设特殊路由**，用现有工具修；Spec 与代码冲突且无法归入实现变更时，停止实现交人类裁决（宪法 16）。
- 同一时间只推进一个 change_id；并行需人类批准。
- 实现工具不得无人值守连续执行；`speckit-implement` 按阶段分批。
- 实现变更若触发 R2/R3 且产生复发约束，同样适用 2.1 的硬化规则。

### 2.3 Spec 布局

- 所有 active Spec 在 `specs/<id>/spec.md`；`specs/README.md` 是唯一 index。
- 已批准 Spec 的版本/生命周期以 `specs/README.md` 为准；AC 状态以 Spec 验收表为准；运行状态以台账为准。
- `docs/specs/` 只做重定向；`specs/sdd-struct-align-01` 为 historical，不入 index。
- 新工作 `specs/<feature>`；变更原地更新；evidence 放 `specs/<id>/evidence/<change_id>/`；不得同时维护两份 active Spec。

### 2.4 R0–R3 与轮次

- R0/R1 最多 1 轮，R2/R3 最多 2 轮（2-FAIL 停）；白名单/模板/DoD/升级以 `review-task.md` 为准；不得降级，作者可升级。

### 2.5 执行模式（非规范，按 R0–R3 取最小够用）

- **R0/R1**：Direct / Reference；不建 Spec/ADR/plan，不套 mode cards。
- **R2**：Plan → Implement（→ Review-fix）；不启用 PO/Architect；发现行为/AC/ADR/迁移变更即停，重分类 R3。
- **R3 契约**：PO → Architect → Plan → Implement → Review-fix；**R3 code-only** 跳过 PO/Architect；**R3 治理** 用 Governance。
- **Phase gate（试点建议，非 current 规则）**：R0 无；R1 G1；R2 G2+G3；R3 契约 G4+G5+G2+G3；code-only G2+G3；治理 G6。细节见 `docs/guides/modes.md`（提升后创建；试点材料在 archive，非 current authority）。Gate 是作者侧 exit checklist，不是批准点/证据；B 不按 gate 判 PASS。
- **Mode card（可选扩展）**：R3 契约建议用；R2 不强制；出现 phase bleed 才用。
- mode/gate 都不是角色/状态/证据；B 仍按 `review-task.md` 审 artifacts，不检查 mode/gate。
- 矩阵与边界见 `docs/archive/2026-11-29-ab-mode-draft/MODE-MATRIX.md`（试点；提升前不生效）。

## 3. 审查者任务书

作者启动审查者时只填以下字段，完整任务书与输出模板见 `review-task.md` §0/§3；不得增删、不得降级：

```text
change_id: <编号>; 级别: 契约变更 | 实现变更 | 治理变更; Spec/ADR: <路径，治理变更写"无">
声称受影响的其他 Spec 的 AC: <编号，没有写"无">
base: <sha>; head: <sha>; 阶段: Spec | 代码
风险层: R0 | R1 | R2 | R3（作者声明；审查者可升级）
```

- 审查者按 `review-task.md` 执行：先独立建模型/事实，再一次给全 blocker，只复跑失败项+diff；不给补丁；设计缺口回 Spec/ADR。

## 4. 台账与提交

- 台账 `docs/review-tracking.md`，最新在上，只有一个插入位置；同日按插入位置判定。
- `SCOPED-PASS` 只表示声明范围证据满足，必须列未覆盖 AC/路径；`release_status: PASS` 不是 Release，Release 只能由人类做。
- 尾注 `change_id`/`Actor`/`Reviewed-by`；作者不合入；未审写 `pending`；格式/字段见 `docs/guides/ledger.md`。
- `change_id`：一次变更一个；新 Spec 用目录名；在途/长期 Spec 在台账登记；登记后不改、不复用。

## 5. 交付与证据

- R0/R1：不要求执行证据；不得声称测试通过。
- R2/R3：按宪法 11–15；证据放 `specs/<id>/evidence/<change_id>/`；绑定 HEAD；高风险附并发/故障证据；R3 标“已验证”须独立 oracle；带对应 AC，缺项按证据不足退回。
- 已知限制：owner/expiry/范围/受影响不变量；人类接受后作注记；细节见 `docs/guides/evidence.md`。

## 6. 度量（观察期）

- 指标：分层轮次、返工率、误报阻断率、验证覆盖；逃逸率仅在有缺陷记录时可选。口径见 `docs/guides/metrics.md`；只用于观察期诊断，不用于个人绩效；目标值由人类定。

## 7. 工具（非规则）

- Spec Kit：契约变更可用 specify/clarify/plan/tasks/implement；implement 分批；checklist 是作者自检；converge 只参考；核心模板/脚本不改；扩展走 preset/override。
- ADR 桥接：plan 必须有 ADR Constraints，tasks 每条带 `ADR: §X`；`implement` 只读 tasks；见 `docs/guides/spec-kit.md`；不引入新角色/状态文件。
