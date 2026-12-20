---
id: SPEC-0030
title: fulfillment — as-is canonical module contract
status: approved
version: 1.0.0
updated_at: 2026-12-20
owner: lead
approved_by: human
approved_at: 2026-12-20
release: FULFILLMENT-CANONICAL-01-R1
domain: fulfillment
change_id: FULFILLMENT-CANONICAL-01
base: 19c2c03
backfill: true
supersedes: ["SPEC-0002 AC-21", "SPEC-0002 AC-22", "SPEC-0002 AC-35", "SPEC-0002 AC-37", "SPEC-0002 AC-57", "SPEC-0002 AC-58", "SPEC-0002 AC-59"]
adr: ["0005", "0007", "0014", "0026"]
---

# SPEC-0030 — fulfillment（as-is canonical，approved v1.0.0）

> **approved 2026-12-20（human）**：Release `FULFILLMENT-CANONICAL-01-R1`；`approved_by: human`。本文件按 `docs/guides/spec-backfill.md` 从 HEAD `19c2c03` 的代码/迁移/测试/ADR 回填，经独立契约复审 `review-fulfillment-canonical` CONDITIONAL-PASS（2026-12-20；`.tmp/review/FULFILLMENT-CANONICAL-01/REVIEW.md`，不提交）后由 human 按 **as-is** 批准为 fulfillment canonical。20 条 `FULFILL-AC-*` 全部保持 `未验证`、审查者/日期 `—`；本 Release 不构成 AC verified，也不声称所有缺陷已修——未关闭 known limitation 见 §8 与 §10。
>
> **Authority split（human 2026-12-20 批准）**：SPEC-0030 是 fulfillment（运单/轨迹/签收证据/自动确认/收货争议/取消及退款准入消费者/结算消费者开关/carrier）的唯一长期权威；SPEC-0002 保留 Order 支付结算、发货许可（`AuthorizeShipment`）、退款准入等 Order 侧规则，其 fulfillment-specific 7 条旧 AC 已标 `historical`、`SHIPMENT_CANCELLED` 旧条款已标 `historical/superseded`（见本文件 §4.1）。[SPEC-0001](../0001-fulfillment-quantity-split/spec.md) 保留 `historical`，仅作溯源；其 §17 AC 状态表不是 current evidence。来源、差异与未知见 [research.md](research.md)。

## Change delta

| operation | canonical reference | 变化 | 结果 |
|---|---|---|---|
| ADDED | SPEC-0030（本文件，fulfillment as-is canonical v1.0.0） | fulfillment domain canonical：CreateShipment/Ship/Receive/ConfirmReceipt、轨迹/异常/carrier、T+1/T+7 自动确认、收货争议与 SLA、取消/退款准入消费者、order.paid/settled 自动建单、结算 switch 启动门、读接口；20 条 FULFILL-AC 全部 `未验证` | approved 2026-12-20（human）；Release `FULFILLMENT-CANONICAL-01-R1` |
| MODIFIED | SPEC-0002 §15.1 AC-57/58/59、§15.2 AC-21/22/35/37 | 7 条 fulfillment-specific 旧 AC 行状态 → `historical`（原 check refs 与 evidence 原文保留）；SPEC-0002 加 supersede 指针与 AC supersession history 表；其它 AC 状态不改 | superseded by SPEC-0030 §4 / §4.1（human 2026-12-20） |
| MODIFIED | SPEC-0002 §4.2 AC-48 条、§5.2、§5.6 `SHIPMENT_CANCELLED` | 追加 historical/superseded 指针：当前实现为通用 `FAILED_PRECONDITION`，见 SPEC-0030 FULFILL-AC-05 / G11 / G2；历史文字保留 | superseded by SPEC-0030；旧 `SHIPMENT_CANCELLED` 码未实现（G2） |
| MODIFIED | SPEC-0002 frontmatter / 顶部 | 加 `partial_superseded_by: SPEC-0030` 与 fulfillment authority split 说明；`superseded_by: null` 保留（整个 spec 未被替代） | 2026-12-20 |
| MODIFIED | SPEC-0030 §7 / §8 G11 | G11 CLOSED 2026-12-20（human authority split approved）；§7 权威兼容改为已批准状态 | closed 2026-12-20 |
| MODIFIED | SPEC-0030 §8 G2 | 同步 `SHIPMENT_CANCELLED` 旧契约 historical/superseded 与当前 generic `FAILED_PRECONDITION` 实现事实 | 2026-12-20 |
| MODIFIED | specs/README.md canonical inventory | 新增 fulfillment → SPEC-0030 canonical（approved 2026-12-20；20 AC 未验证）；删除“fulfillment 无 canonical”条目；SPEC-0002 备注同步 fulfillment-specific historical | 2026-12-20 |

## 1. 目标 / 非目标

**目标**：钉住 fulfillment 当前必须为真的运单、轨迹、签收证据、自动确认、争议、取消/退款准入消费者、结算消费者开关与 carrier 管理行为，作为后续 change 的 canonical 基线。

**非目标**：
- 不重定义 Order 生命周期/组投影/发货许可/退款准入（SPEC-0001/0002/0018）、拆量/分配/库存（SPEC-0028、ADR-0005/0048）、售后流程/责任/退款金额（SPEC-0023）、退款编排/打款（ADR-0026、SPEC-0016）。除按 human 2026-12-20 批准的 authority split 把 SPEC-0002 的 fulfillment-specific 旧 AC/`SHIPMENT_CANCELLED` 条款标 `historical/superseded` 并加指针外，不修改它们的正文。
- 不定义 Gateway/Admin BFF 的路由与鉴权；不定义 carrier webhook 适配器/签名实现；不做 carrier 外呼（本服务只落库调用方给出的 carrier/tracking）。
- 不改变 proto、schema、开关或运行参数；不提出新行为。本文件不覆盖 fulfillment 之外的 canonical。

> **Authority status（human 2026-12-20 已批准，见 §8 G11）**：human 2026-12-20 批准 authority split：SPEC-0030 为 fulfillment canonical；SPEC-0002 保留 Order 支付结算/发货许可/退款准入等 Order 侧规则，其 fulfillment-specific 条款/AC 已标 `historical/superseded`（§15.2 AC-21/22/35/37、§15.1 AC-57/58/59、§4.2 AC-48 与 §5.2/§5.6 的 `SHIPMENT_CANCELLED` 旧条款；映射见 §4.1）。`SHIPMENT_CANCELLED` 当前实现仍为通用 `FAILED_PRECONDITION`（G2/G11）。本文件按 **as-is** 批准，未关闭缺陷见 §8/§10；修复另立 change。

## 2. 边界、owner、上下游

**owner：lead**（本回填 change 指定）。服务 `fulfillment`，库 `mall_fulfillment`，gRPC `:9008`，health/metrics `:9108`，入口 `cmd/fulfillment`（端口来自 deploy/compose 与 `docs/contracts.md`；进程配置由 env 提供）。

| 方向 | 对端 | 交互 |
|---|---|---|
| 上游 | Order | `GetOrder(Admin)` 校验组/仓/行；`AuthorizeShipment(order_no, shipment_no, fulfillment_group_no)` 发货许可；消费 `shop.order.paid.v1`、`shop.order.settled.v1`、`shop.order.refund_admitted.v1` |
| 上游 | AfterSales | 消费 `shop.aftersale.refund_requested.v1`（`order_no`, `group_no`, `after_sale_no`）；不写售后表 |
| 下游 | Order | **仅** `shop.shipment.created.v1`、`shop.shipment.shipped.v1`、`shop.shipment.received.v1` 被 Order consumer bind（不消费 tracked/delivered/exception/dispute.*）；Fulfillment 不写 Order 表，不判定 Order 生命周期 |
| 下游 | AfterSales | 仅 `shop.shipment.dispute.resolved.v1`（durable `aftersales-dispute-refund`）被 AfterSales 消费；Fulfillment 不写售后表 |
| 下游 | 调用方/BFF | 读写 `FulfillmentService` RPC；carrier/tracking 字段由调用方提供；BFF 无状态所有权 |
| 共享 | platform | `outbox.Relay`（main 1s tick）、`outbox.Append` 事件校验、consumer 重试/DLQ、`apperr` 映射、metrics；`outbox_events` 由各业务 tx 写 |

**边界**：Fulfillment 只拥有运单及签收/轨迹事实（SPEC-0001/0002 S6–S8 的落地）。发货许可 `NONE/CONSUMED/REVOKED` 归 Order；订单/组生命周期、退款准入结果归 Order；真实库存/预留归 Inventory；售后单、责任/金额与打款归 AfterSales/Order/Payment。Fulfillment 不拆单、不选仓、不释放库存、不处理钱（无 `_cent` 列），不取消订单。Order 是唯一发货许可裁决者；本服务只调用 `AuthorizeShipment`，不得自行判“可发”。

### 2.1 状态所有权（唯一 writer）

| 状态 / 表与字段 | 唯一 writer | 说明 |
|---|---|---|
| `shipments`（`status`, `track_status`, `carrier*`, `tracking_no`, `warehouse_id`, `fulfillment_group_no`, `shipped_at`, `delivered_at`, `delivery_source`, `exception_state`, `version`）与 `shipment_items` | fulfillment | 只经 CreateShipment/Ship/ConfirmReceipt/RecordTrackingEvent/CancelIfCreated/CancelCreatedShipment/自动确认/争议路径写；其他服务只读/消费事件 |
| `shipment_track_events` | fulfillment | `RecordTrackingEvent` 唯一写入；`(carrier_code, tracking_no, event_id)` 唯一 |
| `delivery_evidence` / `shipment_receipts` | fulfillment | `delivery_evidence` 由承运商 DELIVERED/用户确认写；`shipment_receipts` 只由用户确认、自动确认、争议裁决写；receipt 主键 `shipment_no` |
| `delivery_auto_confirm_jobs` | fulfillment | Ship/DELIVERED 创建/更新，worker 改 `PENDING/DONE/CANCELLED`、lease/attempts |
| `delivery_disputes` / `shipment_operation_cases` | fulfillment | 争议开/裁；异常案 `(shipment_no, exception_type)` upsert；不写金额/退款 |
| `carriers` / `carrier_audit_logs` | fulfillment | carrier RPC 唯一写入；audit 由 Create/Update/SetStatus 写 |
| `outbox_events`（shipment 事件） | fulfillment 业务 tx 写事件；platform relay 发布/重试/归档 | 事件与状态同 tx；`event_id` 唯一；dead-letter 归 platform |
| `settlement_switch_approvals` | 人类运维/受控迁移 | 应用只读；`VerifySettlementSwitch` 启动校验，不写、不热切换 |
| `settlement_shadow_diffs` | **当前无 writer**（schema 已建） | 影子模式未交付；见 §8 G8 |
| `shipment_events` / `shipment_change_logs` | **当前无 writer**（schema 已建） | 见 §5.4/§8 G7；`shipment_change_logs` 的 ADR 约束见 G17 |
| `orders` / 组状态 / `order_shipping_permits` / `order_refund_admissions` | Order | Fulfillment 不写；只调用 `AuthorizeShipment` 并消费/写入自己的运单事实 |
| `after_sales*` / 售后责任与金额 | AfterSales | Fulfillment 只消费 refund-requested；不写 |
| `inventory_*` / 预留 | Inventory | Fulfillment 不读不写库存表 |

### 2.2 状态机

