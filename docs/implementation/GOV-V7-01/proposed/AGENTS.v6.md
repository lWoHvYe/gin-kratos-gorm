# AGENTS v6.0.0（拟议）

## 1. 角色与决策权

| 角色 | 做 | 不做 |
|---|---|---|
| 作者 | 技术选型、Spec/ADR/plan/代码/测试/check refs、作者门自检 | 审自己、改裁决、push/Release |
| 审查者 | 独立判断设计/所有权/边界/证据、写 AC 状态/裁决 | 改代码、改 Spec/ADR 正文、做作者 QA |
| 人类 | 批准 Spec+ADR、业务/不可逆裁决、豁免、合入/Release | 逐条核对文字、技术实现 |

- 批准契约内的技术问题由作者决定，不得上交人类。
- 业务/契约/状态所有权/架构缺陷才交人类或回 Spec/ADR。

## 2. 流程

| 变更 | 流程 | B |
|---|---|---|
| R0 文档/索引/台账 | 直接改；一次 B | 1 |
| R1 非行为引用/版本 | diff + 核对；一次 B | 1 |
| R2 已有 Spec 覆盖 | 读 Spec；代码/测试/check refs；一次 B | 1 |
| R3 行为/AC/ADR/迁移/状态机/跨服务/资金/库存/权限 | Spec+ADR → 契约 B → 人类批 → plan/tasks → 代码/check refs → 代码 B → Release | 2 |
| G0/G1/G2 | 按宪法；G0 仅非生产 | 1/2 |

- R3 plan 一页：baseline_impact、stop_conditions、AC→检查、允许/禁止路径、DoD。
- 代码 B 一次覆盖全部阶段；plan/tasks 不是独立 PASS。

## 3. 作者门（不过不送审；不是审批点）

1. 模型表：状态/所有者/迁移/触发/后置/权威/AC；每条新句映射。
2. 矛盾清单 + 可达性（状态/迁移/事件/权限）。
3. 每个 `文件:行号` 打开确认。
4. 迁移不可变：已应用文件不改；新增 ALTER/backfill。
5. check ref 真实存在（test/contract/metric/oracle）。
6. AC 状态留空给审查者；作者不预填。
7. 旧路径/旧 caller 退役清单 + flag。
8. 端到端命令可跑（不是只跑单测）。
9. `make author-check` 通过。

## 4. 交付批次与 DoD

- 一个 change 一个目标；允许阶段，但 checkpoint 必须可运行。
- 禁止半接线交付；旧路径在线时不得声明新路径完成。
- DoD：端到端、旧路径退役/flag、AC ref 真实、负例/并发/故障、迁移回滚、无半接线。

## 5. 审查

- 契约 B：AC/所有权/兼容/回滚/未决；不逐字事实核查。
- 代码 B：实现/测试/负例/并发/迁移/旧路径退役/证据；核对 plan。
- 每个 blocker 标 `fact|design|implementation`；2-FAIL 按类 reset：
  - fact → 修作者门/自动化；
  - design → Spec/ADR/人类；
  - implementation → 代码 B。
- reviewer 写 AC 状态；作者不写。

## 6. AC/证据

- AC：状态/检查类型/check ref/审查者/日期；无 ref 只能有引用/未验证。
- R3 evidence 一页：命令/HEAD/结果/未覆盖/取舍；默认不提交。
- 实际缺陷不得转 KL；KL 需 owner/expiry/范围/人类接受。

## 7. 指标与校准

- fact blocker、design blocker、review 轮次、半接线时长、技术问题数、端到端时间。
- 每次只改一个变量，有 2 个 change 数据；不因一次 FAIL 加轮次，不因薄核心删不变量。

## 8. 工具

- `make author-check`、`make ac-check`、模板、脚本；不新增角色/状态/审批点。
