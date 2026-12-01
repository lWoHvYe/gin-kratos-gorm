# review — OPS-TOOL-01（R3，Spec 阶段；refund-ops 人工运维工具）

| 项 | 值 |
|---|---|
| change_id | `OPS-TOOL-01` |
| 级别 / 阶段 | 契约变更（ADR）/ **Spec** |
| 风险层 | **R3**（作者声明；审查者不降级；维持 R3） |
| base / head | `de56421` / `552bc3256ba17dd9fa15f0ceaa9ce1d0b33cb887`（`552bc32`） |
| Spec / ADR | `docs/adr/0015-refund-ops-tool.md`（Proposed，101 行） |
| 声称受影响 AC | SPEC-0002 AC-61/62/69/71/72；SPEC-0001 AC-27A（只声明“不改状态”） |
| 审查者 | `reviewer-ops-tool-adr`（独立；未参与写作；只读；只新增本报告与台账条目） |
| 裁决 | **FAIL（R3 1/2；10 blocker）** |
| 轮次 | R3 1/2（本轮为初次审查；作者修复后复审，最多 2 轮） |
| release_status | **NOT RELEASE** |
| AC 位移 | **无**：AC-61/62/69/71 仍 `有引用`；AC-72 仍只有后端段 `已验证`、整体不升级；AC-27A 仍 historical/AC-REF；本 ADR 为 Proposed，不写任何 AC 状态 |

> **阅读顺序**：§1–§3 是独立事实/模型/矛盾清单；§4 是一次列全的 blocker；§5 是 AC 判定；§6 是 §9 唯一去向；§7 是未决/人类裁决；§8 是结论。
>
> **范围声明（reviewer 确定）**：只审 `de56421..552bc32` 的 `docs/adr/0015-refund-ops-tool.md` 及其与宪法 v5.0.0、AGENTS v4.4.1、review-task v1.6.1、ADR-0007 Rev 2.3 §4.1/§5.6/§8/§9/§12.5.1、`docs/adr/0007-amd1-addendum-ops-manual.md`（ACCEPTED 1.0/errata 1.1）、`docs/ops.md` PAY-OPS-REPLAY-01、SPEC-0002 AC-61/62/69/71/72、SPEC-0001 AC-27A、`cmd/refund-commitment-release`、`migrations/order/**`、`migrations/aftersales/**`、`migrations/identity/**`、台账顶部的关系。
>
> **未覆盖范围**：`cmd/refund-ops` 实现（尚不存在）；真实 CLI/MySQL/NATS 演练；身份库运行态；BFF/用户入口（`REVIEW-REQUIRED-ENTRY-01`）；告警规则部署/值班（`REVIEW-REQUIRED-ALERTS-01`）；生产环境；AC 全量验收。**Spec 阶段不要求已提交 HEAD 的代码证据**；本报告不声称任何测试通过，也未运行 CLI/迁移。只读；未改 ADR/代码/迁移/Spec 正文；未提交 git。

## 1. 独立事实与模型

### 1.1 现有权威事实（独立于 ADR-0015 自述）

| # | 事实 | 位置/命令 | 对 ADR 的意义 |
|---|---|---|---|
| F1 | `cmd/refund-ops` 尚不存在；只有 `cmd/refund-commitment-release`（`package main`，115 行） | `ls cmd`；`cmd/refund-commitment-release/main.go:1-115` | Spec 阶段允许未实现；但“包装既有 CLI”没有可导入/可执行的接口契约（见 B5） |
| F2 | Order 迁移已有 `0019_legacy_payment_resolution.sql`，且已到 `0025_legacy_refund_allocations.sql` | `migrations/order/0019_legacy_payment_resolution.sql:1`；`migrations/order/0025_legacy_refund_allocations.sql` | ADR §2/§6.3 写“新增 `0019_refund_ops.sql`”与现有文件号冲突（B1） |
| F3 | `order_refund_admissions`、`refund_batches`、`refund_applications`、`order_refund_commitments`、`refund_commitment_releases` 均在 **Order DB** | `migrations/order/0016_settlement_admission.sql:7`；`0017_refund_batch_ledger.sql:14,35`；`0018_refund_commitment_composition.sql:81` | ADR §1 把“批次”放入 `AFTERSALES_DSN`、把 batch 当 AfterSales 表写，事实错误（B2/B4） |
| F4 | `after_sale_refund_tasks` 在 **AfterSales DB**，字段为 `after_sale_no, status, attempts, last_error, lease_owner, lease_until`，**无 `version`** | `migrations/aftersales/0010_settlement_protocol.sql:88-102` | 普通售后的 task 状态/`last_error` 归 AfterSales；ADR 让 CLI 第二 DSN 直写，所有权未定义（B2/B8） |
| F5 | `refund_batches.state` 的合法集合含 `MANUAL_HOLD`/`FAILED_PERMANENT`；但已批准 abandon 语义是 **batch 保持 `MANUAL_HOLD`**，只把 `refund_applications.state` 置 `FAILED_PERMANENT` | `0017_refund_batch_ledger.sql:44-47`；`docs/ops.md:1185-1197`；`docs/adr/0007-amd1-addendum-ops-manual.md:69` | ADR 写“批次 `MANUAL_HOLD→FAILED_PERMANENT`”改变了已批准状态机（B4） |
| F6 | `refund_commitment_releases` 已保存 D-24 全字段、`UNIQUE(authorization_id)`、`UNIQUE(refund_id)`、金额/双人 CHECK；`cmd/refund-commitment-release` 只做 `RESERVED→RELEASED` | `migrations/order/0018_refund_commitment_composition.sql:81-103`；`internal/services/order/refund_commitment_release.go:69-208` | ADR 新增 `refund_ops_authorizations` 后，release 的“授权权威载体”出现两套，未定义关系（B5/B6） |
| F7 | Identity 迁移只 seed `admin`、`user` 两个 role；代码只按 `r.code = 'admin'` 判管理员 | `migrations/identity/0001_init.sql:56-58`；`internal/services/identity/admin.go:126` | ADR §6.1 要求 `ops`/`admin`/`finance`，但 `ops`/`finance` 不存在，角色前置不可达（B6） |
| F8 | 已批准 runbook 明确 `authorization_id`、`op_id`、`expires_at ≤ 24h`、`ticket = RVW:<refund_id>`、`owner_approval_ref`（abandon）等 D-24 字段；ADR 新表缺 `op_id`/`revoked_at`/`reviewed_at` | `docs/ops.md:966-978,1208-1219`；`docs/adr/0015-refund-ops-tool.md:35` | D-24/AC-62 字段与撤销语义不完整（B6/B8） |
| F9 | 已批准 re-arm 顺序是“先审计 → 终态载体预检/加锁（任何 Order 写之前）→ Order CAS → AfterSales task 更新”；errata 1.1 明确否决“先 Order CAS、后 task 检查” | `docs/adr/0007-amd1-addendum-ops-manual.md:51,55-58`；`docs/ops.md:1066-1138` | ADR §6.2 的“先 Order CAS、再 task”直接回退到已否决的 B-1（B3） |
| F10 | 已批准 `REVIEW_REQUIRED` 的 canonical `last_error` 不得清空；runbook 失败/回滚段明确“do not clear `last_error`” | `docs/ops.md:1130-1138,1140-1142,1226-1229`；SPEC-0002 AC-72（`spec.md:490-507`） | ADR 多处“清 AfterSales task last_error”与 canonical 直接矛盾（B8） |
| F11 | AC-61 不只“每日对账”：还要求 30 分钟支付可见性、永久失败/准入冲突/预留释放失败的人工重放、`payment_no/refund_id/after_sale_no/batch_id` 入口，以及 Payment/intent/Order/非生效捕获/未完成退款/复核项对账 | SPEC-0002 AC-61（`spec.md:320-326`）；`docs/ops.md:985-1024` | ADR 只给 `recon`“只读报表 + 差异退出码”，且无 replay 子命令（B9） |
| F12 | AC-72 要求认领人/时间、24h 首次响应、7 天处置、升级财务/运营负责人、owner、对账；5 分钟告警规则/值班部署仍由 `REVIEW-REQUIRED-ALERTS-01`（DEFERRED）承担 | SPEC-0002 AC-72（`spec.md:490-507`）；台账 `docs/review-tracking.md:10-11` | ADR §4 说“告警规则已交付”，但未设计 SLA/认领升级，且部署仍 DEFERRED（B9） |
| F13 | AC-62 释放有两类合法触发：①打款前 `REJECTED/CANCELLED`；②`FAILED_PERMANENT`/人工放弃 + D-24 授权；①不要求先 abandon | SPEC-0002 AC-62（`spec.md:331-343`）；ADR addendum `§4.2`（`:75-81`） | ADR 只写“仅 D-24 合法触发”，没有矩阵，②的 abandon 前置也未写（B5） |
| F14 | 普通售后 release 在无 `refund_applications` 行时，现有实现不校验 AfterSales task（known limitation） | `internal/services/order/refund_commitment_release.go:254-276`；SPEC-0002 §15.1 AC-62 行 | ADR 声称 AC-62 覆盖，但没有承接/收窄该 known limitation（B5） |
| F15 | 当前 AC 状态：AC-61/62/69/71 `有引用`；AC-72 仅后端段 `已验证`；AC-27A historical/AC-REF | `specs/0002-.../spec.md:1101,1102,1109,1111,1112`；`specs/0001-.../spec.md:940` | 本 ADR 未批准，不能升级任何 AC；ADR 也未明确“不升级”（B10） |