```text
shipments.status: CREATED --Ship--> SHIPPED --ConfirmReceipt/AUTO_T1/AUTO_T7--> RECEIVED
                  CREATED --CancelIfCreated / CancelCreatedShipment--> CANCELLED
track_status:     CREATED(0) -> SHIPPED(1) -> IN_TRANSIT(2) -> OUT_FOR_DELIVERY(3) -> DELIVERED(4)（只升不降；DELIVERED 终态）
exception_state:  NONE / OPEN（异常不改变 track_status）
receipt:          无 receipt 行 -> 一行（source USER/AUTO_T1/AUTO_T7/DISPUTE_RESOLVED）；无 stored PENDING，load 以存在性派生 `receipt_state=CONFIRMED`
dispute:          OPEN -> RESOLVED_UPHELD / RESOLVED_REJECTED（resolved 后本运单不可重开）
auto_confirm job: 正常 PENDING -> DONE/CANCELLED（upsert 不复活 DONE/CANCELLED）；lease 不 fencing 时重复 worker 可把 DONE 覆盖为 CANCELLED（§3.4/G13）
```

- `Receive` RPC 已退役：永远 `FAILED_PRECONDITION`，不由客服/运营直接置签收；receipt 只能来自用户确认、自动确认、争议裁决。
- `CANCELLED` 之后不可 Ship/确认收货；`SHIPPED`/`RECEIVED` 不可被取消路径改写。
- 当前 `RESOLVED_REJECTED` 会写 `DISPUTE_RESOLVED` receipt 并发 received，但不更新 `shipments.status`（G4），因此不在上面的 status 箭头中；`track_status=DELIVERED` 只对 rank 是终态（新 DELIVERED 事件仍改版本/source/evidence，见 §3.3）。

## 3. 当前必须为真的行为

### 3.1 CreateShipment（校验、分组、幂等、carrier）

- `order_no` 去空白后必填；`fulfillment_group_no` 去空白，空→`G1`。至少一个非 nil item；`sku_id>0`、`quantity>0`；重复 SKU 合并数量和，超过 `int32` 溢出 → `INVALID_ARGUMENT`。carrier/display name 截 64、carrier_code 截 32、tracking_no 截 128 rune。
- `CARRIER_REGISTRY_ENABLED=true` 时 `carrier_code` 必须是 `carriers` 中 `enabled=1` 的行，否则 `FAILED_PRECONDITION`（details 含 `available_carriers`/`carrier_code`；空 code 也拒绝）；`carrier` 显示名空时取 registry `name`。开关关闭时不校验 carrier。`shipments.tracking_key = IF(tracking_no='' OR carrier_code='', NULL, CONCAT(carrier_code,':',tracking_no))` 唯一；同 carrier_code+tracking_no 重复 → `CONFLICT`（details 带 carrier_code/tracking_no）。空 carrier_code 的运单不生成 tracking_key，因此不参与唯一性（见 G6）。
- 通过 Order `GetOrder(Admin)` 校验（每次 Create 都需要 order client）：client nil/读取失败 → `UNAVAILABLE`（fail-closed）。订单没有 fulfillment groups 时仅接受 `G1`，否则 `FAILED_PRECONDITION`；有 groups 时 `group_no` 必须存在、`warehouse_id` 必须等于该组仓库（请求 0 或缺省取组仓；无法取到才回退 1），且每个 SKU 的请求数量不得超过该组订单行数量之和；否则 `FAILED_PRECONDITION` 且不建行。
- 新建：`shipment_no=id.Shipment()`，shipment `CREATED`（`version=1` 默认）+ shipment_items + `shop.shipment.created.v1` outbox 同一 tx；事件 payload 含 shipment_no/order_no/fulfillment_group_no/warehouse_id/carrier/carrier_code(omitempty)/tracking_no/status/items。
- 幂等键是 `(order_no, fulfillment_group_no)`（`uk_shipments_order_group`）；`shipment_no` 也唯一。已存在时返回既有 shipment；若调用传了非空 `carrier` 或 `tracking_no`，仅当既有行仍 `CREATED` 时更新 carrier/carrier_code/tracking_no/warehouse_id、`version+1`，否则不动（carrier_code-only 不触发更新）；重复 tracking → `CONFLICT`。并发插入撞唯一键（非 tracking）时回滚并读取赢家返回；读不到 → `CONFLICT`。重复调用不新建第二行、不重复 created 事件。

### 3.2 Ship / Receive / ConfirmReceipt

- **Ship**：`shipment_no` 去空白必填（`INVALID_ARGUMENT`），未知 → `NOT_FOUND`。`CANCELLED` → `FAILED_PRECONDITION`（消息 `shipment was cancelled after the group refund`；**未实现**旧 SPEC-0002 要求的 `SHIPMENT_CANCELLED` 错误码；该旧条款已 historical/superseded，实现缺口见 G2）。`SHIPPED` 重试为幂等 no-op：不要求许可、不发事件；`RECEIVED` → `FAILED_PRECONDITION`；未知状态拒绝。只有 `CREATED` 需要：registry 开时校验 carrier enabled 且 `tracking_no` 非空、需要订单 client、调用 `Order.AuthorizeShipment(order_no, shipment_no, fulfillment_group_no)`；任何拒绝/调用错误 → `FAILED_PRECONDITION`（消息 `shipping permit denied: ...`）并保持 `CREATED`；client nil → `UNAVAILABLE`。
- 成功 Ship 在行锁 tx 中：`CREATED→SHIPPED`，`track_status=SHIPPED`，`shipped_at=COALESCE(shipped_at,NOW(3))`，`version+1`，写 `T7_NO_TRACK` auto-confirm job（due=now+7d；job 与开关无关），同 tx 追加 `shop.shipment.shipped.v1`；被 Ship 与取消在行锁上串行，唯一胜者。`Receive` RPC 永远 `FAILED_PRECONDITION`。
- **ConfirmReceipt**：`shipment_no` 非空且 `user_id>0`，否则 `INVALID_ARGUMENT`；需要 Order client（缺失 `UNAVAILABLE`）；未知 shipment `NOT_FOUND`；`Order.user_id != user_id` → `FORBIDDEN`。`CANCELLED` 拒绝；状态不是 `SHIPPED`/`RECEIVED`（如 `CREATED`）→ `FAILED_PRECONDITION`（消息含 `EVENT_OUT_OF_ORDER`）；存在 `OPEN` 争议 → `FAILED_PRECONDITION`。首次成功：`INSERT IGNORE shipment_receipts(shipment_no, source='USER', evidence_ref='user:<id>')`；写 `delivery_evidence(USER_CONFIRM)`；`status=RECEIVED`、`track_status=DELIVERED`、`delivered_at=COALESCE(delivered_at,NOW(3))`、`delivery_source=IF(空,'USER_CONFIRM',原值)`、`version+1`；取消 `PENDING` auto-confirm job；同 tx 追加 `shop.shipment.received.v1`。**幂等边界**：这些前置检查（Order client、订单读取/归属、CANCELLED、status、OPEN 争议）都在 `INSERT IGNORE` 之前。仅当它们全部通过且 receipt 已存在时，`INSERT IGNORE` 影响 0 行才返回成功且不发事件；若 receipt 后存在 OPEN 争议、Order client 缺失/读取失败或归属不符，重试会先失败而不是幂等成功（G15）。receipt 本身无 stored state（load 由行存在性派生）。

### 3.3 轨迹、异常、carrier

- `RecordTrackingEvent`：`shipment_no`、`event_id` 必填；`status` 与 `exception_type` 至少一个非空；`status ∈ {CREATED,SHIPPED,IN_TRANSIT,OUT_FOR_DELIVERY,DELIVERED}`；`exception_type ∈ {REJECTED,RETURNED,LOST,DAMAGED}`；否则 `INVALID_ARGUMENT`。未知 shipment `NOT_FOUND`。carrier_code 为空时取请求值；请求非空 carrier_code/tracking_no 与运单不一致 → `FAILED_PRECONDITION`。
- 轨迹事件用 `INSERT IGNORE` 以 `(carrier_code, tracking_no, event_id)` 唯一幂等；重复事件提交并返回当前运单（无写入、无事件）。`occurred_at` 默认 `now`，请求 `occurred_at_unix>0` 时用该时间。
- `track_status` 只接受更高 rank；`current=DELIVERED` 后 `track_status` 不再前进（**只对 rank**）。`DELIVERED` 时写 `delivery_evidence(CARRIER_DELIVERED, evidence_ref=event_id)`（唯一键 `(shipment_no,source,evidence_ref)`）、`delivered_at=COALESCE(...,occurred_at)`、`delivery_source=CARRIER_DELIVERED`，并 upsert `T1_DELIVERED` job（due=occurred_at+24h；同 reason 只延后 due，不回缩，已 DONE/CANCELLED 不复活）。每次接受的新 `DELIVERED` 事件都追加 `shop.shipment.delivered.v1`；rank 前进的每个新事件追加 `shop.shipment.tracked.v1`。**并非全字段 no-op**：`track_status` 已 DELIVERED 时，新的不同 `event_id` 的 DELIVERED 仍 `version+1`、把 `delivery_source` 覆盖为 `CARRIER_DELIVERED`（即使此前是 USER_CONFIRM）、`INSERT IGNORE` evidence、尝试 upsert T1 job，并再次追加 delivered（G16）。
- 带 `exception_type` 的新事件：`exception_state=OPEN`（由非 OPEN 变 OPEN 才 version+1）、upsert `shipment_operation_cases(shipment_no, exception_type, status='OPEN', resolved_at=NULL)`，总是追加 `shop.shipment.exception.v1`；**不改变 `track_status`、不自动退款/补发、不改变运单 status**。无任何解决异常案/置 `exception_state` 回 NONE 的 RPC/worker（G9）。
- `RecordTrackingEvent` 不 gate 运单 status：`CREATED`/`CANCELLED` 运单也能被记录轨迹并写 `delivered_at/evidence`（G9）。
- `ListTrackingEvents`：`shipment_no` 空/全空白 → `INVALID_ARGUMENT`；其它情况按 `(occurred_at,id)` 升序返回全部事件，无分页、不校验 shipment 存在。
- carrier 管理：`CreateCarrier` 需 code/name 非空，重复 code→`CONFLICT`，写 `carrier_audit_logs(action=CREATE, operator=admin)`；`UpdateCarrier` 需 code 非空、**不要求 name 非空**（empty name 截断后直接写入），仅改 name/sort_order/version+1（不改 enabled），不存在→`NOT_FOUND`，audit operator=admin；`SetCarrierStatus` 需 code+operator，改 enabled/version+1 并写 operator/reason 的 audit；`ListCarriers` 按 `(sort_order,code)`；`GetCarrier` 仅内部用（不存在 `NOT_FOUND`）。carrier 变更与 audit 是**两个独立写**（无共同 tx）：carrier 行已改后 audit 插入失败会返回 error 但变更不回滚（G17）。服务层无鉴权/授权。

### 3.4 自动确认（T+1 / T+7）

