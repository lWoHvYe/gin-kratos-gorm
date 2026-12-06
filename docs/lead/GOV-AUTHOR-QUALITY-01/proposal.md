# GOV-AUTHOR-QUALITY-01 — A 作者侧质量闸门与 A-B 交付闭环改造提案

> **状态：DRAFT / PILOT PROPOSAL（阶段 1 待执行）。** 本提案是 A 作者质量改造的 full design；阶段 1 只按 [GOV-A-PREFLIGHT-01](../GOV-A-PREFLIGHT-01/README.md) 试点，不修改 live 规范。
>
> | 项目 | 内容 |
> |---|---|
> | change_id | `GOV-AUTHOR-QUALITY-01` |
> | 类型 / 风险 | 治理变更 / R3 |
> | 提案日期 | 2026-12-06 |
> | 审查基线 | `main` @ `0f45c739efcfa76af063027f50e3d959b83db039`（2026-12-06，含 GOV-EXEC-BINDING-01） |
> | 主要对象 | `AGENTS.md`、`.specify/memory/review-task.md`、`docs/guides/`、Spec/Tasks 模板及项目自有 AI 执行入口 |
> | 不改对象 | 宪法 v7.0.0 的核心原则、现有角色模型、R0–R3 分类、Spec Kit 使用范围、业务 Spec/ADR/AC |
> | 目标 | 降低 B 发现的“作者本应在送审前发现”的缺陷，同时保持 B 的独立发现能力和生产质量底线 |
> | 版本建议 | 本文独立落地时 `AGENTS.md` v6.2.0、`review-task.md` v3.2.0；阶段 1 不写；宪法暂不升级 |
>
> **评审后的执行决定（2026-12-06，覆盖下文冲突处）**
>
> - 阶段 1：2 个真实 change（1 R2 + 1 R3），只使用 [`author-verification.md`](../../guides/author-verification.md) 和 [`GOV-A-PREFLIGHT-01`](../GOV-A-PREFLIGHT-01/README.md)；**不写入 AGENTS/review-task**。
> - 阶段 2：阶段 1 有改善再扩到 6 个；之后才决定是否升级 AGENTS v6.2.0 / review-task v3.2.0。
> - 本文第 5 节“试点准入”只适用于阶段 1/2；第 11/14 节的版本建议和“先写 AGENTS”以本决定为准。
> - 评审意见见 [`GOV-A-PREFLIGHT-01` §8](../GOV-A-PREFLIGHT-01/README.md)。

---

## 0. 执行摘要

### 0.1 要解决的不是“B 审查不够严格”，而是“A 交付成熟度不足”

当前反馈是：A 编码完成后，未经足够的作者侧验证便提交 B；B 在第一轮发现了不少本可由 A 通过编译、测试、契约核对、diff 自查或基本反向审查发现的问题。结果是 B 事实上承担了第一轮开发质量控制，A 则在 B 指出问题后才补做基本工作。

这会产生三个后果：

1. **职责倒置**：作者的基本质量责任转移给独立审查者。
2. **审查资源浪费**：B 的时间先花在编译、遗漏 AC、测试假绿、明显逻辑错误等低层问题，而非独立判断设计、状态所有权、跨服务不变量和隐蔽边界。
3. **反馈没有沉淀**：同类问题会在不同 change 中反复出现，B 反复做同样的“首轮 QA”。

本提案将作者责任明确为：

> **A 必须证明本次变更已达到“值得独立审查”的成熟度；B 不替 A 完成基本自检，而是独立判断变更是否真的正确。**

### 0.2 核心方案

采用“一个作者 A + 一个独立审查者 B + 人类决策”的原有三角色模型，不恢复多角色流程，不增加正式角色或状态文件。

在 A 与 B 之间增加一个**作者侧交付前验证（Author Preflight）**，它是一组有客观证据的工程活动，不是新的审批角色，也不是新的状态：

1. A 完成需求、契约和实现。
2. A 运行与风险匹配的确定性检查，并核对检查确实覆盖本次行为。
3. A 逐文件审阅自己的最终 diff。
4. A 进行一次“冷读式反向审查”，主动寻找可能推翻自己实现的证据。
5. A 修复自己发现的问题并复跑受影响检查。
6. A 固定最终 HEAD，提交简短的 Preflight 事实包，之后才请求 B。
7. B 使用独立上下文重新建立事实模型，验证 outcome、契约、关键实现和验证证据。
8. B 仍然报告所有真实 blocker；同时标注其中哪些属于 A 按本提案本应预防的问题。
9. 缺陷分类、复发数据用于改善 A 的工作方法和仓库工具，而不是把审查标准无限加严。

### 0.3 最重要的设计取舍

- 不恢复旧版 5/9 项作者门，不增加几十项勾选表。
- 不要求每个 change 都运行全仓库全部测试；按 R0–R3 和实际影响面选择验证。
- 不以 A 写了“自检通过”作为证据；必须有命令、退出码、测试范围、精确 HEAD 和实际 diff。
- 不以 A 的冷读结论替代 B；A 的内部发现清单默认不进入 B 的判断上下文。
- 不降低 B 标准。B 发现真实问题仍然如实报告，不能因问题“本来应该 A 发现”而降级或隐藏。
- 不把每个新发现都变成新的规范条款。先识别根因，再优先将可重复约束编码到测试、lint、架构检查或脚本。

---

## 1. 现状与问题证据

### 1.1 当前治理基线

当前 live 体系已经具备正确的基本框架：

- 宪法 v7.0.0：行为变更先有 Spec；ADR 记录不可逆决策；AC 状态不能由作者自行标记；审查者独立；高风险变更需要相应证据；Release 由人类决定。
- AGENTS v6.0.0：作者、审查者、人类三角色；R0–R3 风险分层；WIP=1；一个 change 一个 outcome；follow-up 不计进度；时间盒和独立 diff 审计。
- review-task v3.0.0：B 独立建模，检查 outcome、Spec/ADR、代码、测试和 check refs；一次列出 blocker；作者不自行修改裁决。
- Spec Kit：当前只使用 `specify → plan → tasks`，后续由 A 按项目约束手工实现；本提案不把 `speckit-implement` 恢复为必经环节。
- 工程验证：仓库已有 Go、前端 CI、架构检查、Proto/Migration guard、race 和集成测试等设施。

**问题不是没有制度，而是作者侧制度从“可能形式化自证”被精简后，没有补上一套基于实际验证结果的交付准入。**

### 1.2 现行规范的空隙

GOV-DELIVERY-01 删除作者门、阶段名和 DoD 的理由，是避免 AI 用补文档、勾选清单和自报完成制造进度。这个方向是合理的；但“自我证明”与“作者自我验证”不是同一件事：

| 类型 | 典型表现 | 本提案态度 |
|---|---|---|
| 自我证明 | “我检查过了”“应该没问题”，没有原始输出 | 禁止作为证据 |
| 机械勾选 | 勾完清单就声称完成，不知道检查是否真实执行 | 不采用 |
| 确定性验证 | 实际运行测试、build、vet、lint、架构检查并保留结果 | 必须按风险执行 |
| 需求覆盖验证 | 将 AC 映射到实现与真实检查，确认无遗漏 | 必须 |
| 反向审查 | 主动寻找实现不成立、测试假绿、契约冲突的反例 | 必须按风险执行 |
| 独立审查 | B 使用独立上下文重新判断 | 必须保留 |

AGENTS §8 当前强调 outcome、时间盒和非作者 diff 审计，却没有详细定义“代码何时达到可以交给 B 的成熟度”。review-task 对 B 的职责较完整，但缺少一个能让 B 区分“作者应预防的问题”与“独立审查新增发现”的统一诊断维度。

### 1.3 仓库内已发生的具体例子

以下不是泛泛推测，而是当前仓库历史审查报告中的实际发现。它们说明 A 的问题不只是风格问题，而可能涉及事实、契约和测试有效性。