### 1.2 变更切片模型（M1–M10）

| 模型 | 触发/位置 | 状态/所有者 | 迁移/写入 | 后置条件 | 权威/oracle | AC |
|---|---|---|---|---|---|---|
| **M1 CLI 表面** | ADR §1 `:21-30`；`queue/claim/rearm/abandon/release/recon` | ops；CLI 进程 | 无迁移；默认 dry-run，写需 `--apply` | 只读命令不改状态；写命令须授权 | ADR + runbook | 61/62/69/71/72 |
| **M2 授权/审计三表** | ADR §2 `:34-38`；`refund_ops_authorizations`/`refund_ops_actions`/`refund_review_claims` | Order DB（ADR 自述）；`actions` 只追加 | 新增 `0019_refund_ops.sql`（与现有 0019 冲突） | 授权可复用/可消费；action 可追溯；claim 可认领 | DDL + D-24 | 62/69/72 |
| **M3 re-arm** | ADR §1 `:26`；§3 `:42`；§6.2 `:77-78,83` | Order admission + AfterSales task（普通售后）/ Order batch（TCC） | 无新迁移；CAS `version` + task 镜像 | admission 回 `PENDING_REMOTE` 重评；task 保持 PENDING；batch 回 `ADMITTING` | AC-69/71 + errata 1.1 | 69/71 |
| **M4 abandon** | ADR §1 `:27`；§3 `:43`；§6.2 `:79,84` | 普通售后：AfterSales task；TCC：Order `refund_applications` + `refund_batches` | 无新迁移；状态写 | 停止自动重试；admission 保持 REVIEW；承诺 PERMIT 原值；0 Payment | AC-62/69/71 + addendum §4.1 | 62/69/71 |
| **M5 release** | ADR §1 `:28`；§3 `:44`；§6.2 `:85`；§7 `:98` | Order commitment + `refund_commitment_releases` | 无新迁移；包装既有 `cmd/refund-commitment-release` | 只 `RESERVED→RELEASED`；不恢复 permit/不关组/不标退款 | AC-62/D-24 + `refund_commitment_release.go` | 62 |
| **M6 身份/权限** | ADR §3 `:45`；§6.1 `:68-70` | `IDENTITY_DSN` 只读；ops/admin/finance | 无迁移；角色核验 | operator/authorizer/reviewer 分离，失败 fail-closed | D-24 + identity schema | 62/69/72 |
| **M7 并发/崩溃** | ADR §6.2 `:74-85`；W1–W5 | CLI/Order/AfterSales 三者 | 无迁移；CAS/唯一键 | 每个窗口有唯一恢复所有者；不允许双执行者 | 宪法附录 B；review-task §3 | 全部 |
| **M8 迁移/回滚/上线** | ADR §5 `:53-57`；§6.3 `:87-91` | Order DB；ops | `0019_refund_ops.sql`；AfterSales 不改 schema | 只加表；停 CLI 回滚；演练 | migration 目录 + disposable DB | 61/62/69/71 |
| **M9 可观测/对账** | ADR §4 `:48-51`；§1 `:24,29` | ops；queue/recon | 无迁移 | AC-61 每日对账；AC-72 owner/claim/SLA | AC-61/72 | 61/72 |
| **M10 取代/非目标** | ADR §0 `:13-17`；`Supersedes :10`；§6 `:59-64` | 人类/作者 | 无迁移；修改已批准 runbook/addendum | 精确取代/保留；不升级 AC；不改 AC-27A | 宪法 3；AGENTS 2.1 | 全部 |

### 1.3 风险层

**维持 R3**。本变更触及资金（退款承诺/释放）、权限（D-24/双人）、状态机（re-arm/abandon）、跨服务（Order/AfterSales/Fulfillment S6）、迁移（新表/`0019`）与 AC 语义（61/62/69/71/72）；按 review-task §3 的高危下限，不能降为 R2。作者已声明 R3，审查者不升级也不降级。

### 1.4 guideword 检查（“只/仅/必须/不得/所有/从不”）

| 词/承诺 | 出现 | 审查结果 |
|---|---|---|
| “所有写命令必须 `--apply`” | ADR `:30,46,82` | 方向正确；但未定义 `--apply` 与授权消费/审计写入的原子顺序（B6/B7） |
| “仅 REVIEW_REQUIRED/PENDING_REMOTE” | ADR `:26,42` | 前置不完整：漏 `refund_applications` 目标 PENDING、batch 全部非终态、task lease 空闲/过期、S6 精确匹配（B3） |
| “只 RESERVED→RELEASED” | ADR `:28,44` | 方向正确；未写 D-24 两类触发与 ordinary known limitation（B5） |
| “abandon 后禁止 re-arm” | ADR `:26,42` | 与 AC-69/71 一致；但未写“续办只能 Step 2 释放 + 新 `refund_id`”（B4） |
| “不自动 re-arm/release/close” | ADR `:17,46` | 方向正确；`recon` 是否定时由谁运行未定（N1） |
| “仍由 AfterSales 拥有其表” | ADR `:38` | 与“CLI 第二 DSN 直写 task”冲突；所有权/校验未定义（B2） |
| “version 清零” | ADR `:26` | 与 AC-69“version 单调递增”、ADR 自身 `:83` “version+1”矛盾（B3） |
| “清 AfterSales task `last_error`” | ADR `:78,83` | 与 AC-72 canonical、runbook `:1133,1140,1226` 直接矛盾（B8） |
| “批次 `MANUAL_HOLD→FAILED_PERMANENT`” | ADR `:27,43` | 与 AC-71/runbook“batch 保持 MANUAL_HOLD”矛盾（B4） |
| “告警规则已交付” | ADR `:51,97` | 规则文件已交付（OPS-ALERTS-01 SCOPED-PASS），但部署/值班仍 DEFERRED；AC-72 不能据此整体覆盖（B9） |