- `RunDeliveryAutoConfirmWorker` 在 `DELIVERY_AUTO_CONFIRM_ENABLED=false` 时直接返回；开启时每 15s 调一次 batch。batch 选 `state='PENDING'` 且 `due_at<=NOW(3)` 且（`lease_until` 空或过期）按 due_at LIMIT 50。`processAutoConfirmJob` 锁 job 后只检查 `state=PENDING` 且 `now>=due_at+60s`（宽限），**不检查 lease_owner/lease_until，claim UPDATE 也无 lease/version 谓词**；lease 只是 batch 预选过滤，不是 fencing。两个都已选中的 worker 可互相覆盖 lease；先者提交 receipt/status/DONE 后，后者在 evaluate 看到 receipt 仍会无条件把 job UPDATE 为 CANCELLED，可出现 `DONE→CANCELLED`（B2，G13）。没有 two-worker MySQL test。正常领取写 lease 1 分钟、attempts+1、version+1；处理失败清 lease、写 last_error（1000 字符内）、保持 PENDING。
- 评估/提交：`shipment` 不存在、已有 receipt、或存在 OPEN dispute 的三条分支会更新 job `CANCELLED` 并 `Commit`；T1 有有效 `delivered_at` 但尚未到 `delivered_at+24h+60s` 时清 lease、回 PENDING 并 `Commit`；成功分支见下。**未提交的取消分支**：T7 的 `track_status` 为 `IN_TRANSIT`/`OUT_FOR_DELIVERY`、T7 的 `DELIVERED`/其他 track、T1 无有效 `delivered_at`、以及 `!confirm || status != SHIPPED`（如 status 非 SHIPPED）都先执行 `UPDATE ... state='CANCELLED'` 然后直接 `return err`（err 为 nil）而**没有 `tx.Commit()`**；deferred rollback 丢弃更新，job 保持 PENDING 且其 lease 留到过期（B1，G13）。T7 仅当 `track_status ∈ {CREATED,SHIPPED}` 且 `status=SHIPPED` 才 confirm；`AUTO_T7` 不伪造签收。
- 成功：`INSERT IGNORE shipment_receipts(source=AUTO_T1/AUTO_T7, evidence_ref=reason)`（reason 为 `T1_DELIVERED`/`T7_NO_TRACK`），`UPDATE shipments SET status=RECEIVED, version=version+1 WHERE status=SHIPPED`，job `DONE`（lease 清空），同 tx 追加 `shop.shipment.received.v1`。**不改变** `track_status`、`delivery_source`、`delivered_at`；`AUTO_T7` 永不写 `delivery_source`/`DELIVERED`（不伪造签收）。顺序重放时状态 DONE 使 `processAutoConfirmJob` 提前返回（测试覆盖）；并发 lease 缺陷见 G13。
- `upsertAutoConfirmJobTx`：同 reason 只延后 due，不回缩；若既有 PENDING job 的 reason 不同（例如 T7 后再来 DELIVERED 的 T1），会覆盖 reason 并把 due 改为新值（可能提前）。**T7→T1 仲裁尚未决定**：SPEC-0002 §15.2 AC-35 注明确说该语义需 ADR-0005 决策（G16）。

### 3.5 收货争议与 SLA

- `OpenReceiptDispute`：需 shipment_no+user_id、订单归属（FORBIDDEN）与 Order 读取；**调用 `orderForShipment` 前没有 `s.orders==nil` 守卫，未配置 Order client 时直接 panic（不是返回 `UNAVAILABLE`）**（B5，G12）。没有 `delivered_at` 且没有 receipt → `FAILED_PRECONDITION`；窗口为 `delivered_at+24h`（有 receipt 时为 `confirmed_at+15d`），`now>deadline` 拒绝并 details `dispute_deadline`。**窗口检查在查询现有 OPEN 之前**：仅在窗口未过期时已有 OPEN 才返回同一 dispute（无新事件）；窗口过期后即使已有 OPEN 也返回 window-expired，不再幂等返回（G16）。已有非 OPEN 争议 → `FAILED_PRECONDITION`（本运单不再重开）；新 OPEN 的 `deadline_at = now + 3 个工作日`（仅跳周六/日，不建模节假日），取消 PENDING auto-confirm job，同 tx 追加 `shop.shipment.dispute.opened.v1`（payload shipment_no/order_no/source/occurred_at）。
- `ResolveReceiptDispute`：resolution 只允许 `RESOLVED_UPHELD`/`RESOLVED_REJECTED`，reason 与 operator 必填（`INVALID_ARGUMENT`）；不存在 `NOT_FOUND`；非 OPEN → `FAILED_PRECONDITION`；shipment 缺 `fulfillment_group_no` → `FAILED_PRECONDITION`；写 `delivery_disputes.status=resolution`、resolution_reason/resolved_by/resolved_at/version+1。`RESOLVED_UPHELD` 不写 receipt；`RESOLVED_REJECTED` `INSERT IGNORE shipment_receipts(source=DISPUTE_RESOLVED, evidence_ref='dispute:<id>')` 并追加 `shop.shipment.received.v1`——**不检查 `RowsAffected`**：post-receipt 争议即使 receipt 已存在、INSERT IGNORE 0 行，也仍追加第二条 received（B3，G15）。**两种 resolution 都**追加 `shop.shipment.dispute.resolved.v1`（payload 含 shipment_no/order_no/fulfillment_group_no/source=resolution/status/dispute_id/resolved_at_unix/occurred_at）。当前实现 `RESOLVED_REJECTED` **不更新** `shipments.status`、`track_status`、`delivery_source`、`delivered_at`，也不写 delivery_evidence（G4）。
- `RunReceiptDisputeSLAWorker` 立即并每分钟（间隔参数<=0 时默认 1m）只读重算 `OPEN` 且 `deadline_at<=NOW(3)` 的 dispute 数，写 `metrics.ReceiptDisputeOverdue`；不关闭/不裁决/不改任何表。

### 3.6 取消路径与退款准入

- **`CancelIfCreated`**（Order 的退款准入探测，RPC）：`order_no` 必填；`group_no` 空→`G1`；可选 `shipment_no` 收窄到 `(order_no, group_no, shipment_no)`；`FOR UPDATE` 锁定。无行 → `NO_WAYBILL`（不创建/不改其他组，调用方映射 REVIEW_REQUIRED）；`exception_state != NONE` 且 `shipped_at>0` → `ALREADY_SHIPPED`（即使 status 是 CREATED）；`exception_state != NONE` 且无 `shipped_at` → `TRANSIENT_ERROR` 不取消；否则 `CREATED` → 条件更新为 `CANCELLED` 并返回 `CANCELLED`；`CANCELLED` → `CANCELLED`（幂等）；`SHIPPED` → `ALREADY_SHIPPED`；`RECEIVED` → `RECEIVED`；未知 → `TRANSIENT_ERROR`。不写 outbox、不改 version；`refund_id` 未参与幂等（按状态）。
- **`CancelCreatedShipment`**（AfterSales `shop.aftersale.refund_requested.v1` 路径，非 RPC）：只按 `(order_no, fulfillment_group_no)` 将 `status='CREATED'` 行置 `CANCELLED`；`group_no` 空→G1；`order_no` 必填；`SHIPPED`/`RECEIVED` 不动；**不检查** exception_state/shipped_at，不写 version/outbox，忽略 `afterSaleNo`（G5）。
- **退款准入 consumer** `shop.order.refund_admitted.v1`：durable/queue `fulfillment-refund-admitted`，MaxDeliver 10。非法 JSON、缺 order_no 或 refund_id → `consumer.Permanent`（DLQ）；仅 `result='PRE_SHIP_REVOKED'` 调 `CancelIfCreated`（透传 group_no）；其它 result no-op；`ALREADY_SHIPPED`/`RECEIVED` 记错误日志但 ACK，`NO_WAYBILL` 与 `TRANSIENT_ERROR` 也 ACK（当前不会因 TRANSIENT 重试；不检查 `state=result`，G6）。重复 PRE 不会新建/重复取消。
- **AfterSales refund consumer** `shop.aftersale.refund_requested.v1`：durable/queue `fulfillment-aftersale-refund`，MaxDeliver 10；非法 JSON/缺 order_no → Permanent；调 `CancelCreatedShipment`；其它无。

### 3.7 自动建单 consumer（order.paid / order.settled）

- `RunOrderPaidConsumer`：subject `shop.order.paid.v1`，durable `fulfillment-order-paid`，queue `fulfillment-auto-shipment`，MaxDeliver 5。`RunOrderSettledConsumer`：subject `shop.order.settled.v1`，durable `fulfillment-order-settled`，代码传空 queue，但 `consumer.Subscribe` 在 queue 为空时把它设为 durable，因此**有效 queue=durable=`fulfillment-order-settled`**，MaxDeliver 5；两者共用同一 handler。
- handler：非法 JSON/缺 `order_no`/`orders==nil` → Permanent；以 `event.order_no` 调 `GetOrder(Admin)`（失败返回 error 重试；**不使用事件的 `items`**）；订单无 fulfillment groups → 视为 legacy 单组 `G1/warehouse 1`；对每组先判 `autoShipAllowed`：`group_actions` 中 `(group_no, action='ship')`，或 `available_actions` 含 `ship_group:<group_no>`（G1 还接受 trim 后 `ship`）；不允许的组跳过并 info 日志。
- 对允许组从 Order `items` 取 `group_no` 匹配的订单行（空 group_no 仅匹配 G1），跳过 `sku_id<=0`/`quantity<=0`；空 items 组只 warn 不建单；`CreateShipment(order_no, group_no, group.warehouse_id, carrier='AUTO', items)`；某组失败返回 error 触发重试。**重投的 as-is 副作用**：已有 `CREATED` 运单会进入 CreateShipment 的“已存在更新”分支，因为 `carrier='AUTO'` 非空，每次重投都更新 carrier（可能覆盖真实显示名）/warehouse_id、`version+1`、`updated_at`（carrier_code/tracking_no 为空时保持原值），即使不新建第二行、不发第二条 created 事件；若运单已非 CREATED 则 UPDATE 0 行返回原行。因而重投不是无副作用 no-op（B6，G14）。
- `cmd/fulfillment`：默认/`paid` 模式挂 `RunOrderPaidConsumer`；`settled` 模式挂 `RunOrderSettledConsumer`；`shadow` 在启动门后直接 exit 4，不挂任何消费者。

### 3.8 结算 consumer 开关（启动门）

