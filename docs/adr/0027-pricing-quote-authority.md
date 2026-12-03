# ADR-0027 — Pricing：Quote 权威、Coupon/Promotion 状态与清理

| 项 | 值 |
|---|---|
| Status | **Proposed（R3 契约；待审/人类批准）** |
| Change ID | `PRICING-SPEC-01` |
| Tier | L2（价格/优惠/跨服务） |
| Base | `0a52651` |
| Spec | `specs/0017-pricing/spec.md` v0.2 |
| Related | SPEC-0001（historical，quote allocation/AC-03/04/05/28/34/38）、SPEC-0002、ADR-0005 |

## 0. 决策

1. **Quote 是绑定价格输入，不是 advisory**：Quote 有效期内 Order 必须按 quote 的 total/discount/freight/pay 下单，不重新定价；Quote 必须绑定 `user_id`，Order 校验 quote 属于当前用户；过期/hash 不匹配拒绝下单。
2. **Allocation hash 持久化**：`quotes.allocation_hash` 必须写入/读回；Order 以非空 hash 校验 stale preview。当前代码计算但未落库，作为 bug 修复，不是行为。
3. **Coupon 状态机**：`AVAILABLE -> LOCKED -> USED`；`unlock` 仅 LOCKED→AVAILABLE；`consume` 仅 LOCKED→USED；重复 lock 幂等；过期 sweeper 只释放 LOCKED；锁以 `(coupon_id,user_id,order_no?)` 唯一/version CAS（当前无唯一键，修复）。
4. **Promotion stacking**：
   - priority 模式：按 priority 顺序选，`allow_with_coupon=false` 时 coupon 已用则拒绝；`stack_group` 同组互斥；exclusive 不混；最多 10 条。
   - best 模式：候选 >12 时回退 priority；否则选 score=`discount+shipping` 最高；exclusive 优先，不混非 exclusive。
   - 条件环境只提供 `coupon_applied`（不提供 coupon 金额）。
5. **优惠仲裁**：先 coupon 校验/封顶 total，再 promotion 计算；总折扣 > total 时 promotion 优先、coupon 削减；分项金额保持一致。
6. **Freight**：门槛基数为**折后行金额之和**；门槛 9900、运费 1000、每 group 只计一次；`maxQuantity=999`、`quoteTTL=15m`、`quoteRetention=30d`。
7. **清理**：删除 `expires_at < now-30d` 的 quote/lines/groups；不删除 30 天内 quote；“已使用”无独立标记，需在 Spec 记录为缺口并加只读引用检查。
8. **TCC**：Try=LOCKED（幂等）；Confirm 仅 LOCKED→USED；Cancel 仅 LOCKED→AVAILABLE；Query prepared=LOCKED/USED（按实际语义定）；无 coupon quote 的 Query 不得返回误导 true。
9. **所有权**：Pricing 拥有 quotes/quote_lines/quote_groups/coupons/promotion_campaigns/promotion_rules/promotion_reservations/items/budget/outbox；Catalog 拥有 SKU price/status；Order 只读 quote/写 order。
10. **ADR**：本 ADR 取代“pricing 无 ADR”的回填结论；SPEC-0001 历史 AC 以引用保留，不复制。

## 1. 备选与否决

- 保留 quote advisory：Order 可重新定价，与现有 Order 直接复制 quote 金额矛盾；否决。
- 不持久化 hash：stale preview 校验被绕过；否决。
- Coupon 无唯一锁：并发双锁；否决。
- 清理仅 quotes/lines：孤儿 quote_groups；否决。

## 2. 后果

- Quote proto/Order 校验需增加 user_id/绑定；quote hash 落库；coupon 锁唯一键；cleanup 删 groups；promotion 语义/测试补齐；TCC 状态机收紧。
- 迁移：pricing 0001–0011（0004 DROP dtm_barrier 破坏性）；新增列/唯一键需 expand/contract。
- 代码后续实现/审查；本 ADR 不声称已实现。
