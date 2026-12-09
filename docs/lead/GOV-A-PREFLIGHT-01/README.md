# GOV-A-PREFLIGHT-01 — A 交付前验证（试点提案）

| 项 | 值 |
|---|---|
| 状态 | **PILOT PAUSED（2026-12-07）→ 2026-12-09 PARTIAL PROMOTION**：仅 R3 高风险最小版写入 AGENTS §5（[GOV-AUTHOR-QUALITY-03](../GOV-AUTHOR-QUALITY-03/README.md)）；完整 guide 仍非规范；`review-task v3.2.1` 仅增加同类实例扫描 |
| 触发 | 2026-12-06 第二轮治理分析：A 的交付前质量控制缺口 |
| base | GOV-EXEC-BINDING-01 工作树（0dc9b27 + 执行层修改） |
| 范围 | [`docs/guides/author-verification.md`](../../guides/author-verification.md) + 本记录 |
| 非目标 | 不改宪法；不恢复 `author-check.md`；不新增角色/状态/硬门；不做 20 项清单 |

## 1. 判断

第二轮分析指出的核心问题成立：

- `GOV-DELIVERY-01` 删除作者门，是为了去掉“作者自证/打勾”；但“作者自我证明”和“作者自我验证”不是一回事。
- 当前 AGENTS 要求 A 跑检查、写测试、给 check refs，但没有明确要求 A 在交付 B 前**逐 AC 对照 diff、做反向自审、查范围/残留**。
- 结果容易变成：A 简单测试后交给 B，B 替 A 发现编译、明显逻辑、AC 遗漏等本应 A 自己发现的问题。

但第二轮分析中的“P0 直接写 AGENTS”需要修正：A-Preflight 很容易退化成新的打勾游戏；应先做结果型试点，再决定是否写入常驻规范。

## 2. 最小提案（尚未应用）

### 2.1 AGENTS §5 拟增一行

```text
- **A-Preflight（R2/R3，试点）**：交付 B 前，A 实际跑风险相关检查、逐条对照变更 AC 与 diff、做一次反向自审、查范围/残留；结果写 `.tmp/review/<change_id>/A-VERIFY.md`（工作底稿，不提交、不是 evidence、不是 PASS）。B 不因 A-VERIFY PASS 而通过。
```

### 2.2 review-task 拟增诊断标签

```text
blocker 标 `fact|design|implementation` + `author_preventable: yes|no|uncertain` + `prevention_mechanism: command|test_design|contract_trace|diff_review|cold_read|unknown`（试点诊断，不改裁决）。
```

- `yes`：按本提案执行合理 preflight，且依据当时可访问的契约/代码/工具，通常可以发现；B 必须能指出漏掉的检查/AC/命令。
- `no`：主要依赖 B 的独立视角、跨模块隐含知识、未文档化业务事实或新的设计判断；不能合理要求 A 预知。
- `uncertain`：证据不足、Spec 歧义或工具缺失；默认选这个，不猜。
- `prevention_mechanism`：本应由哪一层 preflight 发现（命令/测试设计/契约追踪/diff 审查/冷读）。
- `author_preventable=yes` 只用于定位质量责任，不改变 blocker 是否成立、轮次、严重度或 AC 状态。

## 3. 为什么先不写入 AGENTS/review-task

- 第二轮分析最后一句建议先试点；直接写入会重复 `GOV-DELIVERY-01` 之前的“规则先于验证”。
- AGENTS 当前 97/100 行；A-Preflight 细节应放 guide，AGENTS 只留一行。
- `author-verification.md` 是非规范方法，先把动作跑通，再决定是否升级为硬要求。
- 不新增状态：`A-VERIFY` 是 `.tmp` 工作底稿，不是 Gate/AC/Release。

## 4. Pilot

