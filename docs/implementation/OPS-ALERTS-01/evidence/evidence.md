# OPS-ALERTS-01 evidence

| 项 | 值 |
|---|---|
| change_id | `OPS-ALERTS-01` |
| 级别 / 风险层 / 阶段 | 实现变更（ops 告警配置）/ **R2** / 代码 |
| base | `d70b520` |
| code HEAD | `12726c7` |
| 依据 | AC-61/AC-72；`REVIEW-REQUIRED-ALERTS-01`；reviewer-ops-alerts-01 R2 round 1 B1/B2 |
| 裁决 | pending（R2 round 2） |

## 0. B1/B2 更正

- **B1**：初版 `checks.txt` 绑定 base `d70b520` 却记录 6 条规则（base 只有 4 条），是用未提交工作树跑出的无效证据。现已在 HEAD `12726c7` 重跑并记录真实 HEAD/命令/原始输出；`d70b520` 的 4 条为 review 复现的修复前 oracle。
- **B2**：明确 **5 分钟 SLA 载体 = `MallRefundReviewPending`**（backlog>0，`for:1m`；gauge 1m 刷新，进入复核后约 1–2m firing）。`MallRefundReviewStalled`（oldest>300s，`for:1m`）是 **>5m 升级告警**，约 7m firing，不承担 300s SLA。promtool 边界用例：series 从 5m 起为 1/301，5m 无告警、7m 两条 firing。

## 1. 测试范围（【测试范围】）

| 检查 | 结果 | 日志 |
|---|---|---|
| `./scripts/check-alerts.sh`（HEAD `12726c7`） | `[alerts] OK (6 backlog rules)` + promtool **SUCCESS**，EXIT 0 | `checks.txt` |
| promtool 边界用例 | series `0x5 1x15` / `0x5 301x15`：5m `exp_alerts: []`；7m Pending/Stalled 告警 | `checks.txt` |
| base `d70b520` 同命令 | 4 条规则（修复前 oracle，review 复现） | review §B1 |

## 2. 未覆盖范围

- 真实 Prometheus scrape/eval/firing、Alertmanager 路由/值班、告警投递/去重；`deploy/**` 部署由 ops 负责。
- after-sale 与 review 告警的重复分页、abandon 负债项区分（非本 change）。
- 无 Go/DB 改动，未跑全包/集成测试。

## 3. 取舍

- 用 warning `MallRefundReviewPending` 承担 5 分钟 SLA（1–2m firing），critical `Stalled` 作为 >5m 升级；不承诺 critical 在 300s 内 firing（gauge 1m + for 1m 的物理下限）。
- 规则不改 metrics/后端；`docs/ops.md` 明确 deployment/duty routing 仍是 ops 责任。
- `REVIEW-REQUIRED-ALERTS-01` 的“规则段”交付；AC-72 整体仍按后端/告警/入口三段，不整体升级。

## 4. 独立 oracle

- `scripts/check-alerts.sh` 的结构断言（expr/for/severity）+ promtool 原始输出。
- base 4 条 vs HEAD 6 条的对照（证明新增两条）。

## 5. 已知限制（owner/expiry）

- 真实告警投递/值班路由未验证；owner ops/2026-12-31。
- 用户入口/人工 re-arm 工具仍归 `REVIEW-REQUIRED-ENTRY-01`/后续 ops tool 契约；owner Lead/ops/2026-12-31。
