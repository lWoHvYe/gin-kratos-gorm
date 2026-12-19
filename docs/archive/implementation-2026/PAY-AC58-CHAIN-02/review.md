# PAY-AC58-CHAIN-02 — 独立 R3 code-only 审查（round 1）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-CHAIN-02` |
| 级别 / 阶段 / 风险层 | 实现变更（AfterSales 消费者 + cmd wiring）/ **代码** / **R3**（作者声明；审查者未升级） |
| 任务书 base..head | `3a2f774..e9c1998`（代码 `bb8e013`；`bb8e013..e9c1998` 仅 evidence/台账） |
| 审查时仓库 HEAD | `e9c1998` |
| 审查者 | `reviewer-pay-ac41-01`（同域复用；未参与写作；只读；只新增本报告并更新台账/AC-58 验收表） |
| 裁决 | **FAIL（round 1/2；2 blocker + 证据缺口）** |
| 未覆盖（SCOPED 边界） | 多组/拆单订单（事件无 `group_no`）；零元单未在测试中覆盖；并发投递未测；`RunDisputeConsumer`/NATS JSON 未测；`after_sales.source=USER` 语义；`order.paid_cent` vs Payment captured；`GetOrder` 无 deadline；Payment 退款执行/AC-58 harness（CHAIN-03）；AC-58 仍 `有引用`、非已验证 |
| release_status | **NOT RELEASE**；本裁决不批准合入/Release |

## 0. 裁决摘要

**FAIL，2 个 blocker + 证据缺口。** 作者定向测试通过，消费者与当前 producer 的 `source` 字段能对上，且未触碰 Fulfillment receipt/shipment；但独立复现发现：

- **B1（幂等键被截断，资金/售后）**：`client_request_id` 列为 `VARCHAR(64)`（`migrations/aftersales/0006_client_request_id.sql:5`），`clientRequestID` 又硬截断到 64（`aftersales/service.go:1181-1190`）。生产 `id.New()` 的 order/shipment 各 **38 字符**（`ORD`/`SHP` + 19 位纳秒 + 16 hex），`DISPUTE:<order>:<shipment>` 约 **85 字符**；截断后只剩 shipment 的时间前缀（约前 14 位纳秒），随机后缀全被丢弃。同一订单的两个不同 shipment（时间相近）会映射到同一 `client_request_id`，第二笔争议**不会建售后单**（返回第一笔的 after-sale）。审查者 overlay 复现：两笔不同 shipment 只建 1 张，存储键 `DISPUTE:ORD...:SHP17959630000000`（len 64）。
- **B2（事件契约）**：当前 producer（`fulfillment/delivery.go:160-171,771-779`）把 `trackingEventPayload.Source=resolution`（`RESOLVED_UPHELD/RESOLVED_REJECTED`），消费者按 `source` 过滤（`aftersales/dispute_consumer.go:24,50-52`）。但 ADR-0005 §18.8（`docs/adr/0005-...md:1404`）规定 `shipment.dispute_resolved` 必填 `shipment_no, order_no, dispute_id, status, resolved_at_unix`；注册表（`internal/platform/events/registry.go:377`）只校验 `shipment_no, order_no`，未校验 `source`。消费者依赖一个不在 ADR/registry 必填集合里的 `source`：按 ADR 产生的事件（`status=RESOLVED_UPHELD`、无 `source`）会被**静默 no-op**；payload 也缺 `dispute_id`，消费者只能用 order+shipment 归并，重开的同一 shipment 争议无法区分。plan 的 stop condition 明确“需要事件 payload 增字段/新契约 → 停，升级 R3 契约”，本 change 未升级。
- **证据缺口/测试真实性**：作者测试只断言 type/status≠REFUNDED/reason/user/count；**未断言 amount_cent、待审状态精确值、零元跳过、并发投递、`RunDisputeConsumer`/JSON**；零元/金额的证据表未列。多组/拆单 known limitation 已诚实声明；既有 2 个失败在 base `3a2f774` 复现，非本 change。

## 1. 审查方法与独立复跑

先读 SPEC-0002 AC-58、`docs/implementation/PAY-AC58-CHAIN-01/`（半段 harness）、本 change plan/tasks/evidence、`shipment.dispute_resolved` producer（fulfillment/delivery.go）与 registry、AfterSales `CreateAfterSale`/`findByClientRequest`/`clientRequestID`，再读新消费者；作者自述只作输入。

```bash
export GOCACHE=$PWD/.tmp/gocache GOTMPDIR=$PWD/.tmp GOMODCACHE=$PWD/.tmp/modcache \
       GOPATH=$PWD/.tmp/gopath GOFLAGS=-mod=readonly
TEST_MYSQL_DSN='.../mall_ac58_rev?parseTime=true' \
  go test -race ./internal/services/aftersales -run 'TestAC58' -count=1 -v
# PASS TestAC58DisputeUpheldCreatesPendingAfterSale (0.34s)
TEST_MYSQL_DSN='.../mall_ac58_rev2?parseTime=true' \
  go test -race ./internal/services/aftersales \
  -run 'TestAC12RefundCappedByCapturedRemaining|TestConcurrentAfterSaleCreateRespectsCaptured' -count=1
# FAIL 两者（同 evidence 的 2 个既有失败；race/effective amount）
```

