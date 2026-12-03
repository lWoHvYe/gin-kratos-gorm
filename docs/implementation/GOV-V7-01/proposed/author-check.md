# Author Check（送审前作者门；不过不送审；不是 B/审批点）

1. **模型表**：状态/所有者/迁移/触发/后置/权威/AC；每条新句映射一行。
2. **矛盾/可达**：状态机、迁移、事件、权限、双写；列矛盾清单 + 可达性。
3. **`文件:行号`**：每个引用打开确认；不靠摘要/记忆。
4. **migration 不可变**：已应用文件不改；新增 ALTER/backfill；0027/0028 类问题。
5. **check ref**：test/contract/metric/oracle 真实存在；源码路径不算 test；planned 测试在代码阶段才要求存在。
6. **AC 状态**：作者留空 `—`；不预填未验证/有引用/已验证。
7. **旧路径**：旧 caller/consumer/直退是否退役；flag/回滚明确。
8. **端到端**：命令可跑；不是只跑单测；证据绑定 HEAD。
9. **`make author-check` 通过**（迁移/计划/AC 状态/file:line；代码阶段再加 test/old-path）。

## 决策权（与 AGENTS §10 一致）

- 批准 Spec/ADR 内的技术选型由作者定；业务/契约/状态所有权/架构缺陷/不可逆交人类。
- 人类批准点：Spec+ADR、合入、Release、豁免/KL；技术实现不上交。

## DoD

端到端可运行、旧路径退役/flag、AC ref 真实、负例/并发/故障证据、迁移可回滚、无半接线。

## 2-FAIL 定义

- `1 次 B = 初次 + 一次修复验证`；same issue=同一关闭判据未满足。
- 2 次 FAIL 停止/分类：fact→修作者门+当前 change；design→Spec/ADR/人类；implementation→代码 B。
- reset 回设计层；不做第三版局部补丁。

## 指标（每次 change / Release）

fact/design/implementation blocker 数及占比；review 轮次；半接线时长；技术问题上交数；端到端时间。分母=blocker 总数或 change 数，owner=lead；每次只改一个变量。
