# 阶段 2 复盘 — A-Preflight 试点（2026-12-06）

> 范围：阶段 2 的 4 个真实 change（`PAY-S3S4-01`、`AC27A-LATE-01`、`STORE-PAYSYNC-01`、`PAY-AC58-CHAIN-05`），必要时引用阶段 1 的 2 个 change。
> 数据来自 `.tmp/review/<change_id>/` 的 A-VERIFY、B-REVIEW、PROGRESS 及实际命令记录；不是统计显著结论。

## 1. 结果总览

| sample | change | 风险/类型 | B 首轮 | 最终 | 开放 blocker |
|---|---|---|---|---|---|
| 1 | `PAY-S3S4-01` | R2 test-only | PASS | PASS | 0 |
| 2 | `AC27A-LATE-01` | R2 | FAIL（B1） | SCOPED-PASS | 0 |
| 3 | `STORE-PAYSYNC-01` | R2 | SCOPED-PASS | SCOPED-PASS | 0 |
| 4 | `PAY-AC58-CHAIN-05` | R3 cross-service（test-only） | SCOPED-PASS | SCOPED-PASS | 0 |

阶段 2 合计：**1 PASS + 3 SCOPED-PASS，0 个开放 blocker**；B 首轮无 blocker **3/4**。

## 2. A 首轮漏掉的可预防问题

| sample | B 发现 | 是否可预防 | 已修 | 新增 guide 检查 |
|---|---|---|---|---|
| 1 | N1 既有 CI DSN 缺陷（非本 change） | 否（基础设施） | 独立 `f12dfda` | 第 9 问（CI selector 实际执行） |
| 2 | B1 迟到 RECEIVED 回滚/DLQ；N5 重复 received 非幂等；N6 测试清晰度 | B1/N5 是；N6 否 | `5b5e4a9`、`c1ba9f1`、`842cf14` | 第 11 问（事件双向+幂等） |
| 3 | N1 卸载后继续轮询；N3 “支付已提交”误导；N5 超时提示残留 | 是 | `e0f1256` | 第 12 问（异步 UI 停止条件/中性文案） |
| 4 | N1 `MAX`/latest-row 不能证明单行/总额；N2 未断言 intent 聚合 | 是 | `0d5fcd3` | 第 13 问（断言证明值而非行存在） |

结论：**阶段 2 的 3/4 个 change 存在 A 首轮本可发现的问题**，由 B 发现后修复。A-Preflight 目前更像“从 B 的发现中补检查”，还不是稳定的前置防线。

## 3. 有效的地方

- B 的独立审查确实抓到了 A 未发现的事实/断言/边界问题，并给出了可关闭的判据。
- A 的修复 + B 复验闭环成立：4 个 change 最终都没有开放 blocker。
- 所有变更都有实际命令证据（真实 MySQL、`promtool`、frontend typecheck/build 等），不是纯自述。
- 新检查不是空泛条款，而是从具体失败中提炼：
  - 测试必须被 CI selector 实际选中；
  - 只读 AC 要断言写端口为零；
  - 事件要覆盖双向和重复；
  - 异步 UI 要能停止、文案中性；
  - 断言要证明值/唯一性，不是行存在。

## 4. 仍然不足的地方

- **样本小**：4 个阶段 2 样本，且没有真正的 R3 high-risk。
- **A 首轮可预防项仍多**：3/4 有 B 发现后修复的问题；B 首轮无 blocker 只有 3/4。
- **检查项在增长**：9–13 都是事后补的；需要观察这些检查是否真的降低下一轮的 `author_preventable`，而不是变成新的打勾清单。
- **缺少完整 CI/E2E**：`make test-integration` 全量、frontend Playwright、Prometheus→Alertmanager 端到端未跑；部分测试为本地 MySQL/定向命令。
- **test-only 风险层反复误标**：C7/C8、CHAIN-05 都是 test-only 却按 R3；后续应按 R2，避免过度审查成本。
- **AC 状态仍有未同步项**：AC-S3/S4 仍 `有引用` 且 check ref/§7 待补；AC-58 仍 `有引用`（证据行已同步）；AC-27A 仍 historical。

## 5. 决策建议

### 不建议现在写入 AGENTS/review-task

理由：