**base 复跑**（`git worktree add .tmp/ac58-base 3a2f774`，同一 DSN 分离库）：上述 2 个测试**同样 FAIL**（`TestConcurrent...` race；`TestAC12...` `after-sale refund lines exceed the effective amount`），确认与本 change 无关；evidence 的 base 写的是更早的 `994e40a`，但 `3a2f774` 上同样失败。

**B1 overlay**（`.tmp/repro/ac58_review_test.go`，不改仓库）：

```bash
TEST_MYSQL_DSN='.../mall_ac58_rev_ro?parseTime=true' \
  go test -overlay=.tmp/repro/overlay-ac58.json ./internal/services/aftersales \
  -run 'TestReviewAC58DisputeKeyTruncationCollides' -count=1 -v
# --- FAIL: two distinct shipments created 1 after-sale(s), want 2;
#     stored client_request_id="DISPUTE:ORD1795963000000000000aaaaaaaaaaaaaaaa:SHP17959630000000" len=64
```

- `gofmt -l`/`git diff --check` 无输出；`3a2f774..bb8e013` 只含 `cmd/aftersales/main.go` 一行 + `internal/services/aftersales/{dispute_consumer.go,dispute_consumer_test.go}` + docs；无迁移/proto/Spec；`bb8e013..e9c1998` 仅 evidence/台账。
- 未触碰 Fulfillment：diff 无 fulfillment 文件；消费者只 `GetOrder` + `CreateAfterSale`。

## 2. 模型（变更 + 相邻）

| 事实/状态 | 所有者 | 触发 | 迁移/后置 | 权威 | 结论 |
|---|---|---|---|---|---|
| `shipment.dispute_resolved` | Fulfillment | `ResolveReceiptDispute` | producer payload `shipment_no/order_no/source`；registry 必填 `shipment_no/order_no` | ADR-0005 §18.8；registry | 当前 producer `source` 与 consumer 对上；**ADR required `dispute_id/status/resolved_at_unix` 缺失 → B2** |
| `after_sales` 行 | AfterSales | `HandleDisputeResolved(UPHELD)` | 1 张 `REFUND_ONLY`、`REQUESTED`、amount=paid_cent；`source='USER'`（`service.go:319`） | SPEC-0002 AC-58；人类决策 | 建单语义基本成立；`source=USER` 为审计/语义残留 |
| `client_request_id` | AfterSales | 消费者 metadata | `DISPUTE:<order>:<shipment>`；列 64/截断 64 | AC-58 幂等 | **85→64 截断，shipment 后缀丢失 → B1** |
| `dispute_id` | Fulfillment | 事件 | 未进入 payload/consumer | ADR §18.8 | **缺失；同 shipment 重开争议不可区分 → B2** |
| receipt/shipment | Fulfillment | — | 不变 | AC-58 | 通过（未触碰） |
| 零元单 | AfterSales | UPHELD | `PayCent<=0 || PaidCent<=0` → skip（`dispute_consumer.go:78-81`） | 人类决策 | 代码通过；**测试未覆盖** |
| 多组订单 | AfterSales | UPHELD | `CreateAfterSale` 拒 `split orders require items`（`service.go:129-131`） | plan/evidence known | 已诚实声明；消费者无法处理拆单 |

## 3. Blockers

### B1 — `client_request_id` 截断导致不同 shipment 的争议被当作同一幂等请求（资金/售后）

**违反**：AC-58 的 AfterSales 因果边要求“争议成立 → 进入售后流程”；`client_request_id` 幂等必须能区分不同 shipment/dispute（`pay:<...>` 类身份）；AC-58 evidence 的幂等声明。

**代码**：

- `internal/services/aftersales/service.go:1181-1190`：`clientRequestID` 读取 metadata 后 `if len(key) > 64 { key = key[:64] }`。
- `migrations/aftersales/0006_client_request_id.sql:5`：`client_request_id VARCHAR(64)`；`:10` `UNIQUE(user_id, client_request_id)`。
- `internal/platform/id/id.go:11-16`：`New` = prefix + `UnixNano`（19 位）+ 16 hex；Order/Shipment 各 **38** 字符。
- `internal/services/aftersales/dispute_consumer.go:85-91`：key = `DISPUTE:` + order + `:` + shipment ≈ **85** 字符；`findByClientRequest`（`service.go:1192-1206`）用截断后的 64 字符查重。
- 截断后 shipment 只剩 `SHP` + 前 14 位纳秒；随机 16 hex 后缀被丢弃。同一订单/用户的两个不同 shipment（时间相近）得到同一存储键，第二笔 `CreateAfterSale` 返回第一笔 after-sale，**不建第二张单**。

**可达性**：一个订单/履约组可有多个 shipment（同一组多次发货/多包裹）；`OpenReceiptDispute` 允许对每个 shipment 开争议；`id.New()` 的 shipment 序号在循环中连续生成，时间差常小于 100µs（纳秒前 14 位相同）。单组多 shipment 场景可直接触发；测试用短 ID（`ORD-AC58`/`SHIP-AC58`）掩盖了生产长度。

**复现**：见 §1 的 `TestReviewAC58DisputeKeyTruncationCollides`，输出 `created 1 after-sale(s), want 2`，存储键 len=64。