#### 案例 A：PAY-AC58-CHAIN-01 — 测试通过，但测试计划和证据声明不准确

独立审查报告记录了：

- 证据把尚未验证的 AC-55 描述为“覆盖退款完成”；
- plan 把 `orders.refund_state=REFUNDING` 错误归因给 `AdmitRefund`，实际写入者是 `BlockShipmentForRefund`；
- 测试中的两条并发请求发生在 terminal admission 已存在之后，只走只读快路径，并没有验证首单并发竞态；但作者原本容易把它理解成并发覆盖。

这些问题分别对应**证据真实性、状态写入者核对、测试场景可达性**。若 A 在提交 B 前做了 AC→检查核对、从代码确认 writer、逐步追踪测试实际走过的分支，就有机会自行发现。

报告：<https://github.com/lWoHvYe/gin-kratos-gorm/blob/main/docs/implementation/PAY-AC58-CHAIN-01/evidence/review.md>

#### 案例 B：PAY-AC58-CHAIN-02 — 测试使用过于理想化的短 ID，遗漏生产数据形态

独立审查报告发现：

- 生产 ID 组合后的幂等键约 85 字符，但数据库字段只有 64 字符并执行截断；不同 shipment 在特定情况下会碰撞，导致第二张售后单未创建。
- 测试夹具采用短 ID，未暴露生产长度问题。
- 消费者依赖的 `source` 字段并不属于当时 ADR/registry 规定的必填事件契约；按 ADR 契约产生的事件可能被静默 no-op。
- 测试只直接调用 handler，未覆盖 NATS JSON/consumer 入口等关键接线。

这说明 A 不仅需要“跑测试”，还需要检查**测试数据是否像生产数据、测试是否真实经过目标边界、消费者是否严格依赖已批准的契约字段**。

报告：<https://github.com/lWoHvYe/gin-kratos-gorm/blob/main/docs/implementation/PAY-AC58-CHAIN-02/evidence/review.md>

#### 案例 C：PAY-FB-01 — 断言范围与声称的副作用范围不一致

独立审查报告指出，某测试把 inventory、promotion、pricing 依赖设置为 nil，且没有 `order_items`，因此无法观察“第二支付不会触发库存/优惠/发货副作用”；测试只对订单侧若干表做快照，却容易被描述成更大范围的副作用证明。

这属于测试 oracle 与声称范围不匹配。A 应先问“这个测试实际上观察了什么”，再决定可以声称覆盖哪些 AC。

报告：<https://github.com/lWoHvYe/gin-kratos-gorm/blob/main/docs/implementation/PAY-FB-01/evidence/review.md>

### 1.4 根因模型

将上述问题归纳为六类作者侧缺陷：

| 缺陷类型 | 典型症状 | A 应采用的预防方法 |
|---|---|---|
| 契约读取不完整 | 漏看 ADR 约束、把历史材料当现行权威 | 先读 canonical Spec/ADR；做约束清单 |
| 事实模型错误 | 把状态写入者、事件 owner 或数据来源认错 | 从实际代码追踪 writer、事件 producer/consumer、事务边界 |
| 测试可达性不足 | 测了相邻状态或快速路径，却声称覆盖另一条路径 | 追踪测试真实调用链，说明初始状态、触发条件和最终 oracle |
| 测试数据不真实 | 使用短 ID、简化字段或无真实依赖，掩盖生产约束 | 使用生产形态 fixture；检查长度、精度、并发和真实边界 |
| 测试 oracle 不足 | 只断言返回值，不断言持久化状态、副作用和不变量 | 断言业务结果、数据库状态、事件/副作用和拒绝行为 |
| 证据过度声称 | 测试只覆盖局部，却声称 AC/端到端已完成 | AC→check 映射；未覆盖明确降级；不推断测试覆盖 |

这些问题不能靠“让 B 更仔细”来根治。需要 A 在写完代码后以反向立场重新检查。

---

## 2. 参考的主流工程实践与适用边界

本提案借鉴公开工程实践的机制，不照搬其他公司的组织架构或全部流程。

### 2.1 Google Engineering Practices：作者对提交质量负责，测试与变更同交付

Google 的 Change Author’s Guide 将变更写作、变更大小和处理 review feedback 作为作者职责；其小变更指南强调一个自包含变更应只做一件事，并包含相关测试；Google 的 reviewer 指南明确指出，正常情况下应期望作者在代码审查前已经把变更测试到足够可靠，审查者仍需思考边界、并发及代码阅读可发现的问题。

本项目可吸收：

- A 在提交 B 前先自己读最终 diff；
- 行为变化必须带同一变更中的相关测试；
- 变更聚焦一个 outcome，而非把文档整理、无关重构和业务实现混在一起；
- B 不只是复跑测试，更要独立思考边界、并发、设计和用户可见行为；
- 区分阻断问题与纯 polish，避免“追求完美”重新制造审查成本。

不照搬：Google 以人工工程师和组织 reviewer 为背景的授权、人员配置和 CL 习惯，不直接等于 AI 作者的交付门禁。

参考：
- <https://google.github.io/eng-practices/review/developer/>
- <https://google.github.io/eng-practices/review/developer/small-cls.html>
- <https://google.github.io/eng-practices/review/reviewer/looking-for.html>
- <https://google.github.io/eng-practices/review/reviewer/standard.html>

### 2.2 Anthropic：长时程 Agent 必须增量推进，并在完成前真实验证

Anthropic 对 long-running agents 的实践指出，Agent 容易一次做太多、在上下文边界留下半成品，或者看到已有进度就过早宣布完成；增量推进、留下结构化状态，以及让 Agent 使用工具做真实端到端验证能明显改善结果。

本项目可吸收：

- A 只围绕 outcome 做垂直切片；
- 每个阶段结束时保持可构建、可理解的工作树；
- “看起来实现了”不等于功能完成；应通过调用路径和真实依赖验证；
- 验证环境必须易于 Agent 启动和复现，否则自检会退化成静态猜测。

参考：<https://www.anthropic.com/research/effective-harnesses-for-long-running-agents>

### 2.3 Anthropic Agent Evals：确定性检查、模型判断和人工判断组合

Anthropic 将 Agent grader 分为代码型、模型型和人工型：代码检查速度快、可复现、客观，但不擅长开放式判断；模型型评估可处理语义和复杂判断，但存在非确定性，需要人工校准；人工判断质量高但成本高。其 coding-agent eval 指南强调任务应有清晰成功标准、稳定环境和充分测试。

本项目可吸收：

- 编译、格式、lint、测试、契约检查尽量机械化；
- 对状态所有权、业务合理性、过度设计、隐蔽边界使用模型冷读；
- 高风险契约、资金、库存、权限和 Release 仍由人类负责业务决策；
- 不能用一个 LLM 的“我觉得没问题”替代可复现检查。

参考：<https://www.anthropic.com/research/demystifying-evals-for-ai-agents>

### 2.4 OpenAI Harness Engineering：让约束可读、可执行、可反馈

OpenAI 2026 年的 Harness Engineering 文章描述了 Agent 生产代码、测试、CI、文档和开发工具时，工程师的工作重点转向意图、环境、反馈循环和机械化不变量；Codex 在本地审阅自己的改动，再请求其他 Agent review，并通过自定义 lint、结构测试和可观测工具把反复出现的约束编码进仓库。

本项目可吸收：

- 不只增加文字规范；重复出现的问题优先转为现有测试或检查；
- 为 Agent 提供稳定、可见的测试入口、fixture、日志和证据；
- 让 A 的自我 review 与 B 的独立 review 成为不同上下文的两道检查；
- 从 B 的高频发现中识别仓库缺失的工具能力。

不照搬：OpenAI 文中描述的高吞吐团队、较低阻断式合入策略及高度自动化权限，不适合作为本项目的默认合入政策；本项目保留当前人类合入与 Release 决策。

参考：<https://openai.com/index/harness-engineering/>

### 2.5 GitHub：审查与状态检查必须绑定被批准的具体变更

