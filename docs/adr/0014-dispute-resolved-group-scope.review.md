# ADR-0014 契约审查（R3，Spec 阶段）

| 项 | 值 |
|---|---|
| change_id | `ADR-0014` |
| 级别 / 阶段 / 风险层 | 契约变更 / **Spec** / **R3**（作者声明；审查者未升级） |
| 任务书 base..head | `a2a77dd..bd79c44`（`bd79c44` 仅新增 ADR；中间 `5050204` 为 CHAIN-02 2-FAIL 台账） |
| 审查时 HEAD | `bd79c441a14dbd0a5cb74a2d4ae34829cad43b7f` |
| 审查者 | `reviewer-adr-0014`（独立；未参与写作；只读 ADR/代码，只新增本报告并更新台账，不改 ADR/Spec 正文） |
| 裁决 | **FAIL（round 1/2；7 blocker）** |
| release_status | **NOT RELEASE**；契约 PASS 后仍需人类批准，ADR 状态才可转 Accepted |
| 审查范围 | ADR-0014 全文；ADR-0005 §18.6/§18.8；SPEC-0002 AC-58/INV-34/INV-37/38/41；`internal/platform/events/registry.go`；fulfillment producer（`delivery.go`）；aftersales consumer（`dispute_consumer.go`、`service.go`、`refund_lines.go`、`settlement.go`、`responsibility.go`）；`shipments`/`shipment_items` 迁移；CHAIN-02 plan/evidence/台账 |
| 未覆盖/边界 | 未跑测试、未改代码（Spec 阶段按宪法 11 不要求已提交 HEAD 执行证据）；未审 ADR-0005 其余事件表行；Payment 退款执行/CHAIN-03 不在本 ADR 范围；AC-58 仍为 `有引用`，本报告不升级其状态 |

## 0. 裁决摘要

**FAIL，7 个 blocker。** 组粒度方向与 `shipments.UNIQUE(order_no, fulfillment_group_no)` 一致，但草案存在可执行性问题：

- **B1** 触发事实错误：ADR:6 的“同组多 shipment”在现有模型不可达，且与 ADR:13 自身矛盾；真实可达的是多组（每组一 shipment），而多组本已在 CHAIN-02 plan 的 known limitation 中。
- **B2** 历史/部署兼容的回退“按整单处理”对多组历史事件会被 `service.go:129-131` 直接拒绝（items 为空）→ `Permanent`/DLQ；对单组订单则整单=组、回退无意义；且与“缺字段即契约违规”矛盾，rolling deploy 旧 producer 仍会产出无组事件。
- **B3** reopen“新争议 = 新单”与按组额度账本不自洽：前一张待审/已退时，新 `dispute_id` 的新单会 `InvalidArgument` → `Permanent`/DLQ。
- **B4** “取该组订单行（quantity）”未定义数量口径、组行来源/校验、金额字段与运费分摊；有历史部分退款时按订单数量取组行会直接失败。
- **B5** 决策1（§18.8 字段全部 registry 必填）与影响清单矛盾：清单只写 group 必填，漏 `resolved_at_unix`，也漏 `docs/contracts.md` 同步。
- **B6** 缺少附录 B/模板要求的“目标/非目标”、决策→AC/INV/测试映射、5 个崩溃窗口与恢复所有者、兼容/回滚；且 INV-34 引用错误（receipt 保留是 INV-41）。
- **B7** “ADR-0005 §18.8 字段表增补一行”表述错误；被 2-FAIL 停止的 `PAY-AC58-CHAIN-02` plan/evidence/台账未声明重置/同步，plan 仍写“无新契约、金额=已支付”。

## 1. 独立模型（变更 + 相邻）

| 事实/状态 | 所有者 | 触发 | 迁移/后置 | 权威 | 结论 |
|---|---|---|---|---|---|
| `shipment.dispute_resolved` 事件 | Fulfillment | `ResolveReceiptDispute` | 当前 payload：`shipment_no/order_no/status/dispute_id/resolved_at_unix/source/occurred_at`，**无组**（`delivery.go:776-780`） | ADR-0005 §18.8（`0005:1404`）；registry（`registry.go:378`） | 决策方向可成立，但触发/影响/兼容见 B1/B2/B5 |
| `fulfillment_group_no` 身份 | Fulfillment | `CreateShipment`/`ResolveReceiptDispute` | 一个 `(order, group)` 至多一个 shipment（迁移 `fulfillment/0003_group_shipments.sql:4-6`；`service.go:82-133,155`） | `shipments` 唯一键 | ADR:13 成立；ADR:6 不成立（B1） |
| `after_sales` 行 | AfterSales | `CreateAfterSale` | `REFUND_ONLY`、`REQUESTED`；组取 `items[0].GroupNo`，金额由 `computeLineRefunds` 计算（`service.go:266-320`） | AC-58；SPEC-0002 | 组行/数量/金额口径未定义（B4） |
| `after_sale_amount_ledger` / 行账本 | AfterSales | 创建时 reserve | 超余量 → `InvalidArgument`（`settlement.go:109-115`） | INV-37/38 | 组间额度成立的前提是“每单只取组额度”（B4） |
| `client_request_id` | AfterSales | consumer metadata | `DISPUTE:<dispute_id>`，无 id 回退 shipment/hash（`dispute_consumer.go:109-118`） | AC-58 幂等 | 重放幂等成立；reopen 不自洽（B3） |
| receipt/`shipments` 事实 | Fulfillment | `ConfirmReceipt`/争议 | 争议成立不回滚（`delivery.go:726-790`） | **INV-41**（`spec.md:137`）、AC-58（`spec.md:303-304`） | ADR:24 引用 INV-34 错误（B6） |
| 历史/旧 producer 事件 | Fulfillment/AfterSales | 重放/滚动发布 | 无组事件回退整单（ADR:48） | ADR-0005 §18.8 | 违反组额度且可能 DLQ（B2） |

### 1.1 矛盾清单

| # | 位置 A | 位置 B | 矛盾 |
|---|---|---|---|
| M1 | ADR:6（同组多 shipment 触发） | ADR:13 + `migrations/fulfillment/0003_group_shipments.sql:4-6` + `fulfillment/service.go:82-133,155` | 一组一 shipment；同组多 shipment 不可达，且 ADR 自相矛盾 |
| M2 | ADR:17（§18.8 字段全部成为 registry 必填） | ADR:40（影响清单只列 group 必填）+ `registry.go:378` | `resolved_at_unix` 未被列入 required；按影响清单实现会留下 B2 残留 |
| M3 | ADR:25（每单只占组行金额，组间不侵占） | ADR:48（历史事件按整单处理） | 整单回退会占满 captured，第二组无额度 |
| M4 | ADR:26（reopen 新争议 = 新单） | `settlement.go:109-115` + `dispute_consumer.go:52-55` | 前单待审/已退时，新单无法再占组额度，失败即 Permanent/DLQ |
| M5 | ADR:24（INV-34） | `spec.md:130`（INV-34=PAID 前置）；`spec.md:137`（INV-41=receipt） | 引用错不变量 |
| M6 | ADR:39（§18.8 字段表“增补一行”） | `0005:1404`（每个事件一行） | 应为修改既有 `shipment.dispute_resolved` 行，不是新增行 |
| M7 | ADR:43（AC-58 语义不变，证据补按组） | `PAY-AC58-CHAIN-02/plan.md:29`（金额=已支付）、`review-tracking.md:17`（无 Spec/ADR 变更）、`spec.md:1098`（未覆盖 B3 描述） | 被停止 change 的 plan/evidence 未重置；证据口径与 ADR 冲突 |

### 1.2 可达性

