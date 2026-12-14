# ADR-<NNNN>: <title>

- Status: proposed | accepted | superseded by ADR-<NNNN>
- Date: YYYY-MM-DD
- Deciders: <human/role>
- Related Spec: <path>
- Integration owner: <service/person>

## 背景

问题、约束、当前行为、为什么现在必须决定；引用具体 Spec/INV/代码行。

## Clarify decisions

| question | decision | owner | status(open/closed) | approved_by | date |
|---|---|---|---|---|---|
| | | | | | |

## 决策

一句话结论；列出必须成立的不变量。

## 状态所有权与状态机

| 状态/字段 | 唯一写入方 | 允许迁移 | 终态 |
|---|---|---|---|
| | | | |

- 非法迁移怎么处理；死胡同是否存在。

## 5 个崩溃窗口

| 窗口 | 预期行为 | 恢复所有者 | 幂等/唯一约束 | 证据 |
|---|---|---|---|---|
| 本地提交后崩溃 | | | | |
| RPC 成功后崩溃 | | | | |
| 重复/乱序/延迟 | | | | |
| 取消/确认竞态 | | | | |
| 外部重放缺失 | | | | |

## 备选与否决

- 备选 A：…；否决理由。
- 备选 B：…；否决理由。
- 为什么不用“加锁/加 if/flag 默认 false”等局部修补。

## 反模式自省

- 有没有把多个状态揉进一个字段？
- 有没有同一路径 2 处以上状态分支？
- 有没有把当前实现当设计、让代码反向覆盖契约？
- 兼容期是否有默认切换、收口、移除日期、回滚？
- 是否留下永久 flag/半成品协议路径？

## 假设与不确定性

底层依赖、外部渠道、超时/重试/重放假设；无法证明的部分明确写“不确定”。

## 兼容/回滚

版本、消费者切换、数据迁移、回滚顺序、不会回滚的数据/配置。

## 验证

- 每条决策由哪条 AC/INV/测试/模型/可观测指标核对。
- 高风险：按宪法 12 的并发/故障证据；independent oracle、targeted mutation、stateful property/model 可作辅助。
- 没有独立 oracle 的 claim 标“不能证明 intent”，不得写“已验证”。

## 后果

运维、监控、人工队列、成本、后续清理；取代哪条 ADR（没有写“无”）。