**测试真实性**：`TestAC58DisputeUpheldCreatesPendingAfterSale` 用 `ORD-AC58`/`SHIP-AC58`（key 长度 <64），无法暴露真实 ID 的截断；它也没有断言 `client_request_id` 的实际值/长度。需要短键（哈希/序号）或提高列宽；这属于实现/契约修复，不是测试补丁。

### B2 — 消费者依赖 `source` 而非 ADR/registry 的事件契约字段（跨服务契约）

**违反**：ADR-0005 §18.8（`docs/adr/0005-fulfillment-quantity-split.md:1404`）规定 `shipment.dispute_resolved` 必填 `shipment_no, order_no, dispute_id, status, resolved_at_unix`；plan 的 stop condition 要求 payload 增字段/新契约时停止并升级 R3 契约。

**代码/事实**：

- producer：`internal/services/fulfillment/delivery.go:160-171` 的 `trackingEventPayload`（`shipment_no/order_no/source/occurred_at`）、`:771-779` 的 `Source: resolution`；**没有 `dispute_id`/`status`/`resolved_at_unix`**。
- registry：`internal/platform/events/registry.go:377` 只要求 `{shipment_no, order_no}`，未要求/校验 `source`；注册表通过不代表 ADR 契约成立。
- consumer：`internal/services/aftersales/dispute_consumer.go:24,50-52` 用 `source == "RESOLVED_UPHELD"` 过滤；`dispute_id` 未读取；`createDisputeAfterSale` 的 key 只有 order+shipment。
- 后果：按 ADR 生成（`status=RESOLVED_UPHELD`、无 `source`）的事件会被静默 `return nil`（消费者 ack 但零动作）；同一 shipment 重开/二次争议（不同 `dispute_id`）会被 order+shipment 键合并为一次，无法建立第二张售后单。当前 producer 恰好写 `source`，所以单测通过，但契约层不成立；这正是 plan stop condition 要拦的情形。

**结论**：当前路径可工作，但消费者把非契约字段作为唯一触发条件、且缺 `dispute_id`；需要回到事件契约（补 `dispute_id/status/resolved_at_unix` 并让消费者用契约字段，或明确记录现有 `source` 为临时契约并升级 Spec/ADR）。这不是本 change 的局部补丁可解决。

## 4. 其他证据缺口 / 非阻断

1. **测试断言不足**：`TestAC58...` 只查 `type/status≠REFUNDED/reason/user/count`；**未断言 `amount_cent` = paid_cent**、`status` 精确为 `REQUESTED`（“待审”）、`client_request_id` 值/长度。evidence 表“金额=已支付、待审”未被测试支撑。
2. **零元跳过未测**：tasks T3/人类决策要求零元跳过；代码有 `PayCent<=0 || PaidCent<=0`（`dispute_consumer.go:78-81`），但 `TestAC58` 无零元用例；evidence 未列该未覆盖。
3. **并发投递未测**：`CreateAfterSale` 有 `UNIQUE(user_id, client_request_id)` + duplicate 处理（`service.go:319-334`），但新测试只顺序调用两次；`findByClientRequest` 的并发竞态未验证。
4. **`RunDisputeConsumer`/NATS JSON 未测**：测试直接调 `HandleDisputeResolved`，未验证 registry 编码/`json.Unmarshal`/`source`/`shipment_no` 字段名、`consumer.Permanent` 处理、`MaxDeliver`。
5. **`after_sales.source='USER'`**：`CreateAfterSale` 固定写 `source='USER'`（`service.go:319`）；争议消费者是系统触发，审计/来源字段仍是 USER；reason/client_request_id 可追溯，但语义上未标记 system/dispute。
6. **金额来源**：消费者用 `order.GetPaidCent()`；`CreateAfterSale` 内部 `capturedForOrder` 用 Payment captured（`settlement.go:49-66`）作为 ledger 上限。正常 `PAID` 两者一致；若历史/异常数据不一致，after-sale 金额可能与实际 captured 不同，需明确。
7. **`GetOrder` 无 deadline**：`createDisputeAfterSale` 的 `s.orders.GetOrder(ctx, ...)` 没有 `context.WithTimeout`（消费者 handler 的 ctx 来自 NATS）；Order 挂起会阻塞该消费者。与 C1 不符；属新代码硬化项。
8. **多组/拆单**：`CreateAfterSale` 对 `len(order.FulfillmentGroups)>1 && no items` 返回 `split orders require items`（`service.go:129-131`），消费者固定无 items；known limitation 已由 plan/evidence 声明，但未在 AC-58 主体覆盖，需保持 `有引用`。
9. **既有失败**：`TestAC12RefundCappedByCapturedRemaining`、`TestConcurrentAfterSaleCreateRespectsCaptured` 在 base `3a2f774` 同样失败（race / effective amount），与本 change 无关；evidence 的 base `994e40a` 更早，但结论成立。aftersales 全包仍红，故本 change 只能 SCOPED/FAIL，不能声称全包 PASS。
10. **AC-58 状态**：新增的消费者只覆盖“UPHELD → 建待审 REFUND_ONLY 售后单”这一段；Payment 退款执行、Approval/worker、AC-58 harness（CHAIN-03）、多组/并发仍未覆盖；AC-58 仍 `有引用`，不得升级为 `已验证`。

## 5. 未覆盖 / 边界

