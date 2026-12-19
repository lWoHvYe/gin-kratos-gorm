# AGENTS.md v6.11.0

> 2026-12-19 v6.11.0（MINOR：GOV-SPECKIT-FLOW-01 Spec Kit 标准布局/产物、同模型独立 B、作者工作台）。人类 2026-12-19 指示；冲突以宪法 v7.2.0 为准。
## 0. 读取与引用

- **必读**：本文件、宪法、目标 Spec/ADR。
- **按任务加载**（不默认全读）：
  - 本地 build/test：[docs/development.md](docs/development.md) §1
  - build/镜像/部署：[docs/ops.md](docs/ops.md)；k3s：[deploy/k8s/install/debian-k3s.md](deploy/k8s/install/debian-k3s.md) §6/§7
  - UAT：[docs/runbooks/uat-environment.md](docs/runbooks/uat-environment.md)
  - Spec/plan/tasks：[docs/guides/spec-guide.md](docs/guides/spec-guide.md)；short path：[docs/guides/spec-short-path.md](docs/guides/spec-short-path.md)（规范性引用）
  - R3 流程：[docs/guides/r3-flow.md](docs/guides/r3-flow.md)（规范性引用；含高风险细则）
  - 交付合同：[docs/guides/delivery-contract.md](docs/guides/delivery-contract.md)（规范性引用）
  - 自检/A-Preflight：[docs/guides/preflight-r3-high-risk.md](docs/guides/preflight-r3-high-risk.md)（规范性引用）；完整方法：[docs/guides/author-verification.md](docs/guides/author-verification.md)
  - A-B 交接：[docs/guides/ai-coding-handoff.md](docs/guides/ai-coding-handoff.md)
  - 接口/契约/DTM：[docs/contracts.md](docs/contracts.md)、[docs/dtm.md](docs/dtm.md)；Makefile targets 见 `make help`
  - 审查：[.specify/memory/review-task.md](.specify/memory/review-task.md)
- **监控**：A ≤130（当前 119）、R3 作者 ≤200（当前 162）、R3 B ≤250（当前 213）（超限仅告警）；AGENTS/宪法/review-task 硬限 70/75/65；C 按触发测量。
## 1. 角色

| 角色 | 做 | 不做 |
|---|---|---|
| 作者 | Spec/ADR/plan/tasks/代码/测试/check refs；交人类决定 | 自审；改裁决；Release |
| 审查者 | 独立审 Spec/ADR/代码/测试；写 AC 状态/裁决 | 改代码/正文；给补丁 |
| 人类 | 批准 Spec+ADR、合入、Release；裁决/豁免 | 逐条核对文字 |

- 只用作者/审查者/人类；R0–R3/G0–G2 是分类，不是角色/状态/审批点。
- `lead` 是职责帽，由人类或人类书面指定的非作者承担；未指定即人类；lead 不写代码/不改裁决。
## 2. 流程

| 变更 | 流程 | B |
|---|---|---|
| R0 文档/索引 | 直接改（无语义编辑=错字/纯链接/纯归档且不改权威：diff + 6a 客观项 + 人类抽查，不送 B；Spec/ADR/代码/迁移/脚本不得 R0/R1） | 0 |
| R1 非行为引用/版本 | diff + 核对 | 1 |
| R2 已批 Spec 的实现 | 现有 Spec + R2 一页 plan profile → 代码/测试/check refs | 1 |
| R3 行为/AC/ADR/迁移/状态机/跨服务/资金/库存/权限 | Spec+ADR → Clarify（仅 R3 高风险）→ 人类确认 → 契约 B → 人类批 → plan/tasks → 代码/测试 → 代码 B | 2（契约/代码；code-only 可 1 代码） |
| G0/G1/G2 | dormant；按宪法 §V，不在此展开 | 按层 |

- R2 一页 plan 用 §8 交付合同（outcome/done_when/scope/verification），不单独送 B，代码 B 核对 outcome；G0-G2 非 greenfield 期间 dormant。
### 2.1 R3

1. Spec+ADR 同批；未命中附录 B 写“无 ADR + 理由”。
2. Clarify（仅 R3 高风险；`clarify_decisions` 写 Spec/ADR，open 不得进契约 B；author 清、human 确认）→ 契约 B：AC、状态所有权、兼容/回滚、未决、`clarify_decisions`；code-only 且不改这些不重复契约 B；否则必须。人类批准 Spec+ADR（一次，可含 Clarify）。
3. plan/tasks：R3 高风险必须有 tasks（AC→check/依赖/红 seam/负例/退出）；R2 一页 plan 可无；plan/tasks 不是独立 B 门；高风险另写 `baseline_impact/stop_conditions/AC→check`。
4. 代码/测试/check refs；核心 seam 测试先写红再实现；**R3 高风险** A-Preflight 后送代码 B；人类合入/Release，Release record 写 Spec/ADR。
### 2.2 轮次

