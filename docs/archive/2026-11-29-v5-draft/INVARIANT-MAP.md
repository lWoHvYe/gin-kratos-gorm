# INVARIANT MAP — v4.0.0 → v5.0.0-draft

> **DRAFT / NOT EFFECTIVE。** 只用于评审与提升检查；不修改 live 文件。
> 处置标记：**保留**（语义不变）、**替换**（同位置改写）、**移动**（转引用）、**退役**（不再使用）、**延后**（本次不做）。

## 1. 宪法（v4 20 条 + 附录 A/B/C）

| v4 项 | v5 处置 | 变化 | 理由/风险 |
|---|---|---|---|
| 1 行为变更先有 Spec | 保留 | 无 | 核心契约 |
| 2 bugfix 无特殊路由 | 保留 | 无 | 防止绕过 |
| 3 ADR 与修订 | 保留 | 无 | 机制/契约分离 |
| 4 Spec 权威 | 替换 | 压缩措辞，状态源指向 5 | 去重；不改变语义 |
| 5 状态唯一来源 | 保留 | 无 | 状态只落 Spec/README/台账 |
| 6 审查者不是作者 | 替换 | R0–R3 细节转 review-task，保留原则 | 防重复；审查者仍读 review-task |
| 7 问题可溯源 | 保留 | 无 | 阻断必须可指向 |
| 8 不给补丁 | 保留 | 无 | 独立性 |
| 9 一次给全/有界升级 | 保留 | 无 | 轮次上限/2-FAIL |
| 10 PASS 与 AC | 保留 | 无 | AC 状态只由审查者写 |
| 11 口头 done 无效 | 保留 | 无 | HEAD/证据 |
| 12 R3 证据 | 保留 | 无 | 高风险负例 |
| 13 三件事与 oracle | 保留 | 无 | 独立 oracle |
| 14 Fail-Closed | 保留 | 无 | 资金/库存/配置 |
| 15 不伪造 | 保留 | 无 | 尾注/裁决 |
| 16 人类批准点 | 保留 | 无 | 人类只决策/批准 |
| 17 作者不得自行决定 | 保留 | 无 | 豁免/known limitation |
| 18 流程变更先试点 | 保留 | 无 | 人类可直接落地但须指标/停止/回滚 |
| 19 不新增角色/状态 | 保留 | 无 | R0–R3 不是状态 |
| 20 变更治理 | 替换 | 新增硬化观察项、结构收益；其余保留 | 硬化不阻断；结构收益防过程膨胀 |
| 20 上下文预算 bullet | **新增** | 常驻=宪法+AGENTS；review-task 仅审查者；≤225 行 | 防 instruction bloat；随 clause 20 生效 |
| 附录 A | 替换 | 新增“目标/非目标”“未决问题”两行；其余保留 | 意图完备；只 R2/R3 强制 |
| 附录 B | 保留 | 无 | ADR 触发/内容/核对 |
| 附录 C | 保留 | 无（不拆到 baseline） | 规范不依赖外部引用；避免漂移 |

## 2. AGENTS（v4 0–6 节）

| v4 项 | v5 处置 | 变化 |
|---|---|---|
| 0 读取层级 | 替换 | 增加上下文预算；常驻 205 行（目标 ≤225） |
| 1 角色表 | 保留 | 作者加“硬化”；审查者加“检查硬化/未决”；仍三角色 |
| 2 流程 | 替换 | 指标收敛；自检保留；2.1 加硬化观察项；2.3 状态源压缩 |
| 2.1 契约变更 | 替换 | 加目标/非目标/未决；加硬化观察项；其余保留 |
| 2.2 实现变更 | 保留 | 加“触发 R2/R3 时同样记硬化 backlog” |
| 2.3 Spec 布局 | 保留 | 压缩状态源表述 |
| 2.4 R0–R3 指针 | **替换/新增** | AGENTS 只留一行指针，不复制表；细节以 review-task 为准 |
| 3 审查者任务书 | **移动** | 全文移到 review-task §0/§3；AGENTS 只留字段与指针 |
| 4 台账与提交 | **移动** | 格式/尾注移到 `docs/guides/ledger.md`；SCOPED-PASS/release 语义与 change_id 规则留 AGENTS §4 |
| 5 交付与证据 | **移动** | 细节移到 `docs/guides/evidence.md`；AGENTS 留摘要 |
| 6 工具 | 替换/移动 | 指标移到 §6；工具移到 §7；加 ADR 桥接一句 |

