# 0023 — AI ops brief determinism and webhook delivery

| 项 | 值 |
|---|---|
| Status | Proposed 2026-12-02（backfill 回填；待契约 B/人类批准） |
| Deciders | lead（backfill）；human 待批 |
| Related | SPEC-0010；宪法 C4；AGENTS v5.0.0 |
| Supersedes | 无 |

## 背景

AI ops brief 已有代码/测试但没有 active Spec。回填需固定确定性聚合、每日调度、webhook 签名/失败语义。

## Decision

1. **确定性**：`OpsBrief` 所有数字来自 order/aftersales/inventory 聚合 RPC；不用模型生成数字；summary 只格式化。
2. **窗口**：days 默认 1、上限 30；低库存 threshold=10/limit=5；links 由低库存 SKU 生成。
3. **调度**：每日一次；`ai:ops:brief:<day>` done + 30m lock；失败释放 lock，不写 done。
4. **Webhook**：`X-Mall-Timestamp` + `X-Mall-Signature: sha256=HMAC(secret, timestamp.body)`；secret≥16；非 2xx 失败；失败不写 latest/done。
5. **发布**：成功后 latest/done 48h；latest 读不到 -> NotFound。
6. **反馈**：rating±1、comment≤500、day list 1000/180d；不写业务数据。
7. **失败隔离**：ops brief 失败不影响主链路。

## Alternatives

- 模型生成 brief：否决，数字漂移；确定性聚合。
- 无签名 webhook：否决，伪造/重放；HMAC+timestamp。
- 失败也写 done：否决，当天不再重试；只有成功写 done。

## Consequences

- 需要聚合 RPC/Redis/webhook secret。
- 多副本 scheduler 依赖 lock；lock 过期可能重复生成（幂等 latest/done）。
- webhook 无重试队列；失败当天可重试。
- latest/done 48h 后过期。

## Verification

- SPEC-0010 AC-AIO-01/06（有引用）。
- AC-AIO-02/03/04/05/07/08 未验证/known gap。
- 不执行 AI 代码/测试；回填只写契约。
