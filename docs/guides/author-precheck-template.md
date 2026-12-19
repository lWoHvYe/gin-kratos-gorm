# Author Pre-Contract Check — `<change_id>`

> R3 高风险、contract B 之前由作者填写，复制到 `.tmp/review/<change_id>/AUTHOR-PRECHECK.md`。
> 这是作者自检与 B 输入，不提交、不是 B 判决、不写 AC 状态。每个标题都必须保留；没有内容写“无”并说明理由。写完后再送 contract B，B 会核对它和原始 Spec/ADR/代码。

## 1. Scope matrix

- 订单/实体状态 × 输入来源 × 结果/范围（例如 group_count=1/>1 × source → 哪条路径、哪个 scope、哪些不发）。
- 单组旧行为、legacy、空输入、不支持输入、POST/REVIEW 等边界各是什么。

## 2. Idempotency / durability authority

- 同输入重放靠哪张持久表/唯一键/锁/事务终态？不是哪个（如可清理 outbox/日志/内存）？
- 重放、并发、清理后重放会怎样？已有 guard 哪些保留、哪些按范围绕开？

## 3. Validation / error matrix

- 缺行、数量/金额不符、多值、未知值、跨边界、陈旧版本各是 retry 还是 permanent/DLQ？是否在任何副作用前完成全量校验？
- 旧 scope 的 no-op 或失败分类若保留，逐项明确；不能新 scope 写“不得静默成功”而旧 scope 仍 silent。

## 4. Compatibility / rollback

- 旧事件/旧数据/旧客户端/单组行为如何保持？上线顺序是什么？
- 回滚谁先行、在途/已提交/已 DLQ 的请求怎么恢复？列 stop conditions。
- 哪些 schema/proto/migration 需要，为什么没有？

## 5. Baseline impact

- 哪些现有测试/夹具断言了将被废除的旧行为，逐项点名并说明如何重写。
- 哪些 fixture 不满足新不变量（warehouse、组、scope、source）？哪些测试保持不动？

## 6. Stop conditions

- 哪些事实一旦发现（历史数据违反不变量、依赖未升级、回滚风险、幂等证明失败）必须停止并回到 Spec/ADR？
- 时间盒/2-FAIL 边界。

## 7. AC → check (planned)

| AC | planned check（test/contract/metric/oracle） | 负例/并发 | exit |
|---|---|---|---|
| ... | ... | ... | ... |

## 8. Red seam / test authenticity

- 核心 seam 红测试是什么、在哪次命令/提交观察到失败，绿色条件是什么？
- 负例是否断言错误分类（例如 `consumer.Permanent`）、执行器调用数 0、状态未变？
- 多 item/batch 的负例是否覆盖“非首项”失败，验证“所有校验先于任何副作用”？
- 测试是否真的命中目标分支（不是一个更早 quota/guard 导致 err!=nil 的假绿）？
- 若未按红先行，记录偏差；可用反向变异补充，但不能冒充红先行。