| 场景 | 可达 | 结果 |
|---|---|---|
| 多组订单、每组一个 shipment、争议 | 是（`0003:4-6`；`delivery.go:726-790`） | 当前 consumer 不带 items，`service.go:129-131` 对 `FulfillmentGroups>1 && items==0` **首笔即拒绝** → Permanent/DLQ；组范围（带组 items）可修，但不是 ADR:6 描述的“第二笔额度不足” |
| 同一组两个 shipment | **否**（唯一键 + `CreateShipment` 幂等） | ADR:6 的触发不可达（B1） |
| 旧 producer/滚动发布期间无组事件 | 是（`outbox.go:35-41` 只校验新写入；旧二进制不写组） | 多组历史事件按 ADR:48 走整单 → `items==0` 被拒 → Permanent/DLQ；单组则整单=组（B2） |
| 同一组 reopen（前单待审/已退） | 是（新 `dispute_id` 产生新 key） | `InvalidArgument` → `Permanent`/DLQ（B3） |
| 组行已有部分退款后再争议 | 是 | 按订单行数量会超过剩余，`service.go:204-215`/`refund_lines.go:80-83` 拒绝（B4） |

## 2. Blockers

### B1 — 触发事实错误：同组多 shipment 不可达，且与自身背景矛盾

**位置**：`docs/adr/0014-dispute-resolved-group-scope.md:6`（触发） vs `:13`（一组一 shipment）。

**违反**：附录 B“背景必须引用具体事实/代码行”；R3 模型必须自洽（review-task §9）。

**事实**：

- `migrations/fulfillment/0003_group_shipments.sql:4-6`：`fulfillment_group_no` NOT NULL，`UNIQUE KEY uk_shipments_order_group (order_no, fulfillment_group_no)`——一个 `(order, group)` 至多一个 shipment。
- `internal/services/fulfillment/service.go:82-133,155`：`CreateShipment` 先按 `(order, group)` 查已存在则更新/返回，插入由唯一键兜底；同组第二个 shipment 不会产生。因此“同组多 shipment 的第二笔争议”不可达。
- 真实多组订单（`len(FulfillmentGroups)>1`）上，当前消费者不传 items，`validateAgainstOrder` 的 `service.go:129-131` 会直接返回 `InvalidArgument`（`split orders require after-sale items`）；**第一笔事件就失败**，根本不会出现 ADR:6 描述的“第一张售后单占满整单 captured、第二笔额度不足”。单组订单又只有一个 shipment，不存在第二笔 shipment 争议。
- 因此 ADR:6 的失败链在真实模型下不成立；多组/拆单本就是 CHAIN-02 `plan.md:56-57` 的 known limitation。`docs/implementation/PAY-AC58-CHAIN-02/evidence/review.md:178` 的“同一履约组可拆多个 shipment”与上述 schema/代码相反。

**结论**：ADR 的触发事实不成立且与自身 §背景 矛盾；必须重述真实可达的失败链（多组首笔因缺组行失败，或单组 reopen），或给出同组多 shipment 的代码路径；否则决策解决的不是声明的问题。

### B2 — 历史事件与部署兼容：整单回退在多组上不可执行，且与“契约违规”矛盾

**位置**：`docs/adr/0014-dispute-resolved-group-scope.md:48`（历史回退）、`:25`（组间不侵占）、`:27`（缺字段=契约违规）。

**违反**：ADR:25 自身不变量；AC-58 每个争议应进入售后；宪法 I.3（核心链路不得 Break Change，需双写/版本化/收口/移除日期/回滚，`constitution.md:9`）；C1 fail-closed（`constitution.md:79`）。

**事实**：

- `internal/platform/outbox/outbox.go:35-41`：`Append` 同步 `ValidateJSON`；registry 收紧后，**旧二进制** producer 的 `ResolveReceiptDispute` 会因缺组写 outbox 失败（回滚整个裁决事务）。ADR 没有兼容窗口/双读/版本化/移除日期。
- 已进入 outbox/JetStream 的历史无组事件不会被 registry 重新校验；consumer 只校验 `order_no/shipment_no`（`dispute_consumer.go:65-68`）。
- ADR:48 让它们“按整单处理”，但该路径在多组订单上不可执行：`createDisputeAfterSale` 不带 items（`dispute_consumer.go:96-101`），`validateAgainstOrder` 对 `FulfillmentGroups>1 && items==0` 直接 `InvalidArgument`（`service.go:129-131`），`dispute_consumer.go:52-55` 再转 `Permanent` → DLQ；若改成“带 items 的整单金额”，则第一组售后单占满 captured，违反 ADR:25/INV-38。两种读法都不成立。
- 对单组订单，整单=组，所谓“回退”没有差异；因此 §未决 :48 既未覆盖真正的多组历史事件，也未说明单组之外的语义。
- ADR:27 又称缺字段是契约违规（registry 拒绝），与“历史事件按整单处理”是两条互斥规则；§未决没有 owner/expiry/范围/受影响不变量，R3“未决=0”不满足。

**结论**：历史/回退路径必须是一个确定的、fail-closed 且可告警的决策，并写兼容/收口/移除/回滚与 owner/expiry；当前文本在多组历史事件上不可执行（DLQ），或一旦执行就违额度不变量。

### B3 — reopen 语义与按组额度账本不自洽

**位置**：`docs/adr/0014-dispute-resolved-group-scope.md:26`。

**违反**：AC-58（每个争议进入售后）与幂等不变量；ADR:25 额度语义。

**事实**：

- `dispute_consumer.go:109-118`：`DISPUTE:<dispute_id>` 对**同一 dispute** 的重复投递幂等，这部分成立。
- 但 reopen 是新 `dispute_id` → 新 `client_request_id` → `CreateAfterSale` 再建单；此时同组行数量/额度已被前一张 `REQUESTED/APPROVED/REFUNDED` 售后单占用：行数量校验（`service.go:204-215`）或 amount 账本（`service.go:301-316` 截到 available 后 `reserveAmountTx`，`settlement.go:109-115`）返回 `InvalidArgument`。
- consumer 把 `InvalidArgument` 转 `consumer.Permanent`（`dispute_consumer.go:52-55`）→ DLQ；reopen 不会建单，除 DLQ/日志外没有定义业务结果。
- 若前单已退款，额度账本确实会拒绝新单（不会重复退款），但 ADR 没有把“不得二次退款”写成显式不变量，也没有定义该拒绝的业务结果（仍是 Permanent/DLQ）。

**结论**：“reopen 新争议 = 新单”是无条件表述，与额度账本冲突。必须定义 reopen 在“前单待审/已退/已拒”各状态下的确定结果（含不重复退款），不能把额度不足留给 Permanent/DLQ。

### B4 — 组行数量/金额口径不足，无法保证“按组建单/算金额”

**位置**：`docs/adr/0014-dispute-resolved-group-scope.md:18`（取组行、quantity）、`:25`（只占组行金额）。

**违反**：附录 A/附录 B 的可判定性；AC-58 可达性；ADR:18 自身“由 AfterSales 依据组行计算”。

**事实**：