- R0–R2 最多 1 B；R3 最多 2 B（契约/代码）；治理语义变更 1 B 做一致性、人类做取舍；无语义编辑走 R0。治理语义变更的 ADR/Release 须合入前落地，不得先合后补。
- 2 次 FAIL 人类一次裁决；重开最多 1 次；不自动 reset。代码 B 首个 `design` blocker 的冻结/重计划见 [docs/guides/r3-flow.md](docs/guides/r3-flow.md)。
- 未来新增治理规则（不回溯既有；本规则由 ADR-0040 记录）须有事故/不变量、owner、gate（CI/B/人类）、review-by，并替换或合并一条旧规则；每季度由人类（lead 协助）清理未使用/dormant；无 gate 的只作 guidance。
- 审查开始后升级风险层 → 停审/重送/轮次重置；不得降级。
## 3. 任务书

```text
change_id: <编号>; 级别: 契约|实现|治理; Spec/ADR: <路径，治理写"无">; base: <sha>; head: <sha>; 阶段: Spec|代码
声称受影响的其他 Spec AC: <编号，没有写"无">; 风险层: R0|R1|R2|R3（作者声明；审查者可升级）
```
- 一次给全 blocker，设计缺口回 Spec/ADR，复审只验失败项/diff/相邻状态；B 输入包见 [review-task §0](.specify/memory/review-task.md)。
## 4. AC/Release

- AC 列：`AC | 状态 | 检查类型 | 检查引用 | 审查者/日期`；状态：未验证/有引用/已验证/historical，审查者写；Release record 单独写。
- AC 不链接 evidence；check ref 指 test/contract/metric/oracle；无 ref 只能有引用/未验证；check ref 失效必须降级。
- Release record：release_id/批准人/日期/scope/AC 状态/KL；写 Spec/ADR。
- 运行状态只落 AC/Release/Gate/代码；Gate record 审查者写、人类批、作者不写；`ALLOW/BLOCK`；与 Release 分开。
## 5. 证据

- R0/R1 不执行/不声称测试；R2 一行命令/结果，行为变更至少一个异常/负例；R3 普通一行 E2E，高风险加负例/并发/race；`make verify` ≠ 完整 CI。
- 不建 evidence/逐 AC 矩阵；B 能复跑就复跑，不能复跑写原因/未覆盖 + 人类书面豁免；Evidence 是证明不是契约，默认不提交。
- 不得静默吞异常/用 fallback 掩盖缺陷；不得为完成砍复杂逻辑；不为小问题加第二套分支。
- R3 高风险：核心 seam 红测试先于实现；A-Preflight + 两次/负例/race；B 可为同模型独立实例（独立上下文/只读原始材料，保留人类抽查关键 diff）、记 `reviewer_model/human_spot_check`；preflight 见 [preflight-r3-high-risk.md](docs/guides/preflight-r3-high-risk.md)；不适用写 `N/A + 理由`；完整方法见 `author-verification.md`/[review-task.md](.specify/memory/review-task.md)。
## 6. 提交边界

- 只提交：Spec/ADR/AC、接口/schema/migration、运行契约、Release record、代码/测试、Spec Kit 主体（spec/plan/tasks/research/data-model/contracts/quickstart/checklists；checklist 为 author self-check、非 gate）。
- 不提交：evidence/review/active board/QC/MEMORY/threads/mode cards；放 `.tmp/review/<change_id>/` 或 PR/CI。
- 删除前把 release_id/批准/日期/scope/AC 状态/KL 写进 Spec/ADR；check ref 仍存在。
## 7. 工具

- Spec Kit 为作者工作台（可选）；R2 用一页 plan profile，R3 按需；`analyze` 只作 lint；short path 见 [docs/guides/spec-short-path.md](docs/guides/spec-short-path.md)。
- canonical：所有 plan/tasks 归 `specs/<id>/`；`docs/implementation/` 只作迁移/归档来源，不再承载当前 plan/tasks；同层只放一处；运行命令前读 [docs/development.md](docs/development.md) §1。
## 8. 交付合同

- **WIP=1/outcome**：一个作者一个 active change；只做 outcome/blocker；follow-up 记录不做；拆 change 需非作者批准。
- **时间盒/2-FAIL/暗发布/design FAIL**：细则见 [docs/guides/delivery-contract.md](docs/guides/delivery-contract.md) 与 [r3-flow.md](docs/guides/r3-flow.md)；人类一次裁决，无裁决默认停/缩范围。