## 2. 矛盾清单

| # | 位置 | 冲突/缺口 | 影响 |
|---|---|---|---|
| C1 | ADR §2 `:34`、§6.3 `:89` | 新增 `0019_refund_ops.sql`；现有 `migrations/order/0019_legacy_payment_resolution.sql` 已占用 0019，最新为 0025 | 迁移不可达/覆盖既有迁移（B1） |
| C2 | ADR §1 `:22`、§2 `:38`、§6.2 W4 `:79`、§6.3 `:89` | 把 `refund_batches` 当 AfterSales 表；实际在 Order DB（`0017:14`）；“task 与 batch 两库分别提交”的 abandon 路径不存在 | 跨库模型错误；W4 不可达（B2/B4/B7） |
| C3 | ADR §1 `:26` vs `:83`；AC-69 `:465` | “CAS version 清零” vs “version+1” vs “version 单调递增” | re-arm 的 CAS/幂等语义自相矛盾（B3） |
| C4 | ADR §6.2 `:83` vs addendum `:51,55-58` / ops `:1066-1138` | 先 Order CAS、再 task；已批准要求先 carrier/task 预检/加锁，任何 Order 写之前 | 回退 errata 1.1 的 B-1：terminal task 仍可改写 admission（B3） |
| C5 | ADR §1 `:27`、§3 `:43`、§6.3 `:89` vs AC-71/ops `:1193` | “批次 MANUAL_HOLD→FAILED_PERMANENT” vs “batch 保持 MANUAL_HOLD，只 app→FAILED_PERMANENT” | 改变 TCC 状态机；破坏 `MANUAL_HOLD` 门禁/AC-71（B4） |
| C6 | ADR `:50`（“沿用 canonical last_error”） vs `:78,83`（“清 AfterSales task last_error”） | 同一 ADR 内部矛盾；AC-72 `:494,506` 禁止清空 | 丢失复核审计/破坏 canonical（B8） |
| C7 | ADR `:22`（AFTERSALES_DSN 管 task/批次） vs ADR `:38`（AfterSales 拥有其表） vs AC-69 `:454-457`（AfterSales 拥有 task；Order 不得跨库写） | 第三个直写者（CLI）未定义；Order/CLI 边界未决 | 可能违反唯一写入服务原则（B2） |
| C8 | ADR `:35` 字段 vs ops `:966-978,1208-1219` | 新表缺 `op_id`、`revoked_at`、`reviewed_at`；`expires_at ≤24h`、`ticket = RVW:<refund_id>`、`owner_approval_ref` 仅为 runbook 文本 | D-24/AC-62 字段/撤销/一单一执行者不完整（B6/B8） |
| C9 | ADR `:45` vs ops `:969-972` / `refund_commitment_release.go:237-249` | “operator ≠ authorizer ≠ reviewer（≥1000 元）”表述未区分：<1000 是否允许无 reviewer；reviewer 与 operator 是否必须不同；≥100000 的精确阈值/复核时间 | 权限矩阵有歧义（B6） |
| C10 | ADR `:68-69` vs `migrations/identity/0001_init.sql:56-58` | 要求 `ops`/`admin`/`finance`；实际只有 `admin`/`user` | 角色校验前置不可达（B6） |
| C11 | ADR `:74-80` vs 宪法附录 B `:75` | W1–W5 与“5 个崩溃窗口（本地提交后、RPC 成功后、重复/乱序、取消/确认竞态、外部重放缺失）”不一一对应；W4 错误；无 release 审计窗口 | 崩溃/并发模型不完整（B7） |
| C12 | ADR `:97` vs SPEC-0002 AC-61 `:320-326` / ops `:985-1024` | AC-61 有 30 分钟、DLQ/replay、payment/intent/order projection 对账；ADR 只给 `recon` 只读报表；`queue` 无 replay 子命令 | AC-61 覆盖声明过宽（B9） |
| C13 | ADR `:51` vs `docs/review-tracking.md:10-11` | “告警规则已由 OPS-ALERTS-01 交付”未区分“仓库规则”与“部署/值班”；ALERTS-01 部署仍 DEFERRED | AC-72/AC-61 覆盖声明过宽（B9） |
| C14 | ADR §7 `:95-101` vs `specs/0002` §15.1 `:1101-1112` | ADR 声称覆盖 AC-61/62/69/71/72，但没有逐 clause 验收点、未覆盖清单、owner/expiry，也没有“AC 状态不升级”的明文 | AC 映射/证据计划不足（B9/B10） |
| C15 | ADR `:10` vs `docs/ops.md:948-952,1233-1238`；addendum `:13,92` | ADR 只说“supersedes”但未列精确条款；runbook 正文仍写“no ops tool/no authorization table/forbidden cmd/ops”；approve 后文本自相矛盾 | 已批准文本取代不完整（B10） |
| C16 | ADR `:17` 非目标“不改变 AC-27A 状态” | 只写了 AC-27A；未写 AC-61/62/69/71/72 状态不升级；§7 的 mapping 易被读成“已覆盖/可升级” | 意图/状态边界不完整（B10） |

## 3. 可达性检查

| 对象 | 结论 | 依据 |
|---|---|---|
| `cmd/refund-ops` | **未实现**；Spec 阶段允许，但“包装 `cmd/refund-commitment-release`”没有可导入的库接口；`package main` 不能被 import | `cmd/refund-commitment-release/main.go:1,23`；`ls cmd` |
| `0019_refund_ops.sql` | **不可达**：0019 已被 `0019_legacy_payment_resolution.sql` 占用；最新 0025 | `migrations/order/0019_legacy_payment_resolution.sql:1`；`migrations/order/0025_legacy_refund_allocations.sql` |
| `IDENTITY_DSN` 的 `ops`/`finance` | **不可达**：只 seed `admin`/`user`；无角色授予/迁移 | `migrations/identity/0001_init.sql:56-58`；`internal/services/identity/admin.go:126` |
| TCC 批次在 `AFTERSALES_DSN` | **不可达/错误**：`refund_batches` 在 Order DB | `migrations/order/0017_refund_batch_ledger.sql:14` |
| “abandon 两库分别提交” | **不存在该路径**：普通售后只写 AfterSales task；TCC 只写 Order app/batch；同一 abandon 不会同时产生 task+batch | `docs/ops.md:1164-1197`；`docs/adr/0007-amd1-addendum-ops-manual.md:68-70` |
| AC-61 的 `replay` 入口 | **无子命令**：只有 `queue/claim/rearm/abandon/release/recon`；DLQ replay D1/D2 未被 CLI 覆盖 | ADR `:23-29`；`docs/ops.md:985-1024` |
| AC-72 的 24h/7d/升级/owner | **无设计**：只有 `refund_review_claims(owner,ticket,claimed_at,version)`；无 SLA 截止/升级表/负责人 | ADR `:37`；AC-72 `:496-505` |
| release 的 D-24 触发矩阵 | **未表达**：只有“包装既有 CLI”；① `REJECTED/CANCELLED` 与② `FAILED_PERMANENT` 的差异、ordinary 无 app 的校验限制未写 | ADR `:28,44,98`；`refund_commitment_release.go:254-293` |
| CLI 直写 AfterSales task | **未授权/未定义**：AC-69 说 AfterSales 拥有 task/last_error、Order 不跨库；CLI 是第三写入者 | AC-69 `:454-457`；ADR `:22,38` |
| 新表的 DDL/约束 | **未给出**：只有字段清单；无 PK/UNIQUE/CHECK/只追加授权/DB 权限 | ADR `:34-38` |