- `service.go:129-131`：多组订单必须带 items；`:166-218` 逐项按 `line_no/sku/warehouse/group` 匹配并校验；`:204-215` 用**剩余数量**（订单行数量 − 该行既有售后数量）拒绝超量；`refund_lines.go:80-83` 再次按 ledger 剩余数量拒绝。
- ADR:18 只写“取该组订单行（line_no/sku/warehouse/quantity/group_no）”，没有说 `quantity` 是**订单行数量**还是**剩余可退数量**。若取订单行数量，任何有历史部分退款的组都会 `InvalidArgument` → Permanent/DLQ（`dispute_consumer.go:52-55`），而不是按 §18.6 的“行数量 − `refunded_quantity`”处理（`0005:1338`）。
- 组行来源/校验也未定义：订单项 `group_no` 可能为空（`service.go:158-161` 归一到 G1），而事件组默认 G1；ADR 未规定归一化与“事件组 ∈ 订单组”的校验。若直接按字面过滤，单组订单可能过滤出空 items → 多组订单被拒/单组订单走整单路径（同样可能侵占额度）。
- 金额字段/运费未定义：`CreateAfterSale` 同时写 `amount_cent`（请求值）与 `effective_amount_cent`（计算结果）（`service.go:319-320`）；若消费者只传 items（金额由 AfterSales 算），`amount_cent` 会是 0 而 `effective_amount_cent` 才是组金额；现有 AC-58 证据断言的是 `amount_cent`（`dispute_consumer_test.go:48-50`）。纠纷默认责任 `UNDETERMINED`，运费按组 hold（`responsibility.go:215-251`；`service.go:368-374`）。ADR “金额由 AfterSales 依据组行计算”没有说明哪个字段是组金额、是否含组运费分摊，`只占其组的行金额` 与运费 hold 的关系也未定义，因此 AC-58 的金额断言无法按 ADR 判定。

**结论**：决策不足以让 AfterSales 确定地按组建单/算金额；必须给出组行来源、数量口径（剩余可退）、组归一化/校验和金额字段/运费口径，否则实现仍会落到 Invalid/DLQ 或额度侵占。

### B5 — registry 影响清单与决策矛盾，`resolved_at_unix` 仍未闭环

**位置**：`docs/adr/0014-dispute-resolved-group-scope.md:17`（全部 §18.8 字段成为必填） vs `:40`（影响清单）。

**违反**：ADR 决策/影响一致性；ADR-0005 §18.8 对齐；契约影响清单必须可执行。

**事实**：

- `internal/platform/events/registry.go:378` 当前 required：`shipment_no, order_no, dispute_id, status`；`dispute_id` 已必填，`resolved_at_unix` **未必填**。
- `registry.go:132-149` 的 `shipmentEvent` 没有 `dispute_id`/`resolved_at_unix`；ADR:40 说“增这两个字段”，但只把 `fulfillment_group_no` 列入必填，没有把 `resolved_at_unix` 加入 required。按影响清单实现会继续留下 CHAIN-02 B2 残留（`registry.go:378` 缺 `resolved_at_unix`，`evidence/review.md:149` 的 oracle 显示缺该字段仍通过）。
- `docs/contracts.md:193-194` 仍是旧字段（`shipment_no/order_no/dispute_id/timestamps`，无组、无 `resolved_at_unix`）；ADR-0005:1393 明确要求 registry 收紧后同步 `docs/contracts.md`，ADR:40 未列。

**结论**：影响清单与决策 1 不一致且遗漏文档契约；不能作为可执行变更依据。

### B6 — 缺少附录 B 要求的契约段：目标/非目标、决策→AC/INV/测试、5 崩溃窗口/恢复所有者、兼容/回滚；INV-34 引用错误

**位置**：ADR 全文（无“目标/非目标”“验证”“5 个崩溃窗口”“兼容/回滚”）；`docs/adr/0014-dispute-resolved-group-scope.md:24`（INV-34）。

**违反**：`review-task.md:41-43`（R3 意图检查：Spec/ADR 必须有目标/非目标，缺失必阻断；未决项需 owner/expiry/范围/受影响不变量）；宪法附录 B（`constitution.md:75`：每条决策写明由哪条 AC/INV/测试核对；5 个崩溃窗口与恢复所有者）；宪法 I.3（`constitution.md:9`：核心链路协议变更的兼容/收口/移除/回滚）。

**事实**：

- ADR 只有 背景/决策/不变量/备选/影响/未决与假设；没有目标/非目标，也没有把决策 1–4 映射到 AC-58/INV-41/INV-38 或具体测试/可观测指标。
- 没有 5 个崩溃窗口（本地提交后、RPC 成功后、重复/乱序/延迟、取消/确认竞态、外部重放缺失）及恢复所有者；本变更恰好跨 Fulfillment outbox 与 AfterSales 消费，且 `ResolveReceiptDispute` 的 UPHELD/REJECTED 分支与 receipt 写入耦合（`delivery.go:748-786`），窗口分析不可省略。
- 没有兼容/回滚：事件 subject 仍为 v1，却把字段从可选变必填（B2）。
- `:24` 把“receipt 保留”归到 INV-34；INV-34 是 `PAID` 前置（`spec.md:130`），receipt 不被争议回滚是 **INV-41**（`spec.md:137`）。ADR 未引用 INV-41，也未引用 INV-38（组级隔离）。

**结论**：按 R3 契约 DoD 不成立；ADR 必须补齐这些段并修正不变量引用，才能进入人类批准。

### B7 — 文档/流程一致性：覆盖哪一行表述错误；CHAIN-02 plan/evidence 未声明重置

**位置**：`docs/adr/0014-dispute-resolved-group-scope.md:39`；`PAY-AC58-CHAIN-02/plan.md:6,9,29,56-57`；`docs/review-tracking.md:17,25`；`specs/0002-payment-settlement-admission/spec.md:1098`。

**违反**：AGENTS §2.1 第 3/4 步与 2-FAIL 停止/分类/重置（宪法 20）；ADR 必须声明取代哪条已批准 ADR 的哪一条。

**事实**：

- ADR-0005 §18.8 是“每事件一行”的表（`0005:1395-1406`）；`:39` 写“字段表增补一行”会被读成新增一行同名事件。实际变更是在既有 `shipment.dispute_resolved` 行（`0005:1404`）的字段列表中加入 `fulfillment_group_no`；ADR 未按行号/行内容声明“覆盖哪一行、其余不变”。
- CHAIN-02 已 `round 2/2` FAIL 并被台账记为“2-FAIL 停止/分类”（`review-tracking.md:25`）；但其 plan 仍写“无新契约”（`plan.md:6`）、“金额=已支付”（`plan.md:29`），known limitation 只写多组（`plan.md:56-57`），台账仍写“无 Spec/ADR 变更”（`review-tracking.md:17`）。ADR-0014 的影响清单没有说明该 change 的重置关系（新 plan/tasks/evidence、旧证据如何作废、轮次如何计）。
- AC-58 正文（`spec.md:303-304`）确实不需要改；但 §15.1 证据行（`spec.md:1098`）的“未覆盖 B3 单组多 shipment”前提与 ADR:13 矛盾，且“多组”将从 known limitation 变为本 ADR 的实现范围，代码阶段需同步该证据行（不得由本 ADR 升级 AC-58 状态）。

**结论**：文档/流程不一致会让实现按旧 plan（整单金额、无新契约）继续，必须显式修正覆盖行并重置 CHAIN-02 的 plan/evidence/台账口径。

## 3. 备选评估

| 方案 | 审查结论 |
|---|---|
| 事件带 `amount_cent` | 否决理由成立：金额权威在 Order/AfterSales，Fulfillment 不掌握优惠/运费分摊；且 `capturedForOrder` 以 Payment 为准（`settlement.go:42-66`）。 |
| 事件带 `items[]` | 否决理由成立：`shipment_items` 只有 `(shipment_id, sku_id, quantity)`，无 `line_no`（`migrations/fulfillment/0001_init.sql:22-25`），无法稳定映射到订单行。 |
| AfterSales 按“剩余可退”拆 | 否决理由成立：第一笔仍占满整单，第二笔为 0，语义错误。 |
| **未列入**：AfterSales 用现有 `GetShipment(shipment_no)` 读取 `Shipment.fulfillment_group_no`（`api/proto/mall/v1/mall.proto:1049,1063-1071`） | 这是一个不改事件的可行读路径（代价是新增同步依赖/可用性/超时），ADR 的备选表未评估也未否决。它直接关系到 B2 的兼容方案；不要求采用，但“必须改事件”的结论缺少该备选的否决理由。 |

