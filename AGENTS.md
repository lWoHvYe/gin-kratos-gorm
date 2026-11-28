# AGENTS.md v4.0.0

> 2026-11-29 v4.0.0（MAJOR：重定义审查原则 6/9/10/20 与 R0–R3 分层、模型一致性、轮次上限、文档类边界）；只写操作细节，冲突以宪法 v4.0.0 为准。

## 0. 读取层级

- **每次变更必读**：本文件、宪法、目标 Spec、它链接的 ADR。
- **按阶段读**：plan/tasks、测试日志/证据、台账顶部（运行状态）、目标模块代码；**代码阶段另读 `docs/development.md`**（构建/测试/集成环境）。
- **按需读**：`docs/checklists/**`、`docs/guides/**`、`docs/adr/template.md`；非规范，不作为验收依据。
- **历史/参考**：`docs/archive/**`、`docs/specs/README.md`（重定向）、旧台账条目；不作为 current authority。
- 不要默认加载整个 `docs/`；先读必读，再按问题取用。

## 1. 谁做什么

| 角色 | 是谁 | 做 | 不做 |
|---|---|---|---|
| 作者 | 主会话 | 写 Spec/ADR/plan/tasks；实现；交证据；记录人类决定 | 审自己；改写审查者裁决；合入 |
| 审查者 | 独立 subagent（代码阶段有运行时；该阶段不能复跑时写明原因/未覆盖并取得人类书面豁免） | 按 R0–R3 审 Spec/ADR/代码/文档；写裁决；更新验收表 | 改代码；改 Spec/ADR 正文（验收表除外）；给补丁建议 |
| 人类 | 人 | 批准 Spec/ADR；合入；Release；回答业务裁决题 | 逐条核对文字/语法 |

- 作者和审查者都先读宪法；本文件只把原则落成操作。
- 作者可用 subagent 做机械子任务；审查者始终独立。
- 修改宪法/本文件仍按宪法 Governance：作者起草、审查者审查、人类批准。

## 2. 流程

- 变更范围/停止：见宪法 20。审查按 **R0–R3** 分层（白名单/模板见 `review-task.md`）：R0/R1 最多 1 轮，R2/R3 最多 2 轮；R2/R3 同一问题 2 次 FAIL 停止/分类/重置；R0/R1 不计数，1 轮后由人类裁决。
- **分层审查**：见宪法 6；R0–R3 白名单、模板与 DoD 见 `.specify/memory/review-task.md`。机器门不可放松；R3 的模型/证据要求不得降级。
- **质量指标（台账记）**：逃逸率（合入后缺陷 / change）、送审前自检捕获率、分层轮次（R0/R1 ≤1，R2/R3 ≤2）、误报阻断率；治理变更不追求完美，但实际缺陷即使轻也阻断。

**所有工件送审/报批前，作者必须自检（不过不送审）**：
- R0：通读、每个 `文件:行号` 打开确认、引用/事实/token 检查；不建模型表；实际缺陷（逻辑/纰漏/冲突/悖论/事实）修完再送。
- R1：引用/版本/事实核对，并证明 diff 不含 AC/INV/行为/状态/契约变更；不建模型表。
- R2/R3：先写模型表（状态/所有者/迁移/触发/后置条件/权威/AC），把每条新句映射到表行；附矛盾清单与可达性（代码路径）；R2/R3 无表不送审。能跑的测试/静态检查先跑。
- 所有层：已知限制（如有）登记 owner/expiry/影响；人类接受后作注记；未声明的缺口按缺陷处理。

### 2.1 契约变更

| 步 | 动作 | 谁 | 产物 |
|---|---|---|---|
| 1 | 写 Spec（附录 A）；命中附录 B 写 ADR 并链接 | 作者 | Spec、ADR |
| 2 | 契约审查（§3） | 审查者 | 台账 |
| 3 | 批准 Spec 和链接 ADR；回答业务裁决题 | 人类 | 台账 |
| 4 | 写 plan/tasks：`baseline_impact`、`stop_conditions`、AC→检查；实现按阶段分批，批后停下交证据 | 作者 | plan/tasks/代码/日志 |
| 5 | 代码审查（§3）；更新验收表 | 审查者 | 台账、Spec |
| 6 | 合入、Release | 人类 | 台账 |

- plan 不省略；金额、库存、权限、履约准入不得只写“不涉及”。
- 第 2 步 FAIL 回第 1 步。第 5 步 FAIL：代码不符 Spec/ADR 回第 4 步；架构/设计问题或 R3 同一问题第二次不过且判为设计问题，冻结回 Spec/ADR；越界按契约变更重走。R1 走第 1 步的轻量版（只改引用/版本/非规范文本，不写 plan/tasks），只走 1 轮；R2/R3 最多 2 轮，之后人类分类/重置。
- 紧急修复不设 hotpath：走最短 Spec/实现流程，当日取得人类批准（这是既有 Spec/实现批准，不是新增批准点）；不得用 hotfix/新 change_id 绕过 FAIL。

### 2.2 实现变更