## 4. 阻断项（一次列全）

### B1（blocker，迁移不可达）— `0019_refund_ops.sql` 与既有迁移编号冲突

- **位置**：ADR §2 `:34`、§6.3 `:89`。
- **事实**：`migrations/order/0019_legacy_payment_resolution.sql` 已存在（`0019` 已被 `legacy_payment_resolution` 使用）；Order 迁移已到 `0025_legacy_refund_allocations.sql`。ADR 仍写“新增 Order migration `0019_refund_ops.sql`”，该文件要么覆盖既有迁移，要么根本无法按序应用。另 ADR 只写“只加表/索引”，未给 PK/UNIQUE/CHECK/索引/回滚 DDL，迁移内容不足以评审。
- **影响**：R3 迁移变更的不可达错误；若按字面执行会破坏 `legacy_payment_resolution` 的迁移历史。违反宪法 7（数据完整性/迁移）与附录 B（迁移决策必须可核对）。
- **关闭判据**：ADR/后续 plan 使用**下一个未占用**的 Order 迁移号（由 `migrations/order` 当前最大号决定），给出完整 DDL（含 PK/UNIQUE/CHECK/索引）与迁移顺序；明确无重号、无覆盖、无对既有 0016–0025 的修改；回滚/保留审计策略可执行；用一个 `ls migrations/order` + 迁移 runner 的检查证明无冲突。修复前 oracle：现有 `0019_legacy_payment_resolution.sql` 已占用 0019，任何声称“新增 0019_refund_ops.sql”的文本都与文件系统冲突。

### B2（blocker，跨服务所有权/DB 边界）— CLI 直写 AfterSales DB，且把 Order 的 batch 错放到 AfterSales

- **位置**：ADR §1 `:22`（`AFTERSALES_DSN` 管 `task/批次镜像`）、§2 `:38`（“AfterSales 写通过 CLI 的第二 DSN，仍由 AfterSales 拥有其表”）、§6.2 W4 `:79`、§6.3 `:89`（“AfterSales 不改 schema（写既有 task/batch 状态）”）。
- **事实**：
  - `after_sale_refund_tasks` 在 AfterSales DB（`migrations/aftersales/0010_settlement_protocol.sql:88`）；`refund_batches` 和 `refund_applications` 在 **Order DB**（`migrations/order/0017_refund_batch_ledger.sql:14,35`）。ADR 把 batch 归到 AfterSales，W4 的“task 与 batch 两库分别提交”对应的 abandon 路径在已批准模型中不存在（ordinary 只有 task；TCC 只有 Order app/batch）。
  - SPEC-0002 AC-69 `:454-457` 明确：“普通售后/legacy 的 task 镜像由 **AfterSales** 写，**Order 不得跨库写**”；AfterSales 只拥有 task 状态与 `last_error`，不写 admission/commitment。ADR 现在让一个 CLI（第二 DSN）直接写 AfterSales task，但没有定义这个第三写入者的授权、服务端校验、DB 权限、审计归属，也没有说明是否违反“唯一写入服务/AfterSales 拥有 task”的边界。
  - 对 TCC，CLI 直写 Order 的 `refund_applications`/`refund_batches` 也绕过了 Order 服务对 batch 状态机的写路径；ADR 只把“授权/审计”放在 Order DB，未定义服务端校验。
- **影响**：跨服务所有权/写路径不明确（资金/状态机/审计）。如果 CLI 被当作“运维直写”例外，需要人类明确批准并定义与 AfterSales/Order 服务的责任；如果按现有 AC-69，CLI 直写 AfterSales 与“AfterSales 拥有 task”冲突。违反宪法 7（跨服务/数据完整性）、附录 C1/C2、AGENTS §2.1 的“状态所有权唯一写入服务”。
- **关闭判据**：ADR 增加**表级 writer 矩阵**（`order_refund_admissions`/`refund_batches`/`refund_applications`/`order_refund_commitments`/`refund_commitment_releases`/`after_sale_refund_tasks`/`after_sale_logs` 各自的唯一写者、事务边界、校验点），并对“CLI 直写 AfterSales”给出明确决策（人类批准的直接写例外，或改为 AfterSales RPC/服务端命令）；无论选哪条，都必须保留 AC-69 的 AfterSales 所有权/镜像语义，且不得让 Order/CLI 双写同一事实；AfterSales 侧写入须有对应审计（至少 `after_sale_logs` 或等价载体）；删除“task/批次镜像”与“AfterSales 写 batch”的错误表述。修复前 oracle：`refund_batches` 的 DDL 位于 `migrations/order/`，与 ADR 的 AfterSales 归属矛盾。

### B3（blocker，re-arm 状态机/顺序/CAS）— 先 Order CAS、version 清零、漏终态与 batch CAS，回退已否决的 B-1

- **位置**：ADR §1 `:26`、§3 `:42`、§6.2 `:77-78,83`。
- **事实**：
  1. `:26` 写“CAS `version` 清零回 `PENDING_REMOTE`”。这与 AC-69 `:465` 的“`version` 单调递增”、ADR 自身 `:83` 的“version+1”、runbook `docs/ops.md:1100-1106` 的 `version = version + 1` 三处矛盾。若字面清零，会破坏 CAS/审计；若只是“清复核标记”，文本没有说清。
  2. 前置条件只有 `result=REVIEW_REQUIRED,state=PENDING_REMOTE` 且“task/批次不是 FAILED_PERMANENT”。已批准 re-arm 还要求：普通售后 task `PENDING/PROCESSING` 且 lease 空闲/过期；TCC 目标 `refund_applications.state=PENDING`；**同一 batch 任一 app 的 `FAILED_PERMANENT/REJECTED/CANCELLED` 都禁止**；`refund_batches.state=MANUAL_HOLD`；S6 证据精确匹配 `order_no+group_no`。ADR 全部缺失或只写“非 FAILED_PERMANENT”。
  3. `:83` 的顺序是“先 Order CAS ... 再清 AfterSales task”。已批准 errata 1.1（`docs/adr/0007-amd1-addendum-ops-manual.md:51,55-58`）和 `docs/ops.md:1066-1138` 明确要求**终态载体预检/加锁在任何 Order 写之前**；先 Order CAS 正是被否决的 B-1：ordinary 无 `refund_applications` 行时会把 admission 改写为 `PENDING_REMOTE`，即使 task 已 `FAILED_PERMANENT`。
  4. 缺少 TCC 的 `refund_batches.state: MANUAL_HOLD→ADMITTING` CAS（`docs/ops.md:1109-1118`）与“0 rows 即停止”。
  5. W3 `:78` 说 CAS 成功后重跑“检测到已非 REVIEW → 只补 task 清理”；但正常 re-arm 前置只接受 `REVIEW_REQUIRED`，重跑会被拒绝；W3 没有定义恢复子命令/模式、恢复所有者、以及“task 仍 PENDING/REVIEW”的准确状态（task 没有 REVIEW 状态）。同时“清理”与 canonical `last_error` 保留冲突（见 B8）。
