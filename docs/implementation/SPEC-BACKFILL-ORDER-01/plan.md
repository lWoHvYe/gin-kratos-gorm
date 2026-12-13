# SPEC-BACKFILL-ORDER-01 plan

| 项 | 值 |
|---|---|
| change_id | `SPEC-BACKFILL-ORDER-01` |
| 级别 | 治理/回填（R2） |
| Spec | SPEC-0018（order module，as-is）+ 0001/0002/0016 引用 |
| base | `72642c9` |
| scope | order module: SPEC-0018 + 0001/0002/0016 引用 |
| verification | `spec-delta.md` AC 表；`go test ./internal/services/order` / `go test ./internal/services/payment`（有 MySQL 时）；`go build ./...`；B 静态核对 + 人类 batch 批准 |
| outcome | order 模块 as-is 契约可判定：边界/状态所有权/事件/幂等/接口/异常齐全；现有 AC 保留，缺口补 AC 或标未验证；不复制 0001/0002/0016 |
| done_when | ① ownership 表覆盖 order 表；② produced/consumed 事件矩阵；③ 幂等/并发矩阵；④ 新 read 字段（review marker）和 action policy；⑤ AC→check ref；⑥ 契约 B |

## Batch/WIP

- 人类 2026-12-13 要求 order/payment 一起开始；本批 2 个 change 由人类书面 batch 批准（WIP=1 例外）。

## 非目标

- 不新建第二个 order active Spec；不复制 0001/0002/0016 的领域 AC。
- 不声称 AC 已验证；不改代码/行为。