## 4. 影响面核验与非阻断观察

1. **registry 收紧的其他 producer/消费者**：仓库内只有 Fulfillment 生产 `shipment.dispute_resolved`（`internal/services/fulfillment/delivery.go:781-785`）；consumer 只有 AfterSales（`dispute_consumer.go:44`）。就“其他在仓 producer”而言不破坏；但旧二进制/历史事件/重放见 B2，且 `docs/contracts.md` 未同步（B5）。
2. **AC-39/AC-41/INV-37**：组金额仍受订单级 captured/refunded 账本约束，未发现与 AC-39（足额）、AC-41（重复支付）、INV-37（资金口径）的直接冲突；INV-38（组级隔离）支持本方向。
3. **AC-58**：正文语义不需要改（AC-58 只要求“进入售后/退款流程”，不规定金额）；§15.1 证据行需在代码阶段补“按组”分支并修正 B3 描述，当前仍为 `有引用`。
4. **非本 ADR 的既有观察**（不阻断本 ADR）：`after_sales.source='USER'`（`service.go:319`）、`GetOrder` 无 deadline、`order.paid_cent` vs Payment captured；属 CHAIN-02 后续代码阶段事项。
5. **`shipment.dispute_opened`**：ADR-0005 §18.8 也要求 `dispute_id/opened_at_unix`，但本 ADR 只改 `dispute_resolved`；不在本 ADR 范围，不阻断，但若同批收紧 registry 需另立/说明。

### 4.1 可行性核验（任务书第 4 项）

- **一组一 shipment**：成立（`migrations/fulfillment/0003_group_shipments.sql:4-6`；`fulfillment/service.go:82-133,155`），但正是它证明 ADR:6 的“同组多 shipment”不可达（B1）。
- **`shipment_items` 无 `line_no`**：事实成立（`migrations/fulfillment/0001_init.sql:22-25`），事件带 `items[]` 无法稳定映射订单行，备选的否决理由成立。
- **`CreateAfterSale` 的 REFUND_ONLY + items（组行）**：合法——多组订单只要求带 items（`aftersales/service.go:129-131`），逐项按 `line_no/sku/warehouse/group` 匹配（`:166-192`）；但数量必须 ≤ 剩余可退（`:204-215`），且金额字段/运费见 B4。空 items、未知组或超过剩余数量都会 `InvalidArgument` → Permanent/DLQ。

## 5. 结论

**FAIL（round 1/2；7 blocker）。** 组范围方向本身与 shipment 模型一致，但当前 ADR 的触发事实不可达且自相矛盾（B1），历史/部署回退对多组不可执行（DLQ）且与契约违规规则冲突（B2），reopen 与组额度账本不自洽（B3），组行数量/金额口径不足（B4），registry/影响清单漏 `resolved_at_unix` 与 `docs/contracts.md`（B5），缺少 R3 必需的契约段与错误引用 INV-34（B6），且未声明 ADR-0005 具体覆盖行与 CHAIN-02 重置（B7）。

契约 PASS 后仍需人类批准，ADR 状态才可转 **Accepted**；本裁决不批准实现/合入/Release，AC-58 仍 `有引用`。

**release_status: NOT RELEASE**

# Round 2（2026-11-29，head `a761b42`；最终轮）

| 项 | 值 |
|---|---|
| change_id | `ADR-0014` |
| 级别 / 阶段 / 风险层 | 契约变更 / **Spec** / **R3**（作者声明；未升级） |
| 任务书 base..head | `a2a77dd..a761b42`（ADR `8c286cd`；`a761b42` 仅重置 docs/台账） |
| 审查时 HEAD | `a761b429dc9b9543abad160995f83b8b2e8eeb5d` |
| 审查者 | `reviewer-adr-0014`（未参与写作；只读；只新增本段并更新台账） |
| 裁决 | **FAIL（round 2/2；4 blocker）** |
| release_status | **NOT RELEASE**；2-FAIL 停止，交人类分类/重置；契约 PASS 后仍需人类批准才转 Accepted |
| 审查范围 | ADR-0014 v2 全文；ADR-0005 §18.8/§18.6；SPEC-0002 AC-58/AC-64/INV-37/38/41/42/43/47；producer/consumer/CreateAfterSale/额度与行账本/运费 hold；CHAIN-02 plan/tasks/evidence/台账 |
| 未覆盖 | Spec 阶段未跑测试/未改代码（宪法 11）；未审 ADR-0005 其余事件行；Payment 退款执行/CHAIN-03 不在本 ADR |

## R2.0 摘要

**B1、B2、B3、B5 已关闭；B4、B6、B7 仍未关闭（4 blocker）。** 草案的组方向、缺组 fail-closed、兼容窗口与崩溃窗口的机制描述均比 round 1 明显完整；但金额/数量口径与已批准 INV-47/AC-64 冲突（B4a），运费引用 AC-52 且“不覆盖分摊”与既有 INV-47 hold/补退不一致（B4b），§6 的 5 个窗口不是附录 B 规定的五类（B6），`PAY-AC58-CHAIN-02` 的 plan/tasks 仍未重置、§8 无测试行（B7）。

## R2.1 7 条逐条核验

| 条目 | 结论 | 依据/残留 |
|---|---|---|
| B1 触发事实 | **关闭** | `ADR:6` 已改为多组订单缺组→`split orders require after-sale items`；`ADR:22` 明确一组一 shipment；仍建议把“第二笔（另一组）”改为“首笔（另一组）”，因为多组缺组时首笔即失败（非阻断）。 |
| B2 历史/兼容 | **关闭** | `ADR:32,54,107` 单组整单、多组 fail-closed、历史 owner/expiry；`ADR:69-72` registry 不收紧、consumer fail-closed、owner/expiry；`§3.4` 与 `§7` 一致（单组整单=组，多组缺组 Permanent+DLQ 告警；`consumer.go:118-130` 确有 Error 日志 + DLQ）。 |
| B3 reopen/幂等 | **关闭** | `ADR:31,53` 新 dispute_id 新键；`ADR:44` 行/额度不足→Invalid→Permanent+告警、不重复退款；`§5` 表覆盖 reopen/重复。仅注记：无 dispute_id 旧事件键从既有代码 `DISPUTE:<order>:<shipment>` 改为 `DISPUTE:S:<shipment>`；CHAIN-02 未合入，暂无存量行，但回滚/重放语义未写（非阻断）。 |
| B4 金额/组行 | **未关闭** | B4a：`ADR:39-40` quantity=订单行数量、amount=Σ `line_paid_cent`（全量），与 INV-47/AC-64 的“行剩余”冲突；有历史部分售后时 `validateAgainstOrder` 直接拒绝剩余争议（见 R2.2）。B4b：`ADR:42,18` 运费引 AC-52/“不覆盖分摊”，与既有 INV-47/AC-64 的组运费 hold/168h 补退不一致（见 R2.3）。 |
| B5 registry/contracts | **关闭（有注记）** | `ADR:69,80` 不新增必填；`shipmentEvent` 增 `dispute_id/resolved_at_unix`；`docs/contracts.md:193-194` 列入。注记：ADR 应明确这是对 ADR-0005 §18.8 registry required 的**延后**（owner/expiry 已有），否则读者会认为 §18.8 已立即满足。 |
| B6 崩溃窗口/映射 | **未关闭** | `ADR:57-65` 的 5 行是 producer/consumer/worker 崩溃，不是宪法附录 B 的五类（缺取消/确认竞态、重复/乱序、外部重放缺失）；列出的行 owner/恢复与 outbox/worker 机制一致（见 R2.4）。 |
| B7 文档/流程 | **未关闭** | `ADR:84` 声明 plan/evidence/台账重置，`evidence/evidence.md` 已改；但 `plan.md:6,29,56-57` 仍写“无新契约/金额=已支付”、`tasks.md:1-5` 仍是旧 T1–T4；§8 无测试行（见 R2.5）。 |

