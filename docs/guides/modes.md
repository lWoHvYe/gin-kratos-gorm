# 审查矩阵（一页）

| 变更 | 产物 | B | 人类 |
|---|---|---|---|
| R0 文档/索引 | diff | 1 次 | 合入 |
| R1 非行为性引用/版本 | diff + 核对表 | 1 次 | 合入 |
| R2 已有 Spec 覆盖的实现 | 代码/测试/check refs；plan 可选 | 1 次代码 B | 合入/Release |
| R3 行为/AC/ADR/迁移/状态机/跨服务/资金/库存/权限 | Spec+ADR -> 代码/测试/check refs + 高风险 evidence | 契约 1 次 + 代码 1 次 | 批 Spec+ADR、Release |
| G0 原型 | 1 页 Spec/pitch + ADR-lite + demo | 1 次 | go/no-go |
| G1 首个生产 | Spec/AC/ADR + 高风险 evidence | 契约 + 代码 | Release |
| G2 生产 | 按 R0–R3 | 按层 | 按层 |

- 不再有 mode cards、phase gates、checklists、mode prompts；这些不是证据/批准点。
- 审查者只审 artifacts；不检查“用了什么 mode”。
- 计划/任务不是独立 B 门；只有“只交付 plan/tasks”时才是 R2 审查对象。
