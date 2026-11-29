# DIFF — v4.0.0 → v5.0.0-draft

> 仅列语义/结构变化；不复制全文。所有改动均为草案。

## 1. 四件新增

| # | 新增 | 放在哪 | 理由 |
|---|---|---|---|
| 1 | **硬化步骤（观察项）**：R2/R3 的复发、可机械化 blocker 在修复时优先硬化为 test/lint/arch check/CI；未做只记 backlog，不阻断 PASS；一次性问题不新增门禁 | 宪法 20（原则）+ AGENTS §2.1 + review-task §7 | 文章最强的一点：提示词规则是消耗品，CI 检查是资产；同时防门禁膨胀 |
| 2 | **目标/非目标 + `[NEEDS CLARIFICATION]`** | 宪法附录 A（两行）+ AGENTS §2.1 + review-task §3 | 压住 agent 发散；未决不得用默认假设填空 |
| 3 | **指标收敛**：保留分层轮次/误报阻断；新增返工率/验证覆盖；逃逸仅在有缺陷记录时可选 | AGENTS §6 + `references/metrics.md` | 只留可稳定、低成本度量的；删 lead time/spec debt/active sessions/self-check capture |
| 4 | **上下文预算**：常驻=宪法+AGENTS；review-task 仅审查者；checklists/guides 按需；常驻总量 ≤225 行 | 宪法 20 bullet + AGENTS §0 + 本包 | 防 instruction bloat/context rot |

## 2. 核心文件瘦身

| 内容 | v4 位置 | v5 位置 |
|---|---|---|
| 审查者任务书全文 | AGENTS §3（约 25 行） | `review-task.v5.md` §0/§3（作者只填字段，模板在 review-task） |
| 台账格式/插入/尾注细节 | AGENTS §4 | `references/ledger.md`（提升为 `docs/guides/ledger.md`） |
| 证据/oracle/known limitation 细节 | AGENTS §5 | `references/evidence.md`（提升为 `docs/guides/evidence.md`） |
| 指标定义/口径/owner | AGENTS §2（散落） | `references/metrics.md`（提升为 `docs/guides/metrics.md`） |
| R0–R3 白名单/模板/DoD | review-task（保留） | review-task（保留，新增硬化 §7 与意图检查） |
| 开发/测试命令 | `docs/development.md` | 不变 |
| Spec 写作细节 | `docs/guides/spec-writing.md` | 不变，补充非目标/未决写法 |
| 作者自检 | `docs/checklists/author.md` | 不变，补充非目标/未决/硬化三项 |

行数：常驻 = 宪法 + AGENTS，**207 → 205**（宪法 91→99，AGENTS 116→106；live 头部压缩为单行）；review-task 68→99，只给审查者加载，不计常驻。

## 3. 未改变

- 三角色（作者/审查者/人类）；不新增角色/状态。
- R0–R3 分层、轮次上限（R0/R1=1，R2/R3=2）、2-FAIL 停止、风险层升级重置。
- Spec 权威、AC 状态只在 Spec 验收表、版本/生命周期在 `specs/README.md`、运行状态在台账。
- ADR 触发条件、独立审查、人类批准/合入/Release。
- `review-task.md` 的独立性、不给补丁、模型表、独立 oracle、known limitation。

## 4. 风险

| 风险 | 处理 |
|---|---|
| 硬化变成新门禁膨胀 | 只限“复发 + 可机械化”；一次性问题不强制；新增检查必须登记 owner/成本；人类可豁免 |
| 非目标/未决变成填表 | 只要求 R2/R3；R0/R1 不要求；`[NEEDS CLARIFICATION]` 必须清零或转裁决题，不要求长文 |
| 瘦身导致规则丢失 | `REFERENCE-MAP.md` 逐项映射；提升时 diff 核对；引用文件非规范；附录 C 仍保留在宪法，不依赖外部引用 |
| 指标变成数字游戏 | 指标只用于观察期诊断，不用于个人绩效；目标值由人类定；返工/误报从台账算，验证覆盖从 Spec §15 算，不新建工具 |
| v5 本身是流程变更 | 按宪法 18：人类可直接落地，但必须有目标/指标/停止/回滚；`PILOT.md` 给出 |

## 5. 未决问题

- 版本号：MAJOR（v5.0.0）还是 MINOR（v4.1.0）？
- 硬化暂不作为 R2/R3 PASS 硬条件（已按人类反馈调整）；只记 backlog，是否升级为硬条件留待观察期后决定。
- 返工率/验证覆盖的口径：返工率按“≥1 次 FAIL 的 change / 已审 change”；验证覆盖按 Spec §15 的 `check_type` + 证据路径；不接受无法稳定计算的近似。
- 是否把 `docs/guides/review-protocol.md` 归档：草案不引用它，避免第二套审查协议。
- 硬化是否单列台账列：不单列；用 `待办` + 可选 backlog 文件，避免每行空列；只有升级为硬门禁时才加字段。