- 行为已被批准 Spec 覆盖、且不触及契约主题：走 2.1 第 4–6 步；不新建 Spec/ADR。
- 无法归入或触及契约主题：按契约变更。
- **bugfix 不设特殊路由**：满足上述条件就是实现变更；否则是契约变更。用现有工具修，不新建 Spec。
- Spec 与代码冲突且无法归入实现变更：停止实现，交人类裁决（宪法 16）；不得由实现变更吸收。
- 同一时间只推进一个 change_id；并行需人类批准。
- 实现工具不得无人值守连续执行；`speckit-implement` 按阶段分批。

### 2.3 Spec 布局

- 所有 active Spec 在 `specs/<id>/spec.md`；`specs/README.md` 是唯一 index。
- 状态源见宪法 4/5。
- `docs/specs/` 只做重定向；`specs/sdd-struct-align-01` 为 historical，不进入当前 index。
- 新工作 `specs/<feature>`；变更原地更新；evidence 放 `specs/<id>/evidence/<change_id>/`。
- 不得同时维护同一能力的两份 active Spec。

## 3. 审查者任务书

作者启动审查者时只用下面这段，不得增删。

```text
你是独立审查者。先读 .specify/memory/constitution.md、AGENTS.md、.specify/memory/review-task.md，再读 Spec 和它链接的 ADR。
change_id: <编号>; 级别: 契约变更 | 实现变更 | 治理变更; Spec/ADR: <路径，治理变更写"无">
声称受影响的其他 Spec 的 AC: <编号，没有写"无">
base: <sha>; head: <sha>; 阶段: Spec | 代码
风险层: R0 | R1 | R2 | R3（作者声明；审查者可升级；R0 不得用于 Spec/ADR/代码/迁移/脚本/配置；R1 不得用于代码/迁移/脚本/配置；改变审查流程/状态机的治理文本按 R2/R3；不得降级）
只依据 Spec/ADR/宪法、全部已批准文本、HEAD 代码、plan 与测试日志（含 HEAD 绑定证据与独立 oracle）判断，不依据作者自述；base/head 只用于变更绑定/证据，不是 R2/R3 的模型边界；R0/R1 以变更文本为界，可引用未改条款判冲突；其他输入只作问题提案（宪法 7），不作证据。
按 `.specify/memory/review-task.md` 中该风险层的模板输出；作者声明的风险层只是输入，不同意可升级并说明；风险层在任务书提交时锁定，审查开始后升级按 review-task §3 的“重新送审/轮次重置”规则。

一次给全所有 blocking 问题；只追 blocker；R0/R1 最多 1 轮，R2/R3 最多 2 轮；轮次由 review 计数并记台账；作者修完后复跑失败项+diff，R2/R3 加受影响状态的相邻模型；不给补丁；发现设计缺口就停代码，回 Spec/ADR。
```


## 4. 台账与提交

台账 `docs/review-tracking.md`，最新在上，只有一个插入位置；同日条目按插入位置判定，日期只分组。格式：

```text
### YYYY-MM-DD <审查裁决|人类决定|状态变化>: <change_id> - <一句话>
- Actor / Reviewed-by: ...; 级别: 契约变更 | 实现变更 | 治理变更; 阶段: Spec | 代码; base..head: ...
- Spec 和 ADR: <路径>
- 结论: PASS | SCOPED-PASS | FAIL | 批准 | 冻结 | Release; 范围: ...; release_status: NOT RELEASE | PASS
- 取代: <被取代条目的日期和标题> (没有写"无")
- 阻断项: ...; 待办: ...
- AC 位移: <Spec> <AC 编号> <旧状态> -> <新状态> (证据路径)
- 风险层/模型/轮次: R0|R1|R2|R3; 模型: 全模型|变更切片|不适用; 轮次: n/上限（reviewer 计数）; 升级: 无|Rn→Rm（轮次重置）; 未决问题: ...
```

提交尾注：`change_id:`、`Actor:`、`Reviewed-by:`。作者不合入；人类在合入提交补尾注。尾注必须真实；未审写 `Reviewed-by: pending`。

- `change_id`：一次变更一个；新 Spec 用目录名，在途/长期 Spec 在台账登记；登记后不改，不复用。
- `SCOPED-PASS`：只表示声明范围内证据满足，必须列未覆盖 AC/路径；不是 Spec 全量验收/Release。R0/R1 的 PASS 只表示声明范围内无实际缺陷。
- `release_status: PASS` 只表示该审查范围证据满足，不是 Release；Release 只能由人类做。

## 5. 交付要求

每次代码交付满足宪法 11–15，并带对应 AC：

- 证据与复跑：R0/R1 不要求证据段，不得声称测试通过；R2/R3 按宪法 11–15 与 `review-task.md` §5；路径 `specs/<id>/evidence/<change_id>/`（在途 `docs/implementation/**`，治理变更 `docs/collab/qc-reports/`）；台账写精确路径与 HEAD。缺项按证据不足退回。

## 6. 工具（非规则）

- Spec Kit：契约变更可用 specify/clarify/plan/tasks/implement；implement 分批；checklist 是作者自检；converge 只参考。核心模板/脚本不改；扩展走 preset/override 官方机制。
- 不引入新角色/新状态文件；R0–R3 是审查强度分类，不是角色/状态。