- 阶段 1（先做）：2 个真实 change（1 个 R2 + 1 个 R3）；优先选有实际代码/测试的。
- 阶段 2（仅当阶段 1 有改善）：扩展到 6 个，覆盖 R2 test-only/bugfix、R3 code-only/跨服务/高风险；不制造模拟样本。
- 基线：2026-12-07 v6.1.0/v3.1.0；2026-12-09 部分提升后为 AGENTS v6.2.0 / review-task v3.2.1。
- A：按 `author-verification.md` 做四层 preflight，产出 `.tmp/review/<change_id>/A-VERIFY.md`。
- B：正常独立审查；在 blocker 上临时标 `author_preventable` + `prevention_mechanism`。
- Human：不因 A-VERIFY 存在而跳过 B；只决定是否继续/停止试点。

## 5. 指标

| 指标 | 定义 | 方向 |
|---|---|---|
| A 可预防缺陷占比 | B 判定 `author_preventable=yes` 的 blocker /（yes+no），`uncertain` 单列 | 越低越好 |
| B 首轮通过率 | 首次提交即 PASS/SCOPED-PASS 的比例 | 越高越好，但不脱离缺陷逃逸率 |
| 重复缺陷率 | 同类 `author_preventable=yes` 缺陷在后续 change 复现的比例 | 越低越好 |
| time-to-first-code | 任务确认到首个有效代码/测试的 turn | 不应因 preflight 明显变慢 |
| escaped defects | 合入后发现的、本应在 A/B 阶段发现的问题 | 不应上升 |

## 6. 停止 / 回滚

- 停止：A-VERIFY 变成打勾/复制 plan；或阶段 1 的 `author_preventable=yes` 占比无下降、B 首轮通过率无改善；或 preflight 使 time-to-first-code 增加超过 1 turn 且无质量收益。
- 回滚：删除 A-Preflight 试点要求，保留 `author-verification.md` 作为非规范参考；AGENTS/review-task 不改。
- 不因为试点而降低 B 标准、减少测试或放宽 blocker。

## 7. 决策

- 阶段 1 后：人类决定是否扩展到 6 个样本，或直接停止。
- 阶段 2 后：人类决定写入 AGENTS/review-task，或只保留 guide，或停用。
- 未决定前，不把 A-Preflight 写成硬门；`A-VERIFY` 不构成 PASS/Release 证据。

## 8. 对 [GOV-AUTHOR-QUALITY-01](../GOV-AUTHOR-QUALITY-01/README.md) proposal 的审查（2026-12-06）

- 结论：三份材料中最完整，适合作为 full design；不直接采用，先并入本 pilot。
- 采用：AC→实现→check 的“证明什么/未证明什么”、测试真实性八问、HEAD/SKIP/NOT RUN 绑定、`author_preventable`+`prevention_mechanism`、根因硬化优先级、2→6 分阶段试点。
- 阻塞：版本建议与当前工作树已占用的 v6.1.0/v3.1.0 冲突（并入当前未提交变更可沿用；独立变更需升 v6.2.0/v3.2.0）；位于 retired 的 `docs/convert`；强制准入与 pilot 顺序矛盾；A-VERIFY 模板过长；6 个样本与 2 个样本未统一；plan/tasks 改动与当前工作树重复；B 复跑边界和 AC 状态边界需写死。
- 行动：本 pilot 先吸收采用项；AGENTS/review-task 仍不写入，待 pilot 结果后再决定是否升级到 v6.2.0/v3.2.0。

## 9. 阶段 1 执行清单

- [ ] 选定 1 个 R2 + 1 个 R3（真实代码/测试；不制造样本）。
- [ ] A 在 plan 写 `outcome/done_when/scope/verification`；不新增重复的 `verification_profile`。
- [ ] A 按 `author-verification.md` 做 preflight；`A-VERIFY.md` 放 `.tmp/review/<change_id>/`。
- [ ] B 正常独立审查；每个 blocker 标 `author_preventable` + `prevention_mechanism`；不改变裁决。
- [ ] Human 记录：turns、time-to-first-code、B 首轮 blocker、yes/no/uncertain、rework、escaped。
- [ ] 2 个 change 后复盘：改善则进入阶段 2；否则停用。

## 10. 阶段 1 结果（2026-12-06）

