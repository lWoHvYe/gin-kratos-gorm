# 审查任务书（review-task）v3.0.0（初版）

> 2026-12-04 v3.0.0（MAJOR：代码 B 判 outcome/交付，不审作者门/阶段；must-fix 与 follow-up 分离；人类待确认后送审）。低于宪法 v7.0.0 与 AGENTS v6.0.0。

## 0. 任务书字段

```text
change_id: <编号>; 级别: 契约变更 | 实现变更 | 治理变更; Spec/ADR: <路径，治理变更写"无">
声称受影响的其他 Spec 的 AC: <编号，没有写"无">
base: <sha>; head: <sha>; 阶段: Spec | 代码
风险层: R0 | R1 | R2 | R3（作者声明；审查者可升级）
```

## 1. 独立性

- 不审自己；不改代码/正文；不给补丁；不替作者设计。
- 先独立建模型/事实，再读作者材料；作者自述不是证据。

## 2. 风险层

| 层 | 范围 | 审查要求 | B 次数 |
|---|---|---|---|
| R0 | 文档/索引/台账/非规范文本 | 逻辑/纰漏/冲突/事实；格式只注记 | 1 |
| R1 | 非行为性引用/版本/链接 | 事实/引用/版本；证明无规范变更 | 1 |
| R2 | 已有 Spec 覆盖的实现/测试 | 变更切片 + check refs；能跑就复跑 | 1 |
| R3 | 行为/AC/ADR/迁移/状态机/跨服务/资金/库存/权限/安全 | 完整模型 + 相邻状态 + check refs + 未决清零 | 2（契约/代码各 1） |

- 类型边界：Spec/ADR 不得 R0；代码/迁移/脚本/配置不得 R0/R1；R2 发现 AC/状态/契约变更 → R3。
- 风险层提交时锁定；审查开始后升级 → 停审、重送、轮次重置；不得降级。

### 2.1 Greenfield

| 阶段 | 范围 | B |
|---|---|---|
| G0 | 仅非生产；1–2 周 timebox；1 页 Spec/pitch + ADR-lite + demo；不建正式 AC/ledger | 1 |
| G1 | 补 Spec/AC/ADR + 高风险 evidence；promotion | 契约 + 代码 |
| G2 | R0–R3 | 按层 |

- 资金/库存/权限/跨服务/迁移/真实用户不得 G0；G0 不要求 AC 表/HEAD 证据/独立 oracle。
## 3. 审查内容
### 3.1 契约 B（R3 第一次）

- Spec：目标/非目标、AC 可判定、状态所有权、异常/恢复、兼容/回滚、未决。
- ADR：一页一决策；备选/后果/回滚/取代；未命中附录 B 时“无 ADR + 理由”。
- AC：每条有 check type + check ref；无 check ref 只能“有引用/未验证”。
- plan：`outcome/done_when/deadline/blockers/follow_ups` 是否明确；outcome 是否是调用方可见/AC，不是 docs/index/format/边角测试。
### 3.2 代码 B

- 代码/测试/check refs 与 Spec/ADR 一致；AC 状态由审查者写。
- **outcome**：diff 是否包含 outcome 相关代码/测试/接线；只有 docs/index/format/边角测试 → `FAIL: OUTCOME_MISSING`（不是代码缺陷，是做错工作）。
- R3：一行 E2E/受影响测试结果；高风险另加一个负例/并发；不建 evidence 文件/逐 AC 日志/矩阵；B 能复跑就复跑。
- R2：check refs + 能跑就复跑；行为变更至少一个异常/负例分支；不要求 evidence 文件。
- R0/R1：不要求执行证据；不得声称测试通过。
- 暗发布：默认关、无用户路径、下一批切换可 PASS；半接线线上可达 FAIL。
## 4. 失败后

- 1 次 B = 初次审查 + 一次修复验证；R0/R1/R2 最多 1 次；R3 最多 2 次（契约、代码）。
- 2 次 FAIL 后人类一 turn 裁决：继续/缩范围/放弃/重开；重开最多 1 次；不得自动 reset 循环。
- 作者按关闭判据修；复审范围：失败项、diff、受影响状态/相邻迁移/后置条件；不得扩到无关未改文本。
- 复审项标“根因消除”或“仅症状消除”；仅症状不算关闭。

## 5. AC 与 Release

- AC 表：`AC | 状态 | 检查类型 | 检查引用 | 审查者/日期`；只有审查者写状态。
- 状态：`未验证` / `有引用` / `已验证` / `historical`；Release 记录单独写。
- **AC 不链接 evidence 文件/日志**；检查引用指向 test path / contract check / metric / oracle id。
- `已验证` 必须有 check ref；R3 高风险无独立 oracle 只能 `有引用`/`未验证`；check ref 失效必须降级。
- Release 只能人类；Release record 写 Spec/ADR；不在 ledger 保存历史。

## 6. 输出模板

```text
change_id/级别/阶段/风险层/base/head/审查者
裁决: PASS|SCOPED-PASS|FAIL; 轮次: n/上限; release_status: NOT RELEASE
review_scope: ...
outcome: done|partial|not_started
blocker: B1 ...（文件:行号 + 关闭判据 + must-fix-now|follow-up）
非阻断: N1 ...; AC 位移: ...; 未覆盖: ...
```

## 7. 禁止项

- 禁止把 R0 用于 Spec/ADR/代码；禁止把 R3 降 R1/R2。
- 禁止把格式/版本/台账字段/哈希/工作树当阻断；实际缺陷不因“轻”放行。
- 禁止把“可以更好/建议补充”当阻断；阻断须指向 AC/INV/ADR/Spec/证据/outcome 缺口。
- 禁止给补丁或替作者设计；设计缺口回 Spec/ADR。
- 禁止把作者声明范围当边界；审查者可扩大，但必须写“为何阻塞本 outcome”，否则进 follow-up。
- 禁止在同一 change 上逐轮加严；新标准须人类另行批准。
- 禁止用 docs/index/format/边角测试冒充 outcome；代码 B 直接判 `OUTCOME_MISSING`。

## 8. DoD

- R0/R1：声明范围内无实际缺陷。
- R2：切片自洽 + check refs 可复跑 + outcome 在 diff。
- R3：模型/相邻 + check refs/oracle + 未决清零 + outcome 在 diff。
- 不追求“零 nit”；证据只记录，不阻断；实际缺陷必须阻断。

## 9. 作者门已删除

- 不再要求作者门 5/9 项、citation 表、逐 AC 矩阵、独立 evidence；fact/design/implementation 仍由 B 判定；模型/迁移/旧路径/E2E 仍属 R3 审查点，不是独立自证阶段。