## R2.2 B4a — 金额/数量口径仍违 INV-47/AC-64（资金/AC-58）

**位置**：`docs/adr/0014-dispute-resolved-group-scope.md:39`（quantity=订单行数量）、`:40`（amount=Σ `line_paid_cent`）、`:44`（行数量/额度不足→Permanent）。

**违反**：INV-47（`specs/0002-payment-settlement-admission/spec.md:143`：每笔组级退款“行级 ≤ 行剩余可退额”）；AC-64（`spec.md:378`：商品金额 = 本次退货数量 × 行实付，**封顶行剩余可退额**；`:229` 组剩余商品额度=Σ 行剩余；`:262` 部分组只退剩余部分）；AC-58（争议成立→进入售后）。

**事实/可达性**：

- `validateAgainstOrder` 按行累计**非 REJECTED** 售后数量：`existing + item.Quantity > line.Quantity` 即 `InvalidArgument`（`internal/services/aftersales/service.go:204-215`）；`computeLineRefunds` 再按 `refunded/pending` 剩余数量拒绝（`refund_lines.go:80-83`）。
- ADR:39 明确 quantity=**订单行数量**（不是剩余）。同一组行若已有部分普通售后（例如 2 件中已退 1 件），争议后按 2 件提交 → 2 > 剩余 1 → `InvalidArgument` → `consumer.Permanent` + DLQ（`dispute_consumer.go:52-55`），剩余 1 件永远不进售后；这不满足 AC-58 的“进入售后/退款流程”，也违反 INV-47/AC-64 的行剩余口径。
- ADR:40 的 amount=Σ **全量** `line_paid_cent` 同样不是“行剩余”；即使未来放宽数量校验，也会高估剩余可退。
- 对**干净组**（无历史售后）确实可落地：quantity=订单行数量=剩余，amount=组行实付，`amount_cent`（请求）与 `effective_amount_cent`（账本计算）相等（`service.go:319-320`）；问题只在有历史部分售后的可达态。
- ADR:44 把“行数量或额度不足”一律归为 reopen/重复的终态，但**首次争议 + 此前普通部分售后**并不是 reopen；ADR 未把它列为已知限制，也没有 owner/expiry。

**结论**：B4a 未关闭。要么按 INV-47/AC-64 使用“行剩余数量/剩余行金额”（并保留 `amount_cent`/`effective_amount_cent` 的定义），要么由人类批准修订 INV-47/AC-64/AC-58 并明确声明该限制；当前 ADR 以“全量行”与已批准不变量冲突，不能 PASS。

## R2.3 B4b — 运费引 AC-52 且“不覆盖分摊”与既有 INV-47/AC-64 不一致（资金）

**位置**：`docs/adr/0014-dispute-resolved-group-scope.md:42`（运费）、`:18`（非目标“不覆盖拆单的运费分摊”）。

**违反**：INV-47（`spec.md:143`：`UNDETERMINED` 商品照退、运费挂起 ≤168h，后置补退同组）；AC-64（`spec.md:378-388`：`UNDETERMINED` 商品部分照退、运费挂起、168h 后默认 `MERCHANT_WAREHOUSE` 同组补退）。

**事实**：

- AC-52 是 **SYSTEM 缺货退款**（`spec.md:265-268`），不是普通收货后争议售后；ADR:42 用 AC-52 作为争议运费的“另行判定”依据，引用错误。
- 现有 `CreateAfterSale` 在 `FreightResponsibilityEnabled` 打开时，对已离仓的 `REFUND_ONLY`（争议默认责任 `UNDETERMINED`）会计算**组运费 share** 并写 `after_sale_freight_holds`（`service.go:279-290,368-374`；`responsibility.go:215-251`）；168h worker 会把该 held 运费按 `MERCHANT_WAREHOUSE` 补退（`workers.go:547`；`responsibility.go:287-311`）。
- 该开关默认 false（ADR-0005:968；`config.go:110-113,640`），关闭时“未发货全额、其余不退”的旧口径不产生争议运费；打开后争议售后**确实**产生组运费分配/hold/补退。ADR 的“争议退款不含运费/不覆盖拆单的运费分摊”只在 amount 字段层面成立，未说明既有 hold/补退与开关；与“不覆盖分摊”的表述冲突。
- 若业务意图是“争议完全不退运费”，现有代码路径（开关打开时）会 hold/补退，ADR 必须说明如何抑制；若意图是“按既有 INV-47/AC-64 另行处理”，应改引 INV-47/AC-64 并声明 amount 不含运费但 hold/补退保留。当前两种都没写清。

**结论**：B4b 未关闭；资金口径不能按 ADR 直接实现/验收。

## R2.4 B6 — §6 的 5 个窗口不是附录 B 的五类（契约完整性）

**位置**：`docs/adr/0014-dispute-resolved-group-scope.md:57-65`。

**违反**：宪法附录 B（`constitution.md:75`：本地提交后、RPC 成功后、重复/乱序、取消/确认竞态、外部重放缺失 + 恢复所有者）；ADR 模板 `docs/adr/template.md:26-34`。

**事实**：

- §6 的 5 行分别是：producer 写 outbox 前、outbox 已提交/NATS 未投递、consumer 建单事务未提交、售后单已建/worker 未审批、退款执行崩溃。它们与 outbox/worker 机制**一致**（`outbox.go:56-95` relay；`consumer.go:90-130` 重试/DLQ；`after_sale_refund_tasks` 测试见 `review_task_integration_test.go:46`；退款 worker），第 3 项问答就此而言成立。
- 但它们**替代**了附录 B 的五类：缺 **取消/确认竞态**（`delivery.go:397-404` 的 `ConfirmReceipt` 未决争议守卫、`:748-786` 的 `ResolveReceiptDispute` UPHELD/REJECTED/receipt 分支；争议 UPHELD 不写 receipt，可能与确认/自动确认交错）；缺 **重复/乱序**（`consumer` 把 `InvalidArgument` 一律 `Permanent`，`dispute_consumer.go:52-55`；`GetOrder` 投影滞后/乱序时会把可重试状态永久 DLQ，ADR 未定义）；缺 **外部重放缺失**（outbox `published_at` 后的消息丢失/保留期外的重放，ADR 未给恢复所有者）。
- 既有 ADR 对不适用场景会显式写“不适用/沿用既有 owner”（ADR-0013:67-69；ADR-0005:1619-1620）；本 ADR 既未用五类，也未声明不适用/沿用。

**结论**：B6 未关闭；§6 需按附录 B 五类补齐（可保留现有行作为额外窗口），或逐类声明不适用并引用既有 owner；否则 R3 契约 DoD 不成立。

## R2.5 B7 — plan/tasks 未重置、§8 无测试行、台账重复

**位置**：`docs/adr/0014-dispute-resolved-group-scope.md:84`；`docs/implementation/PAY-AC58-CHAIN-02/plan.md:6,29,56-57`；`tasks.md:1-5`。

**违反**：AGENTS §2.1 第 3/4 步与 2-FAIL 停止/分类/重置；`implement` 只读 tasks（AGENTS §7）；ADR §8 对 plan/evidence/台账的重置声明必须与实际一致。

**事实**：