GitHub 的 Branch Protection 和 Status Checks 文档说明，保护分支可以要求 PR review 与 status checks；review approval 对应当时被审查的 diff，后续 diff 改变时可以使审批失效；status check 可以呈现 build/test/scan 结果。

本项目可吸收：

- A-Preflight 与 B Review 都必须绑定精确 HEAD；
- 新提交后，旧的验证结果不能被当作新 HEAD 的验证；
- CI required checks 要求明确且稳定；
- 不能让 skipped job 或未执行测试被误读为通过。

参考：
- <https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches>
- <https://docs.github.com/en/pull-requests/reference/status-checks>

---

## 3. 设计原则

### P1. 作者责任与独立审查责任分离

A 对交付前的工程质量和证据真实性负责；B 对独立验证负责。A 不得把明显可发现问题转交 B；B 也不得因为 A 做过自检就放弃独立判断。

### P2. 证据优先于自述

任何“通过”“覆盖”“已验证”都必须有可检查事实支撑：精确 HEAD、命令、退出码、测试范围、实际断言和 oracle。A 的文字说明只是索引，不是证据。

### P3. 先验证客观事实，再做语义判断

格式、编译、lint、单元/集成测试、生成文件一致性尽可能由工具完成；语义、契约、架构、并发和业务边界由作者冷读与 B 独立判断补足。

### P4. 以行为和不变量为中心，不以代码行或清单长度为中心

自检不是“检查了多少项”，而是是否能够发现会导致错误业务行为的反例。测试要验证对外行为和真实持久化结果，不能只验证内部方法被调用。

### P5. 风险驱动，不做所有变更同一强度

R0/R1 不套代码自检流程；R2 做局部、可复现的验证；R3 按契约、状态和风险进行完整预检；高风险额外考虑并发、故障和恢复。

### P6. 修复重复根因，避免治理膨胀

同类问题出现两次，优先分析是否可以通过测试、lint、架构 guard、模板约束或执行脚本自动预防。只有工具无法约束的内容才保留在操作指南。

### P7. 不以首轮通过率单独代表质量

若首轮通过率提升是通过减少测试、降低 B 标准或不报告问题实现的，则属于失败。应同时观察 A 可预防 blocker、B 发现的独立风险、回归缺陷和验证成本。

---

## 4. 目标工作模型：A 端完整闭环，B 端独立审查

### 4.1 A 的内部工作阶段

A 仍是一个作者角色。以下是 A 内部工作方式，不是新角色，也不要求每一步单独创建 Agent。

| 阶段 | 名称 | 要完成的事 | 输出/退出条件 |
|---|---|---|---|
| A0 | Scope & Contract | 理解问题、核对当前 Spec/ADR、确认风险、outcome、非目标、调用方可见结果 | 需求和契约可判定；未决业务取舍已交人类 |
| A1 | Thin Plan & Tasks | 形成单一 outcome、done_when、路径边界、验证策略和最小任务切片 | Plan/Tasks 可直接执行；行为变化有测试任务 |
| A2 | Implement | 按垂直切片实现，测试与代码同步演进，不做无关 follow-up | 本次 outcome 的实现、测试、接线均完成 |
| A3 | Deterministic Verify | 执行风险匹配的命令；核对测试真实性、AC 覆盖和当前 HEAD | 所有必须检查均有真实结果；失败已修复或明确停止 |
| A4 | Cold-read Self Review | 换一种立场审视 diff、契约、状态和反例；必要时使用新上下文 | 找到的问题已修复；剩余不确定性诚实记录 |
| A5 | Repair & Re-verify | 修复 A3/A4 发现的问题，重新执行受影响检查 | 修复已由实际结果验证；没有陈旧 HEAD 证据 |
| A6 | Handoff | 固定 base/head，组织简短事实包，明确未覆盖范围 | 达到 Author Preflight 准入条件，方可请求 B |

R0/R1 只执行适用的轻量步骤；R2/R3 的要求见第 6 节。

### 4.2 A 的冷读式反向审查

A4 是本提案的关键，但不能把它设计为“再问模型一次有没有问题”。

**推荐方式：**

1. 使用新的上下文或独立的临时审查会话；
2. 输入原始 Spec/ADR、当前代码 diff、相关现有代码、测试源码和必要运行契约；
3. 不传给冷读者 A 的实现解释、主观完成声明、预期结论或 B 历史审查报告；
4. 要求从业务行为、状态所有权、异常路径、并发、幂等、数据兼容、调用接线、测试真实性、复杂度等方面寻找反例；
5. 输出仅包括可定位的 finding、影响、复现/证据、严重程度和建议验证方法，不输出冗长思维过程；
6. 原始 A 仍负责判断、修复和验证，不允许冷读者代替 A 写补丁或颁发 PASS。

**冷读者不是 B。** 它属于 A 的作者侧质量活动，发现的问题先交还 A 修复。B 不应仅因 A 的冷读结果就接受结论，仍独立建立模型。

**是否必须用不同模型：**

- R2：新上下文优先；可使用同模型，但必须隔离作者的实现叙述。
- R3 普通：新上下文为默认；不同模型作为增强手段，不作为形式化独立性的唯一证明。
- R3 高风险：建议不同模型或具有不同审查提示/验证策略的第二冷读；但不得因此取消真正独立的 B。

### 4.3 A 与 B 的信息边界

| 信息 | A 的冷读者 | B |
|---|---|---|
| 原始 Spec/ADR/AC | 必须 | 必须 |
| 最终代码 diff 和相关源代码 | 必须 | 必须 |
| 测试源码与实际结果 | 必须 | 必须 |
| A 的实现推理和自我解释 | 不需要 | 不提供 |
| A 冷读发现清单/主观答辩 | A 内部使用 | 默认不提供 |
| 精确 base/head | 必须 | 必须 |
| 未覆盖范围 | A 先据事实整理 | B 独立核实 |
| B 的审查报告 | 不适用 | B 自行形成 |

B 必须能够直接访问原始契约和 diff，不能只看 A 的摘要。A-Preflight 交付给 B 的是检查事实和文件指针，不是作者的“自证推理”。

---

## 5. Author Preflight：A 交给 B 前的试点准入

### 5.1 准入不是新状态

Author Preflight 是阶段 1/2 试点期间提交审查前应完成的操作条件；不新增 `READY`、`QC-PASS`、`A-PASS` 等治理状态，也不改变现有 PASS/SCOPED-PASS/FAIL 的含义；阶段 1 不写入 AGENTS/review-task。

- **满足准入**：A 可以请求 B 开始审查。
- **不满足准入**：A 继续修复或补验证；尚未进入 B 的审查轮次。
- **不能运行检查**：写明原因、影响和未覆盖；按现行宪法的人类书面豁免/known limitation 规则处理，不能伪造 PASS。

### 5.2 试点准入条件

以下条件按风险层适用。阶段 1 试点中未满足时，A 继续修复或补验证，不进入 B 的审查轮次；是否升级为永久硬门由阶段 2 后的人类决定。

| 类别 | 准入条件 | 可验证事实 |
|---|---|---|
| 目标 | diff 中存在本次 outcome 的实际代码/测试/接线；纯文档除外 | base..head diff |
| 契约 | A 已读取对应 Spec/ADR；契约冲突和业务未决已停止并上交 | Spec/ADR 路径、版本、未决清单 |
| 范围 | 逐文件检查 diff；不存在未解释的越界修改 | `git diff --name-status`、逐文件 review |
| 格式/构建 | 执行项目适用的格式、构建和静态检查 | 真实命令、退出码、输出摘要 |
| 测试 | 行为变化有新增/更新测试；测试能验证行为而非只验证内部实现 | 测试源文件、断言和执行结果 |
| AC 覆盖 | 本次声称完成的 AC 能映射到实现和实际检查 | AC→代码→check 映射 |
| 负例 | 对关键拒绝、异常和边界行为有适当验证 | 负例测试/故障注入或书面不适用理由 |
| 测试真实性 | fixture 不会规避生产约束；测试确实经过声称的路径 | ID 长度、数据 shape、调用链、DB/event oracle |
| 证据 | 测试结果绑定当前最终 HEAD；SKIP/未运行不当作 PASS | SHA、命令、退出码、范围 |
| 自我反审 | A 完成冷读/反向检查，发现项已修复或按现行规则处理 | 仅记录 finding 及 disposition，不提供长篇自评 |
| 未覆盖 | 没有把局部测试夸大为完整 AC/端到端；剩余风险诚实列出 | uncovered 清单与 Spec AC 状态 |

