# SPEC-BACKFILL-PAYMENT-01 plan

| 项 | 值 |
|---|---|
| change_id | `SPEC-BACKFILL-PAYMENT-01` |
| 级别 | 治理/回填（R2） |
| Spec | SPEC-0013 + 0015 + 0016（payment module as-is）；0002/ADR-0034 引用 |
| base | `72642c9` |
| outcome | payment 模块 as-is 契约：intent/callback/settlement/TCC/replay/refund executor 的边界、所有权、事件、幂等、接口、异常齐全；不复制 0002/0016 AC |
| done_when | ① ownership 表；② event/API matrix；③ idempotency matrix；④ TCC new-gid replay 归位；⑤ AC→check ref；⑥ 契约 B |

## 非目标

- 不新建第二个 payment active Spec；不复制 0002/0016 的 AC；不声称已验证。
