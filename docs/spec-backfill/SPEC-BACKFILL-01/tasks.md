# SPEC-BACKFILL-01 — tasks

> 只作执行进度；不承载 AC/Release 状态。Plan: [plan.md](plan.md)

## T1 — seckill discovery

- [x] 圈边界：入口/事件/表/上下游/非目标。
- [x] 列行为：reserve/publish/expire/DLQ/reconcile；标 owner。
- [x] 列现有 test/check ref；无测试的行为标 `未验证`。
- [x] 列未知/歧义；标 owner/expiry。
- [x] 判 ADR：并发/库存/过期/DLQ 是否命中附录 B。

## T2 — seckill spec

> Discovery: [specs/0004-seckill/DISCOVERY.md](../../specs/0004-seckill/DISCOVERY.md)

- [ ] 按 `spec-backfill.md` 模板写 `specs/0004-seckill/spec.md`。
- [ ] AC 可判定；每条 check ref 或 `未验证`。
- [ ] 状态所有权/接口/错误/异常/恢复/兼容写清。
- [ ] ADR 链接或“无 ADR + 理由”。
- [ ] 标 `backfilled` / confidence / unknown。

## T3 — seckill 契约 B

- [ ] 独立 reviewer 审 Spec/ADR；不给补丁。
- [ ] 核边界/非目标、AC 可判定、状态所有权、未知项。
- [ ] 关闭 blocker；记录结果。

## T4 — catalog discovery

> Discovery: [specs/0005-catalog/DISCOVERY.md](../../specs/0005-catalog/DISCOVERY.md)

- [x] 圈边界：商品/SKU 读模型、游标、库存投影消费；不覆盖 inventory 写。
- [x] 列行为/AC/check ref/未知项。
- [x] 判 ADR：跨服务投影/游标/兼容。

## T5 — catalog spec + 契约 B

- [ ] 写 `specs/0005-catalog/spec.md`。
- [ ] 独立 reviewer 审；关闭 blocker。

## T6 — 复盘

- [ ] 记录实际耗时 vs 估算。
- [ ] 统计 AC/check ref/未知项/blocker。
- [ ] 决定：扩到下一批模块 / 调整模板 / 停止。