### 5.3 不能用作准入证明的内容

以下任何单项都不能说明作者已完成自验证：

- “我已经检查过”。
- `go test` 有一条通过日志，但没有说明实际运行范围。
- 测试文件存在，但没有核对断言和可达路径。
- 某 AC 在测试名中出现，但测试没有验证该 AC 的业务结果。
- 测试通过，但 fixture 与生产数据形态不一致。
- 只查看 `git diff --stat`，没有逐文件理解修改内容。
- 把 `SKIP`、`not-run`、环境无法启动解释为成功。
- 复制上一次提交的测试结果，却没有确认最终 HEAD 未改变。
- 用 `A-VERIFY.md` 的作者声明代替 CI 或命令原始结果。

### 5.4 A-Preflight 的产物与存放

保留一个简短、结构化、可核验的文件：

```text
.tmp/review/<change_id>/A-VERIFY.md
```

可另存实际命令输出：

```text
.tmp/review/<change_id>/checks/
```

这些材料默认不提交 Git，遵循当前 AGENTS §6 的提交边界。PR/CI 可保留相应 artifact；如果没有 PR，则在 B 启动时提供可访问的本地文件或命令输出。

`A-VERIFY.md` 只记录事实，不写 A 的长篇实现推理，也不宣称审查 PASS。建议模板见附录 A。

### 5.5 证据绑定规则

- A 最终验证前记录 `base` 和 `head`。
- 验证完成后如有任何源代码、测试、配置、Spec/ADR 变动，受影响检查必须重跑；无法证明影响无关时，重跑相应检查。
- `head` 必须与交给 B 的代码 HEAD 一致。
- 若 B 审查中 A 又提交了新 commit，B 依据当前 review-task 的规则核对新 diff；所有依赖旧 HEAD 的测试结果失效时，A 必须重跑。
- 每条命令必须区分 `PASS`、`FAIL`、`SKIP`、`NOT RUN`；后两者不能计入通过数量。
- 对依赖环境的检查，记录环境标识和必要前置条件，不保存秘密信息。

---

## 6. 按 R0–R3 分层执行

本提案不改现行风险定义和 B 轮次上限，只定义 A 的交付前验证深度。

### 6.1 风险矩阵

| 风险层 | 适用范围 | A 的 Preflight | 冷读方式 | B 的重点 |
|---|---|---|---|---|
| R0 | 纯文档/索引/非规范文字 | 核对事实、链接、引用、diff；不运行代码测试 | 通常不需要 | 逻辑、事实、冲突、引用 |
| R1 | 非行为性引用/版本变化 | 核对来源、版本、diff 不含行为/AC/INV 变化 | 可选 | 是否真的没有规范语义变化 |
| R2 | 已批准 Spec 下的实现/测试 | 适用格式/build/vet/lint；受影响包测试；行为负例；AC→check；逐文件 diff；简短冷读 | 新上下文为默认 | 关键逻辑、测试有效性、边界、范围、是否完成 outcome |
| R3 普通 | 行为/AC/ADR/迁移/状态机/跨服务/资金/库存/权限 | 完整 Preflight；测试、契约、调用链、状态写入者、事务/事件、异常恢复核对 | 新上下文必须 | 独立事实模型、相邻状态、兼容/回滚、证据独立性 |
| R3 高风险 | 金钱、库存、权限、安全、数据完整性、跨服务并发、生产迁移等 | R3 全部要求；额外至少一个有针对性的负例、并发或故障验证；必要时真实依赖 E2E | 不同模型/第二冷读建议 | 并发/故障窗口、幂等、恢复、fail-closed、权限边界、数据一致性 |

R3 高风险验证应沿用宪法 C1–C5 与 `docs/development.md`，不重复创造新一套领域规则。

### 6.2 Go 服务变更的验证 profile

本仓已有 `docs/development.md`、Makefile、Go CI，先利用既有设施，不立即新增一套并行质量系统。

| 变更类型 | A 最低验证建议 |
|---|---|
| 单包逻辑变更 | `gofmt`（改动文件）、相关 `go test`、相关 `go vet` 或仓库约定等价检查 |
| 跨包变更 | 受影响包测试、`go vet`、`go build ./...`，并按变更面执行架构/契约 guard |
| Proto/API 变更 | 相关生成命令、生成物一致性检查、proto evolution/contract guard、受影响测试 |
| Migration/schema 变更 | migration guard；新建 disposable DB 实测迁移；相关集成测试；升级/回滚边界说明 |
| 并发/幂等/资金/库存变更 | 相关测试的 `-race`；真实并发或故障注入/等价负例；必要时 MySQL/NATS/Redis 集成测试 |
| 只改测试 | 不仅跑新测试；确认测试在正确前态可达、断言能捕获目标缺陷、没有降低或删除原有断言 |

注意：

1. 不要求每个变更都运行 `make verify`、全量集成测试或全仓 `-race`。选择范围必须由实际 diff 和风险决定。
2. CI 中的完整检查仍是合入保护；本地 A-Preflight 是更早发现问题，不取代 CI。
3. `make verify` 当前不包含 lint 和集成测试；不得把 `make verify` 的结果描述为完整 CI 结果。
4. 集成测试 `SKIP` 不算 PASS；需要依赖时按 `docs/development.md` 配置真实依赖。
5. 若某条测试耗时高，可以按风险选择针对性用例；不能仅为节省时间省略唯一能验证关键不变量的测试。

### 6.3 前端变更的验证 profile

- UI 行为：相关 Unit Test、Typecheck、Build；有用户路径/交互变化时，应运行对应 E2E 或浏览器真实路径验证。
- API 类型/生成代码：重新生成并检查 diff clean。
- 权限/支付状态/订单状态 UI：除了页面渲染，还要验证 API 返回、状态映射、错误/空状态和禁用操作。

### 6.4 R3 契约阶段与代码阶段

- R3 契约阶段仍按现行规则：Spec/ADR → 契约 B → 人类批准 → Plan/Tasks → 实现。
- 代码阶段增加 A-Preflight 后再交 B。
- R3 code-only 使用既有批准 Spec/ADR；不重复重写契约，但 A 必须确认本次 diff 没有暗改契约。

---

## 7. A 的核心验证方法

### 7.1 AC → 实现 → Check 映射

A 只映射本次 change 声称实现或验证的 AC，不建立无差别全仓矩阵。

| AC | 业务可观察结果 | 实际实现/owner | 检查引用 | 检查证明什么 | 未证明什么 |
|---|---|---|---|---|---|
| AC-x | 用户/调用方实际看到的行为 | 真实 writer/handler/consumer | 测试/契约/metric | 精确断言 | 相邻未覆盖范围 |

要求：

- writer/owner 必须从当前代码核实，不能照搬旧 plan 或猜测。
- 检查引用应指 test、contract、metric 或 oracle；测试名本身不构成证明。
- 对于“不得发生”的行为，要有能观察该副作用的 oracle；依赖为 nil 或没有产生可观察数据时，不能声称验证了“无副作用”。
- 若测试只有局部覆盖，应明确标记 `有引用` 或 `未验证`，不声称 AC-VERIFIED。
- 跨服务链要区分“两个服务分别工作”与“事件/调用因果链实际完成”。

### 7.2 测试真实性检查

A 至少要回答：

