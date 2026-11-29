# 证据要求（v5 draft reference）

> **DRAFT。** 提升后放到 `docs/guides/evidence.md`；非规范，冲突以宪法/AGENTS 为准。

## 1. 按风险层

| 层 | 要求 |
|---|---|
| R0 | 不要求执行证据；不得声称测试通过。只写取舍/已知限制。 |
| R1 | 不要求执行证据；核对事实/引用/版本；不得声称测试通过。 |
| R2 | 变更切片可复跑；证据计划/命令/结果绑定 HEAD；至少一个异常分支。 |
| R3 | 宪法 11–15；能复跑必须复跑；不能复跑须原因/未覆盖/人类书面豁免；标“已验证”须仓内、HEAD、独立 oracle。 |

## 2. 绑定与路径

- 证据必须绑定 `git rev-parse HEAD`；HEAD 变化要重新确认差异/受影响验证。
- 路径：`specs/<id>/evidence/<change_id>/`；在途可用 `docs/implementation/**`；治理变更 `docs/collab/qc-reports/`。
- 台账写精确路径 + HEAD；AC 位移写路径。

## 3. 独立 oracle

- 不依赖实现自述的验收来源：验收示例、公开契约/schema、领域不变量、稳定旧行为、外部 conformance、生产 trace。
- 没有独立 oracle 的 claim 只能标“未验证”。
- 测试绿灯不等于 intent-level 验证；SKIP ≠ PASS。

## 4. 已知限制

- 必须有 owner、expiry、范围、受影响不变量；人类接受后作注记。
- 实际缺陷不得转 known limitation；R3 PASS 前未决=0。
- 到期未关闭阻断对应范围；不得删行/批量续期/换 change_id 规避。

## 5. 交付三件事

【测试范围】【未覆盖范围】【取舍】；R0/R1 只写取舍/已知限制。
