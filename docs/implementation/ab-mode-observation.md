# A-B 模式试点观测记录（非规范）

> 按 `docs/archive/2026-11-29-ab-mode-draft/PILOT.md` 记录；不进台账状态字段。
> 目的：验证"按 R0–R3 取最小够用模式"是否减少 over-process/phase bleed，同时不削弱独立审查。

## 记录

### PAY-AC58-CHAIN-01（R3 code-only）

| 指标 | 值 |
|---|---|
| R 层 | R3 code-only（跨服务 + 资金链路；无 Spec/ADR 变更） |
| mode 序列 | Implement → Review-fix（跳过 PO/Architect） |
| phase gate | G2 + G3（plan/tasks 与实现证据见 `PAY-AC58-CHAIN-01/`） |
| over-process | 无（未建 Spec/ADR/PO/Architect artifact） |
| phase bleed | 无（Implement 只写测试 harness；未改生产代码/迁移/契约） |
| 轮次 | 2/2（round 1 FAIL：3 blocker；round 2 SCOPED-PASS） |
| 返工 | 1 次（B1 证据事实 / B2 模型归因 / B3 并发与负例） |
| 覆盖 | AC-58：争议成立 → 售后退款准入 POST → receipt/shipment 不回滚（跨服务真实迁移 + 真实服务） |
| 上下文规模 | packet 指针：plan(1) + tasks(1) + 测试(1) + evidence(1)；未加载 Spec/ADR 全文 |
| B 独立性 | B 只拿 artifacts/evidence；未要求检查 mode/gate |
| gate 完整性 | G2 5/5；G3 7/7 |
| 备注 | 首次试点 change；B 独立（只拿 artifacts）；SCOPED-PASS 未覆盖：AfterSales 因果边、Payment 退款执行（AC-55 未验证）、首单并发、多组/跨实例 |


### OPEN-WORK-R0-01（R0）

| 指标 | 值 |
|---|---|
| R 层 | R0（非规范快照） |
| mode 序列 | Direct（无 Spec/ADR/plan/mode card） |
| phase gate | 无（R0） |
| over-process | 无 |
| phase bleed | 无 |
| 轮次 | 1/1 PASS |
| 返工 | 0 |
| 覆盖 | open-work 事实刷新（T5 收口、AC-58 SCOPED-PASS、试点、未推数） |
| 上下文规模 | 只读 open-work + 来源台账/§15 |
| B 独立性 | 只拿 diff；未跑测试（纯文档） |
| 备注 | 审查非阻断：`:24`/`:118` 的“8 个 commit”、`:86` 的“33 个未推送”为历史残留，下次快照校正 |


### SPEC0001-REFSYNC-01（R1）

| 指标 | 值 |
|---|---|
| R 层 | R1（引用/版本同步） |
| mode 序列 | Reference（无 plan/tasks/mode card） |
| phase gate | G1 |
| over-process | 无 |
| phase bleed | 无（只改债务登记行；未碰 AC/INV） |
| 轮次 | 1/1 PASS |
| 返工 | 0 |
| 覆盖 | SPEC-0001 §16.2 `SPEC-0002-REF-SYNC-01` 关闭（指向 SPEC-0002 v1.12） |
| 上下文规模 | 只读该行 + 0002 v1.12 记录 + 台账条目 |
| B 独立性 | 只拿 diff；未要求检查 mode |
| 备注 | 审查提出处置偏差：台账曾记“0001 文本不改”，本 change 改了文本；交人类合入确认 |


### BUILD-INTEGRATION-TEST-01（R2）

| 指标 | 值 |
|---|---|
| R 层 | R2（构建接线） |
| mode 序列 | Plan → Implement |
| phase gate | G2 + G3 |
| over-process | 无（未启用 PO/Architect，未建 Spec/ADR） |
| phase bleed | 无（只改 Makefile + docs） |
| 轮次 | 1/1 PASS |
| 返工 | 0 |
| 覆盖 | `internal/integration` 接入 `make test-integration`；新步骤 1/1 PASS |
| 上下文规模 | Makefile `test-integration` + `scripts/test-dsn.sh` + 既有测试 |
| B 独立性 | 只拿 artifacts；独立复跑 2 次 |


## 试点汇总（R0/R1/R2/R3 各一）

| 指标 | R0 `OPEN-WORK-R0-01` | R1 `SPEC0001-REFSYNC-01` | R2 `BUILD-INTEGRATION-TEST-01` | R3 `PAY-AC58-CHAIN-01` |
|---|---|---|---|---|
| mode | Direct | Reference | Plan → Implement | Implement → Review-fix |
| gate | 无 | G1 | G2+G3 | G2+G3 |
| 轮次 | 1/1 PASS | 1/1 PASS | 1/1 PASS | 2/2 SCOPED-PASS |
| 返工 | 0 | 0 | 0 | 1（round 1 FAIL 3 blocker） |
| over-process | 0 | 0 | 0 | 0 |
| phase bleed | 0 | 0 | 0 | 0 |
| 上下文规模 | 1 文件 | 1 行 + 依据 | Makefile + 3 docs | 1 test + 4 docs |
| B 独立性 | 只拿 diff | 只拿 diff | 只拿 artifacts | 只拿 artifacts |

- 结论（作者观察，非裁决）：按 R0–R3 取最小模式未出现 over-process/phase bleed；R2/R3 的返工都来自真实缺陷（不是流程），B 独立性未被削弱。
- gate 只是作者侧 exit checklist；B 未按 gate 判 PASS（四次审查均按 artifacts/evidence）。
- 局限：R0/R1 是文档/引用类；只有 R2/R3 含可执行证据（符合 PILOT "至少一个含代码/测试"）。

## 结论（2026-11-29 人类决定，`AB-MODE-CLOSE-01`）

- **选择 1：提升 AGENTS §2.5 + review-task v1.4。** 文本已于 `9aaaeba` 提升（人类批准 `GOV-AB-MODE-01`），本次不再改文本；本文件作为试点记录归档。
- 试点四层（R0/R1/R2/R3）各一个 change，均经独立审查；未出现 over-process/phase bleed；B 独立性未削弱。
- 保留的非规范内容：`docs/guides/{modes,mode-prompts}.md`（gate/card 参考），不作为证据/批准点。

## 待办
- 非阻断清理：`open-work.md` P3-11 随 R1 失效（下次 R0）；`Makefile:228` 示例 DSN 文字陈旧；R1 的处置偏差待人类确认。
- 试点结束由人类决定：提升 §2.5+review-task v1.4 / 保留 mode cards / 放弃。