- `evidence/evidence.md` 已标注“已被 ADR-0014 重置”；但 `plan.md:6` 仍是“无新契约”、`:29` 仍是“金额=已支付”、`:56-57` 的 known limitation 仍是旧多组口径；`tasks.md:1-5` 仍是 T1–T4（消费者/ wiring/旧测试/证据），没有 ADR-0014 的组 items、缺组 fail-closed、reopen/legacy 分支、registry/ contracts 同步、测试任务。round-2 台账条曾称“plan/evidence 已标注”，对 plan/tasks 不成立。
- ADR §8 无**测试**行：需要覆盖 `dispute_consumer_test.go`（组 items/金额、缺组 fail-closed、reopen/重复、单组回退）、`fulfillment/delivery_integration_test.go`（producer 带组）、`platform/events`（可选字段 + `docs/contracts.md`）、`internal/integration/ac58_chain_test.go`（端到端）；当前 §8 只列 producer/consumer/contracts/registry/spec/CHAIN-02。
- 台账顶部出现两条 ADR-0014 条（作者 round-2 待审 + 本轮 round-1 FAIL）；审查者已合并为一条（见台账），避免运行状态双源；此条本身不再是 blocker。

**结论**：B7 未关闭；在人类批准/实现前必须把 plan/tasks 改成 ADR-0014 口径并登记测试，否则实现会按旧任务继续。

## R2.6 任务书 5 问回答

1. **7 条是否关闭/新矛盾**：B1/B2/B3/B5 关闭；B4/B6/B7 未关闭。§3.4（单组整单、多组缺组 fail-closed）与 §7（registry 不收紧、consumer fail-closed、收口 2026-12-31）**一致**，未发现两者互相矛盾；新矛盾集中在 B4a（全量行 vs INV-47/AC-64 行剩余）、B4b（AC-52 vs INV-47/AC-64 运费 hold）、B6（窗口分类）、B7（plan/tasks）。
2. **金额口径可实现性**：干净组可落地（`validateAgainstOrder` + `amount_cent`/`effective_amount_cent` 在 `service.go:319-320` 自洽；`effective` 由账本、`amount_cent` 为请求值）；有历史部分售后的组**不可**按 ADR:39 落地（B4a）；运费按开关可能产生组 hold/168h 补退（B4b），ADR 未定义。
3. **§6 owner/恢复与 outbox/worker**：现有 5 行的 owner 与 `outbox` relay、NATS consumer（Error+DLQ）、`after_sale_refund_tasks` 退款 worker 一致；缺的是附录 B 五类中的取消/确认竞态、重复/乱序、外部重放缺失（B6）。
4. **§8 影响面**：producer/consumer/contracts/registry/spec/CHAIN-02 已列；**漏测试**；plan/tasks 未实际同步（B7）；`docs/contracts.md` 已列。
5. **SPEC-0002 文本**：AC-58 正文语义不需要改（争议成立→售后，不规定金额）；但 ADR:39-40 的“全量行”若作为业务口径，需要修订 INV-47/AC-64（当前 ADR 未声明、也无人类批准），否则应按 INV-47/AC-64 的“行剩余”；AC-58 仍 `有引用`，§15.1 证据在代码阶段补“按组”分支。

## R2.7 结论

**FAIL（round 2/2；4 blocker：B4a、B4b、B6、B7）。** B1/B2/B3/B5 已关闭；组方向与缺组 fail-closed 可落地。剩余阻断均为资金/契约完整性：金额/数量未按 INV-47/AC-64 的行剩余口径（B4a），运费引用 AC-52 且与既有 INV-47 hold/补退不一致（B4b），§6 不是附录 B 五类（B6），plan/tasks/测试未重置（B7）。

R3 契约 2-FAIL 停止；契约 PASS 后仍需人类批准才转 **Accepted**。本裁决不批准实现/合入/Release，AC-58 仍 `有引用`。

**release_status: NOT RELEASE**

# Round 3（2026-11-29，head `9d9749f`；人类授权重置后）

| 项 | 值 |
|---|---|
| change_id | `ADR-0014` |
| 级别 / 阶段 / 风险层 | 契约变更 / **Spec** / **R3**（作者声明；未升级） |
| 任务书 base..head | `a2a77dd..9d9749f`（ADR `2ff46a5`；`9d9749f` 重置 CHAIN-02 plan/tasks/evidence） |
| 审查时 HEAD | `9d9749f2a07b2c8c311818fdc827122cf6c4fa40` |
| 审查者 | `reviewer-adr-0014`（未参与写作；只读；只新增本段并更新台账） |
| 裁决 | **FAIL（1 blocker）** |
| release_status | **NOT RELEASE**；契约 PASS 后仍需人类批准才转 Accepted |
| 审查范围 | ADR-0014 v3 全文；ADR-0005 §18.8；SPEC-0002 AC-58/AC-64/INV-47；`service.go:204-215`、`refund_lines.go`、`responsibility.go`、`workers.go`；CHAIN-02 plan/tasks/evidence/台账 |
| 未覆盖 | Spec 阶段未跑测试/未改代码（宪法 11）；未审 ADR-0005 其余事件行；Payment 退款执行/CHAIN-03 不在本 ADR |

## R3.0 摘要

**B1、B2、B4a、B4b、B5、B6、B7 均关闭；B3 因 round-3 改写回退了“无 `dispute_id` 旧事件”的幂等键回退，重开为 B3R（1 blocker）。** 其余为注记（金额公式的 1 分精度、§6 行 2 的标签/行 3 的瞬态、旧 `evidence/review.md` 的历史措辞）。

## R3.1 逐条核验

| 条目 | 结论 | 依据/残留 |
|---|---|---|
| B1 触发 | **关闭** | `ADR:6` 改为多组缺组、另一组无单；`ADR:22` 一组一 shipment。 |
| B2 历史/兼容 | **关闭** | `ADR:32,54,110` 单组整单剩余/多组 fail-closed/owner+expiry；`ADR:70-72` registry 不收紧、consumer fail-closed、收口 owner/expiry；`§3.4` 与 `§7` 一致。 |
| B3 reopen/幂等 | **未关闭（B3R）** | `ADR:31` 只定义 `DISPUTE:<dispute_id>`；`round 3` 删除了 round-2 的 `DISPUTE:S:<shipment>` 回退；`ADR:70-71` 又称旧事件单组可消费，而旧事件可能无 `dispute_id`（`dispute_id` 在 registry 非必填），此时键为空/`DISPUTE:0`，所有旧事件碰撞。见 R3.2。 |
| B4a 剩余/金额 | **关闭**（有注记） | `ADR:40` quantity=行剩余，与 `service.go:204-215` 同口径；`:41` 剩余 0 不建单+成功告警；`:42` amount 按 AC-64/§6.3；`:43` effective 由账本。注记：`:42` 的分数式与 `computeLineRefunds`（`refund_lines.go:84-91`，`unit=linePaid/lineQty` + 末笔补差）在除不尽时可能差 1 分，应以 AC-64/既有计算器为准（见 R3.3）。 |
| B4b 运费 | **关闭** | `ADR:44` 删除 AC-52，改引 INV-47/AC-64 的组 hold/168h 补退，受 `freightResponsibilityEnabled` 开关；与 `responsibility.go:215-251`、`workers.go:547`、`service.go:279-290,368-374` 一致。 |
| B5 registry/contracts | **关闭**（有注记） | `ADR:70,81` 不新增必填；`shipmentEvent` 增 `dispute_id/resolved_at_unix`；`docs/contracts.md:193-194`。注记：ADR-0005 §18.8 的 registry required 被延后，应显式写“延后”而非只写“不收紧”（非阻断）。 |
| B6 五窗口 | **关闭**（有注记） | `ADR:58-66` 已含本地提交后/RPC 成功后/重复、乱序、延迟/取消、确认竞态/外部重放缺失；owner 与 outbox relay、consumer、Fulfillment 一致。注记：行 2 实际是 consumer 本地提交后（RPC 成功窗口由行 1 的 Fulfillment RPC/outbox 覆盖）；行 3 未覆盖“order 投影滞后”的瞬态；行 4 的“Fulfillment 行 CAS”是既有守卫的概括（非阻断）。 |
| B7 文档重置 | **关闭**（有注记） | `plan.md`/`tasks.md`/`evidence.md` 已按 ADR-0014 重置；`§8` 有测试行 `TestAC58MultiGroupCreatesPerGroupAfterSale` 等；`grep` 旧口径只命中历史 `evidence/review.md:100,170`（round 1/2 审查记录，非当前证据；建议标注历史）。 |