- 多组/拆单（事件无 `group_no`）、零元/非 PAID、并发投递、`RunDisputeConsumer`/NATS JSON、`source=USER` 审计语义、`GetOrder` deadline、Payment 退款执行/AC-58 端到端 harness。
- B1 的短键/哈希方案、B2 的事件 payload 契约补字段（`dispute_id/status/resolved_at_unix`）属于实现/契约修复，须回到 plan/Spec/ADR；不在此给补丁。
- AC-58 仍 `有引用`（本报告只补充 AfterSales 一段证据，不声称 AC-VERIFIED）。

## 6. 结论

**FAIL（round 1/2；2 blocker + 证据缺口）。**

1. **B1**：`client_request_id` 的 64 字符截断使生产 ID 的 `DISPUTE:<order>:<shipment>` 丢失 shipment 随机后缀；同一订单的两个不同 shipment 争议只建 1 张售后单（overlay 复现）。
2. **B2**：消费者依赖当前 producer 的 `source`，而 ADR-0005 §18.8/registry 的契约字段是 `dispute_id/status/resolved_at_unix`（registry 只校验 shipment/order）；缺 `dispute_id` 还会合并重开争议；plan 的 stop condition 要求先升契约。
3. **证据缺口**：金额/待审精确状态/零元/并发/`RunDisputeConsumer` 未测；`source=USER`、`GetOrder` deadline、多组 known limitation 需明确。既有 2 个失败在 base `3a2f774` 复现，非本 change。

作者需修 B1/B2（短键/哈希、事件契约字段或明确临时契约并升级），补金额/状态/零元/并发/消费者 JSON 测试，并重跑 aftersales 定向与 base 对照；不得把既有失败当本 change PASS。**release_status: NOT RELEASE；AC-58 仍 `有引用`；合入/Release 由人类决定。**

---

# Round 2（2026-11-29，head `45f5176`；最终轮）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-CHAIN-02` |
| 级别 / 阶段 / 风险层 | 实现变更（AfterSales/Fulfillment/registry）/ **代码** / **R3** |
| 任务书 base..head | `3a2f774..45f5176`（代码 `c658b33`；`c658b33..45f5176` 仅 evidence/台账） |
| 审查时仓库 HEAD | `45f5176` |
| 审查者 | `reviewer-pay-ac41-01`（同域复用；只读；只追加本段并更新台账/AC-58 验收表） |
| 裁决 | **FAIL（round 2/2；1 新 blocker B3 + B2 残留 + 证据缺口）** |
| 未覆盖（SCOPED 边界） | 单组多 shipment 的整单金额分配（B3）；`resolved_at_unix` 的 registry 必填（B2 残留）；并发投递；`RunDisputeConsumer`/NATS JSON；`source` 旧 producer 回退；Payment 退款执行/CHAIN-03；多组 known；AC-58 仍 `有引用` |
| release_status | **NOT RELEASE**；AC-58 仍 `有引用`、未验证 |

## R2.0 结论摘要

**B1（key 截断碰撞）已关闭；B2 主路径（producer/consumer/registry dispute_id+status）已关闭，但 registry 仍漏 `resolved_at_unix`；新发现 B3：同一单组订单的两个不同 shipment，第一张 1000 全额售后单会占满 captured，第二张被 `CreateAfterSale` 以 `after-sale amount 1000 exceeds remaining refundable amount 0` 拒绝，`RunDisputeConsumer` 把它当 InvalidArgument → 永久（DLQ），第二笔争议无售后单。**

- **B1 关闭**：`disputeAfterSaleKey` 优先 `DISPUTE:<dispute_id>`，无 id 回退 shipment，>64 用 sha256 缩写（`dispute_consumer.go:105-119`）；列/`clientRequestID` 的 64 截断不再作用于本 key。`TestAC58DisputeKeyIsBoundedAndUnique` PASS；`client_request_id=DISPUTE:501`。
- **B2 主路径关闭**：producer 补 `DisputeID/Status/ResolvedAtUnix`（`fulfillment/delivery.go:160-172,772-780`）；registry 要求 `dispute_id/status`（`registry.go:378`）；consumer 以 `Status` 为准、`Source` 回退（`dispute_consumer.go:69-75`）；`fulfillment` + `platform/events` 全包 PASS。
- **B3（新 blocker）**：B1 修复后，B1 overlay 的两个不同 shipment 不再碰撞（key 不同），但第二笔 `CreateAfterSale` 因第一笔已 reserved 1000 而失败；消费者对 `InvalidArgument` 返回 `consumer.Permanent`（`dispute_consumer.go:56-62`），第二笔争议永久无售后单。overlay 输出：`INVALID_ARGUMENT: after-sale amount 1000 exceeds remaining refundable amount 0`。
- **B2 残留**：ADR §18.8 的 `resolved_at_unix` 仍未列入 registry 必填；`shipmentEvent` 类型也没有 `dispute_id`/`resolved_at_unix`（`DisputeID` 被加到了 `inventoryEvent`，`registry.go:73`），required 检查只对 raw JSON key 生效。oracle：`ValidateJSON("shipment.dispute_resolved", {shipment_no,order_no,dispute_id,status})` 通过（缺 `resolved_at_unix` 仍接受）。

## R2.1 独立复跑