1. **起始状态是什么？** 测试是不是在真实允许的业务状态上触发？
2. **实际走了哪条路径？** 测试调用是否进入声称的事务、CAS、锁、消息消费者或状态转换？
3. **断言观察了什么？** 返回值、DB 持久化、outbox/event、调用方可见结果，还是仅内部调用计数？
4. **能否捕获目标缺陷？** 如果目标逻辑被删掉/错误改变，测试是否会失败？
5. **fixture 是否贴近生产？** ID 长度、字段精度、枚举、空值、数量、时序、依赖配置是否真实？
6. **负例是否可达？** 并发测试是否真正同时竞争首单；重放测试是否真正重放同一业务身份；异常路径是否真正进入错误分支？
7. **测试有没有被手工预置成不可能状态？** 若有，是否明确这是损坏状态/恢复测试，而非正常路径证据？
8. **有没有未观察到的副作用？** 例如依赖为 nil、没有订单行，却声称库存/促销/履约无副作用。

### 7.3 负例、并发与故障验证

不要求给所有变更机械地加故障注入，但对高风险路径必须验证合理的失败行为。

典型场景：

| 类别 | 需要考虑的反例 |
|---|---|
| 幂等 | 同请求重复、不同请求碰撞、并发首次提交 |
| 金额 | 超额、少额、精度、重复退款、零元/部分退款 |
| 库存 | 超卖、重复释放、并发确认、跨仓隔离 |
| 状态机 | 非法迁移、终态重入、撤销后重放 |
| 消息 | 重复投递、乱序、字段缺失、consumer ack 时机 |
| 事务 | commit 前崩溃、commit 后响应丢失、重试 |
| 兼容 | 老客户端/旧事件格式、滚动升级期间混合版本 |
| 权限 | 越权用户、租户不匹配、身份来自客户端而非服务端 |

A 要选择与本次 outcome 和风险匹配的场景，并说明为什么不相关的场景不执行。

### 7.4 Mutation / 故意破坏测试：作为测试强度工具，而非普遍硬门

对高风险、难以证明测试有效性的场景，可使用以下一种或多种方法：

- mutation testing 工具；
- 临时移除关键条件/断言，确认测试失败后恢复；
- 构造错误事件/非法状态/重复输入，观察系统是否 fail-closed；
- 断言数据库或外部副作用，而非只断言 mock 调用。

不要求每个 change 都跑完整 mutation suite。目标是证明测试不是“必绿测试”，而不是追求 mutation score 数字。

### 7.5 最终 diff 的作者逐文件审查

A 应按文件理解最终 diff，而非只看修改统计。至少确认：

- 是否混入无关文件、格式化或生成物噪音；
- 是否删除/弱化测试断言、错误处理、日志、权限检查或旧兼容行为；
- 是否新增不必要依赖、抽象层、重复分支或可避免的 fallback；
- 是否遗漏调用方、注册表、wire、DI、路由、migration、配置、API 类型或部署接线；
- 是否有硬编码、截断、默认值、错误吞没或 silent no-op；
- 新代码是否符合现有架构和唯一事实来源。

### 7.6 代码质量的合理边界

A-Preflight 关注影响正确性、安全性、可维护性和项目约束的缺陷，不把所有风格偏好变成 blocker。

- 真实功能错误、数据一致性问题、权限问题、接口/契约不兼容、测试假绿：必须修复。
- 可读性、复杂度、重复代码：若会让维护者容易引入 bug 或明显违反项目约束，应修；纯主观风格偏好不阻断。
- 未来可能需要的抽象或扩展：不做 speculative over-engineering；先解决当前已知 outcome。
- 代码不需要“完美”，但不能把明确可避免的缺陷交给 B。

---

## 8. B 的职责调整：保留独立性，增加缺陷归因

### 8.1 B 不是 A 的第一轮 QA

B 仍执行当前 review-task 的职责：独立建模、核实 Spec/ADR、检查 outcome、代码、测试和 check refs。B 不因为有了 A-Preflight 而降低检查强度，也不接受 A 的自我结论作为 PASS 依据。

B 的重点时间应优先用于：

1. 需求和实现是否有语义偏差；
2. 状态所有权、状态迁移、事务/事件因果和相邻状态是否正确；
3. 并发、幂等、重试、故障和恢复是否闭环；
4. 测试是否存在假绿、未观察的副作用或错误 oracle；
5. 兼容、回滚、部署和运行契约是否完整；
6. outcome 是否真实完成，是否存在半接线和虚假覆盖。

B 可以复跑最关键的检查或针对疑点新增独立验证，但不需要重复执行 A 已提供且风险相称的全部全量命令。

### 8.2 增加“作者可预防性”诊断维度

保留现行 blocker 分类 `fact | design | implementation`。只新增一个诊断字段，不改变 blocker 类型和裁决状态：

```text
author_preventable: yes | no | uncertain
prevention_mechanism: command | test_design | contract_trace | diff_review | cold_read | unknown
```

定义：

- `yes`：按本提案要求执行合理的 A-Preflight，且依据当时可访问的契约、代码和工具，通常可以发现该问题。
- `no`：问题主要依赖 B 的独立视角、跨模块隐含知识、未文档化业务事实或新的设计判断；不能合理要求 A 自己预知。
- `uncertain`：当前证据不足以判断，或存在 Spec 歧义/工具缺失。

示例：

| B 发现的问题 | 作者可预防性 | 理由 |
|---|---|---|
| 编译失败、格式失败 | yes | 适用命令直接可发现 |
| AC 已列明但实现/测试遗漏 | yes | AC→实现→check 核对可发现 |
| 测试声称并发但实际只走顺序快路径 | yes | 检查调用路径和初始状态可发现 |
| fixture 使用过短 ID，漏掉列宽/截断碰撞 | yes | 生产数据形态核对可发现 |
| 消费者依赖非 ADR 字段 | 通常 yes | 契约字段与 producer/consumer 对照可发现 |
| 未文档化的跨域业务规则 | uncertain | 需要人类澄清或权威资料 |
| B 发现一种合理但不明显的极端竞态 | 通常 no/uncertain | 不能用事后视角要求作者无穷枚举 |
| 人类刚刚改变业务取舍 | no | 属于新增决策而非 A 漏检 |

### 8.3 真实 blocker 不能因为“本该由 A 发现”而降级

`author_preventable=yes` 仅用于定位质量责任，不改变：

- blocker 是否成立；
- 现行 R0–R3 轮次和 2-FAIL 规则；
- 高风险证据下限；
- AC 状态或 Release 决策。

若问题是真实缺陷，仍然报告 blocker。B 不应该为了保护 A 的首轮通过率而把真实缺陷写成 follow-up。

### 8.4 B 的输出格式建议

在现有 review-task 输出基础上，每个 blocker 增加：

```text
B1: <问题标题>
类型: fact | design | implementation
作者可预防: yes | no | uncertain
预防机制: command | test_design | contract_trace | diff_review | cold_read | unknown
位置: <file:line>
事实与影响: <可复核事实>
违反: <Spec/ADR/AC/INV/AGENTS 条款>
关闭判据: <可判定条件>
处理: must-fix-now | follow-up（遵循现行定义）
```

非阻断 N 项同样可以标注作者可预防性，但不要求每条都强制分类，避免增加无意义文书成本。

### 8.5 B 不应做的事

- 不替 A 写代码或提供完整补丁；
- 不替 A 重新设计架构；
- 不因 A 的 Preflight 报告就跳过独立事实核验；
- 不把“能更好”都变成 blocker；
- 不把新发现的一般建议逐轮升级为新标准；
- 不把作者可预防性字段变成对作者的个人绩效评分。

---

## 9. A 发现问题后的修复与反馈闭环

### 9.1 A-Preflight 内部修复

A 在 A3/A4 发现问题时，应先修复，再提交 B。每个问题至少有：

- finding：问题是什么；
- evidence：为什么判断它是问题；
- fix：实际修复在哪个 diff；
- retest：哪条命令/测试证明修复有效。

