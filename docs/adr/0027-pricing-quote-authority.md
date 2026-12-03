# ADR-0027 — Pricing：Quote 权威、Coupon/Promotion 状态与清理

| 项 | 值 |
|---|---|
| Status | **ACCEPTED 1.0（2026-12-03 human；R3 契约 B SCOPED-PASS）** |
| Change ID | `PRICING-SPEC-01` |
| Tier | **R3**（价格/优惠/跨服务/迁移） |
| Base | `0a52651` |
| Spec | `specs/0017-pricing/spec.md` v0.2 |
| Related | SPEC-0001（historical，quote allocation/AC-03/04/05/28/34/38）、SPEC-0002、ADR-0005 |

## 0. 决策

1. **Quote 是绑定价格输入，不是 advisory**：Quote 有效期内 Order 必须按 quote 的 total/discount/freight/pay 下单，不重新定价；Quote 必须绑定 `user_id`，Order 校验 quote 属于当前用户；过期/hash 不匹配拒绝下单。
2. **Allocation hash 持久化**：`quotes.allocation_hash` 必须写入/读回；Order 以非空 hash 校验 stale preview。当前代码计算但未落库，作为 bug 修复，不是行为。
3. **Coupon 状态机**：`AVAILABLE -> LOCKED -> USED`；unlock 仅 LOCKED→AVAILABLE；consume 仅 LOCKED→USED；重复 lock 幂等；sweeper 仅释放 LOCKED（TTL 30m）；锁以 coupon 行 `id + status + version` 的 CAS 实现（coupon 行唯一，不需要额外唯一键；当前缺 version CAS，修复）。
4. **Promotion stacking**：
   - priority 模式：按 priority 顺序选，`allow_with_coupon=false` 时 coupon 已用则拒绝；`stack_group` 同组互斥；exclusive 不混；最多 10 条。
   - best 模式：候选 >12 时回退 priority；否则枚举所有合法子集，选 score=`discount+shipping` 最高；exclusive 只能单独（不与任何其他规则组合），但**不因 exclusive 而优先**；per-campaign `stack_mode=EXCLUSIVE` 同 campaign 只选一条；并列保留先枚举者。
   - 条件环境只提供 `coupon_applied`（不提供 coupon 金额）。
5. **优惠仲裁**：先 coupon 校验/封顶 total，再 promotion 计算；总折扣 > total 时 promotion 优先、coupon 削减；分项金额保持一致。
6. **Freight**：门槛基数为**折后行金额之和**；门槛 9900、运费 1000、每 group 只计一次；`maxQuantity=999`、`quoteTTL=15m`、`quoteRetention=30d`。
7. **清理**：删除 `expires_at < now-30d` 的 quote/lines/groups；不删除 30 天内 quote；“已使用”无独立标记，需在 Spec 记录为缺口并加只读引用检查。
8. **TCC**：Try 接受 LOCKED/USED（幂等）；Confirm 仅 LOCKED→USED（当前代码直接 Consume，需修复）；Cancel 仅 LOCKED→AVAILABLE（当前可回退 USED，需修复）；Query prepared=LOCKED/USED；无 coupon quote 的 Query 返回 false（当前 true，需修复）。
9. **所有权**：Pricing 拥有 quotes/quote_lines/quote_groups/coupons/promotion_campaigns/promotion_rules/promotion_reservations/items/budget/outbox；Catalog 拥有 SKU price/status；Order 只读 quote/写 order。
10. **ADR**：本 ADR 取代“pricing 无 ADR”的回填结论；SPEC-0001 历史 AC 以引用保留，不复制。

## 1. 备选与否决

- 保留 quote advisory：Order 可重新定价，与现有 Order 直接复制 quote 金额矛盾；否决。
- 不持久化 hash：stale preview 校验被绕过；否决。
- Coupon 无唯一锁：并发双锁；否决。
- 清理仅 quotes/lines：孤儿 quote_groups；否决。

## 2. 后果

- Quote proto/Order 校验需增加 user_id/绑定；quote hash 落库；coupon 行 CAS；cleanup 删 groups；promotion 语义/测试补齐；TCC 状态机收紧。
- 迁移：pricing 0001–0011（0004 DROP dtm_barrier 破坏性）；新增列/Quote proto 字段需 expand/contract；coupon 行 CAS 不涉及 schema。
- 代码后续实现/审查；本 ADR 不声称已实现。

## 3. Verification

- AC-Q1/Q2/Q6：`create_quote_test.go`（必填/上限）、`quote_groups_test.go`（拆分 2/3 上限）、`quote_discount_arbitration_test.go`（coupon/promotion 封顶）；当前未实现，标未验证。
- AC-Q3/Q4/Q5：`quote_groups_test.go` 的 AC38/AC04/AC05 可复跑 PASS；Q4 需补“有折扣跨门槛”。
- AC-Q7：`promotion_test.go` 的 select 单元 + 新 Evaluate/stack/12 回退测试；exclusive 不得优先于更高分组合。
- AC-Q8/Q10：新 coupon/TCC 状态测试，覆盖 LOCKED/USED/Confirm/Cancel/Query no-coupon。
- AC-Q9/Q11/Q12/Q13/Q14：新 reservation/authority/cleanup/migration/schema upgrade 测试；Q14 只覆盖 allocation_hash + Quote user_id 的 expand/contract。
- 所有 AC 状态由审查者写；作者不预填。

## 4. Rollback

- `quotes.allocation_hash`/Quote user_id 采用 expand/contract：先加列/字段并双读，回填/校验，再切 Order 校验，最后旧代码不写；回滚停新校验，旧列保留。
- 迁移 0004 `DROP dtm_barrier` 不可回滚；0008/0010/0011 增量可保留；新增列/字段失败时回滚到上一迁移并保留数据。
- Coupon/TCC 修复回滚：停 sweeper/consumer，保留状态；不得把 USED 回退成 AVAILABLE。
