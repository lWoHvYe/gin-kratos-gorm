# MODE CARDS — A 的轻量/完整 modes + B 的 reviewer mode

> 非规范试点。Mode 不是角色/状态；A 始终是作者，B 始终是独立审查者。
> 每个 mode 只做一件事；跨 mode 的决策必须落 artifact，不靠聊天记忆。
> **只按 `MODE-MATRIX.md` 使用**：R0/R1 不用 cards；R2 用 Plan/Implement；R3 契约用 PO/Architect/Implement，R3 code-only 跳过 PO/Architect，R3 治理用 Governance。
> 下方 A0/A0R 只是定义，R0/R1 不加载 card；R2/R3 才加载对应 card。
> **Gate 是试点建议；card 是可选扩展**；先过 `PHASE-GATES.md`，再决定是否用 card。

## A0. Direct mode（R0）

| 项 | 内容 |
|---|---|
| Goal | 直接改文档/索引/台账/非规范文本 |
| Inputs | 目标文件；相关链接；台账顶部（如需） |
| Allowed | 指定文档/索引；格式/链接/措辞 |
| Forbidden | Spec/ADR/代码；行为/状态/契约变更 |
| Stop | 发现行为/契约变更 → 停，改 R1/R2/R3 |
| Output | diff；台账（如状态变化） |
| Exit | diff 可读；无规范变更 |

## A0R. Reference mode（R1）

| 项 | 内容 |
|---|---|
| Goal | 只改引用/版本/链接/非规范 Spec/ADR 措辞 |
| Inputs | 目标 Spec/ADR；引用表；台账顶部 |
| Allowed | 引用、版本、链接、非规范措辞 |
| Forbidden | AC/INV/行为/状态/契约语义 |
| Stop | diff 触及 AC/INV/行为/状态 → 升级 R3 |
| Output | diff + 核对表（证明无规范变更） |
| Exit | 事实/引用/版本正确；无规范变更 |

## A2P. Plan mode（R2）

| 项 | 内容 |
|---|---|
| Goal | 写 plan/tasks：目标、AC→检查、allowed/forbidden、stop、baseline_impact |
| Inputs | 已批准 Spec/ADR（如有）；台账顶部；development.md |
| Allowed | plan/tasks；证据计划 |
| Forbidden | 改 Spec/ADR；写代码 |
| Stop | 发现行为/AC/ADR/迁移变更 → 停，重分类 R3 |
| Output | plan/tasks |
| Exit | 每个 AC 有检查；allowed/forbidden/stop 明确；baseline_impact 写清 |

## A1. PO mode

| 项 | 内容 |
|---|---|
| Goal | 把业务意图变成可判定 Spec：目标/非目标、AC、状态所有权、业务裁决题、未决 |
| Inputs | 人类需求；当前 Spec/README；相关 ADR/INV；台账顶部 |
| Allowed | Spec、业务裁决题、`[NEEDS CLARIFICATION]`；不改 ADR/代码 |
| Forbidden | 技术选型、API/表结构、实现细节；替人类做业务取舍 |
| Stop | 业务 Trade-off、契约缺口、无法判定 AC → 人类 |
| Output | Spec 草案（附录 A）；未决清单 |
| Exit | AC 可判定；非目标明确；未决清零或转裁决题 |

## A2. Architect mode

| 项 | 内容 |
|---|---|
| Goal | 把已批准 Spec 落成 ADR：机制、状态机、失败窗口、迁移、恢复所有者 |
| Inputs | 已批准 Spec；ADR 模板；architecture baseline；现有 ADR |
| Allowed | ADR/Revision/Addendum；不改 Spec/代码 |
| Forbidden | 写业务/AC；写代码；用 plan 代替 ADR |
| Stop | 跨服务/契约缺口、未知依赖、风险无法闭环 → 人类/回 Spec |
| Output | ADR（附录 B）；5 崩溃窗口；备选与否决；假设 |
| Exit | 决策可追溯到 AC/INV/测试；未决清零 |

## A3. Implement（Developer）mode

| 项 | 内容 |
|---|---|
| Goal | 按已批准 Spec/ADR 写 plan/tasks、代码、测试、证据 |
| Inputs | Spec/ADR；plan/tasks；`docs/development.md`；台账顶部 |
| Allowed | 计划内的代码/测试/迁移；`specs/<id>/evidence/` |
| Forbidden | 改 Spec/ADR；越界改未授权文件；用局部锁/if 绕过协议 |
| Stop | 契约不符、设计缺陷、测试无法证明 → 停，回 Spec/ADR |
| Output | 代码/测试/日志；【测试范围】【未覆盖】【取舍】；反妥协自检 |
| Exit | 证据绑定 HEAD；受影响 AC 有对应检查；硬化 backlog 已记 |

## A4. Review-fix mode

| 项 | 内容 |
|---|---|
| Goal | 只修 B 的 blockers；不扩范围、不改设计 |
| Inputs | B 的 verdict；失败项；diff；模型表 |
| Allowed | 只改失败项 + 必要相邻；重跑失败项+diff |
| Forbidden | 新增范围；改契约；用"加锁/加 if"掩盖设计问题 |
| Stop | 设计缺口、同一问题 2 次 FAIL → 回 Spec/ADR/人类 |
| Output | 修复 diff；复跑证据；模型表更新 |
| Exit | blockers 关闭；未引入新失败；台账可记 |

## A5. Governance mode（R3 治理）

| 项 | 内容 |
|---|---|
| Goal | 改宪法/AGENTS/review-task/流程/状态机文本 |
| Inputs | 旧/新文本；invariant map；台账顶部 |
| Allowed | 治理文本；invariant map（保留/替换/退役/延后） |
| Forbidden | 业务/AC/代码；夹带契约变更 |
| Stop | 无法映射的旧规则/冲突 → 人类 |
| Output | diff + invariant map + 台账 |
| Exit | 每条旧规则有处置；无业务变更；R3 审查 |

## B. Reviewer mode（独立上下文）

| 项 | 内容 |
|---|---|
| Goal | 独立判断 PASS/SCOPED-PASS/FAIL；不替作者设计 |
| Inputs | Spec/ADR、diff、plan/tasks、测试日志、台账顶部；**不给 A 的推理链** |
| Allowed | 读；写裁决/报告；更新 Spec 验收表 |
| Forbidden | 改代码；改 Spec/ADR 正文（验收表除外）；给补丁 |
| Stop | 证据不足/契约缺口/R3 未决 → 不 PASS |
| Output | 裁决 + 问题 + AC 位移 + review_scope + release_status |
| Exit | 独立模型；证据绑定 HEAD；R3 未决=0；硬化只记录 |

## Mode 切换规则

1. **一次只在一个 mode**；A 不并行演两个 mode。
2. 切换前：写 artifact + 更新台账（如果状态变化）；否则只写 artifact。
3. **compact**：只带决策/约束/未决/证据指针，丢掉聊天过程。
4. 下一个 mode 只加载自己的 inputs；不继承整段对话。
5. 发现 role bleed（PO 谈实现、Dev 改契约、Architect 写代码）→ 停，回上一个 mode 或人类。
6. B 不参与 A 的 mode 切换；B 只拿到 artifacts/diff。