没有复测的修复不能标成已关闭。

### 9.2 B 发现作者可预防问题后的修复

B 报告 blocker 后，A 应按原有流程修复。额外要求：

- 不只修 B 点名的文本，还要检查同一根因在本次 diff 的其他位置；
- 若问题来自测试设计，应补能捕获该缺陷的测试，而不是只改测试名称或 evidence 文案；
- 若问题来自错误契约理解，应回到 Spec/ADR，而非在实现中打补丁；
- 若问题来自事实/工具缺口，应说明下次怎样在 A 阶段发现。

### 9.3 根因硬化

当 `author_preventable=yes` 的同类问题出现两次，或一次造成高严重度缺陷时，应由作者提出一种适当硬化方式：

优先级从高到低：

1. 补充/修正自动化测试；
2. 扩展现有 lint、architecture guard、contract guard 或 migration guard；
3. 增加可复跑的 Makefile/script 命令；
4. 更新 Spec/Tasks 模板或项目自有 Skill；
5. 更新 `author-verification.md` 操作规则；
6. 最后才考虑增加宪法/AGENTS 的规范条文。

禁止：

- 为单次偶发问题增加一套新的 CI 系统；
- 通过大量新增 checklist 替代工具修复；
- 把某个具体缺陷的补丁包装成全仓新抽象；
- 未经人类批准自行增加新的强制门禁或依赖。

### 9.4 复发处理

同一类作者可预防问题在硬化后再次发生，A 在 Preflight 应检查新硬化是否被实际执行；B 可将其标注为重复作者可预防缺陷。是否升级治理规则由人类根据证据决定，不自动增加新的审查轮次或新状态。

---

## 10. Spec Kit 与模板的一致性修正

### 10.1 保持当前 Spec Kit 使用范围

本提案不要求使用 Spec Kit `implement`、`analyze` 或 full SDD。继续采用：

```text
specify → plan → tasks → A 手工实施 → A-Preflight → B 独立审查
```

Spec Kit 主要承担需求、设计和任务前置，不负责代替项目自己的编码与验证流程。

### 10.2 必须修复的明确冲突

当前 `.specify/templates/tasks-template.md` 规定行为变化必须有测试/证据任务，不要把测试标为 optional；但 `.dsh/skills/speckit-tasks/SKILL.md` 的 Task Generation Rules 又规定测试只有用户明确要求或要求 TDD 时才生成。

这是会直接导致 A 少做测试的指令冲突，必须在实施中解决。

方案：

1. 确立项目规范：**所有行为变化都必须有能验证本次行为的测试/检查任务；纯文档/治理变更可以写不需要代码测试的理由。**
2. 更新仓库自有模板和项目自有执行说明，使其与该规范一致。
3. `.dsh/skills/speckit-*` 是生成/管理文件，不直接手工修改生成结果。先确认 Spec Kit/DSH 支持的 override、extension 或项目命令入口；若无受支持的覆盖点，再按 `spec-kit-upgrade.md` 将必要差异作为有记录、可重放的 managed delta，并加 drift check。
4. 在升级检查中验证生成后的 Skill 不再携带与项目规范冲突的“Tests are OPTIONAL”指令。

### 10.3 建议调整的模板

**Tasks 模板**：

- 每个行为任务都应有相关测试或验证任务；
- 对每条任务写清 AC/ADR 对应关系；
- 测试任务必须描述真实行为、失败条件和关键断言，不仅仅写“增加测试”；
- 不强制传统 Setup/Foundational/Polish 阶段；允许按一个 outcome 的垂直切片组织；
- 不要求把一个 change 拆成过多互相依赖的小任务。

**Plan 模板**：

- 继续采用当前 outcome/done_when/deadline/blockers/follow_ups；
- 增加 `verification_profile` 或等价说明：本次需要跑什么、为什么、什么结果可证明完成；
- 对高风险增加 `AC→check`、baseline impact、stop conditions；
- 不再要求为每个小变更生成无必要的 research/data-model/contracts/quickstart。

**Spec 模板**：

- 不改变宪法附录 A 的要求；
- 增加“可测试行为与负例”提示，避免只写 happy path；
- 生产 ID、金额精度、字段长度、枚举、幂等键等约束必须在数据模型/契约中显式表达。

### 10.4 不修改 `speckit-implement` 作为前提

由于实际实现由 A 手工完成，本提案不把 `.dsh/skills/speckit-implement/SKILL.md` 的流程改造作为 P0，也不要求恢复 Spec Kit 自动实施工作流。后续若需要使用 `implement`，应另行验证其通用行为（例如自动创建 ignore 文件）是否与本项目 outcome-only 规则冲突。

---

## 11. 规范与文件改造清单

### 11.1 规范改造建议

| 优先级 | 文件 | 建议改动 | 版本/处置 |
|---|---|---|---|
| P1（阶段 2 后） | `AGENTS.md` | 阶段 1 不写；阶段 2 试点有改善后再决定是否加 A-Preflight 准入、证据绑定、冷读不替代 B | v6.2.0，MINOR |
| P1（阶段 2 后） | `.specify/memory/review-task.md` | 阶段 1 不写；阶段 2 后再决定是否加 `author_preventable` 诊断字段 | v3.2.0，MINOR |
| P0 | `docs/guides/author-verification.md` | 具体流程、风险 profile、测试真实性、冷读 prompt、Preflight 模板 | 阶段 1 试点指南；由 GOV-A-PREFLIGHT-01 引用 |
| P0 | `docs/guides/README.md` | 增加何时读取 author-verification 的指针 | PATCH |
| P0 | `.specify/templates/tasks-template.md` | 行为变化测试任务不能 optional；按 outcome/垂直切片组织 | 已由 GOV-EXEC-BINDING-01 完成；阶段 1 复核 |
| P0 | `.specify/presets/gin-kratos-spec/tasks-template.append.md` | 加强 AC/ADR→测试/检查 traceability | 已由 GOV-EXEC-BINDING-01 完成；阶段 1 复核 |
| P1 | `.specify/templates/plan-template.md` / plan append | 使用现有 `verification` 字段，不新增重复的 `verification_profile`；保持 thin plan | 已由 GOV-EXEC-BINDING-01 完成；阶段 1 复核 |
| P1 | 项目自有 task-generation 入口/override | 解决 generated Skill 与模板相冲突的测试可选规则；不改生成物 | 已由 preset append + AGENTS 覆盖；阶段 1 复核 |
| P1 | `.github/workflows/go.yml` / `Makefile` | 将缺陷高发且成本合适的检查转为稳定 CI 或统一命令；避免重复执行完整 CI | 独立实现变更 |
| P2 | `scripts/` | 根据试点结果，自动收集 HEAD、diff、检查命令和退出码 | 只有确有收益才新增 |

### 11.2 不改的内容

- 不改 `.specify/memory/constitution.md` v7.0.0；当前原则已能容纳作者质量责任。
- 不新增 Author、Quality Checker、Architect、Lead 等正式角色。
- 不新增 `A-PASS`、`QC-PASS`、`preflight_status` 等治理状态。
- 不恢复旧 checklist system，也不把每个检查项都变成阻断。
- 不修改任何业务 Spec、ADR、AC 或 Release 记录。
- 不改 Spec Kit `implement` 作为当前编码方式的强制入口。
- 不改变 R0–R3 风险定义、B 轮次上限、人类审批权和 Release 权。

### 11.3 与 GOV-DELIVERY-01 的关系

本提案是对 GOV-DELIVERY-01 的**补充校准**，不是撤销其瘦身方向：

- 保留 WIP=1、一个 change 一个 outcome、follow-up 不计进度、时间盒和非作者 diff 审计；
- 保留删除的 Architect/Plan/Review-fix 阶段名；
- 不恢复作者形式化自检门；
- 只补入基于真实执行结果的 Author Preflight；
- 将“作者是否完成自验证”与“B 是否独立 PASS”明确分开。

