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
