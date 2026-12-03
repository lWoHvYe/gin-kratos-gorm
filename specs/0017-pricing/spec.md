# Pricing — quote / coupon / promotion / TCC（v0.2）

| 项 | 值 |
|---|---|
| status | **approved 1.0（2026-12-03 human；契约 B 限定 PASS；代码待实现）** |
| owner | lead |
| version/base | v0.2 / `40eac24` |
| ADR | **ADR-0027**（quote 权威、coupon 状态、promotion stacking、cleanup） |
| scope | PricingService：quote、coupon、promotion、TCC、cleanup/sweeper |
| non-goals | 不写 Order/Inventory/SKU 表；不实现新促销引擎；不复制 SPEC-0001 历史 AC |

## 1. 核心链路

1. `CreateQuote`：user/items → Catalog SKU 价/状态 → 行金额 → coupon → promotion → 拆分/分组 → 折扣仲裁 → freight/pay → 持久化。
2. `GetQuote`：存在/过期；返回持久化快照。
3. Coupon：Lock/Unlock/Consume + 过期 sweeper。
4. Promotion：Evaluate（priority/best/exclusive）→ Reserve/Confirm/Release/Expiry；order paid/cancelled consumer。
5. TCC：Try/Confirm/Cancel/Query。
6. Cleanup：过期 quote retention。

## 2. 行为（as-is + 决策）

- 金额整数分；行金额溢出/总价溢出拒绝。
- `CreateQuote`：正 user/quantity；SKU `ENABLED/ON_SALE`；Catalog 失败 Unavailable；无 coupon/promotion 时仍生成 quote。
- **Quote 是绑定价格输入**：有效期内 Order 必须按 quote 的 total/discount/freight/pay 下单；Quote 绑定 `user_id`，Order 校验归属；过期/hash 不匹配拒绝下单（ADR-0027）。
- Coupon：`AVAILABLE→LOCKED→USED`；unlock 仅 LOCKED→AVAILABLE；consume 仅 LOCKED→USED；重复 lock 幂等；sweeper 只释放过期 LOCKED；锁 coupon 行 `id+status+version` CAS。
- Promotion：
  - priority：按 priority 顺序；`allow_with_coupon=false` 且 coupon 已用则拒绝；`stack_group` 同组互斥；exclusive 不混；最多 10 条。
  - best：候选 >12 回退 priority；否则枚举所有合法子集，score=`discount+shipping` 最高；exclusive 只能单独、**不优先**；per-campaign `stack_mode=EXCLUSIVE` 同 campaign 只选一条；priority 按 `priority DESC,id ASC`。
  - 条件环境只有 `coupon_applied`，无 coupon 金额。