- 配置：`FULFILLMENT_SETTLE_CONSUMER_MODE` 只接受 `paid`/`shadow`/`settled`（未设置默认 `paid`；空/未知/大小写不符 → config 错误，`main` panic 退出 2）；legacy `FULFILLMENT_CONSUME_ORDER_SETTLED=true`（未显式 mode 时）视为请求 `settled`，false 视为 `paid`；显式 mode 与 legacy 冲突 → 启动失败。除 `settled` 外 `SETTLE_RELEASE_APPROVAL_ID` 必须为空（N5）；`settled` 必填 approval id；`shadow`/`settled` 必须 `SETTLE_RELEASE_RANGE` 非空（空不是通配符）。
- `VerifySettlementSwitch` 在注册任何 worker/consumer 之前运行：`paid` 无 DB 读取；`shadow` 要求 approval id 空、range 非空、DB 可用，读取所有 `target_mode='shadow'` 行（按 `approved_at DESC, approval_id ASC`），任一 `status='APPROVED'`、未过期（`expires_at IS NULL OR expires_at > NOW(3)`，DB 时钟）且 `release_range=range` 即通过；`settled` 按 approval_id 取行，要求 `target_mode='settled'`、`status='APPROVED'`、`expires_at` 非空且未过期（DB 时钟）、range 匹配；原因 token 稳定（`APPROVAL_ROW_MISSING`/`APPROVAL_NOT_APPROVED`/`APPROVAL_EXPIRED`/`RELEASE_RANGE_MISMATCH`/`APPROVAL_DB_UNAVAILABLE`/`RELEASE_RANGE_MISSING`/`N5_APPROVAL_ID_MODE_MISMATCH`/`MODE_UNKNOWN`）。任何拒绝 → main exit 3，绝不回退 paid/不写 approval/不热生效。
- **AS-IS G18（跨开关）**：`CARRIER_REGISTRY_ENABLED=true` 时，order.paid/settled 自动建单仍传 `Carrier="AUTO"` 且无 `carrier_code`；`CreateShipment` 的 registry 校验会因空 code 返回 `FAILED_PRECONDITION`，consumer 重试至 MaxDeliver 后 DLQ（不会建单）。
- `shadow` 通过批准门后 main 仍 exit 4（`T4_4_SHADOW_NOT_DELIVERED`），不消费、不比对、不建单；`settlement_shadow_diffs` 无 writer。`settled` 启动后只消费 `order.settled`；`paid` 只消费 `order.paid`；运行期不轮询 expiry。
- migration `0010` 建 `settlement_shadow_diffs` 与 `settlement_switch_approvals`（含 mode/status/removal CHECK）；`0011` 先打印/阻断 `settled` 且 `expires_at IS NULL` 的存量行（`SIGNAL`），再加 `chk_switch_settled_expiry`（`settled` 必须有 expires_at）。

### 3.9 读接口

- `GetShipment`：空号 `INVALID_ARGUMENT`，不存在 `NOT_FOUND`；返回 shipment 全字段与 items；`receipt` 存在→`receipt_state=CONFIRMED`；投影最新 dispute（按 id DESC）、`dispute_status`/`dispute_reason`/`dispute_deadline_at_unix`；`shipped_at`/`delivered_at` 有值才设 unix；未设置字段保持 proto 零值。
- `GetShipmentByOrder`：空号 `INVALID_ARGUMENT`；0 行→`NOT_FOUND`；>1 行→`FAILED_PRECONDITION`（要求 shipment_no）；1 行→load 第一行。`ListShipments`：按 `status`/`order_no` 精确 trim 过滤；`page<=0→1`，`page_size<=0 || >100→20`；`ORDER BY id DESC`；返回 total 和完整 shipment。
- `GetShipment`/`GetShipmentByOrder` 不校验用户归属；归属在 ConfirmReceipt/OpenReceiptDispute 中由 `order.user_id` 校验。

## 4. AC（20 条，全部 `未验证`）

> 作者只给可判定候选与 check refs；`未验证` 只是未经独立审查，不代表代码失败。无直接测试的条款用 oracle + gap，不得据此改成 `已验证`。