## R3.2 B3R — 旧事件无 `dispute_id` 时幂等键未定义（跨版本/资金）

**位置**：`docs/adr/0014-dispute-resolved-group-scope.md:31`（只定义 `DISPUTE:<dispute_id>`）、`:70-71`（旧事件单组可消费）、`:110`（历史无组）；`ADR:52-53` 只覆盖“同 `dispute_id` 重复投递/同 shipment 新 id”。

**违反**：AC-58/INV-42 的幂等；`§7` 的旧事件兼容声明；round-2 已关闭的 B3。

**事实**：

- `dispute_id` 在 `§7`/registry 中**非必填**（`ADR:70` 不新增必填）；旧 producer 事件可无 `dispute_id`。
- `ADR:31` 只给 `DISPUTE:<dispute_id>`；无 `dispute_id` 时键为 `DISPUTE:0`（或空），所有旧事件共享同一键：第一张单之后的旧事件被 `findByClientRequest` 当作同一请求返回，**不同 shipment/争议无售后单**；若实现改为不回退则无键可用。
- round-2 草案明确有 `DISPUTE:S:<shipment_no>` 回退；round-3 删除该回退，但 `§7` 仍承诺旧事件单组可消费，形成回退。
- 现有代码 `internal/services/aftersales/dispute_consumer.go:109-118` 的 `disputeAfterSaleKey` 有 `DISPUTE:<order>:<shipment>` 回退，可作为实现参考；ADR 未声明保留，plan/tasks 也无该分支。

**可达性**：滚动/历史窗口内，旧 producer 的 `shipment.dispute_resolved`（无 `dispute_id`）仍会进入 consumer；单组订单按 `§3.4` 走整单剩余并建单，键冲突即丢单。

**结论**：B3R 是真实 blocker。必须在 §3.3/§5/§7/§11 明确无 `dispute_id` 旧事件的幂等键回退（保留既有 `DISPUTE:<order>:<shipment>` 或 round-2 的 `DISPUTE:S:<shipment>`），并说明与 reopen 的边界；否则不能 PASS。

## R3.3 非阻断注记

1. **B4a 金额分数式**：`ADR:42` 的 `line_paid_cent × 剩余数量 / 行数量` 在除不尽时与 `computeLineRefunds` 的 `unit*remaining + (linePaid - unit*lineQty)`（`refund_lines.go:84-91`）可能差 1 分；`amount_cent` 是请求值、`effective_amount_cent` 是账本值（`service.go:319-320`），实际退款以 effective 为准。建议实现直接复用既有计算器/AC-64，避免新公式；不阻断。
2. **B6 行 2**：`ADR:63` 的“RPC 成功后崩溃（consumer 建单已提交、ack 前）”实际是 consumer 本地提交后；Fulfillment RPC 成功后（outbox 已提交）由行 1 覆盖。建议改标签或补一行；不阻断。
3. **B6 行 3**：`ADR:64` 的“重复/乱序/延迟”未覆盖 `GetOrder`/order 投影滞后导致的 `FailedPrecondition`→Permanent（`dispute_consumer.go:52-55`）；若该状态可瞬态出现，应在行 3 说明重试/告警边界；不阻断（事件来自已收货 shipment，order 通常已 PAID+）。
4. **B6 行 4**：`ADR:65` 的“Fulfillment 行 CAS”是 `ConfirmReceipt`/`CancelIfCreated` 既有守卫的概括；`ResolveReceiptDispute` 锁 `delivery_disputes` 行，非同一行 CAS；消费者不写 Fulfillment 的部分成立；不阻断。
5. **B5 延后**：ADR-0005 §18.8 的 registry required 被 `ADR:70` 延后；应显式写“§18.8 的 required 对本事件延后至收口评估”，避免读者误判已满足；不阻断。
6. **B7 历史审查**：`docs/implementation/PAY-AC58-CHAIN-02/evidence/review.md:100,170` 仍含“金额=已支付”等 round 1/2 措辞；该文件是历史审查记录，`evidence.md` 已声明旧实现废弃；建议加“历史，不再作为证据”标注；不阻断。
7. **AC-58/§15.1**：AC-58 正文语义不变（`spec.md:303-304`）；§15.1 证据行（`spec.md:1098`）在代码阶段补“按组/剩余”分支；当前仍 `有引用`，本 ADR 不升级。

## R3.4 任务书 5 问回答

1. **B4a/B4b 与现有实现**：B4a 的 quantity=行剩余与 `service.go:204-215` 一致，剩余 0 不建单；amount 以 AC-64/账本为准（分数式注记）；`effective` 由 `after_sale_amount_ledger` 计算。B4b 与 `responsibility.go`/`workers.go` 的 hold/168h 及 `freightResponsibilityEnabled` 开关一致；AC-52 已删除。
2. **§6 五窗口**：五类已覆盖；owner/恢复与 outbox relay、consumer、Fulfillment 一致；行 2 标签、行 3 瞬态、行 4 CAS 为注记。
3. **§8/CHAIN-02 文档**：plan/tasks/evidence.md 已重置；§8 有测试行；`grep "金额=已支付"/"无新契约"` 只命中历史 `evidence/review.md`（历史审查，非当前证据）；无旧口径残留于 plan/tasks/evidence.md。
4. **SPEC-0002 文本**：AC-58 正文不需要改；B4a 已对齐 INV-47/AC-64 的行剩余；§15.1 证据在代码阶段补“按组/剩余”。
5. **人类批准三点**（作者将在 PASS 后列）：ADR 状态转 Accepted、AC-58 维持 `有引用`、CHAIN-02 重置范围（plan/tasks/evidence）。本审查者不代替人类批准。

## R3.5 结论

**FAIL（round 3；1 blocker：B3R）。** B1/B2/B4a/B4b/B5/B6/B7 已关闭（B4a/B6/B7 带非阻断注记）；B3R 为旧事件无 `dispute_id` 的幂等键回退缺失，属跨版本/资金缺口，必须修复后才能 PASS。契约 PASS 后仍需人类批准，ADR 才转 Accepted；本裁决不批准实现/合入/Release，AC-58 仍 `有引用`。

**release_status: NOT RELEASE**

# Round 4（2026-11-30，head `d78d731`；人类授权）

| 项 | 值 |
|---|---|
| change_id | `ADR-0014` |
| 级别 / 阶段 / 风险层 | 契约变更 / **Spec** / **R3** |
| 任务书 base..head | `a2a77dd..d78d731`（ADR `3dd5386` + `d78d731`；CHAIN-02 重置 `9d9749f`） |
| 审查时 HEAD | `d78d73196fb97735096272215624059087c468ae` |
| 审查者 | `reviewer-adr-0014`（未参与写作） |
| 裁决 | **PASS（0 blocker；8 非阻断注记）** |
| release_status | **NOT RELEASE**；契约 PASS 后仍需人类批准才转 Accepted |
| 审查范围 | ADR-0014 v4 全文；ADR-0005 §18.8；SPEC-0002 AC-58/AC-64/INV-47；`service.go:204-215`、`refund_lines.go`、`responsibility.go`、`workers.go`、`dispute_consumer.go:109-118`；CHAIN-02 plan/tasks/evidence/台账 |
| 未覆盖 | Spec 阶段未跑测试/未改代码（宪法 11）；未审 ADR-0005 其余事件行；Payment 退款执行/CHAIN-03 不在本 ADR |

