# Review Task v2.0.0（拟议）

## 0. 输入

change_id; 级别; Spec/ADR; 受影响 AC; base/head; 阶段; 风险层。

## 1. 契约 B

- 目标/非目标/边界；AC 可判定/check ref/状态留空。
- 状态所有权/唯一写者；迁移不可变/兼容/回滚。
- ADR 备选/后果/回滚/取代；未决清零。
- 不逐字事实核查；发现 fact 标 `fact`，不扩成全文 QA。

## 2. 代码 B

- 代码/测试/check refs 与 Spec/ADR 一致。
- 负例/并发/故障（R3 高风险）；迁移/旧路径退役/flag。
- 证据绑定 HEAD；未覆盖/取舍/KL。
- 核对 plan 的 baseline/stop/AC→检查/允许禁止路径。

## 3. Blocker

- 每条：`文件:行号` + 关闭判据 + 类别 `fact|design|implementation`。
- 一次列全；不给补丁；不改代码/Spec 正文。

## 4. 2-FAIL

- 同问题 2 次 FAIL：停止/分类/reset；不自动放行、不第三版局部补丁。
- reset 回设计层；fact 问题修作者门，不增加 review 轮次。

## 5. AC/输出

- 审查者写 AC 状态；SCOPED-PASS 列未覆盖；PASS≠Release。
- 输出：裁决/blocker/AC 状态/未覆盖/是否可批准。