- 优惠仲裁：先 coupon 校验/封顶 total，再 promotion；总折扣 > total 时 promotion 优先、coupon 削减；分项一致。
- 拆分：allocations 覆盖每 SKU、数量和=请求、每 SKU ≤2 行、总组 ≤3；group 按 warehouse_id 升序 G1..。
- 运费：门槛基数=折后行金额之和；门槛 9900、运费 1000；每 group 只计一次；`pay=total-discount+freight`。
- 折扣分摊：订单级折扣按行最大余数；运费折扣只进 group/freight，不进 line；单位 paid 由分摊结果派生。
- Quote 保存 lines/groups/discounts/freight/coupon/promotion snapshot/version/**allocation_hash**；hash 必须写入并读回（当前代码未落库，修复项）。
- 过期 quote 不能下单；`quoteTTL=15m`、`quoteRetention=30d`、`maxQuantity=999`。
- Cleanup：删除 `expires_at < now-30d` 的 quotes/lines/**groups**；30 天内不删；“已使用”无独立标记，作为缺口跟踪。
- Promotion reserve/confirm/release 幂等；过期释放；order paid/cancelled consumer。
- TCC：Try 接受 LOCKED/USED（幂等，当前代码）；**目标** Confirm 仅 LOCKED→USED、Cancel 仅 LOCKED→AVAILABLE、无 coupon Query=false（当前代码不满足，列入 P4 修复）。

## 3. AC（状态由审查者写；当前不预填）

| AC | behavior | check type | planned check | status | 审查者/日期 |
|---|---|---|---|---|---|
| AC-Q1 | CreateQuote 必填/SKU 状态/金额/总价上限 | test | `service_test.go` + 新 `create_quote_test.go`（SKU/上限/非法） | — | — |
| AC-Q2 | 拆分覆盖/数量和/每 SKU≤2/组≤3 | test | `quote_groups_test.go` + 新 2/3 上限负例 | — | — |
| AC-Q3 | group 编号按 warehouse_id 升序 | test | `quote_groups_test.go`（TestAC38） | — | — |
| AC-Q4 | 运费基数=折后行金额；9900/1000；每 group 一次 | test | `quote_groups_test.go`（AC04/05）+ 折扣跨门槛用例 | — | — |
| AC-Q5 | 折扣分摊/行 paid/运费折扣不进 line | test | `quote_groups_test.go`（AC03/34） | — | — |
| AC-Q6 | 优惠仲裁：coupon 先/ promotion 后/超 total 时 promotion 优先 | test | 新 `quote_discount_arbitration_test.go` | — | — |
| AC-Q7 | promotion priority/best/exclusive/allow_with_coupon/stack_group/10/12 回退 | test | `promotion_test.go` + 新 stacking/Evaluate 测试 | — | — |
| AC-Q8 | coupon AVAILABLE/LOCKED/USED/unlock/consume/sweeper | test | 新 `coupon_state_test.go`（含并发 lock） | — | — |
| AC-Q9 | promotion reserve/confirm/release/expiry | test | 新 `promotion_reservation_test.go` | — | — |
| AC-Q10 | TCC Try(LOCKED/USED)/Confirm(LOCKED)/Cancel(LOCKED)/Query(no coupon=false) | test | 新 `tcc_consume_test.go` | — | — |
| AC-Q11 | quote 权威/user 绑定/过期/hash 校验 | test | 新 `quote_authority_test.go` + Order 校验 | — | — |
| AC-Q12 | cleanup 删除 quotes/lines/groups；30 天内保留 | test | `quote_cleanup_integration_test.go` 扩展 groups/负例 | — | — |
| AC-Q13 | 迁移/回滚（0004 DROP dtm_barrier、0010/0011） | test | 新 `pricing_migration_test.go` | — | — |
| AC-Q14 | 新增 allocation_hash/Quote user_id 的 expand/contract/回滚 | test | 新 `pricing_schema_upgrade_test.go` | — | — |

> AC 状态/审查者/日期由契约 B 审查者填写；作者不预填。

## 4. 所有权（实际表）

| 状态/表 | 唯一写者 |
|---|---|
| `quotes` / `quote_lines` / `quote_groups` | Pricing |
| `coupons` | Pricing |
| `promotion_campaigns` / `promotion_rules` | Pricing |
| `promotion_reservations` / `promotion_reservation_items` / `promotion_budget_ledger` | Pricing |
| `outbox_events`（pricing topics） | Pricing |
| Catalog SKU price/status | Catalog |
| Order 使用 quote | Order（只读 quote/写 order） |

## 5. 异常/恢复

- Catalog 不可用 → CreateQuote Unavailable，不生成 quote。
- Coupon 并发 → coupon 行 `id+status+version` CAS；重复 lock 幂等；sweeper 只释放过期 LOCKED。
- Promotion reserve/confirm/release 幂等；过期释放；consumer 重试。
- Cleanup 失败重试/告警；只删过期 >30d；groups 同步删除。
- TCC 重复 Try → LOCKED/USED 幂等；Confirm/Cancel 状态机拒绝非法迁移。
- Order 下单时 quote 过期/hash 空或不匹配/用户不符 → 拒绝。

## 6. 迁移/兼容

- pricing 0001–0011；0004 `DROP dtm_barrier` 破坏性，0008 coupon_locked_at，0010 quote_warehouse，0011 split_money；新增列/Quote proto 字段用 expand/contract；coupon 行 CAS 不涉及 schema。
- 回滚停 consumer/sweeper/cleanup；quote 快照保留；不回滚已消费 coupon/已确认 promotion。

## 7. 缺口/冲突

| # | 缺口 | owner/expiry |
|---|---|---|
| P1 | allocation_hash 当前未落库，Order stale-preview 校验被绕过 | lead/2026-12-31（修复项） |
| P2 | coupon 锁缺 version CAS，并发双锁风险 | lead/2026-12-31 |
| P3 | cleanup 未删 quote_groups，且“已使用”无标记 | lead/2026-12-31 |
| P4 | TCC Confirm 未校验 LOCKED；Cancel 可回退 USED；无 coupon Query 返回 true | lead/2026-12-31 |
| P5 | Quote 无 user_id 字段/Order 未校验归属 | lead/2026-12-31（契约修复） |
| P6 | coupon/promotion/TCC 行为测试不足 | lead/2026-12-31 |
| P7 | 折扣仲裁/运费门槛边界无测试 | lead/2026-12-31 |

## 8. ADR

- **ADR-0027**（quote 权威/coupon 状态/promotion stacking/cleanup）；SPEC-0001 historical 的 AC-03/04/05/28/34/38 仅引用，不复制。

## 9. 引用

- SPEC-0001 §6.4/AC-03/04/05/34/38（historical）；ADR-0005；Order 下单校验；SPEC-0002 价格/结算边界。