## R4.0 摘要

**PASS。** B3R 已关闭：`ADR:31` 恢复 `DISPUTE:<dispute_id>` 主键 + `DISPUTE:S:<shipment_no>` 旧事件回退；`ADR:54` 增加旧事件行；`ADR:72` 写兼容窗口；`ADR:112` 给 owner/expiry。§4 的 `amount_cent` 改为“以既有 `computeLineRefunds` 为准，不另写舍入”；§6 五窗口按附录 B 澄清。B1/B2/B4a/B4b/B5/B6/B7 无回归。以下 8 条为**非阻断注记**（不改变 PASS）。

## R4.1 B3R 关闭核验

- `ADR:31`：主键 `DISPUTE:<dispute_id>`；旧 producer 无 id → `DISPUTE:S:<shipment_no>`；不同 shipment 不碰撞；同一 shipment 重复事件归并。
- `ADR:54`：§5 增加“旧事件无 dispute_id”行；`ADR:72`：§7 兼容窗口；`ADR:112`：§11 owner `lead`/expiry 2026-12-31，新 producer 齐全后不再产生。
- **与现实现比较（任务书 Q1）**：现 `dispute_consumer.go:109-118` 的回退是 `DISPUTE:<order>:<shipment>`（≤64，超长 sha256 缩写），ADR 是 `DISPUTE:S:<shipment_no>`。**两者不一致**。当前 CHAIN-02 实现是 2-FAIL 停止、NOT RELEASE、未合入；没有生产 `after_sales` 行，因此不构成生产 blocker。但新实现必须**统一采用 ADR 的 `DISPUTE:S`**（或保留旧键并对旧行做 alias/迁移）；`§7` 的“回滚”应说明跨键行为。此条为非阻断注记（R4.3-1）。
- 结论：B3R 的“无键可用/所有旧事件 `DISPUTE:0` 碰撞”已消除；兼容窗口、owner/expiry 已写；**B3R 关闭**。

## R4.2 回归核验（round 3 已关闭项）

| 条目 | 结果 | 依据 |
|---|---|---|
| B1 触发 | 无回归 | `ADR:6,22` 多组缺组、一组一 shipment。 |
| B2 历史/兼容 | 无回归 | `ADR:32,54,111` 单组整单剩余/多组 fail-closed/owner+expiry；`§3.4` 与 `§7` 一致。 |
| B4a 金额/数量 | 无回归 | `ADR:40` 行剩余（`service.go:204-215`）；`:41` 剩余 0 不建单+告警；`:42` **以 `computeLineRefunds` 为准**（`refund_lines.go`，不再写独立分数式）；`:43` effective 由账本。 |
| B4b 运费 | 无回归 | `ADR:44` INV-47/AC-64 组 hold/168h，受 `freightResponsibilityEnabled`；`responsibility.go:215-251`、`workers.go:547`、`service.go:279-290,368-374` 一致；无 AC-52。 |
| B5 registry/contracts | 无回归 | `ADR:71,82` 不新增必填；`shipmentEvent` 增 `dispute_id/resolved_at_unix`；`docs/contracts.md:193-194`。 |
| B6 五窗口 | 无回归 | `ADR:63-67` 本地提交、consumer 本地提交、重复/乱序/延迟、取消/确认、外部重放；owner 与 outbox/consumer/Fulfillment 一致。 |
| B7 文档 | 无回归 | `plan.md`/`tasks.md`/`evidence.md` 已重置；`§8` 有测试行；旧 `evidence/review.md:100,170` 为历史审查记录。 |

## R4.3 非阻断注记（8）

1. **幂等键与现 draft 不一致**：ADR `DISPUTE:S:<shipment_no>` vs `dispute_consumer.go:109-118` 的 `DISPUTE:<order>:<shipment>`。新实现须用一个键；若保留旧行/回滚，需 alias/迁移；当前 draft NOT RELEASE、无生产行，故非阻断。
2. **§6 行 3 “不读滞后的 Order 投影”**：`items/line_paid/quantity` 仍来自 `GetOrder`（`service.go:204-215`），只有**行剩余**以 AfterSales 账本为准；建议把行 3 写成“剩余用账本、行快照用 Order；order 状态滞后按 §3.4/允许状态处理或重试”。非阻断。
3. **§6 行 4 “Fulfillment 行 CAS/状态机”**：`ConfirmReceipt` 锁 `shipments`（`delivery.go:397-404`），`ResolveReceiptDispute` 锁 `delivery_disputes`（`:748-786`），不是同一行 CAS；消费者确实不写 Fulfillment，owner=Fulfillment 既有守卫；建议措辞为“既有 Fulfillment 守卫/状态机”。非阻断。
4. **§6 行 1/2 标签**：行 1 覆盖 Fulfillment 本地提交 + RPC 成功后（outbox）；行 2 是 consumer 本地提交后；五类仍覆盖。非阻断。
5. **§6 行 5 外部重放**：恢复依赖 Fulfillment 查询/人工重放；无自动 re-drive 机制，owner 为 operator；可接受，建议在 runbook 落操作。非阻断。
6. **B5 ADR-0005 §18.8 延后**：`ADR:71` 不收紧 registry；应显式写“§18.8 的 required 对本事件延后至收口评估（owner/expiry）”，避免误判已满足。非阻断。
7. **B7 历史审查措辞**：`docs/implementation/PAY-AC58-CHAIN-02/evidence/review.md:100,170` 仍含“金额=已支付”等 round 1/2 措辞；`evidence.md` 已声明旧实现废弃，建议给 `review.md` 加“历史”标注。非阻断。
8. **ADR 头 “round 3”**：`docs/adr/0014...md:3` 仍是 round 3；本轮 round 4 后应更新为 round 4/日期（人类批准前）。非阻断。

## R4.4 任务书 Q1–Q3

1. **B3R/回退键**：B3R 关闭；回退键**不与现 draft 完全一致**（见 R4.3-1），但当前 draft 未合入/NOT RELEASE、无生产行，故非阻断；新实现必须统一到 ADR 键或迁移。
2. **§5 旧事件行 vs §7**：一致——旧事件无 id → `DISPUTE:S`（同 shipment 1 张）；新 id reopen → 新单；旧事件下 reopen 会归并（`ADR:112` 已写 owner/expiry）。未发现新矛盾。
3. **无回归**：B1/B2/B4a/B4b/B5/B6/B7 均保持关闭；仅 R4.3 注记。

## R4.5 结论

**PASS（0 blocker；8 非阻断注记）**。B3R 关闭；B1/B2/B4a/B4b/B5/B6/B7 无回归；§4 金额以既有 `computeLineRefunds`/INV-47/AC-64 为准，§6 五窗口与附录 B 对齐，CHAIN-02 plan/tasks/evidence 已重置，§8 含测试行。

**人类批准点（供 lead 整理）**：
1. ADR-0014 `Proposed` → `Accepted`（契约批准）。
2. AC-58 维持 `有引用`，不升级 `已验证`；§15.1 证据在代码阶段补“按组/剩余”。
3. CHAIN-02 重置范围（plan/tasks/evidence 按 ADR-0014；实现与证据另行 R3 代码审查）；`release_status: NOT RELEASE`，合入/Release 由人类决定。

契约 PASS 后仍需人类批准，ADR 才转 Accepted；本裁决不批准实现/合入/Release。

**release_status: NOT RELEASE**