```bash
export GOCACHE=$PWD/.tmp/gocache GOTMPDIR=$PWD/.tmp GOMODCACHE=$PWD/.tmp/modcache \
       GOPATH=$PWD/.tmp/gopath GOFLAGS=-mod=readonly
TEST_MYSQL_DSN='.../mall_ac58_r2?parseTime=true' \
  go test -race ./internal/services/aftersales -run 'TestAC58' -count=1 -v
# PASS TestAC58DisputeUpheldCreatesPendingAfterSale / TestAC58DisputeKeyIsBoundedAndUnique / TestAC58ZeroOrderDisputeSkipped
go test -race ./internal/platform/events -count=1
# ok
TEST_MYSQL_DSN='.../mall_ac58_r2_ff?parseTime=true' go test -race ./internal/services/fulfillment -count=1
# ok 10.387s（fulfillment-race.txt 101 RUN）
```

- B1 overlay（旧 `TestReviewAC58DisputeKeyTruncationCollides`，两 shipment 无 `DisputeID`）现在**不是 key 碰撞**，但第二笔在金额处失败：`INVALID_ARGUMENT: after-sale amount 1000 exceeds remaining refundable amount 0`。key 不同（sha 路径正确），所以 B1 的“截断碰撞”关闭；暴露的是 **B3**。
- `TestAC58` 已补 `amount=1000`、`status=REQUESTED`、`client_request_id=DISPUTE:501`（≤64）、零元跳过；作者证据补强成立。

## R2.2 B3 — 单组多 shipment 的第二笔争议无售后单（资金/售后）

**违反**：AC-58 的 AfterSales 因果边应覆盖每个争议 shipment；plan/evidence 的 known limitation 只写“多组订单（`len(FulfillmentGroups)>1`）”，未声明同组多 shipment；人类决策“金额=已支付”对同一订单的多 shipment 全额重复预留不可行。

**代码/事实**：

- `createDisputeAfterSale` 用 `ExpectedAmountCent: order.GetPaidCent()`（`aftersales/dispute_consumer.go:97-99`）——每张售后单都是整单已支付金额。
- `CreateAfterSale` 用 `capturedForOrder`（`settlement.go:49-66`）与 `reserveAmountTx` 占用 captured 剩余；第一张全额售后单 reserved 1000，第二张 available=0，`computedCent > available` 后 `reserveAmountTx` 返回 `InvalidArgument`（`service.go:270-320`）。
- `RunDisputeConsumer` 把 `InvalidArgument`/`FailedPrecondition` 转 `consumer.Permanent`（`dispute_consumer.go:56-62`），第二笔争议进 DLQ，不再重试；用户第二笔 shipment 争议没有售后单/退款。

**可达性**：同一履约组可拆多个 shipment（同组多次发货/多包裹）；每个 shipment 的 post-receipt dispute 都会发 `shipment.dispute_resolved`。`FulfillmentGroups` 只有 1 个时 `validateAgainstOrder` 不拒（`service.go:129-131` 只在 >1 组时拒），消费者会走到金额冲突。

**复现**：B1 overlay 的两个 shipment（`longOrder`+`longShipA/B`）现在 key 不同；第一笔成功、第二笔 `INVALID_ARGUMENT: after-sale amount 1000 exceeds remaining refundable amount 0`。作者 `TestAC58DisputeKeyIsBoundedAndUnique` 只测 `disputeAfterSaleKey`，没有真正建两张售后单，因此未发现 B3。

**说明**：这不是“多组 known limitation”已覆盖的场景；需要按 shipment/组分配金额、或明确声明同组多 shipment 不进入本消费者（known limitation + owner/expiry），不能以 key 修复代替。

## R2.3 B2 残留 / 范围

- **B2 主路径**：producer 已按 ADR §18.8 补 `dispute_id/status/resolved_at_unix`；registry 要求 `dispute_id/status`；consumer 用 `status`；`fulfillment`+`platform/events` 全包 PASS；当前只有 Fulfillment 一个 producer，未发现其他 producer/consumer 因收紧失败。
- **残留**：ADR §18.8 的 `resolved_at_unix` 仍不是 registry 必填；`shipmentEvent` 类型无 `dispute_id`/`resolved_at_unix`，`DisputeID` 被加到 `inventoryEvent`（`registry.go:73`），required 只检查 raw key。oracle 显示缺 `resolved_at_unix` 仍通过；建议补齐，否则 ADR 对齐不完整。
- **plan/scope**：`3a2f774..45f5176` 只含 aftersales/fulfillment/registry/tests/docs，无迁移/proto/Spec；但 plan 的 `baseline_impact`/允许路径仍只写 aftersales+cmd（round 1 文本），未同步 fulfillment/registry；属文档不一致（非 blocker）。
- **`source=USER`**、`order.paid_cent` vs captured、`GetOrder` 无 deadline：round 1 的观察仍在，未在本轮处理。

## R2.4 证据 / 既有失败

- aftersales 既有 2 失败在 base `3a2f774` 同样失败（race / effective amount），非本 change；aftersales 全包仍红，不能声称全包 PASS。
- `fulfillment` + `platform/events` 全包 `-race` PASS（101 RUN）；`TestAC58` 3/3 PASS。
- 仍未覆盖：并发投递、`RunDisputeConsumer`/NATS JSON、`source` 旧 producer 回退、单组多 shipment 金额（B3）、多组、Payment 退款执行/CHAIN-03；AC-58 仍 `有引用`。

## R2.5 结论