- **影响**：资金/状态机的核心人工入口；可能留下“admission 已清、task 仍 REVIEW/terminal”或反向的不一致；回退已批准的 errata 1.1。违反宪法 7、9、12、附录 B/C1，AC-69/71。
- **关闭判据**：ADR 给出**逐路径**（普通售后 / TCC）的 re-arm 状态表，明确：所有前置（task status/lease、目标 app PENDING、batch 全部 app 非终态、batch MANUAL_HOLD、S6 精确证据、授权/有效期）；写入顺序（audit → carrier/task precheck/lock → Order admission CAS（`result=PENDING_REMOTE,state=PENDING_REMOTE,version=version+1`）→ TCC batch CAS（`MANUAL_HOLD→ADMITTING,version+1`）→ AfterSales task 更新（status=PENDING, attempts=0, lease cleared，保留 canonical last_error））；每步 rows affected 必须为 1；CAS 后崩溃的恢复子命令/所有者；abandon 后禁止；W3 的恢复不以“清理 last_error”为动作。版本语义必须与 AC-69 的“单调递增”一致；若作者认为需要清零，必须回 Spec/ADR 升版并经人类批准，不能在本 ADR 内改。修复前 oracle：`docs/ops.md:1100-1106` 的 `version = version + 1` 与 ADR `:26` 的“清零”直接冲突；`docs/ops.md:1066` 的“carrier precheck/lock before any Order write”与 ADR `:83` 的“Order CAS first”直接冲突。

### B4（blocker，abandon 状态机）— 把 batch 置 FAILED_PERMANENT，漏 app/task 前置、授权与审计

- **位置**：ADR §1 `:27`、§3 `:43`、§6.2 W4 `:79`、§6.3 `:89`。
- **事实**：
  - 已批准 abandon 的普通售后路径：AfterSales `after_sale_refund_tasks` 必须 `PENDING/PROCESSING` 且 lease 空闲/过期，写 `status=FAILED_PERMANENT`、清 lease、**保留 `last_error`**、写 `after_sale_logs('OPS_NOWB_ABANDON')`（`docs/ops.md:1164-1180`；addendum `:68`）。
  - TCC 路径：Order `refund_applications SET state='FAILED_PERMANENT', version=version+1 WHERE refund_id=? AND state='PENDING' AND version=?`，RowsAffected=1；**`refund_batches` 保持 `MANUAL_HOLD`**，`last_error` 保留；admission 保持 `REVIEW_REQUIRED/PENDING_REMOTE`；commitment `RESERVED`；permit 原值；组不关闭；0 Payment（`docs/ops.md:1185-1197`；AC-71 `:481-488`）。
  - ADR 却说“task/批次 `MANUAL_HOLD→FAILED_PERMANENT`”。这会把 batch 从 `MANUAL_HOLD` 改成 `FAILED_PERMANENT`，改变已批准状态机与 `TCC_BATCH_REQUIRES_MANUAL_HANDLING` 门禁；且未区分 ordinary task 与 TCC application，漏 task lease、app version CAS、`after_sale_logs`、batch `last_error`。
  - AC-62 要求 abandon 必须取得 D-24 的书面授权（`owner_approval_ref`）；ADR §3 `:43` 完全没写授权/`owner_approval_ref`，§1 `:27` 也没写。新表有字段但无规则。
- **影响**：改变 TCC 状态机/门禁；可能使批次不再被识别为 `MANUAL_HOLD`，或让 abandon 无授权执行；违反 AC-62/71、附录 C2、资金/状态机不变量。
- **关闭判据**：ADR 给出 abandon 的逐路径状态表：ordinary task（前置 status/lease、写 FAILED_PERMANENT+清 lease+保留 `last_error`+`after_sale_logs`、admission 不变）；TCC app（version CAS、RowsAffected=1、batch 保持 MANUAL_HOLD、`last_error` 保留、admission 不变）；两条路径均要求 `owner_approval_ref` + D-24 授权 + 有效期 + 操作人；明确 0 Payment/不释放/不恢复 permit/不关组；删除“batch MANUAL_HOLD→FAILED_PERMANENT”；明确 abandon 后只能 Step 2 释放 + 新 `refund_id` 续办。修复前 oracle：`docs/ops.md:1193` 的“The batch stays MANUAL_HOLD”与 ADR `:27/:89` 的“批次 FAILED_PERMANENT”直接冲突。

### B5（blocker，release/D-24 矩阵）— 没写两类触发、双表授权权威、ordinary known limitation 与包装接口

- **位置**：ADR §1 `:28`、§3 `:44`、§6.2 `:85`、§7 `:98`。
- **事实**：
  - AC-62 `:331-343` 与 addendum `:75-81` 有两类合法触发：①打款前 `REJECTED/CANCELLED`（申请终止；不要求先 abandon）；②`FAILED_PERMANENT`/人工放弃 + D-24 授权（②要求 Step 1 之后）。ADR 只写“仅 D-24 合法触发/保留矩阵”，没有把两类触发、reason code、application 状态写成可验收矩阵。
  - ADR 新增 `refund_ops_authorizations`，但 Order 已有 `refund_commitment_releases`（`migrations/order/0018_refund_commitment_composition.sql:81-103`），后者已有 `UNIQUE(authorization_id)`、D-24 全字段与 CHECK。ADR 没有定义：release 以哪张表为授权权威、是否两表同写/同事务、新表 `used_at` 与既有 release 的唯一键如何对应、重复 release 以哪张表判幂等。若两表可分离，可能出现“授权已用但 release 未写”或反之。
  - ordinary（无 `refund_applications` 行）的 release 触发在现有实现中不校验 AfterSales task（`refund_commitment_release.go:254-276` 的 known limitation，SPEC-0002 §15.1 AC-62 行 N-2）。ADR 声称 AC-62 覆盖，却没有承接/收窄该限制，可能让人误以为工具已解决 ordinary Step 1 的跨服务校验。
  - `cmd/refund-commitment-release` 是 `package main`；ADR 说“包装”，但没有定义是 exec 子进程还是重写；exec 路径下，新 CLI 的授权表校验能否约束被包装命令、环境变量/DSN/退出码如何传递均未定。