| change | risk | 结果 | 说明 |
|---|---|---|---|
| `AC27A-ALERT-01` | R2 | **PASS**（0 blocker） | B first-pass 1/1；N5（AC 状态措辞）为 `author_preventable=yes`，已修；N1 promtool SUCCESS、N2 DB 读路径测试 PASS |
| `PAY-C7C8-01` | R3（test-only，N5 认为应 R2） | **SCOPED-PASS**（0 blocker） | 首轮 FAIL；B2（只读断言写端口）修复，B1（DB 测试未执行）在 506bbfc 用真实 MySQL 全 PASS 后关闭；1 个 fix commit；AC-C7/C8 已在 558aa43 落盘为已验证 |

### 发现

- A-Preflight 首轮没有发现“新增测试未被 CI selector 选中”（B1）和“只读 AC 只查 DB、未断言写端口”（B2）；两项已写回 `author-verification.md` 第 4.1 节第 9/10 问。
- B 的修复验证是有效的：R3 首轮 FAIL 后，B1/B2 均关闭，说明“独立审查→修复→复验”闭环成立；但这也说明 A 首轮交付仍漏了两个本可预防项。
- R3 对 test-only diff 属过分类；风险锁定未降级，后续同类 test-only change 应按 R2 处理。
- 阶段 1 两个 change 均为 SCOPED-PASS，但样本小；暂不推广到 6 个样本，也不写入 AGENTS/review-task。阶段 2（6 个样本）需人类另行批准。

### 阶段 1 指标（观察值，不是统计结论）

| 指标 | R2 | R3 |
|---|---|---|
| time-to-first-code | 1 turn | 1 turn |
| A-Preflight cost | ~1 turn | ~1 turn |
| B first-pass | 1/1 | 0/1（修复后 SCOPED-PASS） |
| B blockers | 0 | 2（B1/B2 均关闭） |
| `author_preventable` | 1 yes（N5） | 1 yes（B2）；1 uncertain（B1） |
| rework | 1 docs fix | 1 fix commit |
| escaped defects | n/a（未合入/Release） | n/a（未合入/Release） |

## 11. 阶段 2 进度（2026-12-06）

> 阶段 2 复盘：[STAGE2-RETRO.md](STAGE2-RETRO.md)（2026-12-06）。

| sample | change | 类型 | 结果 | 说明 |
|---|---|---|---|---|
| 1 | `PAY-S3S4-01` | R2 test-only | **PASS**（0 blocker） | SPEC-0015 S3/S4 settlement 负例；真实 MySQL PASS；B first-pass 1/1 |
| 2 | `AC27A-LATE-01` | R2 | **SCOPED-PASS**（0 blocker） | 迟到 SHIPPED/RECEIVED 重开+告警；B1（RECEIVED 回滚/DLQ）、N5（重复 received）、N6（测试清晰度）关闭；N1–N4 follow-up |
| 3 | `STORE-PAYSYNC-01` | R2 | **SCOPED-PASS**（0 blocker） | checkout→订单详情 PENDING 轮询；N1 卸载取消/N3 中性文案/N5 残留提示关闭；N2/N4 follow-up；E2E NOT RUN |
| 4 | `PAY-AC58-CHAIN-05` | R3 cross-service | **SCOPED-PASS**（0 blocker） | CHAIN-03 4 服务 harness 补 refunds COUNT/SUM/status、intent 聚合、dispute 终态；N1/N2 关闭、N3 证据行已同步；N4–N6 follow-up；AC-58 仍有引用 |
| 5 | `ALERT-CI-01` | R2 CI/test-only | **SCOPED-PASS**（0 blocker） | 冷读发现 promtool 重复/脚本 false-green/9-of-15/版本 skew/整套 Go CI；已修 4 项，6 条 firing 覆盖 follow-up；B 使用 v3.2.0 字段 |
| 6 | —（不开展） | R3 high-risk | — | 无真实 high-risk 工作项；不制造样本；AC-50-FIX-01 已实质关闭，不适合当新样本 |

