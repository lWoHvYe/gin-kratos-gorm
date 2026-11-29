# evidence — PAY-AC58-CHAIN-02（按 ADR-0014 重置）

| 项 | 值 |
|---|---|
| change_id | `PAY-AC58-CHAIN-02` |
| 级别 | 契约 + 实现变更 |
| 风险层 | R3 |
| 重置点 | `a2a77dd`（round 2 2-FAIL 后，人类授权按 ADR-0014 重置） |
| 当前状态 | **契约 ADR-0014 round 3 待审；实现未开始** |

## 历史

round 1/2 的实现已按 ADR-0014 废弃；证据不沿用：
- 旧实现按整单 `paid_cent` 建 REFUND_ONLY、无组；
- round 2 的 registry/consumer 改动需按 ADR-0014 §8 重新实现（金额按组行剩余、缺组 fail-closed）。

## 待实现后的证据（tasks T1–T5）

- 多组订单两组各一张售后单，金额=组行剩余；
- 有历史部分售后时按剩余建单，剩余 0 不建单+告警；
- 缺组多组 fail-closed；
- reopen 不重复退；
- key `DISPUTE:<dispute_id>` ≤64。
