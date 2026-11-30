# GOV-AB-SYNC-01 — 非规范同步记录

| 项 | 值 |
|---|---|
| change_id | GOV-AB-SYNC-01 |
| 级别 / 风险层 | 治理变更（非规范同步）/ R0 |
| 依据 | GOV-AB-BALANCE-01 v5.0.0/v4.4.0/v1.6.0（R3 PASS）；`docs/lead/GOV-AB-BALANCE-01/C6-SYNC.md` |
| base / head | `01b2db1` / 本提交（C6 sync） |
| 结论 | 已同步；R0 4/4 关闭（不请求新轮次）；未改规范文件 |

## 文件:行号 → 改动

| 文件:行号 | 改动 |
|---|---|
| `docs/guides/mode-prompts.md:3` | 版本引用改为宪法 v5.0.0 / AGENTS v4.4.0 / review-task v1.6.0 |
| `docs/guides/mode-prompts.md:137-139` | Review-fix：按关闭判据修；受影响模型表；复审含失败项/diff/受影响状态及相邻迁移/后置条件 |
| `docs/guides/mode-prompts.md:148` | Reviewer prompt 版本改为 review-task v1.6.0 |
| `docs/guides/mode-prompts.md:157-158` | 补关闭判据/注记去向/三节退回/不代劳/复审范围（宪法 9 下限） |
| `docs/guides/modes.md:3` | 版本引用改为 AGENTS v4.4.0 / 宪法 v5.0.0 / review-task v1.6.0 |
| `docs/guides/modes.md:42` | G1：规范措辞 → R2；行为/AC/状态/契约 → R3 |
| `docs/guides/modes.md:130` | Reference：同上 |
| `docs/guides/modes.md:195` | “一个 change 一个问题” → “一个 change 一个交付目标或根因” |
| `docs/guides/README.md:15` | `review-protocol.md` 指针改为已归档 |
| `docs/guides/metrics.md` | 加退回数/注记去向诊断；两阶段 baseline；不采用 A 可自查/审查时长 |
| `docs/guides/review-protocol.md` | 移到 `docs/archive/2026-11-30-governance/review-protocol.md`（先建目录） |

## 未改（按 C6 边界）

- `AGENTS.md` §5 / 证据路径政策：未改；保留 live 三条路径。
- `docs/guides/evidence.md`：未改。
- `docs/guides/ledger.md`：未改结论枚举/字段；`退回` 只写现有 `待办` 行，known limitation 用现有“已知限制”行。
- `docs/checklists/README.md`：L18 是指针、L24 是权威顺序；未硬改。

## 验证

- `git diff --check`：通过（无输出）。
- 改动只涉及 `docs/guides/**` + 归档移动；无宪法/AGENTS/review-task/代码/CI 改动。
- 关键词复核：`review-protocol` 仅剩 `docs/guides/README.md` 的归档指针；版本引用已同步。
- 未执行归档移动的历史引用清理（`docs/collab` 历史不属当前）。

## 复审

- C6 4/4 已由 `reviewer-gov-balance-01` 在 `REVIEW-RESET.md` 关闭；本执行不请求新 R0 轮次。
- 人类批准 GOV-AB-BALANCE-01 后执行；未合入/Release。