| AC | 行为 | 状态 | 检查类型 | 检查引用 | 审查者/日期 |
|---|---|---|---|---|---|
| FULFILL-AC-01 | `CreateShipment` 输入校验与规整：order_no 去空白必填；至少一个非 nil item；`sku_id>0`/`quantity>0`；重复 SKU 合并数量、int32 溢出拒绝；错误 `INVALID_ARGUMENT`；group 空默认 G1 | 未验证 | test; oracle | `internal/services/fulfillment/service_test.go::TestValidateCreateShipment`, `internal/services/fulfillment/service_test.go::TestValidateCreateShipmentMergesDuplicateSKUs`; oracle `internal/services/fulfillment/service.go::validateCreateShipment`, `internal/services/fulfillment/service.go::CreateShipment` | — |
| FULFILL-AC-02 | `CreateShipment` 依赖 Order 校验：无 client/读取失败 `UNAVAILABLE` fail-closed；legacy 无 groups 只许 G1；有 groups 时组必须存在、warehouse 必须匹配（缺省取组仓，兜底 1）、每 SKU 数量不得超过该组订单数量；否则 `FAILED_PRECONDITION` 且不建行 | 未验证 | test; oracle | `internal/services/fulfillment/settlement_integration_test.go::TestCreateShipmentValidatesGroupWarehouseAndItems`; oracle `internal/services/fulfillment/service.go::orderForGroup`, `internal/services/fulfillment/service.go::groupWarehouse`, `internal/services/fulfillment/service.go::validateShipmentGroup` | — |
| FULFILL-AC-03 | `CreateShipment` 幂等键 `(order_no, fulfillment_group_no)`：已存在返回原行；传非空 carrier/tracking_no 只更新 `CREATED` 行的 carrier/carrier_code/tracking/warehouse 并 version+1，重复 tracking `CONFLICT`；并发唯一键冲突回滚读赢家；新建 shipment+items+created outbox 同 tx，不重复建行/事件 | 未验证 | oracle（无直接测试） | oracle `internal/services/fulfillment/service.go::CreateShipment`, `internal/services/fulfillment/service.go::shipmentNoByOrderGroup`, `migrations/fulfillment/0003_group_shipments.sql` | — |
| FULFILL-AC-04 | Carrier registry 开关开时 Create/Ship 的 carrier_code 必须存在且 enabled，否则 `FAILED_PRECONDITION`+available_carriers；显示名缺省取 registry name；`uk_shipments_tracking` 拒绝同 carrier+tracking（`CONFLICT`+details）；空 tracking 不占唯一键；关时不做 registry 校验 | 未验证 | test; oracle | `internal/services/fulfillment/delivery_integration_test.go::TestAC17CarrierRegistryRejectsUnknownCarrier`, `internal/services/fulfillment/delivery_integration_test.go::TestAC18DuplicateTrackingIsRejected`; oracle `internal/services/fulfillment/delivery.go::validateCarrier`, `migrations/fulfillment/0004_carrier_delivery.sql` | — |
| FULFILL-AC-05 | `Ship`：空号 `INVALID_ARGUMENT`、未知 `NOT_FOUND`、`CANCELLED` → `FAILED_PRECONDITION`（未实现 `SHIPMENT_CANCELLED`；旧条款已 superseded，G2）；`CREATED` 需 `AuthorizeShipment`（用 shipment 的 group），拒绝/错误 `FAILED_PRECONDITION` 且保持 `CREATED`；成功 `CREATED→SHIPPED`、`track_status=SHIPPED`、`shipped_at` 首写、version+1、T7 job、同 tx shipped 事件；`SHIPPED` 重试幂等 no-op（不调 permit/不发事件），`RECEIVED` 再 Ship 拒绝；并发行锁唯一胜者（仅 code oracle，无 race test，G10） | 未验证 | test; oracle | `internal/services/fulfillment/settlement_integration_test.go::TestShipRequiresOrderPermit`, `internal/services/fulfillment/settlement_integration_test.go::TestShipUsesShipmentGroup`, `internal/services/fulfillment/service_test.go::TestShipOutcome`; oracle `internal/services/fulfillment/service.go::Ship`, `internal/services/fulfillment/service.go::advance` | — |
| FULFILL-AC-06 | `Receive` RPC 永远 `FAILED_PRECONDITION`；`ConfirmReceipt` 需 shipment_no+user_id（`INVALID_ARGUMENT`）、Order client（缺失 `UNAVAILABLE`）、订单归属（`FORBIDDEN`）；`CANCELLED`/非 `SHIPPED`/`RECEIVED` 拒绝（CREATED 消息含 `EVENT_OUT_OF_ORDER`）；OPEN 争议拒绝；成功写唯一 USER receipt+delivery evidence、`status=RECEIVED`/`track_status=DELIVERED`/`delivered_at`/source、version+1、取消 PENDING 自动确认 job、received 事件。**幂等成功仅当前置检查全部通过且 receipt 已存在**；post-receipt OPEN 争议、Order client 缺失/失败、归属不符的重试会先失败（G15）；receipt 无 stored PENDING | 未验证 | test; oracle | `internal/services/fulfillment/delivery_integration_test.go::TestAC23DirectReceiveRejected`, `internal/services/fulfillment/t5_ac57_test.go::TestAC57ReceiptGates`, `internal/services/fulfillment/delivery_integration_test.go::TestAC59ReceiptBeforeShipmentRejected`; oracle `internal/services/fulfillment/delivery.go::ConfirmReceipt`, `internal/services/fulfillment/delivery.go::confirmReceiptTx` | — |
| FULFILL-AC-07 | 自动确认**已提交的成功/取消路径**：开关开时 15s tick、LIMIT 50；成功 T1（有 delivered 证据且 `now>=delivered_at+24h+60s`）、成功 T7（SHIPPED 且 track CREATED/SHIPPED，不伪造 delivery_source/DELIVERED）；60s 宽限内不确认；已有 receipt/OPEN 争议分支 commit CANCELLED；顺序重放 DONE 提前返回；成功发 received。**未提交的取消分支、lease 并发与 status!=SHIPPED 在 AC-20/G13** | 未验证 | test; oracle | `internal/services/fulfillment/delivery_integration_test.go::TestAC20AutoConfirmT1`, `internal/services/fulfillment/delivery_integration_test.go::TestAC21AutoConfirmT7`, `internal/services/fulfillment/delivery_integration_test.go::TestAC37AutoT7DoesNotClaimDelivered`, `internal/services/fulfillment/delivery_integration_test.go::TestAC35AppealGraceBeforeAutoConfirm`, `internal/services/fulfillment/delivery_integration_test.go::TestAC35AutoConfirmRechecksOpenDispute`, `internal/services/fulfillment/delivery_integration_test.go::TestAC20DuplicateDeliveredDoesNotShrinkWindow`; oracle `internal/services/fulfillment/delivery.go::runAutoConfirmBatch`, `internal/services/fulfillment/delivery.go::processAutoConfirmJob`, `internal/services/fulfillment/delivery.go::evaluateAutoConfirmJob` | — |
| FULFILL-AC-08 | 轨迹校验/幂等/单调与 DELIVERED 副作用（as-is）：shipment_no/event_id 必填、status/exception 至少一个/枚举合法；carrier/tracking 非空须匹配运单；按 `(carrier_code,tracking_no,event_id)` INSERT IGNORE 去重；track rank 只升、DELIVERED 后 rank 不再前进；新 DELIVERED 写 evidence/delivered_at/source + T1 job、发 tracked/delivered；同 event_id 重放、枚举/匹配校验、track 已 DELIVERED 后的新事件仍改 version/source/evidence 当前无直接测试（oracle，G10/G16） | 未验证 | test; oracle | `internal/services/fulfillment/delivery_integration_test.go::TestAC19TrackingIsMonotonic`, `internal/services/fulfillment/delivery_integration_test.go::TestAC20AutoConfirmT1`; oracle `internal/services/fulfillment/delivery.go::RecordTrackingEvent` | — |
| FULFILL-AC-09 | 异常轨迹只把 `exception_state` 置 OPEN、upsert `shipment_operation_cases(shipment_no,exception_type)`、发 exception 事件；不改 `track_status`、不自动退款/补发/改运单 status；未知 exception `INVALID_ARGUMENT`；当前无异常解决/关闭路径 | 未验证 | test; oracle | `internal/services/fulfillment/delivery_integration_test.go::TestAC24ExceptionDoesNotChangeTrackStatusOrRefund`; oracle `internal/services/fulfillment/delivery.go::RecordTrackingEvent`, `migrations/fulfillment/0004_carrier_delivery.sql` | — |
| FULFILL-AC-10 | 收货争议开启：订单归属（需 Order client；nil client 当前 panic，G12）；无证据拒绝；窗口 delivered+24h 或 receipt+15d、过期拒绝；**仅在证据窗口未过期时**已有 OPEN 返回同一 dispute（窗口检查先于 OPEN 查询；窗口过期后不再幂等返回，G16）；已 resolved 不可重开；新 deadline=now+3 工作日（跳周末）；取消 PENDING job；发 dispute_opened；SLA worker 只读刷新 OPEN 且 deadline<=NOW gauge；窗口过期边界/周末算术/late OPEN 无直接测试（G10） | 未验证 | test; oracle | `internal/services/fulfillment/delivery_integration_test.go::TestAC22ReceiptDisputeFreezesAutoConfirm`, `internal/services/fulfillment/delivery_integration_test.go::TestAC22ReceiptDisputeOpenAndResolveErrors`, `internal/services/fulfillment/delivery_integration_test.go::TestAC36PostReceiptDisputeDoesNotRollback`, `internal/services/fulfillment/dispute_sla_test.go::TestReceiptDisputeOverdueGauge`; oracle `internal/services/fulfillment/delivery.go::OpenReceiptDispute`, `internal/services/fulfillment/dispute_sla.go::refreshReceiptDisputeOverdue` | — |
| FULFILL-AC-11 | 争议裁决：resolution 仅 `RESOLVED_UPHELD`/`RESOLVED_REJECTED`、reason/operator 必填；仅 OPEN 可裁；UPHELD 不写 receipt；**REJECTED 写 `DISPUTE_RESOLVED` receipt 并无条件追加 received（不检查 RowsAffected，post-receipt 再 REJECTED 会重复发，G15）**；有组时发 dispute_resolved；当前 REJECTED 不改 shipments.status/track_status/delivery；REJECTED 分支无直接测试（G10） | 未验证 | test（UPHELD/校验）; oracle（REJECTED） | `internal/services/fulfillment/delivery_integration_test.go::TestAC22ReceiptDisputeFreezesAutoConfirm`, `internal/services/fulfillment/delivery_integration_test.go::TestAC22ReceiptDisputeOpenAndResolveErrors`, `internal/integration/ac58_chain_test.go::TestAC58DisputeUpheldThenRefundKeepsReceipt`, `internal/integration/ac58_chain3_test.go::TestAC58FourServiceDisputeToRefund`; oracle `internal/services/fulfillment/delivery.go::ResolveReceiptDispute` | — |
| FULFILL-AC-12 | `CancelIfCreated` 结果矩阵：无行 `NO_WAYBILL`（不建行/不动兄弟组）；CREATED→CANCELLED（幂等）；CANCELLED→CANCELLED；SHIPPED→ALREADY_SHIPPED；RECEIVED→RECEIVED；异常+shipped_at→ALREADY_SHIPPED 不取消；异常无 shipped_at→TRANSIENT_ERROR 不取消；未知→TRANSIENT_ERROR；group 默认 G1，可被 shipment_no 收窄；不写 outbox/version，refund_id 不参与幂等 | 未验证 | test; oracle | `internal/services/fulfillment/cancel_if_created_test.go::TestCancelIfCreatedOnlyCancelsCreated`, `internal/services/fulfillment/cancel_if_created_test.go::TestCancelIfCreatedRefusesExceptionAfterShipment`, `internal/services/fulfillment/cancel_if_created_test.go::TestCancelIfCreatedNoWaybill`; oracle `internal/services/fulfillment/cancel_if_created.go::CancelIfCreated` | — |
| FULFILL-AC-13 | `CancelCreatedShipment` 只把 `(order_no, group_no 默认 G1)` 的 CREATED 行置 CANCELLED，SHIPPED/RECEIVED 不动；order_no 必填；不检查 exception/shipped_at、不改 version、不发 outbox、忽略 afterSaleNo；afterSale refund consumer 调用它 | 未验证 | test; oracle | `internal/services/fulfillment/settlement_integration_test.go::TestCancelCreatedShipmentOnlyVoidsDraft`; oracle `internal/services/fulfillment/service.go::CancelCreatedShipment`, `internal/services/fulfillment/refund_consumer.go::RunAfterSaleRefundConsumer` | — |
| FULFILL-AC-14 | refund_admitted consumer：JSON/缺 order_no/refund_id → Permanent→DLQ；仅 `result=PRE_SHIP_REVOKED` 调 CancelIfCreated；重复 PRE 只取消一次/不建行；REVIEW_REQUIRED/POST_SHIP_ALLOWED no-op；ALREADY_SHIPPED/RECEIVED 记错误日志并 ACK；NO_WAYBILL 与 TRANSIENT_ERROR 也 ACK（不重试）；不校验 `state=result` | 未验证 | test; oracle | `internal/services/fulfillment/review_consumer_integration_test.go::TestRefundAdmittedConsumerReviewAndDuplicate`, `internal/services/fulfillment/review_consumer_integration_test.go::TestOrderPaidCreatesRealPlaceholderThenReviewNoop`; oracle `internal/services/fulfillment/admission_consumer.go::RunRefundAdmittedConsumer` | — |
| FULFILL-AC-15 | order.paid/settled 自动建单：durable/queue/MaxDeliver 5（settled 有效 queue=durable=`fulfillment-order-settled`）；非法 JSON/缺 order_no/无 order client → Permanent；GetOrder 失败重试；无 groups → legacy G1/W1；只对 `autoShipAllowed`（group_actions ship 或 available_actions `ship_group:<g>`/G1 `ship`）的组建单；items 取订单行（不用事件 items）、过滤非法行、空组跳过；`Carrier=AUTO`；**重投已有 CREATED 运单会更新 carrier/warehouse/version+1（非 no-op，G14）**；main 按 mode 选 consumer | 未验证 | test; oracle | `internal/services/fulfillment/review_consumer_integration_test.go::TestOrderPaidCreatesRealPlaceholderThenReviewNoop`; oracle `internal/services/fulfillment/consumer.go::runOrderSettlementConsumer`, `internal/services/fulfillment/consumer.go::autoShipAllowed`, `cmd/fulfillment/main.go` | — |
| FULFILL-AC-16 | 结算 switch 启动门**矩阵**（逐项判定，非单一断言）：paid 无 approval/默认；N5 非 settled 带 approval 失败；mode 仅 paid/shadow/settled、未知/空失败；legacy true→settled；settled 需 approval+range，按 DB 时钟校验 target/status/未过期/range；shadow 需 range、approval 为空且存在 APPROVED 未过期行；DB 不可读 fail-closed；拒绝 exit 3 不回退/不写审批；shadow 通过后仍 exit 4；启动校验先于 worker/consumer | 未验证 | test | `internal/platform/config/settlement_switch_test.go::TestSettlementSwitchConfigMatrix`, `internal/platform/config/settlement_switch_test.go::TestSettlementSwitchRangeIsTrimmed`, `internal/platform/config/settlement_switch_test.go::TestSettlementSwitchLegacyBooleanMatrix`, `internal/platform/config/settlement_switch_test.go::TestLoadSettlementDefaultPaid`, `internal/services/fulfillment/settlement_switch_integration_test.go::TestSettlementSwitchConfigFailuresDoNotTouchDB`, `internal/services/fulfillment/settlement_switch_integration_test.go::TestSettlementSwitchPaidNeedsNoApprovalRow`, `internal/services/fulfillment/settlement_switch_integration_test.go::TestSettlementSwitchShadowMatrix`, `internal/services/fulfillment/settlement_switch_integration_test.go::TestSettlementSwitchSettledMatrix`, `internal/services/fulfillment/settlement_switch_integration_test.go::TestSettlementSwitchReadFailureDoesNotFallBackToPaid`, `cmd/fulfillment/main_test.go::TestStartupFailsClosedOnMissingSettledApproval`, `cmd/fulfillment/main_test.go::TestStartupDefaultPaidPassesGate`, `cmd/fulfillment/main_test.go::TestStartupRefusesShadowWithoutConsumerImplementation`, `cmd/fulfillment/main_test.go::TestStartupRejectsApprovalIDOutsideSettled`, `cmd/fulfillment/main_test.go::TestStartupLegacySettledBoolRequiresApproval` | — |
| FULFILL-AC-17 | Carrier 管理 API：Create 需 code/name、重复 code CONFLICT、audit CREATE；Update 只改 name/sort_order/version+1、不改 enabled、不存在 NOT_FOUND、**不要求 name 非空**；SetStatus 需 code+operator，改 enabled/version+1 并写 operator/reason audit；List 按 sort_order,code；carrier 写入与 audit 不是同一事务（audit 失败不回滚 carrier）；服务层无授权 | 未验证 | oracle（无直接测试） | oracle `internal/services/fulfillment/delivery.go::CreateCarrier`, `internal/services/fulfillment/delivery.go::UpdateCarrier`, `internal/services/fulfillment/delivery.go::SetCarrierStatus`, `internal/services/fulfillment/delivery.go::ListCarriers` | — |
| FULFILL-AC-18 | 读接口：GetShipment 空号 `INVALID_ARGUMENT`/不存在 `NOT_FOUND`，投影 receipt_state/最新 dispute/时间/exception；GetShipmentByOrder 0 行 `NOT_FOUND`、>1 行 `FAILED_PRECONDITION`；ListShipments status/order_no 过滤、page 默认 1、size<=0 或 >100 默认 20、id DESC；ListTrackingEvents 空/全空白 shipment_no `INVALID_ARGUMENT`，按 occurred_at,id 且无分页/存在性校验 | 未验证 | test; oracle | `internal/services/fulfillment/settlement_integration_test.go::TestShipUsesShipmentGroup`, `internal/services/fulfillment/delivery_integration_test.go::TestAC29GroupShipmentExposesTracking`, `internal/services/fulfillment/delivery_integration_test.go::TestAC22ReceiptDisputeFreezesAutoConfirm`; oracle `internal/services/fulfillment/service.go::loadShipment`, `internal/services/fulfillment/service.go::GetShipmentByOrder`, `internal/services/fulfillment/service.go::ListShipments`, `internal/services/fulfillment/delivery.go::ListTrackingEvents` | — |
| FULFILL-AC-19 | fulfillment 自有 schema/migrations：`uk_shipments_no`、`uk_shipments_order_group(order_no,fulfillment_group_no)`、`uk_shipments_tracking` 生成列、shipment_items/evidence/receipts/jobs/disputes/cases/carriers/audit 索引；0003 默认 G1/唯一键替换、0004 carrier/track backfill、0010/0011 switch 表与 expiry precheck；事件与业务同 tx 且 `outbox.Append` 经 registry 校验；取消与既有行更新不发事件；`shipment_events`/`shipment_change_logs` 无 writer。**共享 outbox 平台行为（0005/0006/0007/0009、retry/lease/trace/dead-letter）不属本 AC，见 §5.4 平台测试注** | 未验证 | oracle | oracle `migrations/fulfillment/0001_init.sql`, `migrations/fulfillment/0002_shipment_events.sql`, `migrations/fulfillment/0003_group_shipments.sql`, `migrations/fulfillment/0004_carrier_delivery.sql`, `migrations/fulfillment/0010_settlement_shadow_switch.sql`, `migrations/fulfillment/0011_switch_expiry_check.sql`, `internal/platform/outbox/outbox.go::Append`, `internal/platform/events/registry.go` | — |
| FULFILL-AC-20 | **as-is 高风险（oracle only，无直接测试）**：自动确认未提交的取消分支——T7 的 `IN_TRANSIT`/`OUT_FOR_DELIVERY`、T7 的 `DELIVERED`/其他 track、T1 无有效 `delivered_at`、非 confirm 或 `status != SHIPPED` 都 UPDATE job CANCELLED 后不 `Commit`，rollback 后 job 仍 PENDING 且 lease 留到过期（B1/G13）；lease 无 lease/version 谓词、不 fencing，两个已选中 worker 可让后者覆盖 lease 并在先者 DONE 后把 job 改 CANCELLED（DONE→CANCELLED，B2/G13）；T7→T1 仲裁仍未定（G16） | 未验证 | oracle | oracle `internal/services/fulfillment/delivery.go::runAutoConfirmBatch`, `internal/services/fulfillment/delivery.go::processAutoConfirmJob`, `internal/services/fulfillment/delivery.go::evaluateAutoConfirmJob`, `internal/services/fulfillment/delivery.go::upsertAutoConfirmJobTx` | — |