1. A 首轮仍漏掉可预防问题，硬门会先增加文本负担，而不是先证明质量提升。
2. 只有 4 个阶段 2 样本，且没有真实 high-risk；不满足 proposal 的 6 样本目标。
3. 完整 CI/E2E 尚未跑通；现在写死规则会重复“规则先于验证”的旧问题。

### 建议保留 guide + pilot

- 继续把 `author-verification.md` 作为非规范 guide；
- 继续要求 B 独立审查，A-VERIFY 不是 PASS；
- 后续只在真实工作项出现时再开样本，不制造第 5/6 个样本。

### 未来考虑写入 AGENTS 的最低条件（建议）

至少满足：

- 再有 2 个真实 change（含至少 1 个真实 R3 high-risk），或累计 6 个样本；
- B 首轮无 blocker 率不低于当前（3/4），且 `author_preventable` 占比下降；
- time-to-first-code 不因 preflight 增加超过 1 turn；
- 合入后 escaped defects 不增加；
- 完整 CI（含 `make test-integration`、frontend E2E）在相关 change 上实际 green。

满足后再讨论：只保留 guide、最小写入 AGENTS（一行准入 + 证据绑定），还是停用。

## 6. 下一步清单

1. **AC 同步**：AC-S3/S4 补 check ref、更新 §7 S2/S4；AC-58 状态/证据由 reviewer 决定是否升级；AC-27A 保持 historical。
2. **CI 证据**：跑一次完整 `make test-integration`（新 DSN 已修）和 frontend Playwright；把 promtool 放入 CI 固定步骤。
3. **分类修正**：test-only change 按 R2 处理，不再默认 R3。
4. **检查收敛**：观察第 9–13 问是否真的减少下一轮 B 的可预防 blocker；若没有，删减而不是继续加。
5. **不新增样本**：等真实 R3 code-only/high-risk 工作项；`AC-50-FIX-01` 需 ADR addendum 后再开。

## 7.1 2026-12-07 增量

| 项 | 结果 |
|---|---|
| `GOV-AUTHOR-QUALITY-02` | `review-task v3.2.0` 增加 B 诊断字段与 B 时间优先说明；B **PASS**，0 blocker；人类 2026-12-07 决定提前接入 |
| `ALERT-CI-01` | 新上下文冷读 + B 使用新字段；**SCOPED-PASS**，0 blocker；冷读发现 6 项，修复 4 项（独立 Alerts workflow、REQUIRE_PROMTOOL fail-closed、v2.54.1、路径隔离/只读挂载） |
| 覆盖缺口 | `alerts_test.yml` 仍只 firing-test 9/15 条规则；6 条列为 follow-up，文档不再声称全量覆盖 |
| 结论 | 冷读机制有效；B 字段可用；**试点停在 5 个样本**；仍缺真实 R3 high-risk，A-Preflight 不升级为 AGENTS 硬门 |

## 7. 下一步执行结果（2026-12-06）

| 项 | 结果 |
|---|---|
| AC-S3/S4 check ref/§7 文案 | 已由 `reviewer-s3s4` 同步（`44a526e`）；状态仍 `有引用` |
| AC-58 证据行 | 已同步 CHAIN-05（`1bd5ee3`）；状态仍 `有引用` |
| 完整 `make test-integration` | **PASS**（outbox/consumer/AI/seckill/inventory/order/payment/aftersales/fulfillment/catalog/pricing + AC-58 race；AC-58 `8.5s`） |
| promtool CI | 已加入 `go.yml` 固定步骤（`1cd5d01`），本地 `SUCCESS` |
| frontend Playwright | **NOT RUN**（无完整 storefront+backend 栈） |
| test-only 风险层 | 复盘约定后续按 R2；未改 AGENTS |

本地集成环境说明：`redis-unicorn` 需要密码，首次 integration 在 AI 段报 `NOAUTH`；改用无密码 disposable Redis（`6380`）后全绿。CI 使用无密码 Redis，不受影响。

## 8. 结论

A-Preflight 的方向是对的，闭环也已经跑通；但当前证据不支持“写入 AGENTS 硬门”。**2026-12-07 决定：试点停在 5 个样本，不开展第 6 个 high-risk 样本；A-Preflight 保持非规范 guide，`review-task v3.2.0` 只保留 B 诊断字段。** AC-50-FIX-01 已收口；AC-27 仍 `有引用`。