**FAIL（round 2/2；1 新 blocker B3 + B2 残留 + 证据缺口）。** B1 的 key 截断碰撞已修；B2 的 producer/consumer/registry 主路径已按 ADR §18.8 对齐（但 registry 漏 `resolved_at_unix`，且类型字段未落到 `shipmentEvent`）。B3 是真实售后缺口：同一单组订单的多 shipment 都发全额 1000 售后单，第二张被 captured 余量拒绝并永久 DLQ，用户第二笔争议没有售后单/退款；plan/evidence 的 known limitation 只覆盖多组，未覆盖同组多 shipment。

作者需修 B3（按 shipment/组分配金额，或明确把同组多 shipment 排除并 human/known limitation），补 `resolved_at_unix` registry 必填/`shipmentEvent` 类型、并发/消费者 JSON/旧 source 回退测试；重跑 aftersales 定向 + base 对照。**release_status: NOT RELEASE；AC-58 仍 `有引用`；合入/Release 由人类决定。**

---

# Round 3（ADR-0014 Accepted 重置后；base `a2a77dd`，head `b9a470e`，实现 `06e027c`）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-CHAIN-02` |
| 级别 / 阶段 / 风险层 | 契约 + 实现变更 / **代码** / **R3** |
| 任务书 base..head | `a2a77dd..b9a470e`（实现 `06e027c`；实现提交只含 aftersales/fulfillment + docs） |
| 审查时仓库 HEAD | `b9a470e`（`06e027c..b9a470e` docs；ADR-0014 由 `reviewer-adr-0014` round 4 PASS，人类 2026-11-30 Accepted） |
| 审查者 | `reviewer-pay-ac41-01`（同域复用；只读；只追加本段并更新台账/AC-58 验收表） |
| 裁决 | **FAIL（R3；2 blocker：B1 registry 契约未对齐、B2 producer 组来源 COALESCE；B3 错组未 fail-closed 非阻断；证据缺口）** |
| 未覆盖 | 部分剩余、行金额 1 分余数/运费、并发投递、旧无组事件端到端、`RunDisputeConsumer`/NATS JSON、CHAIN-03；AC-58 仍 `有引用` |
| release_status | **NOT RELEASE**；AC-58 保持 `有引用` |

## R3.0 结论摘要

ADR-0014 的核心实现已到位：`validateAgainstOrder` 的剩余口径被 `disputeItems` **逐字复用**（`status <> 'REJECTED'` + `line_no` + `quantity`，`service.go:204-215` 对 `dispute_consumer.go:164-168`）；按组 items + `computeLineRefunds` expected 已在测试中验证；多组缺组 fail-closed、单组回退、剩余 0 跳过、`DISPUTE:<dispute_id>`/`DISPUTE:S:<shipment>` 均已实现。**但 2 个 blocker 仍在：**

- **B1（registry 契约未按 ADR-0014 §7 对齐）**：当前 `registry.go:378` 仍是 round 2 的 `required ⊆ {shipment_no, order_no, dispute_id, status}`；ADR-0014 §7 明确“registry 对 `fulfillment_group_no/dispute_id/resolved_at_unix` **不新增必填**（避免滚动期旧 producer 写失败）”，并计划把 `shipmentEvent` 增 `dispute_id/resolved_at_unix`（可选）。实现提交 `06e027c` **没有改 registry**；`shipmentEvent`（`registry.go:132-149`）仍无 `dispute_id/resolved_at_unix`，而 `DisputeID` 被放在 `inventoryEvent`（`:66-83`）。task/evidence 的“registry 补字段（可选，不收紧）”与现状不符；旧 producer（无 `dispute_id/status`）事件仍会被 required 拒绝。
- **B2（producer 组来源对 legacy 不可靠）**：`ResolveReceiptDispute` 用 `LEFT JOIN shipments ... COALESCE(s.fulfillment_group_no, 'G1')`（`fulfillment/delivery.go:739-742`）。ADR-0014 §3.1 要求新 producer **必填真实组**；§11 明确“历史无组事件：单组按整单剩余；**多组 fail-closed**”。`COALESCE` 把缺失/空的组静默写成 `G1`，多组 legacy/缺失 shipment 行会被当作 G1；consumer 因 `event.GroupNo != ""` 不会走 fail-closed，可能给错组建单/退错额度。
- **B3（非阻断）**：consumer 对“事件带了组但组不在订单”没有校验（`disputeGroup` 直接返回 `event.GroupNo`，`dispute_consumer.go:139-156`），`disputeItems` 无行 → 走“剩余 0 跳过+告警”（ack），而不是 fail-closed；ADR §3.4 只写了“缺组”，但错组同样是不可信组范围。建议把 group 存在性校验并入 fail-closed。

## R3.1 已核验通过