### 4.1 AC supersession history

2026-12-20 human 批准 fulfillment authority split 不改任何 AC 的验证状态：本文件 20 条仍 `未验证`、审查者/日期 `—`。SPEC-0002 的 7 条 fulfillment-specific 旧 AC 行已标 `historical`（原 check refs/evidence 原文保留）；下表把旧 AC 映射到本文件 §4 的当前候选 AC。`superseded_by` 是行为归属指针，不是 verified 证据。旧 AC-37 的展示文案不在 fulfillment canonical 范围（展示层）；旧 AC-58 的售后/退款流程归 SPEC-0023/0002；旧 AC-59 的其余乱序对（退款投影/库存/缺货）归 Order/Payment。

| 被替代 AC | 状态 | superseded_by | release | 审查者/日期 |
|---|---|---|---|---|
| AC-21（无轨迹自动确认） | historical | FULFILL-AC-07, FULFILL-AC-20 | FULFILLMENT-CANONICAL-01-R1 | human / 2026-12-20 |
| AC-22（签收争议） | historical | FULFILL-AC-10, FULFILL-AC-11 | FULFILLMENT-CANONICAL-01-R1 | human / 2026-12-20 |
| AC-35（申诉优先于自动确认） | historical | FULFILL-AC-07, FULFILL-AC-10 | FULFILLMENT-CANONICAL-01-R1 | human / 2026-12-20 |
| AC-37（自动确认文案） | historical | FULFILL-AC-07（T7 不伪造签收；展示文案不在 fulfillment canonical 范围） | FULFILLMENT-CANONICAL-01-R1 | human / 2026-12-20 |
| AC-57（未发货不可确认收货） | historical | FULFILL-AC-06, FULFILL-AC-10 | FULFILLMENT-CANONICAL-01-R1 | human / 2026-12-20 |
| AC-58（收货后争议） | historical | FULFILL-AC-11（售后/退款流程归 SPEC-0023/0002） | FULFILLMENT-CANONICAL-01-R1 | human / 2026-12-20 |
| AC-59（乱序收敛） | historical | FULFILL-AC-06, FULFILL-AC-10（其余乱序对属 Order/Payment） | FULFILLMENT-CANONICAL-01-R1 | human / 2026-12-20 |

## 5. 接口 / 事件 / schema

### 5.1 RPC（`api/proto/mall/v1/mall.proto` §FulfillmentService）

`CreateShipment`, `Ship`, `CancelIfCreated`, `Receive`, `GetShipment`, `GetShipmentByOrder`, `ListShipments`, `RecordTrackingEvent`, `ConfirmReceipt`, `OpenReceiptDispute`, `ResolveReceiptDispute`, `ListTrackingEvents`, `CreateCarrier`, `UpdateCarrier`, `SetCarrierStatus`, `ListCarriers`。`GetCarrier` 仅为 Go 内部方法，无 RPC。

请求/返回字段以 proto 为准：`Shipment` 含 shipment/order/status/carrier/tracking/items/created/group/warehouse/carrier_code/track_status/shipped/delivered/source/exception/receipt_state/dispute 投影；`CreateShipmentRequest` 含 group 与 carrier_code；`CancelIfCreatedReply.status` 注释列 `CANCELLED|NO_WAYBILL|ALREADY_SHIPPED|RECEIVED|TRANSIENT_ERROR`（`NO_WAYBILL` 是 addendum 的 additive 语义，Order 映射 REVIEW_REQUIRED，不是 fulfillment 的准入裁决）。

### 5.2 生产事件（business tx + outbox；aggregate `shipment`/shipment_no）

| 主题 / event_type | 追加条件 | 实质 payload |
|---|---|---|
| `shop.shipment.created.v1` / `shipment.created` | 新 CreateShipment 提交 | shipment_no, order_no, fulfillment_group_no, warehouse_id, carrier, carrier_code?, tracking_no, status, items[] |
| `shop.shipment.shipped.v1` / `shipment.shipped` | Ship 的 `CREATED→SHIPPED` | shipment_no, order_no, group, warehouse_id, carrier, tracking_no, status, items[] |
| `shop.shipment.tracked.v1` / `shipment.tracked` | 轨迹 status rank 实际前进 | shipment_no, order_no, group?, carrier_code, tracking_no, status, event_id, occurred_at |
| `shop.shipment.delivered.v1` / `shipment.delivered` | 接受的新 DELIVERED 轨迹事件（每次；含 track_status 已 DELIVERED 时的新 event_id） | shipment_no, order_no, group?, carrier_code, tracking_no, status=DELIVERED, source=CARRIER_DELIVERED, occurred_at |
| `shop.shipment.exception.v1` / `shipment.exception` | 接受的新异常事件 | shipment_no, order_no, group?, carrier_code, tracking_no, exception_type, event_id, occurred_at |
| `shop.shipment.received.v1` / `shipment.received` | ConfirmReceipt 新插入 receipt；自动确认成功；REJECTED 争议无条件追加（即使 receipt 已存在/0 行） | shipment_no, order_no, status=RECEIVED, source（USER/AUTO_T1/AUTO_T7/DISPUTE_RESOLVED）；当前 payload 未带 group |
| `shop.shipment.dispute.opened.v1` / `shipment.dispute_opened` | 新建 OPEN 争议 | shipment_no, order_no, source=USER_CONFIRM, occurred_at |
| `shop.shipment.dispute.resolved.v1` / `shipment.dispute_resolved` | 每次裁决（UPHELD/REJECTED） | shipment_no, order_no, fulfillment_group_no, source=resolution, status=resolution, dispute_id, resolved_at_unix, occurred_at |

无 `shipment.cancelled` 事件；取消路径不写 outbox。`outbox.Append` 每次调用 `events.ValidateJSON`；registry 的最低必填字段：created/shipped/delivered/tracked=`shipment_no,order_no,status`，exception=`shipment_no,order_no,exception_type`，received=`shipment_no,order_no,source`，dispute_opened/resolved=`shipment_no,order_no`。共享平台 outbox 的 relay/重试/20 次 dead-letter/7 天归档（`0009`）由 `platform/outbox` 负责（其测试见 `internal/platform/outbox/*_test.go`；不把这些共享行为算作 fulfillment 自有 AC）。

**仓库内 shipment 事件消费者（精确）**：Order consumer 只 bind `shop.shipment.created.v1` → `order-shipment-created`、`shop.shipment.shipped.v1` → `order-shipment-shipped`、`shop.shipment.received.v1` → `order-shipment-received`（不消费 delivered/tracked/exception/dispute.*）；AfterSales 只消费 `shop.shipment.dispute.resolved.v1`（durable/queue `aftersales-dispute-refund`）；`tracked`/`delivered`/`exception`/`dispute.opened` 当前无 in-repo consumer。

### 5.3 消费事件

| subject | durable / queue | MaxDeliver | 行为 |
|---|---|---|---|
| `shop.order.paid.v1` | `fulfillment-order-paid` / `fulfillment-auto-shipment` | 5 | 自动建 CREATED 运单（见 §3.7） |
| `shop.order.settled.v1` | `fulfillment-order-settled` / 同 durable（空 queue 入参被平台默认） | 5 | 同一自动建单 handler；仅 `settled` 模式启动 |
| `shop.order.refund_admitted.v1` | `fulfillment-refund-admitted` / 同名 | 10 | 仅 PRE_SHIP_REVOKED 调 CancelIfCreated |
| `shop.aftersale.refund_requested.v1` | `fulfillment-aftersale-refund` / 同名 | 10 | 调 CancelCreatedShipment |

### 5.4 schema / migrations

- `0001_init.sql`：`shipments`（初始 `uk_shipments_no`, `uk_shipments_order`, status 索引）、`shipment_items`（`uk_shipment_items_sku(shipment_id,sku_id)`）、`outbox_events`。
- `0002_shipment_events.sql`：建 `shipment_events` 表但当前无代码 writer（G7）。
- `0003_group_shipments.sql`：加 `fulfillment_group_no` 默认 G1，删 `uk_shipments_order`，加 `uk_shipments_order_group(order_no, fulfillment_group_no)`。
- `0004_carrier_delivery.sql`：加 carrier_code/track_status/shipped_at/delivered_at/delivery_source/exception_state 与 `tracking_key` 生成列 + `uk_shipments_tracking`；回填 carrier_code 与 SHIPPED/RECEIVED 的 track/shipped_at；建 carriers、shipment_track_events、delivery_evidence、shipment_receipts、delivery_auto_confirm_jobs、delivery_disputes、shipment_operation_cases、shipment_change_logs、carrier_audit_logs；为 legacy SHIPPED 无 track 运单插入 T7 job。
- `0005/0006/0007/0009`：outbox `next_attempt_at`/dead_lettered_at/retry 索引、lease 列/索引、traceparent、`outbox_dead_letters` 归档表。无 `0008` 文件。
- `0010_settlement_shadow_switch.sql`：`settlement_shadow_diffs`、`settlement_switch_approvals`（mode/status/removal/expires CHECK）。`0011_switch_expiry_check.sql`：先 precheck 存量 `settled` NULL expiry（`SIGNAL` 阻断，不改行），再条件加 `chk_switch_settled_expiry`。

共享 outbox 表/平台行为（retry/lease/traceparent/dead-letter）**不属 fulfillment 的业务所有权**；相关平台测试：`internal/platform/outbox/outbox_test.go::TestEncodePayloadAcceptsRawJSON`、`internal/platform/outbox/lease_integration_test.go::TestClaimLeasesRowsAndSkipsLeased`、`internal/platform/outbox/lease_integration_test.go::TestMarkFailedBacksOffThenDeadLetters`、`internal/platform/outbox/lease_integration_test.go::TestPruneArchivesDeadLettersBeforeDeleting`、`internal/platform/outbox/lease_integration_test.go::TestAppendPersistsTraceparentForTheRelay`。

### 5.5 错误语义（当前实现）

