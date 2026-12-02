# Evidence（证明，不是契约）

> 非规范；冲突以宪法/AGENTS 为准。Evidence 只证明某 HEAD 上执行过什么，不定义契约。**默认不提交**；放 `.tmp/review/<change_id>/` 或 PR/CI artifact。

## 1. 按风险

| 层 | 要求 |
|---|---|
| R0/R1 | 不要执行证据；不得声称测试通过 |
| R2 | 可选：一页命令/HEAD/结果；不强制 |
| R3 高风险 | 一页：变更、命令/HEAD、结果、未覆盖、取舍、已知限制；必须有并发/故障注入或等价负例；不适用须人类书面豁免；能复跑必须复跑 |
| R3 不能复跑 | 写明原因/未覆盖 + 人类书面豁免；无豁免不得代码阶段 PASS |

## 2. 结构（R3）

```text
# evidence — <change_id>
HEAD / 命令 / 环境
结果（PASS/FAIL + 关键输出）
未覆盖（原因/owner/expiry/豁免）
取舍（做了什么/没做什么）
已知限制（owner/expiry/范围/INV）
```

## 3. 边界

- **不写 AC 表**；AC 的 check ref 在 Spec §15。
- **不链接日志/截图作为契约**；日志可删。
- **不替代独立 oracle**：R3 标“已验证”必须有 test/contract/metric/oracle id；没有只能“未验证/有引用”。check ref 被改名/删除后，AC 必须降级。
- 默认不提交；误提交的同一 change 内删除，不用等 Release；AC 检查引用必须指向仍存在的 test/contract/metric。

## 4. 禁止

- 用测试绿灯冒充 intent-level 验证。
- 用 mock 弱化生产边界；R2 行为变更至少一个异常/负例分支，R3 高风险必须有并发/故障或等价负例。
- 伪造 HEAD、命令、结果、未覆盖。