- **剩余口径同源**：`disputeItems` 的 `SELECT SUM(i.quantity) ... WHERE a.order_no=? AND a.status <> 'REJECTED' AND i.line_no=?` 与 `validateAgainstOrder`（`service.go:205-210`）逐字一致；`remaining = line.quantity - used`；`after_sale_items` 汇总、`line_no`、`quantity` 同口径。
- **computeLineRefunds expected**：`disputeItems` 的 `items.Quantity = remaining`；`computeLineRefunds`（`refund_lines.go:36+`）计算 `refunds`；`expected = Σ refund.AmountCent`；`CreateAfterSale` 用同一 `computeLineRefunds`（`service.go:270-320`）算 `computedCent`。对 post-receipt（`orderUnshipped=false`）运费为 0，expected 与最终 `effective_amount_cent` 同源；最后一行余数由既有 `computeLineRefunds` 处理（未另写舍入）。
- **多组缺组/单组/剩余 0**：`disputeGroup` 多组缺组 → `apperr.Failed` → `consumer.Permanent`（`dispute_consumer.go:56-62,141-148`）；单组回退该组、无组回退 `G1`；`len(items)==0` → `Warn` + `return nil`（ack），NATS 重投只重复告警、不建单；reopen 新 `dispute_id` 在行剩余 0 时同样跳过。
- **key**：`DISPUTE:<dispute_id>`（ADR §3.3/§5）；无 id 回退 `DISPUTE:S:<shipment_no>`（不是旧 draft 的 `DISPUTE:<order>:<shipment>`）；>64 用 sha256 缩写；`TestAC58DisputeKeyIsBoundedAndUnique` PASS。旧 draft key 无生产存量（ADR 兼容窗口）；实现已统一为 `DISPUTE:S:`。
- **测试**：`TestAC58MultiGroupCreatesPerGroupAfterSale`（两组各 500）、`TestAC58MissingGroupFailsClosed`、`TestAC58ReopenUsesRemaining`、`TestAC58DisputeKeyIsBoundedAndUnique`、`TestAC58ZeroOrderDisputeSkipped` 共 **5/5 PASS**（`-race`）；`fulfillment + platform/events` 全包 101 RUN/0 FAIL（`fulfillment-events-race.txt`）；aftersales 2 个既有失败（AC12/Concurrent）仍为 base 问题。
- **未触碰 Fulfillment receipt/shipment 事实**：消费者只读 Order、写 AfterSales；producer 只读 `shipments.fulfillment_group_no`。

## R3.2 证据缺口 / 范围

1. **部分剩余/1 分/运费未测**：现有 5 个测试只有 full remaining 与 remaining 0；没有“部分剩余建部分单”、行金额非整除（1 分余数）、`freightResponsibilityEnabled` 下的运费后置补退用例。
2. **并发/旧事件/JSON 未测**：`RunDisputeConsumer`/NATS JSON、无 `dispute_id` 旧 producer（`DISPUTE:S:` 回退）、并发投递/同 dispute 重投的端到端未覆盖；`after_sale_items` 中 `REJECTED` 的排除仅有代码层面同源，无独立用例。
3. **范围**：实现提交 `06e027c` 只含 `aftersales/dispute_consumer.go|_test.go`、`fulfillment/delivery.go` + docs；**没有 registry 改动**（B1）。`a2a77dd..b9a470e` 的 range 还包含 ADR-0014 文档、`SPEC-0001/0002/0003/README`、`docs/guides`/`checklists`/`mode-prompts`/`ac-coverage`/qc 等（来自 ADR/格式/状态同步的中间提交）；实现提交本身 scoped，但“range 只含 fulfillment/registry/aftersales/tests/docs、无 Spec 正文”的表述不成立，需在 evidence 中区分实现提交与契约/格式提交。ADR-0014 属本 change 的修订，Spec 的 v1.13.1 引用退场属另一 change（`SPEC0002-AC-COVERAGE-RETIRE-01`）。
4. **producer 组来源**：`LEFT JOIN shipments` 在 resolve 事务内读取，`FOR UPDATE` 覆盖 dispute+shipment 行；但 `COALESCE(...,'G1')` 使 missing/空组不可 fail-closed（B2）；`shipments.UNIQUE(order_no, fulfillment_group_no)` 保证一组一 shipment 的前提成立。

## R3.3 结论

**FAIL（R3；B1/B2 blocker + B3/证据缺口）。** ADR-0014 的组范围、剩余口径、expected 同源、缺组 fail-closed、剩余 0 跳过、key 回退均实现；但 registry 仍带 round 2 的 required `dispute_id/status`、`shipmentEvent` 未补字段（与 ADR §7 及 task 声明不符），producer 的 `COALESCE` 又把缺失组当 G1（多组 legacy/缺失 shipment 会错组）。这两点会破坏滚动兼容与组归属，必须在合入前修复/对齐；错组 present 的 fail-closed 与部分剩余/1 分/运费/并发/旧事件证据为补充项。

**release_status: NOT RELEASE；AC-58 仍 `有引用`；合入/Release 由人类决定。**

---

# ADR-0014 Round 2（reset 后 round 2/2；`2a3ade0`；chronological Round 4）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-CHAIN-02` |
| 级别 / 阶段 / 风险层 | 契约 + 实现变更 / **代码** / **R3** |
| 任务书 base..head | `a2a77dd..ff3dca3`（实现 `06e027c`/`2a3ade0`；docs `ff3dca3`） |
| 审查时仓库 HEAD | `ff3dca3` |
| 审查者 | `reviewer-pay-ac41-01`（同域复用；只读；只追加本段并更新台账/AC-58 验收表） |
| 裁决 | **SCOPED-PASS（reset 后 2/2；0 blocker；B1–B3 关闭；列未覆盖）** |
| 未覆盖 | 部分剩余、行金额 1 分余数、运费后置、并发投递、旧无组事件、`RunDisputeConsumer`/NATS JSON、CHAIN-03；B2 的 producer 空组/`JOIN` 失败无独立测试；无 groups 订单 + 非 G1 事件组的 fail-closed 边界未测 |
| release_status | **NOT RELEASE**；AC-58 仍 `有引用`，不声称已验证 |