- `INVALID_ARGUMENT`：参数空/非法（order_no、sku/quantity、shipment_no、resolution、carrier code/name/operator 等）；`CONFLICT`：重复 tracking / 重复 carrier；`FAILED_PRECONDITION`：组/仓/数量不匹配、carrier 不在 registry、许可拒绝、非法状态/已收/未发收货/争议存在、已裁/不可重开、非 OPEN 争议等；`NOT_FOUND`：shipment/dispute/carrier 缺失；`FORBIDDEN`：ConfirmReceipt/OpenReceiptDispute 订单归属不符；`UNAVAILABLE`：order client 未配置或读取失败（**OpenReceiptDispute 例外：nil client 当前 panic，B5/G12**）；`INTERNAL`：DB/编码/事务失败。
- 当前实现未提供 `SHIPMENT_NOT_SHIPPED`/`RECEIPT_DISPUTE_OPEN`，也**未提供**旧 SPEC-0002 §5.2/§5.6 要求的 `SHIPMENT_CANCELLED`（该旧条款已 historical/superseded）；均返回通用 `FAILED_PRECONDITION` 与消息文本（G2；G11 CLOSED）。`Receive` 的拒绝信息为 “direct receipt is not allowed; use ConfirmReceipt, auto-confirm or dispute resolution”。

## 6. 异常 / 恢复 / 幂等 / 并发

- 写事务：shipment/items/outbox、状态变更/outbox、receipt/evidence/status/outbox、取消（仅状态）、争议/outbox 均在各自 MySQL 本地事务；outbox 失败使业务 tx 回滚，事件不会先于状态提交；启动 `outbox.Relay` 持续发布。
- 重复投递：consumer 重试由 durable/JetStream 驱动；Permanent → DLQ，其它错误重投到 MaxDeliver。CreateShipment 以 `(order_no, group_no)` 唯一键保证不建第二行/不重复 created 事件，但已有 CREATED 行遇到 AUTO 重投仍会更新字段/version（G14）；轨迹以 `(carrier_code, tracking_no, event_id)` 幂等；receipt 主键与 `INSERT IGNORE` 幂等有前置检查边界（G15）；争议 OPEN 重入仅在证据窗口未过期时返回同一行（G16）；auto-confirm lease 只是 batch 预选过滤、不 fencing（G13）；outbox `event_id` 唯一。重复 PRE 退款准入 no-op。
- 并发：Ship 与 CancelIfCreated 用同一 shipment 行锁串行，唯一胜者（code oracle；无 race test，G10）；CreateShipment 并发唯一键冲突回滚读赢家（code oracle）；自动确认按 job/shipment 行锁，但 lease 1 分钟过期后另一副本可接管，且 `DONE` 可被另一个已选中的 worker 覆盖为 `CANCELLED`（G13，无 two-worker test）；重复 DELIVERED 不缩短 T1 窗口；track rank 只升不降。
- 崩溃/超时：outbox relay 租约 4m、backoff、20 次 dead-letter，7 天后归档/prune；consumer 失败 5s 后 Nak（平台默认），到 MaxDeliver 进 DLQ；自动确认 job 的 attempts 与 last_error 保留；DB 失败/许可调用失败保持 `CREATED`（fail-closed）。
- 远程依赖：Order client 缺失或读取失败在 CreateShipment/ConfirmReceipt 返回 `UNAVAILABLE`；**OpenReceiptDispute 没有 nil 守卫，会 panic（B5/G12，不是 `UNAVAILABLE`）**；AuthorizeShipment 任何错误包装为 `FAILED_PRECONDITION`；Fulfillment 事务内不调用 Order（Ship 先 permit 后 advance 事务），不存在跨库事务。
- 已知恢复缺口：`CancelIfCreated`/`CancelCreatedShipment` 不写 outbox/version，取消不可由 shipment 事件观察；异常/cancel 缺少独立回放队列（见 §8）。

## 7. 兼容 / 回滚

- 本回填不改行为、proto、schema、开关；只是 as-is 文本。未来改动须从本 canonical 出发并按规范流程更新 AC/条款。
- 开关：`CARRIER_REGISTRY_ENABLED`、`DELIVERY_AUTO_CONFIRM_ENABLED` 默认 false；关闭时可回到旧自由文本/无自动确认路径；`FULFILLMENT_SETTLE_CONSUMER_MODE` 默认 `paid`。`settled→paid` 只能由 Director 批准回滚 + 重启；无自动 fallback、无热切换；批准行/expiry/range 不匹配启动即失败（exit 3）。`shadow` 当前始终 exit 4。
- 滚动兼容：`CancelIfCreatedReply.status` 的 `NO_WAYBILL` 是 additive（无新字段）；旧 Order 消费者可能把它视为失败/未知（当前 Order 侧已支持，属 coupling，见 SPEC-0002/Addendum）。`shop.shipment.received.v1` 缺 group 的 payload 属当前兼容缺口（G3），回滚/多组投影须按 human 决定处理。
- **权威兼容**：2026-12-20 human 批准 authority split 后，SPEC-0030 是 fulfillment canonical；SPEC-0002 的 fulfillment-specific 7 条旧 AC 已 `historical`（§4.1），`SHIPMENT_CANCELLED` 旧条款已 `historical/superseded`，SPEC-0002 保留 Order 侧规则且整体未被替代。按 as-is 批准，不声称旧缺陷已修；后续 fulfillment 行为变更须从本 canonical 起步并另立 change。
- schema 只增：0003/0004/0010/0011 无 down SQL；回滚按 ADR 0005 §13.3/ADR-0007 §12 保留数据、代码回退/开关回退；不得静默删数据或回滚已建运单。`0011` 对存量 `settled` NULL expiry 是 fail-closed precheck（需 Director 重签，不自动回填）。

## 8. 已知缺口 / 未决（owner lead，expiry 2026-12-31）

| # | 缺口 / `[NEEDS CLARIFICATION]` | owner / expiry |
|---|---|---|
| G1 | `docs/services/fulfillment.md` 已落后（唯一键 `(order_no)`、无取消、无 consumer、无 integration tests、Receive 参与状态机、delivered 由 Receive 触发等）——见 research §3。建议在 canonical 审查后另做文档勘误；当前以本文件+代码为准。 | lead / 2026-12-31 |
| G2 | `docs/contracts.md` 的 shipment 事件必填字段与 registry/payload 不一致（如 `confirmed_at_unix`、`track_status`、`occurred_at_unix`、`dispute_id`），且仍写 Order 消费 delivered、只列 2 个 fulfillment consumer。另旧 SPEC-0002 AC-57 的 `SHIPMENT_NOT_SHIPPED`/`RECEIPT_DISPUTE_OPEN` 与 §5.2/§5.6 的 `SHIPMENT_CANCELLED` 业务错误码当前均未实现（通用 `FAILED_PRECONDITION`）；这些旧 AC/条款已于 2026-12-20 标 `historical/superseded`（G11 CLOSED），但实现缺口仍是 G2 的 known limitation（按 as-is 批准，修复另立 change）。 | lead / 2026-12-31 |
| G3 | `shop.shipment.received.v1` 的 ConfirmReceipt/自动确认/REJECTED 争议 payload 不含 `fulfillment_group_no`；Order `RunShipmentConsumer` 对空 group 默认 G1。多组订单收货可能投影到错误组——需 human 决定补 producer 字段或改 Order consumer（跨服务契约变更）。 | lead / 2026-12-31 |
| G4 | `RESOLVED_REJECTED` 写 receipt 并发 received，但不更新 `shipments.status`/`track_status`/delivery 字段；无直接测试。与“receipt 确认收货”的直观语义不一致，需裁决是否修。另 `RESOLVED_REJECTED` 的 received 无条件追加（post-receipt 已有 receipt 也会再发一条，见 G15）；状态图已按实际行为修正（receipt 无 stored PENDING，REJECTED 不进 status 箭头）。 | lead / 2026-12-31 |
| G5 | `CancelCreatedShipment`（AfterSales refund-requested）绕过 `exception_state/shipped_at` 守卫、不修改 version、不写 outbox；可取消一个 `CancelIfCreated` 会回答 `ALREADY_SHIPPED` 的 CREATED+exception+shipped_at 运单。两取消路径语义需统一或明确边界。 | lead / 2026-12-31 |
| G6 | `refund_admitted` consumer 不检查 `state=result`；`TRANSIENT_ERROR`/`NO_WAYBILL` 被 ACK 不重试；`CancelIfCreated` 的 `refund_id` 未参与幂等（按状态）。carrier_code 为空时 `tracking_key=NULL`，同 tracking_no 不会被唯一键阻断（仅 registry 开启并且 carrier_code 非空时成立）。 | lead / 2026-12-31 |
| G7 | 既有 CREATED 运单的 carrier/tracking 更新只走 CreateShipment 重入，未强制 Admin/`change_reason`，不写 `shipment_change_logs`；该表与 `shipment_events` 无 writer；没有独立运单改号 RPC。无 carrier webhook 签名适配器实现代码。 | lead / 2026-12-31 |
| G8 | shadow 模式通过批准门后 exit 4（T4.4 未交付）；`settlement_shadow_diffs` 无 writer，无 dual-consume/比对；`docs`/ADR 描述 shadow “只记录/比对”但当前 fail-closed 不启动。 | lead / 2026-12-31 |
| G9 | 轨迹/异常入口不 gate shipment.status：CREATED/CANCELLED 运单也能被写 DELIVERED、delivered_at、evidence、T1 job；异常只 OPEN，`shipment_operation_cases` 无解决/关闭 API/worker；out-of-order 轨迹未专门测试。 | lead / 2026-12-31 |
| G10 | 直接测试缺口（oracle only）：CreateShipment 幂等/并发/已存在更新、Ship 重试不调 permit、ConfirmReceipt 归属/Forbidden/事件、carrier CRUD/audit、Get/List 分页、`ListShipments`/`ListTrackingEvents` 边界（含空 shipment_no）、order.settled consumer、refund consumer TRANSIENT、取消/更新事件、`0011` 迁移执行、outbox payload 断言；**新增**：B1 的 T7/T1 未提交取消分支、B2 two-worker lease race、B3 post-receipt REJECTED/replay 的 event count、B5 nil Order client、B6 重投 version/字段副作用、AC-05 Ship/cancel race、AC-08 同 event_id replay 与枚举/匹配校验、AC-10 窗口过期/周末算术/late OPEN、AC-11 REJECTED 分支、AC-19 共用 outbox 测试。所有 AC 仍 `未验证`，不得仅凭这些 oracle 声称已验证。 | lead / 2026-12-31 |
| G11 | **CLOSED 2026-12-20（human authority split approved）**：human 2026-12-20 批准 SPEC-0030 为 fulfillment canonical；`specs/README.md` canonical inventory 已登记 fulfillment → SPEC-0030；SPEC-0002 §15.1 AC-57/58/59、§15.2 AC-21/22/35/37 已标 `historical`（原 check refs/evidence 保留），§4.2 AC-48 与 §5.2/§5.6 的 `SHIPMENT_CANCELLED` 条款追加 historical/superseded 指针（映射见本文件 §4.1）。`SHIPMENT_CANCELLED` 仍未实现（通用 `FAILED_PRECONDITION`，留 G2；按 as-is 批准，修复另立 change）。原记录保留：「**B4：SPEC-0002 双权威/错误契约**。`specs/README.md` 仍说 fulfillment 无 canonical 并指向 SPEC-0002；SPEC-0002 §15.2 的 fulfillment AC-21（`有引用`）、AC-22/35/37（`已验证`）、§15.1 AC-57/58（`有引用`）、AC-59（`未验证`）及 `SHIPMENT_CANCELLED` 条款仍未 historical/superseded。本 draft 未改它们；human 必须确认 authority split（fulfillment 拥有运单/轨迹/签收/争议，SPEC-0002 保留 Order 准入/许可/退款）并给出逐条 supersession/history 映射，然后才可更新 SPEC-0002 状态与 README canonical inventory。`SHIPMENT_CANCELLED` 当前未实现（返回通用 FAILED_PRECONDITION）：修代码或经 human 批准 supersede 旧条款，不能以文档勘误关闭。」 | lead / 2026-12-31（closed 2026-12-20） |
| G12 | **B5：`OpenReceiptDispute` 无 Order client 会 panic**。`OpenReceiptDispute` 直接调 `orderForShipment`，后者调用 nil `s.orders.GetOrder`；没有 `ConfirmReceipt` 的 nil 守卫。当前不是 `UNAVAILABLE` 而是 panic；需修代码并加错误路径测试，或由 human 接受该高风险缺陷（owner/expiry）。 | lead / 2026-12-31 |
| G13 | **B1+B2：auto-confirm 事务与 lease 缺陷**。B1：T7 `IN_TRANSIT`/`OUT_FOR_DELIVERY`、T7 `DELIVERED`/其他 track、T1 无有效 `delivered_at`、非 confirm 或 `status != SHIPPED` 分支 UPDATE job `CANCELLED` 后未 `tx.Commit()`，rollback 丢弃，job 保持 PENDING 且 lease 留到过期（已有 receipt/OPEN dispute/missing shipment 分支 commit；T1 未到期 commit 回 PENDING；成功 commit DONE）。SPEC-0002 §15.2 AC-35 注已记该 pre-existing 问题。B2：lease 不 fencing（claim 无 lease/version 谓词），两个已选中 worker 可覆盖 lease；先者提交 receipt/status/DONE 后后者仍可把 job 改为 CANCELLED，出现 DONE→CANCELLED；需修复并加 focused two-worker MySQL test，或 human 明确接受为 as-is 高风险 gap。 | lead / 2026-12-31 |
| G14 | **B6：自动建单重投副作用/有效 queue**。order.paid/settled 的 handler 总传 `Carrier='AUTO'`；已有 CREATED 运单重投时进入 CreateShipment existing 分支（carrier 非空），重写 carrier/warehouse/`version+1`/`updated_at`（carrier_code/tracking_no 为空则保留原值），即使不建第二行也不发新 created；非 CREATED 时 UPDATE 0 行。`RunOrderSettledConsumer` 入参 queue 为空，但 `consumer.Subscribe` 使有效 queue=durable=`fulfillment-order-settled`。需 human 决定是否把重投改成真正 effect-idempotent；当前 as-is 见 §3.7/§5.3。 | lead / 2026-12-31 |
| G15 | **B3：receipt/event 幂等边界**。`ResolveReceiptDispute` 的 REJECTED 分支在 `INSERT IGNORE` 后**不检查 RowsAffected**，无条件 append received；post-receipt dispute（receipt 已存在）再 REJECTED 会再发一条 received，且不更新 status（G4）。`ConfirmReceipt` 的幂等成功只在 Order client/订单归属/CANCELLED/status/OPEN dispute 前置检查全部通过且 receipt 已存在时成立；post-receipt OPEN 争议、Order client 缺失/失败或归属不符会先失败。canonical 需 human 决定是否改成“仅新插入 receipt 才发 received”并补 post-receipt REJECTED/replay 的 event-count 测试。 | lead / 2026-12-31 |
| G16 | **未决语义（非阻断）**：① T7→T1 仲裁未定——`upsertAutoConfirmJobTx` 会把仍 PENDING 的 T7 改成 T1 并换 due（可能提前），SPEC-0002 §15.2 AC-35 注要求 ADR-0005 决策；② `OpenReceiptDispute` 先检查证据窗口再查 OPEN，窗口过期后已有 OPEN 不再幂等返回（dispute 自己的 3 工作日 SLA 可能超过 24h/15d 证据窗口）；③ `track_status=DELIVERED` 只对 rank 是终态，新 DELIVERED 事件仍 version+1、覆盖 delivery_source（包括 USER_CONFIRM）、写入/忽略 evidence、尝试 upsert T1 job、追加 delivered；④ `receipt` 无 stored PENDING，load 由行存在性派生。 | lead / 2026-12-31 |
| G17 | **非阻断 security/audit 缺口**：carrier 变更与 `carrier_audit_logs` 插入是两个独立写（无事务）：carrier 行已改后 audit 失败会返回 error 但变更不回滚；`UpdateCarrier` 不要求 name 非空（empty name 可写入），且只有 Create 有非空 name 校验；服务层无鉴权/授权。需修或 human 接受为 as-is gap。 | lead / 2026-12-31 |
| G18 | **跨开关：carrier registry 开 + 自动建单**。`CARRIER_REGISTRY_ENABLED=true` 时 consumer 自动建单传 `Carrier=AUTO`、`carrier_code` 空；`CreateShipment` 校验失败 `FAILED_PRECONDITION` → 重试/DLQ，无法自动建单。需 human 决定默认 carrier 或开关交互；当前 as-is 事实见 §3.7。 | lead / 2026-12-31 |