---

## 12. 试点设计与评估方法

### 12.1 先建立基线，不用历史自由文本硬算

现有历史 review/evidence 文件信息丰富，但 blocker 格式、轮次记录和作者自检信息并不完全结构化。不得把旧记录强行算成精确的作者可预防率。

建议：

1. 从最近 5–8 个 R2/R3 代码变更中抽样；
2. 使用本提案的 `author_preventable` 定义，回顾性分类 B 的实际 blocker；
3. 对无法根据证据判断的记录标 `uncertain`，不猜；
4. 记录 change 类型、风险层、代码/测试范围、是否 test-only、是否跨服务；
5. 这组历史样本只作为定性基线，不用于个人绩效和硬 KPI。

### 12.2 试点样本

建议分两阶段：**阶段 1 先跑 2 个真实 change（1 R2 + 1 R3）做 smoke test**；阶段 1 有改善再扩到 6 个。不为凑样本制造任务。以下 6 个样本用于阶段 2 覆盖：

| 样本 | 类型 | 希望验证的能力 |
|---|---|---|
| 1 | R2 单服务实现 | A 基本 diff review、单包测试、Preflight 成本 |
| 2 | R2 test-only | 测试真实性、断言是否证明所声称行为 |
| 3 | R2 bugfix | 复现→修复→回归测试闭环 |
| 4 | R3 code-only | 已有 Spec 下的契约遵守、作者冷读、B 独立性 |
| 5 | R3 跨服务/状态机 | writer/owner、事件字段、调用链及相邻状态 |
| 6 | R3 高风险（资金/库存/权限等实际 change） | 负例、并发/故障、真实依赖和 fail-closed |

若 6 个样本里没有真实高风险变更，不能用模拟任务冒充；高风险验证延后至真实 change。

### 12.3 指标定义

| 指标 | 定义 | 用途 |
|---|---|---|
| A 可预防 blocker / change | B 判定 `author_preventable=yes` 的 blocker 数除以已审 change 数 | 核心改进指标 |
| A 可预防 blocker 占比 | `yes` /（`yes` + `no`），`uncertain` 单列 | 区分 A 漏检与 B 独立发现 |
| 首轮 blocker 数 | B 首轮发现的全部 blocker | 观察总体问题，不单独作为目标 |
| B 首轮通过率 | 第一次代码 B 即 PASS/SCOPED-PASS 的 change 比例 | 辅助指标，不单独优化 |
| 复审修复成本 | 因 B blocker 引起的 A 修复轮数/变更范围 | 观察返工 |
| 验证完整率 | 适用的必需命令实际执行并绑定 HEAD 的比例 | 防止形式 Preflight |
| 测试假绿/错误覆盖 | B 发现的测试不能证明声称行为、测试路径不可达或 oracle 缺失 | 核心质量信号 |
| 逃逸缺陷 | 合入/Release 后发现的、应由本次检查发现的缺陷 | 长期质量结果 |
| Preflight 成本 | A3–A6 实际 turn/命令时长及主要阻塞原因 | 防止治理过重 |

### 12.4 试点成功条件

试点后建议满足以下方向性条件，才推广为常规规则：

1. 后 3 个样本中的 A 可预防 blocker/change 相比前 3 个样本下降，或出现明确的自动化机制减少重复问题；
2. 测试假绿、虚假覆盖、明显事实错误等问题明显减少；
3. B 仍能发现独立设计风险、跨服务风险和非显然边界问题，未出现为了提高首轮通过率而漏报的迹象；
4. Preflight 没有退化为大量自评文本，且执行成本与风险相称；
5. 没有因为 A-Preflight 而降低高风险测试、B 独立审查或人类批准标准。

小样本不支持统计显著性结论，试点只用于判断机制是否值得保留；不应用单一百分比宣布“质量已提高”。

### 12.5 停止/回滚条件

出现以下任一情况时应暂停推广并由人类审议：

- Preflight 变成大量文字和打勾，实际执行证据缺失；
- A 可预防 blocker 没有下降，且额外成本明显上升；
- B 因看到 Preflight 报告而减少独立检查；
- 首轮通过率上升，但测试覆盖下降或逃逸缺陷上升；
- 冷读上下文与 B 越来越难区分，导致 A 的内部审查实际取得了 B 的裁决权；
- 新增的执行入口/脚本无法稳定运行或与 Spec Kit 升级机制冲突。

回滚时撤销新增强制 Preflight 规则，保留已证明有效的自动化测试/guard；不回滚原有宪法 v7、AGENTS v6 的 WIP/outcome 机制。

---

## 13. 风险与对策

| 风险 | 表现 | 对策 |
|---|---|---|
| 自检形式主义复活 | A 写很多“已检查”，但没有原始结果 | 只接受命令、退出码、HEAD、测试断言等事实；材料限短 |
| A 冷读与 B 混同 | A 冷读报告被当成独立 review 结论 | 冷读仅给 A；B 不接收 A 的推理/答辩；角色和状态不变 |
| 过度测试 | 所有 change 都跑全仓 CI/race/E2E | 按风险与 diff 选 profile；高风险不省略唯一关键证据 |
| 首轮通过率驱动漏报 | A 不报告问题或把测试缩小 | 首轮通过率不作为独立 KPI；同时看逃逸、测试假绿和 B 独立发现 |
| 误判可预防性 | 事后用 B 的视角苛求 A | 使用“当时可访问的事实 + 规定的检查”标准；允许 uncertain；人类抽样裁决 |
| 模型共同盲点 | A 冷读与 A 使用相同模型仍看漏问题 | B 独立；R3 高风险不同模型/第二冷读；客观 oracle 优先 |
| Skill 规则漂移 | 生成 Skill 与项目模板再次冲突 | managed override/diff check；升级流程复核 |
| 证据过期 | A 修改 HEAD 后继续引用旧测试结果 | HEAD 绑定；变更后重跑受影响检查；B 核对最终 diff |
| 测试环境不可用 | A 把没跑测试说成通过 | 明确 NOT RUN/SKIP；高风险按现行豁免规则处理 |
| Preflight 影响交付速度 | A 花太多时间写报告 | 简短 A-VERIFY；命令优先；不要求完整分析报告 |

---

## 14. 实施顺序

### 阶段 0：提案审查与人类批准

- 对本提案做独立 R3 治理审查；
- 审查是否误把“作者应有责任”扩大成新的角色/状态/审批点；
- 人类批准是否采用；
- 未批准前 live 规范不变。

### 阶段 1：先落试点指南（不写 live 规范）

- 使用现有 `docs/guides/author-verification.md` 和 `GOV-A-PREFLIGHT-01`；
- 阶段 1 不改 AGENTS/review-task；
- 阶段 2 试点有改善后，再决定是否升 AGENTS v6.2.0 / review-task v3.2.0；
- 不改宪法。

### 阶段 2：模板与 Skill 一致性（阶段 1 复核，不重复改）

- 复核现有 Tasks/plan 模板与 preset；已由 GOV-EXEC-BINDING-01 完成的部分不重复改；
- `speckit-tasks` 的 Tests OPTIONAL 已由 preset append + AGENTS 覆盖；不改 `.dsh/skills`；
- 如需 drift check，放在阶段 2 后；
- 不把 `speckit-implement` 改为必用。

### 阶段 3：真实 change 试点

- 抽样记录基线；
- 阶段 1：2 个真实 change（1 R2 + 1 R3）；阶段 2 有改善再扩到 6 个；
- B 每个 blocker 记录 `author_preventable`；
- A-VERIFY 采用短模板，不新增长期状态账本；
- 每 2 个 change 复盘一次流程成本和问题类型。

### 阶段 4：自动化硬化

只对试点证明高频且可机械化的问题扩展现有 Makefile/CI/guard；优先扩展既有 Go/Frontend CI，不创建第二套全量 CI。

### 阶段 5：推广或回滚