## ADR2.0 结论摘要

**B1/B2/B3 均关闭；0 blocker；SCOPED-PASS。** 作者 round 2 定向测试 **6/6 PASS**；`fulfillment + platform/events` 全包 `-race` PASS（101 RUN）；实现/证据的 range 说明已补。剩余为未覆盖/证据项，不影响本轮关闭：

- **B1 关闭**：`registry.go:378` 的 `shipment.dispute_resolved` required 恢复为 `{shipment_no, order_no}`；`shipmentEvent`（`:132-149`）补 `dispute_id/resolved_at_unix`（omitempty）；`inventoryEvent` 的误加 `DisputeID` 已移除。与 ADR-0014 §7“不新增必填”一致。
- **B2 关闭**：`delivery.go:739-742` 改为 `JOIN shipments s` 取 `s.fulfillment_group_no`，去掉 `COALESCE(...,'G1')`；`:752-754` 对空组返回 `Failed("dispute shipment has no fulfillment_group_no")`。producer 不再静默 G1。
- **B3 关闭**：`disputeGroup` 在 `len(groups)>0` 时校验事件组属于订单（`dispute_consumer.go:147-158`）；不在则 `apperr.Failed("dispute event group is not part of the order")`；`TestAC58UnknownGroupFailsClosed` PASS，0 张单。
- **范围**：evidence 已注明实现提交 `06e027c`/`2a3ade0` 与 `a2a77dd..HEAD` 中其他工作提交（Spec 0001/0002/0003/README、docs/guides 等）的区别；实现提交只含 fulfillment/aftersales/docs，无迁移/proto。ADR-0014 属本 change 契约；Spec v1.13.1 引用退场属另一 change。

## ADR2.1 复跑

```bash
export GOCACHE=$PWD/.tmp/gocache GOTMPDIR=$PWD/.tmp GOMODCACHE=$PWD/.tmp/modcache \
       GOPATH=$PWD/.tmp/gopath GOFLAGS=-mod=readonly
TEST_MYSQL_DSN='.../mall_ac58_r2adr?parseTime=true' \
  go test -race ./internal/services/aftersales -run 'TestAC58' -count=1 -v
# PASS MultiGroup / MissingGroup / Reopen / Key / Zero / UnknownGroup（6/6）
TEST_MYSQL_DSN='.../mall_ac58_r2adr_f?parseTime=true' \
  go test -race ./internal/services/fulfillment ./internal/platform/events -count=1
# ok 9.917s + 1.112s（fulfillment-events-race 101 RUN）
```

- 剩余口径仍与 `validateAgainstOrder` 逐字同源（`status <> 'REJECTED'`、`line_no`、`quantity`）；`computeLineRefunds` expected 与 `CreateAfterSale` 的 `computedCent` 同源（post-receipt 运费 0）。
- 多组缺组 fail-closed、单组回退、剩余 0 跳过+告警、`DISPUTE:<dispute_id>`/`DISPUTE:S:<shipment>`、旧 draft 无存量；未发现新回归。
- aftersales 全包仍有 2 个 base 既有失败（AC12/Concurrent），非本 change；未触碰 Fulfillment receipt/shipment 事实。

## ADR2.2 未覆盖 / 证据缺口（非 blocker）

1. **部分剩余/1 分/运费**：现有 6 个测试覆盖 full remaining、remaining 0、两组；没有“部分剩余建部分单”、行金额非整除（1 分余数）、`freightResponsibilityEnabled` 运费后置补退。
2. **并发/旧事件/JSON**：`RunDisputeConsumer`/NATS JSON、无 `dispute_id` 旧 producer 的 `DISPUTE:S:` 回退、并发投递/同 dispute 重投未端到端覆盖；`after_sale_items` 的 `REJECTED` 排除只靠代码同源。
3. **B2 producer 边界**：`JOIN shipments` 无行（dispute 的 shipment 丢失）与空组 `Failed` 路径没有独立测试；`fulfillment` 全包只证明无回归。
4. **B3 边界**：`len(order.groups)==0` 且事件组非 G1 时 `disputeGroup` 返回该组，`disputeItems` 无行 → 走“剩余 0 跳过”而非 fail-closed；该形态不会由新 producer 产生（新 producer 空组即 Failed），但边界未测。
5. **CHAIN-03**：Payment 退款执行/四服务端到端仍未覆盖；AC-58 仍 `有引用`。
6. **范围**：`a2a77dd..ff3dca3` 含其他工作的 Specs/docs 提交；实现提交已由 evidence 范围说明；Spec v1.13.1 引用退场不属本 change。

## ADR2.3 结论

**SCOPED-PASS（reset 后 2/2；0 blocker；B1–B3 关闭）。** registry 已按 ADR-0014 §7 恢复 `{shipment_no, order_no}` required 并补可选 `dispute_id/resolved_at_unix`；producer 用真实组、空组 fail-closed；consumer 对未知组 fail-closed；6/6 定向与 101 RUN 全包通过；剩余仅为已列明的未覆盖/证据项（部分剩余/1 分/运费、并发/旧事件/JSON、CHAIN-03、边界测试）。

**release_status: NOT RELEASE；AC-58 仍 `有引用`；合入/Release 由人类决定。**