- **影响**：AC-62 资金释放的合法触发/授权/幂等/审计可能出现两套真相；ordinary 路径可能绕过 Step 1 校验；违反 AC-62/D-24、附录 C1/C2。
- **关闭判据**：ADR 写出 release 的触发×状态×reason 矩阵（①/②），明确每类的前置 application/task 状态、禁止项、0 变更条件；明确唯一授权权威（新表与 `refund_commitment_releases` 的关系、同事务/幂等键/`used_at`），不得出现双真相；明确 ordinary 无 app 的跨服务校验限制及其 owner/expiry/人类接受；明确“包装”的接口契约（exec/库调用、DSN、身份、退出码、错误映射），并说明新 CLI 的授权校验如何约束该路径。修复前 oracle：`refund_commitment_release.go:254-293` 已实现两类触发与 ordinary 的 no-row 放行，ADR `:28/:44` 未表达该矩阵。

### B6（blocker，身份/权限）— `ops`/`finance` 角色不存在、无撤销/原子消费、双人矩阵不精确

- **位置**：ADR §3 `:45`、§6.1 `:68-70`、§2 `:35`。
- **事实**：
  - ADR 要求核验 `user_roles` 的 `ops`/`admin`/`finance`；实际 Identity 迁移只 seed `admin`/`user`（`migrations/identity/0001_init.sql:56-58`），没有 `ops`/`finance` 的定义、授予方式或迁移。角色前置不可达。
  - 没有要求 `users.status='ACTIVE'`；被禁用的命名账号仍可能通过角色查询。
  - AC-62 `:337-338` 要求“授权过期/**被撤销**”都拒绝；新表有 `expires_at` 但**没有 `revoked_at`/撤销状态/撤销路径**。
  - runbook `:975` 要求 `expires_at ≤ 24h`；ADR 只写“有效期”，没有 24h 上限。
  - D-24 要求“仅授权角色可授权；金额 ≥1000 元必须双人复核”；ADR `:45` 写“operator ≠ authorizer ≠ reviewer（≥1000 元必须第二复核）”，但没有精确说明：<1000 时 reviewer 是否可选、reviewer 是否必须与 operator 不同、≥100000 cent 的精确阈值、reviewed_at 是否必填、authorizer 必须是什么角色。runbook `:969-972` 与 `refund_commitment_release.go:237-249` 的口径不完全相同。
  - `refund_ops_authorizations.used_at` 的消费在 W1 `:76` 只说“为空则复用，已用则拒绝”，没有原子条件更新；两个执行者可同时读到空 `used_at` 并各自写业务状态。缺少 `op_id`（runbook `:978` 要求）与一单一执行者。
- **影响**：权限/双人/撤销/过期是资金操作的核心控制；角色不可达、无撤销、无原子消费会直接破坏 AC-62/D-24 与 fail-closed。违反宪法 7/9/12、附录 C2。
- **关闭判据**：ADR/后续 plan 给出角色矩阵：每个动作（rearm/abandon/release）允许哪些 identity role，operator/authorizer/reviewer 的最低角色与互异关系，<1000/≥100000 的精确 reviewer 要求与 reviewed_at；`users.status=ACTIVE` 校验；`revoked_at`（或等价撤销状态）及撤销后拒绝；`expires_at ≤ 24h`；授权消费必须用 `used_at IS NULL` 的原子 CAS（或唯一约束）且失败返回零变更；`op_id` 唯一、一单一执行者；Identity DB 不可用时写命令 fail-closed（dry-run 可读）且不得降级。修复前 oracle：`migrations/identity/0001_init.sql` 无 `ops`/`finance`，`refund_commitment_release.go:237-249` 只对 reviewer 做 `ReviewedBy != AuthorizedBy` 检查，而 ADR `:45` 要求三方互异且未写阈值。

### B7（blocker，并发/崩溃窗口）— W1–W5 与附录 B 五窗口不对应；W4 路径不存在；无双执行者/原子消费

- **位置**：ADR §6.2 `:74-85`（W1–W5）。
- **事实**：
  - 宪法附录 B `:75` 要求 5 个崩溃窗口：本地提交后、RPC 成功后、重复/乱序、取消/确认竞态、外部重放缺失。ADR 的 W1–W5 是“授权写入后、CAS 前、re-arm CAS 后、abandon task/batch、并发提交”，与要求不一一对应；缺少：
    - 外部 replay 缺失（`docs/ops.md:985-1024` 的 D1/D2；本 CLI 没有 replay 子命令）；
    - 取消/确认竞态（S6 `CANCELLED` vs 实时 `SHIPPED`，runbook `:1049-1152` 的 D5/D6；ADR 没有该窗口）；
    - “RPC 成功后本地未记录/补偿”（若走 AfterSales RPC 则必须；若直写 DB 则要写清为何不需要）；
    - release 已提交、审计/action 缺失（addendum `:128` 的第 6 窗口）。
  - W4 `:79` 的“abandon task 与 batch 之间，两库分别提交”在已批准模型中不存在：ordinary 只有 task，TCC 只有 Order app/batch；不会有一个 abandon 同时写 task 和 batch。若作者真按文本执行，会跨库写不属于同一路径的表。
  - W1 `:76` 的 `used_at` 非原子；W2 没有业务写但未定义“重跑 dry-run 如何识别同一失败”；W3 的恢复子命令不存在（见 B3）；W5 只说 CAS/唯一键，没有跨两库的 `op_id`/执行租约；双执行者可能一人写 admission、一人写 task。
- **影响**：崩溃/并发是资金/跨服务变更的 R3 必备证据；缺少窗口会让“部分提交”无主，可能产生不一致或重复退款/释放。违反宪法 9/12、附录 B/C1。
- **关闭判据**：ADR 给出完整窗口表（至少覆盖宪法附录 B 的五类，并补 release 审计窗口），每行有：窗口/持久意图/唯一恢复所有者/机制/恢复命令/失败可观察信号；明确 `op_id` 唯一与“一单一执行者”；授权消费原子 CAS；跨 Order/AfterSales 的部分提交恢复只补缺失步骤且不重复 CAS；W4 改为真实存在的路径（ordinary 或 TCC 分开）；对取消/确认竞态给出 S6 变更后的处理（不再 PRE/只走 POST 或回 REVIEW）；对外部 replay 缺失给出停止/转 abandon/不猜的策略。修复前 oracle：`docs/ops.md:985-1024` 的 D1/D2 与 `:1049-1152` 的 D5/D6 是现成反例，ADR 的 W1–W5 未覆盖。

### B8（blocker，canonical/审计/防篡改）— 清 `last_error` 矛盾；三表无追加/删除保护；缺 `op_id`/撤销/唯一 action

- **位置**：ADR §4 `:50`、§6.2 `:78,83`、§2 `:35-37`。
- **事实**：
  - `:50` 说“沿用 AC-72 canonical `last_error`”，但 `:78` W3 说“只补 task 清理”、`:83` 说“再清 AfterSales task `last_error`”。AC-72 `:494,506` 要求 canonical 格式且“不得清空/重置 `last_error`”；AC-69 `:465` 把“清空 `last_error`”列为禁止的复核处置；runbook `:1133,1140,1226-1229` 要求保留 canonical。
  - `refund_ops_actions` 声称“只追加，不更新/删除”，但 ADR 没有 DB 权限/触发器/唯一约束来保证；`refund_ops_authorizations` 需要更新 `used_at`/`version`，`refund_review_claims` 需要更新 claim，均无变更历史；没有 `revoked_at` 的撤销轨迹。
  - 三表没有 `op_id`（runbook `:978`），`refund_ops_actions` 没有 `(authorization_id, action, step)` 等唯一键；重试可能重复 action，审计无法幂等。
  - `ticket` 在 `refund_ops_authorizations`/`refund_review_claims` 中只是字段，没有“必须等于 `RVW:<refund_id>`”的校验；`owner_approval_ref` 的必填条件未写；`refund_ops_actions` 的 `detail` 是自由文本，缺少 D-24/AC-72 的 `amount_cent`/`evidence_ref`/`after_sale_no/group_no/batch_id`（虽可由 authorization 关联，但无外键/唯一关系）。
- **影响**：复核负债的 canonical 审计会被清空；授权/审计表可被更新/删除而无可追溯；action 重试可重复；D-24/AC-72 的“可追溯复核审计”不成立。违反宪法 7/15、AC-72、附录 C1。
- **关闭判据**：明确 re-arm/abandon/release 均**保留** canonical `last_error`（不得清空/重置），并给出写入/解析的唯一格式；三表定义不可变/追加边界（`actions` 只 INSERT，authorizations/claims 只允许受控状态列更新且有历史或审计）；DB 账号无 DELETE/无任意 UPDATE，或等价 DB 约束/触发器；`op_id` 唯一、一单一执行者；action 具唯一幂等键；`ticket=RVW:<refund_id>` 与 `owner_approval_ref` 的必填/格式规则；审计 join 能还原 D-24/AC-72 所需的金额/证据/前后状态。修复前 oracle：ADR `:50` 与 `:83` 的“保留”与“清空”同文冲突；`docs/ops.md:1226-1229` 明确“do not clear last_error”。

### B9（blocker，AC 映射/证据计划）— AC-61/62/69/71/72 的覆盖声明过宽；无 clause→检查→证据/owner/expiry

- **位置**：ADR §7 `:95-101`；§4 `:48-51`；§1 `:24,29`。
- **事实**：
  - AC-61 `:320-326` 不仅“每日对账”，还包括 30 分钟支付可见性、永久失败/准入冲突/预留释放失败的人工重放、`payment_no/refund_id/after_sale_no/batch_id` 入口、Payment/intent/Order/非生效捕获/未完成退款/复核项对账。ADR 的 `queue` 只列 REVIEW 准入、MANUAL_HOLD 批次、FAILED_PERMANENT/PENDING task；`recon` 只是“只读报表 + 差异退出码 + 可重放记录”；**没有 replay 子命令**，D1/D2 DLQ replay 未被 CLI 覆盖。
  - AC-62 的①/②矩阵与 ordinary known limitation 未写（B5）。
  - AC-69/71 的 re-arm/abandon 状态模型错误（B3/B4），不能声称覆盖。
  - AC-72 的 24h/7d SLA、升级财务/运营、owner、认领、对账未设计；`refund_review_claims` 只有 `owner/ticket/claimed_at/version`，没有 SLA/升级/负责人；5 分钟告警规则/值班仍归 `REVIEW-REQUIRED-ALERTS-01`（DEFERRED，`docs/review-tracking.md:10-11`），ADR `:51` 的“已交付”只对仓库规则成立，不能说明部署/值班。
  - §7 只有一张 5 行 AC→“本 ADR 覆盖”表，没有逐 clause 的验收点、检查类型、证据路径、未覆盖范围、owner/expiry；Spec 阶段可以没有运行证据，但必须有**证据计划**（review-task §3/§5、宪法 13）。
- **影响**：AC 覆盖声明与实际交付不符；后续实现可能以“ADR 已覆盖”跳过 AC-61 replay/SLA 等关键分支；违反 review-task §3（R3 完整模型/证据计划）与 §9（DoD）。
- **关闭判据**：ADR 增加 AC 覆盖矩阵：每条相关 AC 的每个 clause → CLI 子命令/状态/检查 → 验收方式（test/drill/对账/人类）→ 证据计划路径 → 未覆盖范围 → owner/expiry；明确 AC-61 的 replay 入口归属（本工具或另立，若是另立须写 change_id/owner/expiry）；AC-72 的 SLA/认领/升级在本 change 的实现或明确 DEFERRED；明确 AC-62 ①/②与 ordinary known limitation；删除“告警规则已交付”导致的部署/值班暗示，写“规则在仓库、部署/值班仍 DEFERRED”；不声称任何 AC `已验证`。修复前 oracle：AC-61 `:320-326` 的 clause 数/内容与 ADR §7 的一行覆盖不对应；`docs/ops.md:985-1024` 的 replay 步骤没有对应子命令。

### B10（blocker，目标/非目标与取代）— 未精确取代已批准文本；runbook 正文仍禁止工具；未写 AC 不升级

- **位置**：ADR §0 `:10`、`:13-17`；§6 `:59-64`；§7 `:95-101`；`docs/ops.md:948-952,1233-1238`；`docs/adr/0007-amd1-addendum-ops-manual.md:13,92`。
- **事实**：
  - ADR `:10` 只说 supersedes `docs/ops.md` 的“no tool/no admin RPC/授权表”限制和 addendum 的“manual SQL-only 补偿控制”，但没有列出精确的章节/条款、由谁/何时 errata、批准后旧文本如何标记。当前 `docs/ops.md:948-952` 仍写“no ops tool... cmd/ops、0024、授权表、admin RPC 已撤回”，`:1233-1238` 仍把“`cmd/ops`、授权表、新迁移”列为 forbidden；addendum `:13` 仍写“不新增/改代码、RPC、proto、表、迁移、worker”，`:92` 仍禁止“`cmd/ops`、0024、授权表、新迁移”。如果 ADR 获批而 runbook/addendum 不 errata，三份已批准文本直接冲突，且 ops 可能仍按旧文执行/拒绝。
  - ADR 没有写**人工 SQL runbook 是否仍可用**（回退/双轨）。§5 说“回滚停用 CLI 即可”，但没有说停用后是否恢复 runbook、是否允许人工 SQL、如何避免两套控制并存。
  - 非目标 `:17` 只写“不改变 AC-27A 状态”，没有写 AC-61/62/69/71/72 的状态不升级、由审查者按证据更新；§7 的覆盖表容易被读成“本 ADR 已使这些 AC 可验收/接近已验证”。
  - 非目标没有明确“不新增 DLQ replay/不新增 BFF/不新增 worker/不改变 order lifecycle”等边界；`recon` 的“可重放记录”与 CLI 的 replay 缺失容易混淆。
- **影响**：违反宪法 3（已批准 Spec/ADR 不得静默改写；要变就升版/新 ADR 并重新批准）、AGENTS §2.1 第 3 步；批准后文本冲突/执行歧义；AC 状态可能被误升级。
- **关闭判据**：ADR 增加“取代清单”：逐条列出被取代/保留/延后的已批准条款（runbook 的 waiver/no-tool/forbidden 段、addendum 的硬边界/§4.2/§5、SPEC-0002 AC-62/S20、SPEC-0001 AC-27A 的“不改”），并指定 errata 的载体/owner/时点；明确手动 SQL runbook 在批准后是保留、退役还是仅回退，以及两套控制不并存；明确 AC-61/62/69/71/72 不因本 ADR 升级、AC 状态仍由审查者/人类按证据更新；非目标补“DLQ replay 不在本 change（或明确纳入）”“BFF/worker/自动路径不新增”等边界。修复前 oracle：`docs/ops.md:1233-1238` 与 ADR `:61-64` 同时有效时会给出相反指令（禁止 `cmd/ops`/授权表 vs 新增 `cmd/refund-ops`/三表）。

## 5. AC 状态判定

| AC | 当前状态（审查前） | 本 ADR 后 | 依据/缺口 |
|---|---|---|---|
| AC-61 | `有引用` | **保持 `有引用`（无位移）** | ADR §7 只给 `recon` 一行；AC-61 的 30min/DLQ replay/人工重放/多源对账未覆盖（B9）；Spec 阶段无运行证据 |
| AC-62 | `有引用` | **保持 `有引用`（无位移）** | D-24 两类触发/双表授权/ordinary known limitation 未表达（B5）；新表字段/撤销不完整（B6/B8） |
| AC-69 | `有引用` | **保持 `有引用`（无位移）** | re-arm 顺序/版本/终态前置/CAS 与已批准文本冲突（B3）；canonical 冲突（B8） |
| AC-71 | `有引用` | **保持 `有引用`（无位移）** | abandon 的 batch 状态错误（B4）；TCC re-arm batch CAS/终态集合缺失（B3） |
| AC-72（后端段） | `已验证`（仅后端段；整体不升级） | **保持后端段 `已验证`；不整体升级** | SLA/认领/升级/对账未设计（B9）；5 分钟告警部署/值班仍 DEFERRED（`REVIEW-REQUIRED-ALERTS-01`）；不得据本 ADR 声称“告警已上线” |
| AC-27A | historical/AC-REF（SPEC-0001） | **保持 historical/AC-REF（无位移）** | ADR 未改 AC-27A 正文；但 ADR 的 batch 状态错误若实施会触及关闭谓词，需在 B2/B4 修复时确认不影响 AC-27A；本 ADR 不升级 |

**结论**：本 ADR 为 Proposed，不能写 AC 状态；审查者**不升级**任何 AC。ADR §7 的“覆盖”只能作为待实现的映射，不是验收证据。

## 6. 非阻断项与 §9 唯一去向

| # | 观察 | 去向（唯一） |
|---|---|---|
| N1 | `recon` 的每日调度/运行 owner/失败告警未写；CLI 无 `--timeout`/DB 超时（宪法 C1 的 deadline 原则虽主要针对跨服务 RPC，但资金工具应有 DB 超时） | **hardening**（plan/runbook + CLI 超时测试；owner `lead`/ops，expiry 2026-12-31） |
| N2 | `refund_review_claims.version` 存在但未定义 claim 冲突/转移/释放语义；两个 ops 同时 claim 同一 `refund_id` 的行为未写 | **hardening**（test：并发 claim/转移；owner `lead`，expiry 2026-12-31） |
| N3 | `refund_ops_actions.detail` 为自由文本，未规定结构/长度/敏感信息；`queue/recon` 输出格式/退出码仅有“差异退出码”一句 | **hardening**（输出/审计 schema 测试；owner `lead`，expiry 2026-12-31） |

> 说明：N1–N3 是观测/硬化项，不是实际缺陷，不阻断本 ADR；若作者认为其中任一项已影响 AC 可判定性，则应升为 blocker 而不是走 hardening。ADR §4 的“告警规则已交付”措辞已并入 B9；`docs/ops.md:948-952` 的旧“no tool”文本已并入 B10；不另列非阻断项。

## 7. 未决与需人类裁决

本 ADR 已无 `[NEEDS CLARIFICATION]` 标签（作者称人类 2026-12-01 已清除），但审查发现 **3 个需要人类/架构裁决的开放项**，它们同时是 blocker 的一部分：

1. **B2 — CLI 直写 AfterSales DB 还是改用 AfterSales RPC/服务端命令？** 若选直写，必须人类书面接受“ops CLI 作为 AfterSales task 的第三写入者”，并定义 DB 权限/审计/校验；若选 RPC，需要新的服务端契约（可能是另一个 change）。这不是审查者能替作者选的设计。
2. **B6 — `ops`/`finance` 角色模型**：是在 Identity 新增角色（需要迁移/授权流程），还是只用 `admin` 并区分 operator/authorizer/reviewer 的职责？需要人类/架构确定最小角色集与撤销流程。
3. **B10 — 已批准 runbook/addendum 的取代范围与人工 SQL 回退**：批准后是否仍允许人工 SQL；若不允许，ops 在 CLI 故障时的应急路径是什么；若允许，如何避免两套控制并存。需要人类批准精确的取代/errata 文本。

**未决计数**：0 个 `[NEEDS CLARIFICATION]` 标签；3 个业务/架构裁决（上述）+ 10 个 blocker（其中 B1/B3/B4/B5/B7/B8/B9 可在本 ADR 内修复；B2/B6/B10 需要人类/架构输入）。

## 8. 结论与 DoD

**FAIL（R3 1/2；10 blocker）**。本 ADR 的意图（受控、可审计、默认 dry-run、不自动 re-arm/release/close、不改 AC-27A）方向正确，但作为契约不可批准：

- 迁移号不可达（B1）；
- 跨服务所有权/DB 边界未定义，且把 Order 的 batch 错放到 AfterSales（B2/B4）；
- re-arm 回退已否决的“先 Order CAS、后 task 检查”，version/终态/CAS 与已批准文本冲突（B3）；
- abandon 改变 TCC batch 状态机（B4）；
- release 的 D-24 两类触发/双授权权威/ordinary 限制未表达（B5）；
- 角色不可达、无撤销、无原子消费（B6）；
- W1–W5 不满足附录 B 五窗口，W4 路径不存在（B7）；
- canonical `last_error` 被“清空”，审计表无防篡改/唯一 action（B8）；
- AC-61/62/69/71/72 覆盖声明过宽，无 clause→检查→证据计划（B9）；
- 取代/非目标/AC 不升级不精确，批准后与 runbook/addendum 冲突（B10）。

**R3 Spec 阶段 DoD 未满足**：模型不自洽（C1–C16）、存在不可达迁移/角色、缺后置条件/所有者、未决未清零。**release_status: NOT RELEASE**。作者按关闭判据修复后，需重跑模型表（M1–M10）并重新送审；本 reviewer 复审范围至少覆盖 B1–B10、修复 diff、受影响状态及其相邻迁移/后置条件（review-task §6）。在 10 个 blocker 未关闭前，不得进入 plan/tasks/实现，不得把任何 AC 升级。

## 9. 本次审查执行的只读核对

| 检查 | 结果 |
|---|---|
| `git diff --name-status de56421..552bc32` | 仅 `A docs/adr/0015-refund-ops-tool.md`；无代码/迁移/Spec 改动 |
| `git status --porcelain`（写本报告前） | 空；工作树干净 |
| `ls migrations/order` | 0019 = `0019_legacy_payment_resolution.sql`；最大 0025；0019 冲突成立 |
| `grep` Identity roles | 只 seed `admin`/`user`；`ops`/`finance` 不存在 |
| `grep` batch/task schema | `refund_batches`/`refund_applications` 在 `migrations/order/`；`after_sale_refund_tasks` 在 `migrations/aftersales/` |
| `grep` release table | `refund_commitment_releases` 已有 D-24 字段/UNIQUE/CHECK |
| 单元/集成/CLI 运行 | **未运行**：Spec 阶段无实现；本报告不声称测试通过；不冒充 HEAD 证据 |