## 3. review-task（v4 1–8 节）

| v4 项 | v5 处置 | 变化 |
|---|---|---|
| 1 独立性 | 保留 | 无 |
| 2 先读 | 保留 | 无 |
| 3 R0–R3 模板 | 替换 | 加“目标/非目标/未决”检查；加硬化观察检查（不阻断） |
| 4 有界 | 保留 | 无 |
| 5 证据 | 保留 | 无 |
| 6 失败后 | 保留 | 无 |
| 7 硬化 | **新增** | R2/R3 观察项：只记录，不阻断 |
| 8 禁止项 | 替换 | 原 §7 顺延；阻断依据不含硬化 |
| 9 妥协/DoD | 替换 | 原 §8 顺延；DoD 不含硬化 |

## 4. 引用/新增/退役

| 内容 | 处置 | 目标 |
|---|---|---|
| 台账格式 | 移动 | `docs/guides/ledger.md`（草案 `references/ledger.md`） |
| 证据要求 | 移动 | `docs/guides/evidence.md`（草案 `references/evidence.md`） |
| 指标定义 | 移动 | `docs/guides/metrics.md`（草案 `references/metrics.md`） |
| 非目标/未决写法 | 新增 | `docs/guides/spec-writing.md` 追加（草案 `references/spec-writing.append.md`） |
| 作者自检 | 更新 | `docs/checklists/author.md` 追加（草案 `references/author-checklist.append.md`） |
| `review-protocol.md` | **退役候选** | 不引用；避免第二套审查协议（延后归档） |
| spike 路径 | **延后** | 本次不加；遇到未知领域再议 |
| 硬化作为 PASS 硬条件 | **延后** | 本次只记录 backlog；观察期后再定 |
| lead time / spec debt / active sessions / self-check capture | **退役（指标）** | spec debt 保留为 R2/R3 审查检查项，不作指标 |

## 5. 丢失检查（已逐项核对）

- [x] v4 AGENTS §3 任务书字段与输出要求在哪？  
  review-task §0/§3/§2：字段、依据（全部已批准文本/base-head 非模型边界）、一次给全、不给补丁、复跑失败项+diff。
- [x] v4 AGENTS §4 台账格式/尾注/SCOPED-PASS 在哪？  
  AGENTS §4 保留 SCOPED-PASS/release_status 规范语义；格式/字段/尾注在 ledger 引用；杜绝第二权威。
- [x] v4 AGENTS §5 证据 HEAD/oracle/known limitation/路径在哪？  
  AGENTS §5 保留摘要 + 带对应 AC/缺项退回；细节在 evidence 引用。
- [x] v4 review-task §3/§6 的白名单/轮次/停审/下层轮次/不得只改失败句在哪？  
  review-task §3 风险层锁定/升级、§6 修完不得只改失败句；均已恢复。
- [x] v4 宪法附录 A 8 项是否保留？  
  是；新增目标/非目标、未决两项；附录 C 未拆。
- [x] 是否出现第二权威？  
  否：规范语义留 AGENTS；guides/references 非规范；附录 C 保留在宪法。

## 5.1 行数实测

- v4 常驻：宪法 91 + AGENTS 116 = **207**。
- v5 live：宪法 99 + AGENTS 106 = **205**（净 −2；草案两行头部压缩为一行）。
- review-task：68 → 99（仅审查者，不计常驻）。

## 6. 提升门槛

1. 独立 R3 审查 PASS/SCOPED-PASS（本草案）；
2. 人类批准 v5；必要时定版本 v5.0.0 vs v4.1.0；
3. 按 `REFERENCE-MAP.md` 提升 live；`docs/guides/*` 新建；
4. 按 `PILOT.md` 观察 2 个 change（不设日历期限）；
5. 不达标回退 v4.0.0 文件；已合入业务代码不回退。
