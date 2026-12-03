# GOV-AB-MIN-01：A-B 阶段出口 + 工程完整性 + 证据最小化

| 项 | 值 |
|---|---|
| change_id | `GOV-AB-MIN-01` |
| 类型 | 治理 / **MINOR** |
| base | `ea82cd6` |
| 版本 | 宪法 v6.2.0、AGENTS v5.2.0、review-task v2.2.0 |
| 目标 | 在 A-B 内补阶段出口/工程完整性/结果进度；删掉过重证据要求；不恢复旧角色/文档/批准点 |
| 文件 | proposal + 3 canonical + guide（5 个文件；`author-check` 9→5） |
| 批准 | **APPROVED 2026-12-03 human（GOV-AB-MIN-01）**；审查 PASS（round 2 + compaction B4） |

## 1. 改动（3 canonical + guide）

- 宪法 #9 替换为“证据按风险，最小够用”；#24 作者门统一为 5 项；新增 **1 条** #27 A-B 执行完整性（阶段出口/batch exit/反妥协/Fail-Closed/结果进度）。
- AGENTS §5 缩为 4 行；§10 压成 5 条（决策权/阶段出口/作者门 5 项/工程完整性+2-FAIL/进度+反绕过）。
- review-task §3.2 证据最小化；§9 去重；§10 代码 B 判 batch exit；代码实现 FAIL 只 Review-fix，design/fact 按 2-FAIL。

## 2. 明确不加

- 不新增角色/状态/批准点；
- 不新增 mode matrix/guide/evidence 文件；
- 不恢复五角色/threads/tsv/L0–L2/机器门禁；
- 不要求逐 AC 日志/覆盖率矩阵/全量并发。

## 3. 验收

- 宪法 85 行、AGENTS 121 行、review-task 98 行；5 个文件只含上述 diff。
- 批准时用 `proposed/author-check.v5.md` 替换 `docs/guides/author-check.md`（9→5）。
- 审查者核对：A-B 仍成立、证据要求确实变轻、batch exit 可执行、无新增重机器。
- 人类批准后替换 canonical；随后按此执行退款 AfterSales binary exit。