### 阶段 2 最终决定（2026-12-07）

- **停在 5 个样本，不开展第 6 个 high-risk 样本**：没有真实、就绪的高风险工作项；不为凑数制造样本。
- **A-Preflight 不写入 AGENTS/review-task 的准入条款**；guide 保留为非规范方法，`review-task v3.2.0` 只保留 B 诊断字段。
- **AC-50-FIX-01 已收口**：2026-11-29 实质关闭，本次同步 §16.2/§16.3/§16.4 与 ADR 过时 guard 文字；AC-27 仍 `有引用`，其余三前置仍开。
- 重新评估条件：出现真实 R3 high-risk，且先有 ADR/契约；否则不推广。

### 阶段 2 发现

- `PAY-S3S4-01` 暴露既有 CI 缺陷：`go.yml` 的 `TEST_MYSQL_DSN` 用 `mall_outbox_test`，`scripts/test-dsn.sh` 只接受 `/mall_integration_test`，CI 的 `make test-integration` 实际无法启动。已由独立修复 `f12dfda` 改为 `mall_integration_test`，并用派生 payment DSN 复跑 C7/C8/S3/S4 全 PASS。
- `STORE-PAYSYNC-01` 暴露 A-Preflight 首轮未覆盖“卸载取消/超时文案/残留提示”；已修 N1/N3/N5，并在 `author-verification.md` 新增第 12 问（异步 UI 停止条件与中性文案）。
- 该缺陷不属于 A 的 preflight 漏检（既有基础设施问题），但说明“测试被 selector 选中”仍不足以保证 CI 能跑；后续 sample 需同时验证 `test-dsn.sh` 链路。
- AC-S3/S4 仍为 `有引用`；B 建议补 check ref 并更新 §7 S2/S4，不升级为已验证（只覆盖 dup/cancel，mismatch/取消失败窗口未覆盖）。
- `AC27A-LATE-01` 暴露 A-Preflight 首轮只测 SHIPPED、未测 RECEIVED 和重复投递；已新增 `author-verification.md` 第 11 问（事件/状态双向且幂等），并把 RECEIVED/duplicate 测试补进 change。
- `PAY-AC58-CHAIN-05` 暴露断言质量问题：`MAX`+latest-row 不能证明单行/总额，且未断言 intent 聚合；已改为 `COUNT=1 + SUM=1000` 并补 `payment_intents REFUNDED/1000`。同时确认 Payment 行状态是 `SUCCEEDED`、intent 才是 `REFUNDED`。
- `ALERT-CI-01` 的独立冷读（新上下文）发现了 A 首轮未发现的 6 项：promtool 重复执行、脚本无 promtool 仍 exit 0、9/15 firing 覆盖、CI v3.1.0 与部署 v2.54.1 不一致、alert-only 触发整套 Go CI、镜像可写挂载。已修 4 项并拆出独立 Alerts workflow；6 条未测规则明确列为 follow-up。
- `GOV-AUTHOR-QUALITY-02` 已把 B 的 `author_preventable`/`prevention_mechanism` 诊断字段接入 `review-task v3.2.0`（B PASS，0 blocker）；`ALERT-CI-01` 是首个实际使用该字段的样本。
- 阶段 2 收尾：AC-S3/S4 check ref/§7 与 AC-58 证据行已同步（状态均未升级）；完整 `make test-integration` 在真实 MySQL/NATS/无密码 Redis 上 PASS；promtool 已加入 Go CI；frontend Playwright 仍 NOT RUN。

### 下一候选（需真实工作项，不制造样本）

- R2：P3-13 AC-27A 迟到 shipment 告警/端到端；P2-7 frontend 支付状态同步。
- R3 code-only：待真实工作项；若没有则跳过（不制造样本）。
- R3 high-risk：`AC-50-FIX-01`（需 ADR addendum + 写路径修复）；P1-7 生产 cutover 当前未就绪。
- 说明：`PAY-AC58-CHAIN-05` 的 test-only diff 按 N6 仍属 R3 过分类，后续同类应按 R2。
