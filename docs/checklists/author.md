# Author checklist（非规范）

> 操作辅助，冲突以宪法/AGENTS 为准。目标：在提交审查前自己先挡住“趋易避难/自我妥协”。

## 1. 开始前

- [ ] 已读宪法、AGENTS、当前 Spec/ADR；不是只看摘要。
- [ ] 已判定变更类型：契约/feature、实现变更；bugfix 只是“是否已批准 Spec 覆盖、是否触契约主题”的分类，不是特殊路由。
- [ ] 契约变更：已列出上游 Spec/ADR/INV 的批准状态；未批准/未决业务题先停。
- [ ] 现状可复现：测试/命令/`文件:行号`；不是凭印象。

## 2. 写 Spec/plan

- [ ] Spec 只写业务、AC、状态所有权、异常恢复；机制在 ADR/plan，不塞进 Spec。
- [ ] 每条 AC 可判定，能落到测试/契约检查/可观测指标；无 AC 的条款不算验收。
- [ ] 状态机无死胡同；并发/超时/部分成功/崩溃/重复/乱序有预期行为。
- [ ] 5 个窗口逐条回答：本地提交后崩溃、RPC 成功后崩溃、重复/乱序、取消/确认竞态、
      外部重放缺失；每条有恢复所有者。
- [ ] 没有用 if-else/局部锁/默认放行掩盖协议问题；同一路径 2 处以上状态分支就停。
- [ ] 业务裁决题带编号选项；没有写“无”。
- [ ] 治理变更：目标/非目标、可验证指标、停止/回滚、结构收益已写；无指标不落地。
- [ ] 延期/豁免有 owner、expiry、范围；没有“以后再说”。
- [ ] 每条 AC 有现有触发态 `文件:行号` 或 `[不确定]`；假设/不确定性已列。
- [ ] 验收表列（AC/状态/检查类型/证据路径/审查者）与延期 owner/expiry 已填。
- [ ] 用 spec-template 时 User Scenarios/Edge Cases/Requirements/Success Criteria/Assumptions + 附录 A 对照已齐；Key Entities 如涉及数据；frontmatter 含 id/title/status/version/updated_at/owner/change_id/parent_change_id/approved_by/approved_at/domain/supersedes/superseded_by/adr；头部统一用 `---` frontmatter（不用 YAML 围栏）。
- [ ] ADR 含元数据/背景/反模式/验证/后果；plan 含非目标/模型表/ADR Constraints/tasks/已知限制。
- [ ] evidence 按 docs/guides/evidence.md 结构（头表/变更/AC 检查/命令/测试范围/未覆盖/取舍/已知限制/复审）；
- [ ] tasks 每条有 ID/精确路径/AC/ADR/依赖/DoD，且可执行/可验证；行为变更有测试任务（负例/边界），纯文档/治理写 no-test 理由；迁移/回滚/兼容切换/清理/文档/quickstart 如适用；tasks 落 `specs/<feature>/tasks.md` 或 `docs/implementation/<change_id>/tasks.md`，不维护两份。

## 3. 写代码前

- [ ] 已确认没有更简的等价方案；没有为了赶进度砍分支。
- [ ] 没有 TODO/空实现/静默 catch 掩盖核心逻辑；异常要么阻断，要么持久补偿。
- [ ] 依赖缺失/配置缺失 fail-fast；没有 nil 默认放行。
- [ ] 事务/幂等/Outbox 有唯一约束或 CAS；不是只靠 Redis。
- [ ] 先做状态机/并发，再做 CRUD。

## 4. 交付前

- [ ] 实际执行日志绑定 `git rev-parse HEAD`；不是“跑过了”。
- [ ] 【测试范围】【未覆盖范围】【取舍】写清楚。
- [ ] 异常分支至少一个；mock 符合真实边界。
- [ ] 受影响的其他 Spec AC 已列出并有非回归证据。
- [ ] 作者没有自标 AC `[x]`；AC 状态留给审查者。
- [ ] commit trailer 不冒充 review；未审写 `Reviewed-by: pending`。

## 5. 自问

1. 并发/超时/部分成功时，系统会怎样？谁恢复？
2. 有没有绕过架构加 if/flag/锁？
3. 向现实妥协了什么？这个妥协是否应该先回 Spec/ADR？

## v4.1 新增自检

- [ ] **目标/非目标**写清；非目标不是“无”，要明确不做什么、不覆盖谁、不保证什么。
- [ ] 每处歧义已标 `[NEEDS CLARIFICATION]`；批准前清零，或转业务裁决题/known limitation。
- [ ] R2/R3 的复发、可机械化约束已登记 hardening（test/lint/arch check/CI）或记入 backlog；一次性问题没有被硬加门禁。