## 9. ADR / 来源 / 回填置信度

- **ADR**：ADR-0005（运单/轨迹/签收、carrier registry、tracking 唯一、T1/T7、争议、开关；A-08/A-09、§7/§13/§14）与 ADR-0007（发货许可、`CancelIfCreated`、自动建单与 `order.settled` 三态 switch、影子/回滚；§5.2/§5.3/§6、§12.5.6）为主；ADR-0014（`shipment.dispute_resolved` 增加 `fulfillment_group_no`）；ADR-0026（Order 单一退款写者/退款编排边界，仅作边界引用）；ADR-0007 Amendment 1 Addendum AC-50（`NO_WAYBILL`/REVIEW_REQUIRED）。未找到 `docs/adr/0028-*`（本仓无该 ADR），不能引用；`docs/adr/README.md` 无 fulfillment 专属 0028。
- **置信度**：CreateShipment 校验/分组/幂等、Ship 许可、轨迹/自动确认/争议主路径从代码+MySQL 集成测试高；读取/管理 API、消费者边界、并发恢复有 oracle 或部分测试为中；docs 漂移、跨服务 group payload、reject 收货状态、取消路径一致性、shadow 未实现、B1/B2 auto-confirm 提交/lease、B3 receipt/event 幂等、`SHIPMENT_CANCELLED` 未实现、B5 nil Order client、B6 自动建单重投副作用为低/需 human 决策。`未验证` 表示未经独立审查，不代表代码失败；本文件已按 `.tmp/review/FULFILLMENT-CANONICAL-01/REVIEW.md` 的独立复审意见（先 FAIL，后 CONDITIONAL-PASS）修正为 as-is 文本，2026-12-20 human 按 as-is 批准（B4 authority split 已批准，G11 CLOSED）。
- **输入来源**：
  - 代码：`internal/services/fulfillment/{service,delivery,cancel_if_created,delivery,consumer,admission_consumer,refund_consumer,dispute_sla,settlement_switch}.go`；`cmd/fulfillment/main.go`。
  - 测试：`internal/services/fulfillment/*_test.go`（AC 表逐项列名）；`cmd/fulfillment/main_test.go`；`internal/platform/config/settlement_switch_test.go`；`internal/integration/ac58_chain*.go`。
  - 迁移：`migrations/fulfillment/0001`–`0011`（含缺号 0008）。
  - Proto/平台：`api/proto/mall/v1/mall.proto` §FulfillmentService/消息、`internal/platform/{outbox,events,consumer,config}`。
  - Spec/ADR：SPEC-0001（historical 溯源）、SPEC-0002（S5/S6/S20/AC-50/AC-57/AC-58/AC-59）、SPEC-0018（Order event matrix/§12）、SPEC-0023（aftersales 边界）、ADR-0005/0007（含 Addendum）、ADR-0014、ADR-0026、ADR-0042/0048（仅边界/对照）。

## 10. Release record

| 项 | 值 |
|---|---|
| release_id | `FULFILLMENT-CANONICAL-01-R1` |
| approved_by | human |
| approved_at | 2026-12-20 |
| scope | fulfillment as-is canonical v1.0.0：运单、轨迹/异常、签收证据/自动确认（T+1/T+7）、收货争议与 SLA、取消/退款准入消费者、order.paid/settled 自动建单、结算 consumer 开关启动门、carrier 管理、读接口；按 base `19c2c03` 的代码/迁移/测试回填（当前 HEAD `50e9937` 仅新增 SPEC-0031，不在本 release 范围）；不改行为/proto/schema/开关；SPEC-0002 的 7 条 fulfillment-specific 旧 AC 标 historical、`SHIPMENT_CANCELLED` 旧条款 historical/superseded（§4.1） |
| AC | 20 条 `FULFILL-AC-01..20` 全部仍 `未验证`，审查者/日期保持 `—`；无 AC verified。SPEC-0002 七条旧 AC 为 `historical`（非 current evidence） |
| supersedes | SPEC-0002 AC-21/22/35/37/57/58/59 → §4.1 的 FULFILL-AC successor；SPEC-0002 `SHIPMENT_CANCELLED` 条款 → FULFILL-AC-05 / G2（当前 generic `FAILED_PRECONDITION`） |
| authority | human 2026-12-20 批准 authority split：SPEC-0030 = fulfillment canonical；SPEC-0002 保留 Order 支付结算/发货许可/退款准入，整体未被替代；`specs/README.md` canonical inventory 已登记 |
| review | 独立契约复审 `review-fulfillment-canonical` CONDITIONAL-PASS（2026-12-20；`.tmp/review/FULFILLMENT-CANONICAL-01/REVIEW.md`，不提交）：B1/B2/B3/B5/B6 文本 blocker 关闭但风险保留；B4 双权威由 human 2026-12-20 authority split 关闭（G11）。本 Release 不声称 PASS 或缺陷已修 |
| known_limitation | 按 as-is 批准、未关闭（owner lead / expiry 2026-12-31，G11 已 closed）：B1/B2 → G13（auto-confirm 未提交取消分支、lease 不 fencing / `DONE→CANCELLED`）；B3 → G15（receipt/event 幂等边界、post-receipt REJECTED 重复 received）；B5 → G12（`OpenReceiptDispute` nil Order client panic）；B6 → G14（自动建单重投重写字段/version）；B4 的 `SHIPMENT_CANCELLED` 未实现 → G2；G3（received payload 缺 group）、G4、G5、G6、G7、G8（shadow exit 4）、G9、G10（直接测试缺口）、G16、G17、G18 仍 open；docs gaps：G1（`docs/services/fulfillment.md` 落后）、G2（`docs/contracts.md` 漂移）。所有缺陷未在本 Release 修复，修复另立 change |
| rollback | 文档回退须另立 human 批准的 change：保留本 Release record、§4.1 与历史原文，再恢复 `specs/README.md`/SPEC-0002 指针；不得静默把 SPEC-0002 旧 AC/`SHIPMENT_CANCELLED` 复为 current。运行/实现回退按 §7：`CARRIER_REGISTRY_ENABLED`、`DELIVERY_AUTO_CONFIRM_ENABLED` 默认 false；`FULFILLMENT_SETTLE_CONSUMER_MODE` 回滚须 Director 批准 + 重启（无自动 fallback/热切换）；schema 只增，不回滚已建运单、不静默删数据 |