- 试点达到成功条件：保留规则，形成长期指南；
- 只有部分机制有效：保留工具、缩减文字门禁；
- 无改善或成本过高：回滚新增 Preflight 规范，不影响原有 A-B 独立审查。

---

## 15. 需要人类明确决定的问题

阶段 1 按 `GOV-A-PREFLIGHT-01` 和 `author-verification.md` 执行；以下 2–5 留给阶段 2 决策。

1. **A 冷读强度？** 阶段 1 分层：R2 可选/轻量，R3 建议，R3 高风险必须；阶段 2 再决定是否升级为统一强制。
2. **A-VERIFY 是否作为 B 的输入？** 建议只给 B 事实字段（HEAD、命令、退出码、测试范围、未覆盖）；不把 A 冷读的主观推理和答辩给 B。
3. **作者可预防性字段是否加入 B 报告？** 建议加入，但明确它只做根因诊断、不改变 blocker、轮次和 AC 状态。
4. **是否把“行为变化必须有测试任务”上升为项目强制规范？** 当前模板已如此要求，但 generated Skill 冲突必须解决。
5. **是否先做模板/指南，再决定是否加脚本？** 建议先用现有命令试点，避免过早工具化。
6. **试点规模？** 已定阶段 1 跑 2 个（R2+R3），阶段 2 有改善再扩到 6 个；高风险不足不制造样本。

---

## 附录 A：A-VERIFY.md 推荐模板

```markdown
# A-VERIFY — <change_id>

- risk: R0 | R1 | R2 | R3
- base: <full SHA>
- head: <full SHA>
- outcome: <本次调用方可见结果>
- done_when: <可判定完成条件>

## 1. Scope

- changed_paths: <实际 diff 文件/目录>
- out_of_scope_changes: none | <逐项解释>

## 2. Contract / AC coverage

| AC / invariant | implementation location | check reference | observed result | uncovered |
|---|---|---|---|---|

## 3. Commands

| Command | Exit code | Result | Scope / notes |
|---|---:|---|---|

仅允许 PASS / FAIL / SKIP / NOT RUN；SKIP/NOT RUN 不计为 PASS。

## 4. Test validity

- initial state and trigger:
- actual call path:
- oracle / assertions:
- negative or boundary cases:
- fixture production-shape checks:
- unobserved side effects:

## 5. Author cold-read findings

| Finding | Evidence/location | Disposition | Fix commit/hunk | Retest |
|---|---|---|---|---|

若无发现，写 none；不得仅写“全部通过”。

## 6. Remaining gaps

- not covered:
- reason:
- owner/expiry/waiver reference if applicable:

## 7. Final handoff

- final head matches command evidence: yes/no
- all applicable required checks executed: yes/no
- any failure/skip/not-run: <list>
- ready to request B: yes/no
```

**使用说明：** 这份文件是作者侧事实记录，不是独立审查报告，不得写 `PASS` 或替代 B 的裁决。

---

## 附录 B：A 冷读式反向审查提示词

```text
你是作者侧冷读验证者，不是最终 Reviewer，也不是代码作者。

目标：找出本次实现中作者在提交独立审查前应该发现并修复的真实问题。

输入：
- 原始 Spec / ADR / 相关 AC 与不变量
- base..head 的最终 diff
- 涉及的当前源代码、接口、事件契约和 migration
- 新增/修改测试源码与实际测试结果

隔离要求：
- 不读取作者的实现解释、主观完成声明、预期结论或之前的自我辩护。
- 不假设作者声称覆盖的行为真的被覆盖。
- 不把测试通过等同于需求正确。

重点检查：
1. AC、ADR、状态所有权和不变量是否逐项落实。
2. 代码实际 writer、producer、consumer、事务和状态迁移是否与计划一致。
3. 测试是否走到声称的路径，初始状态是否真实可达。
4. 断言是否观察到了真实业务结果、持久化事实和禁止的副作用。
5. fixture 是否覆盖生产字段长度、精度、枚举、空值、真实依赖和并发形态。
6. 是否有错误吞没、静默 no-op、错误 fallback、幂等键碰撞、越权、数据竞争和恢复漏洞。
7. 是否混入无关改动、过度抽象或不必要的复杂度。
8. 测试或证据是否夸大了实际覆盖范围。

输出：
- 只列可定位、可复核的问题；没有问题也说明检查范围和未覆盖。
- 每条问题写：严重程度、文件:行号、事实、可能影响、如何复现/验证。
- 区分确定缺陷与不确定疑点。
- 不提供补丁，不修改文件，不给 PASS/Release 裁决。
- 不输出冗长推理过程。
```

---

## 附录 C：B Review 报告增量字段示例

```text
B1 — 幂等键截断可能导致不同 shipment 合并
类型: implementation
作者可预防: yes
预防机制: test_design + cold_read
位置: internal/services/aftersales/service.go:1181-1190
事实: 生产键约 85 字符，列宽 64 且截断；短 ID fixture 未覆盖生产长度。
影响: 不同争议可能复用同一 after-sale 记录。
关闭判据: 使用生产形态 ID 证明不碰撞；修复键生成/存储约束；补回归测试。
```

该字段只帮助分析 A 的质量，不替代原 blocker 分类和关闭判据。

---

## 附录 D：提案审查关注点

独立审查者应重点判断：

1. 是否准确区分自我证明、自我验证和独立验证？
2. 是否真的补上 A→B 的质量断点，而没有恢复旧版作者门/阶段门？
3. Author Preflight 是否基于客观证据，而非增加新的自评文件？
4. 冷读上下文与 B 是否真正隔离？
5. 不同风险层的验证要求是否可执行且成本相称？
6. 测试有效性、生产形态 fixture、真实 oracle 是否得到足够重视？
7. `author_preventable` 是否能用可复核标准判断，是否可能被用来压制 B？
8. 是否与 WIP=1、outcome、时间盒、2-FAIL、人类批准和提交边界兼容？
9. Spec Kit/DSH 生成文件的修改方式是否可维护？
10. 是否有更轻、更直接的自动化方法可以替代部分文本规范？

审查者应提出 blocker、关闭判据和明确未覆盖范围；不应因提案篇幅长而自动认为方案完备，也不应因某些执行细节尚需试点而默认 PASS。

---

## 参考资料

1. Google Engineering Practices — CL Author’s Guide: <https://google.github.io/eng-practices/review/developer/>
2. Google Engineering Practices — Small CLs: <https://google.github.io/eng-practices/review/developer/small-cls.html>
3. Google Engineering Practices — What to Look for in a Code Review: <https://google.github.io/eng-practices/review/reviewer/looking-for.html>
4. Google Engineering Practices — The Standard of Code Review: <https://google.github.io/eng-practices/review/reviewer/standard.html>
5. Anthropic — Effective Harnesses for Long-Running Agents (2025-11-26): <https://www.anthropic.com/research/effective-harnesses-for-long-running-agents>
6. Anthropic — Demystifying Evals for AI Agents (2026-01-09): <https://www.anthropic.com/research/demystifying-evals-for-ai-agents>
7. OpenAI — Harness Engineering: Leveraging Codex in an Agent-First World (2026-02-11): <https://openai.com/index/harness-engineering/>
8. GitHub Docs — About Protected Branches: <https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches>
9. GitHub Docs — Status Checks: <https://docs.github.com/en/pull-requests/reference/status-checks>

---

## 结论

本提案的核心并非让 A 写更多自检报告，而是让 A 在进入 B 之前完成本来属于作者责任的验证：理解契约、核实事实、证明测试有效、逐文件审查 diff、进行冷读反审，并以当前 HEAD 的真实结果证明交付成熟度。

B 仍然独立、严格，继续承担发现 A 未能发现问题的职责；但 B 不应再被迫承担第一轮基本 QA。

**最终期望：A 的第一轮交付质量显著提高，B 的审查注意力回到独立判断，重复缺陷逐步通过工程工具而非新增文字规则消除。**
