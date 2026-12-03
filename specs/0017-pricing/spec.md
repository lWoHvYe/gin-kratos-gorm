# Pricing — quote / coupon / promotion / TCC

| 项 | 值 |
|---|---|
| status | backfilled (draft)；契约 B 待审 |
| owner | lead |
| version/base | v0.1 / code `a873687` |
| scope | PricingService：quote、coupon、promotion evaluate/reserve/confirm/release、TCC consume、cleanup/sweeper |
| non-goals | 不改 Inventory/Order 价格权威；不写 payment；不设计新促销引擎 |

## 1. 核心链路覆盖

1. `CreateQuote`：校验 user/items → 读 Catalog SKU 价格/状态 → 行金额 → 优惠（coupon+promotion）→ 拆分 allocations/分组 → 分摊折扣/运费 → 持久化 quote。
2. `GetQuote`：存在/过期；返回持久化快照。
3. Coupon：Lock/Unlock/Consume + 过期 sweeper；按 user/code/时间/门槛校验。
4. Promotion：Evaluate（priority/best/exclusive）→ Reserve/Confirm/Release → 过期释放；order paid/cancelled consumer。
5. TCC：Try/Confirm/Cancel/Query consume。
6. Cleanup：过期 quote retention 清理。

## 2. 行为

- 金额整数分；行金额 `price*quantity` 溢出检查；quote 总价上限检查。
- `CreateQuote` 只接受正 user、正数量；SKU 必须 ENABLED/ON_SALE；Catalog 读取失败 fail-closed。
- Coupon：resolve by code/id；校验 user、门槛、有效期、状态；折扣不超过 total；锁定需幂等/CAS；未锁/已消费不能重复。
- Promotion：规则条件（expr）匹配 scope；priority 不混 exclusive；best 选最高折扣；`CouponApplied/CouponDiscountCent` 参与条件；返回 discount/shipping_discount/snapshot/version。
- 折扣分摊：订单级折扣按行最大余数分摊；运费折扣只进 group/freight，不进 line discount；行 paid 金额/单价不可变。
- 拆分：allocations 必须覆盖每个 SKU、数量之和等于请求、每 SKU ≤ `maxQuoteLinesPerSKU`；group 编号按 warehouse_id 升序 G1..；≤ `maxQuoteGroups`。
- 运费：订单级门槛（AC-05）；每个 group 只计一次（AC-04）；`pay_cent = total - discount + freight`。
- Quote 保存快照（lines/groups/discounts/freight/coupon/promotion snapshot/version/allocation hash）；过期 quote 不能用于下单（GetQuote 返回 FailedPrecondition）。
- Promotion reserve/confirm/release 幂等；过期释放；order paid consumer 确认；order cancelled consumer 释放。
- TCC consume 幂等；Query 返回 prepared；confirm/cancel 只对 prepared。
- Quote cleanup 按 retention 删除过期 quote/line，不删未过期/已使用。

## 3. AC

| AC | behavior | check type | check ref | status |
|---|---|---|---|---|
| AC-Q1 | quote 必填/SKU 状态/金额/上限 | test | `service_test.go`；`quote_groups_test.go` | 未验证 |
| AC-Q2 | 拆分覆盖/数量和/每 SKU 上限/≤3 组 | test | `quote_groups_test.go` | 未验证 |
| AC-Q3 | group 编号按 warehouse 升序 | test | `quote_groups_test.go`（TestAC38） | 未验证 |
| AC-Q4 | 运费门槛 order 级/每 group 一次 | test | `quote_groups_test.go`（AC04/AC05） | 未验证 |
| AC-Q5 | 折扣分摊/行 paid/运费折扣不进 line | test | `quote_groups_test.go`（AC03/AC34） | 未验证 |
| AC-Q6 | promotion priority/best/exclusive | test | `promotion_test.go` | 未验证 |
| AC-Q7 | coupon lock/unlock/consume/校验 | test | 无直接 quote coupon 测试（未验证） | 未验证 |
| AC-Q8 | promotion reserve/confirm/release/过期 | test | `promotion_test.go`（部分）；reserve/release 待补 | 未验证 |
| AC-Q9 | TCC consume/prepared/query | test | `tcc.go` 无行为测试（未验证） | 未验证 |
| AC-Q10 | quote cleanup retention | test | `quote_cleanup_integration_test.go` | 未验证 |
| AC-Q11 | 过期 quote 不能下单 | test | 无直接测试（GetQuote 过期未验证） | 未验证 |

## 4. 所有权

| 状态/表 | 唯一写者 |
|---|---|
| `quotes/quote_lines` | Pricing |
| `coupons/coupon_locks` | Pricing |
| `promotion_rules/campaigns/promotion_reservations` | Pricing |
| Catalog SKU price/status | Catalog |
| Order pay/quote 使用 | Order |

## 5. 异常/恢复

- Catalog 不可用 → CreateQuote Unavailable，不生成 quote。
- Coupon 锁定并发 → CAS/唯一键；重复 lock 幂等；过期 sweeper 释放。
- Promotion reserve/confirm/release 幂等；过期释放；consumer 重试。
- Quote cleanup 只删过期且未使用；失败重试/告警。
- TCC Try 重复 → prepared；Confirm/Cancel 只对 prepared。

## 6. 兼容/回滚

- 迁移 0001–0011（0004 DROP dtm_barrier、0008 coupon_locked_at、0010/0011 quote/split money）；非纯增量历史。
- 回滚停 consumer/sweeper/cleanup；quote 快照保留。

## 7. 缺口/冲突

| # | 缺口 | owner/expiry |
|---|---|---|
| P1 | coupon lock/unlock/consume 无直接测试 | lead/2026-12-31 |
| P2 | TCC consume 无行为测试 | lead/2026-12-31 |
| P3 | 过期 quote 不能下单无测试 | lead/2026-12-31 |
| P4 | Promotion reserve/confirm/release 测试不足 | lead/2026-12-31 |
| P5 | `quoteTTL`/retention 边界未在 AC 断言 | lead/2026-12-31 |
| P6 | 与 Order 价格权威边界（quote 是 advisory）未在 SPEC-0002 明示 | lead/2026-12-31 |

## 8. ADR

- 无新 ADR：as-is 回填；价格/促销既有 ADR 继续有效。

## 9. 引用

- SPEC-0002 AC-03/04/05/28/34/38 的报价/分摊/运费/组号；Order 下单校验。
