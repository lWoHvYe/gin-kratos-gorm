# Author Check（送审前作者门；不过不送审）

1. **模型表**：状态/所有者/迁移/触发/后置/权威/AC；每条新句映射。
2. **矛盾/可达**：状态机、迁移、事件、权限、双写；列矛盾清单。
3. **file:line**：每个引用打开确认；不靠摘要/记忆。
4. **迁移不可变**：已应用 migration 不改；新增 ALTER/backfill；旧 0027/0028 类问题。
5. **check ref**：test/contract/metric/oracle 真实存在；源码路径不算 test。
6. **AC 状态**：作者留空 `—`；不预填未验证/有引用。
7. **旧路径**：旧 caller/consumer/直退是否退役；flag/回滚明确。
8. **端到端**：命令可跑；不是只跑单测；证据绑定 HEAD。

自动化：`make author-check`（路径/迁移/check ref/AC 状态/旧调用）。
失败：不送审；先修事实/设计，不把 reviewer 当 QA。
