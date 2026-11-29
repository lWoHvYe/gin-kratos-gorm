# REFERENCE-MAP — 核心 → 引用

> 原则：**规范只留在宪法/AGENTS；操作细节转引用**。引用文件非规范，冲突以宪法/AGENTS 为准。
> 本表是提升时的检查清单；未提升前，引用路径只是草案目标。

| 内容 | v4 位置 | v5 目标位置 | 类型 |
|---|---|---|---|
| 审查者任务书字段/输出模板 | AGENTS §3 全文 | `.specify/memory/review-task.md` §0/§3 | 移动（review-task 仅审查者加载） |
| R0–R3 白名单/轮次/DoD | review-task | 保留 review-task | 保留 + 硬化/意图检查 |
| 台账格式、插入位置、尾注 | AGENTS §4 | `docs/guides/ledger.md` | 移动（新增）；**SCOPED-PASS/release 语义与 change_id 规则保留 AGENTS §4** |
| 证据/HEAD/独立 oracle/known limitation/测试范围 | AGENTS §5 | `docs/guides/evidence.md` | 移动（新增） |
| 指标定义/口径/owner/目标 | AGENTS §2 散落 | `docs/guides/metrics.md` | 移动（新增） |
| 非目标/未决写法 | 无 | `references/spec-writing.append.md` → `docs/guides/spec-writing.md` + 宪法附录 A | 新增/更新 |
| 作者自检（含非目标/未决/硬化） | `docs/checklists/author.md` | `references/author-checklist.append.md` → 同文件更新 | 更新 |
| ADR 模板/决策记录 | `docs/adr/template.md` | 不变 | 保留 |
| 构建/测试/集成命令 | `docs/development.md` | 不变 | 保留 |
| Spec Kit 命令/ADR 桥接 | `docs/guides/spec-kit.md` | 不变 | 保留 |
| 设计/五窗口/反模式 | `docs/checklists/design.md` | 不变 | 保留 |
| 非规范 review 试点 | `docs/guides/review-protocol.md` | 不引用；可归档 | 退役候选 |

## 规则

1. 引用文件不得定义新的角色、状态、批准点；只是操作说明。
2. 同一规则只在一处定义；其他位置只链接，不复制。
3. 常驻预算：宪法 + AGENTS 合计 ≤225 行（宪法 ≤100、AGENTS ≤125）；review-task 仅审查者 ≤100，不计常驻；超出时先移细节，不加行。
4. `review-task.md` 只给审查者；作者只看字段，不默认加载全文。
5. 提升时逐项核对本表；未映射的内容不得删除。
