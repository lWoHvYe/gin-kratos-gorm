# ADR-0054: 支付生产模式：无真实 Provider 时非 dev fail-fast

| 项 | 值 |
|---|---|
| Status | **ACCEPTED 2026-12-30**（human approved SPEC-0037+ADR-0054+high-risk classification and explicit production-blocking/old-instance consequences；Release `PAYMENT-CHANNEL-PROD-VALIDATION-01-R1`；merged 2026-12-30） |
| Change ID | `PAYMENT-CHANNEL-PROD-VALIDATION-01` |
| Tier | 高风险（payment/security 入口、生产启动与可用性；human 确认） |
| Date | 2026-12-30 |
| Deciders | human；lead（作者） |
| Related Spec | [SPEC-0037](../../specs/0037-payment-channel-production-validation/spec.md) |
| Related | [SPEC-0013](../../specs/0013-payment-core/spec.md)、[SPEC-0021](../../specs/0021-gateway/spec.md)、[SPEC-0004](../../specs/0004-seckill/spec.md)、[SPEC-0036](../../specs/0036-seckill-per-user-limit/spec.md) |
| Integration owner | payment / gateway / seckill |

## 背景

仓库的支付实现是 mock-only（`docs/services/payment.md`：`pay_url` 为
`mock://`，没有真实支付 SDK/provider）。现有配置只在非 dev 禁止
`PAYMENT_MOCK_ENABLED=true`，并要求 payment 服务在 mock 禁用时提供
`PAYMENT_SECRET`；但：

- gateway checkout 与 seckill worker 仍固定以 `MOCK` 表示 channel；
- payment service 的默认 channel 仍是 `mock`；
- 没有“真实 production payment provider 已实现/可用”的能力事实；
- 因而非 dev 可以在 mock 路由关闭、secret 已设置的情况下继续启动，并保留
  创建/接受 mock payment intent 的代码路径。

Human 于 2026-12-30 明确选择 **启动即 fail-fast**：本 change 不接入真实 SDK，
非 dev 的 payment/gateway/seckill 支付能力因无真实 provider 而启动失败，
不创建 mock intent；dev 继续 mock；生产支付在后续真实渠道 change 前明确
不可用。

## Clarify decisions

| question | decision | owner | status | approved_by | date |
|---|---|---|---|---|---|
| 非 dev 只有 mock provider、无真实 provider 时怎么处理 | 启动即 fail-fast；payment/gateway/seckill 全进程在 init/listen 前拒绝启动 | author | closed | human | 2026-12-30 |
| 是否允许非 dev 配置非 mock channel 占位 | 不允许；没有真实 provider/SDK，本 change 不提供生产支付 | author | closed | human | 2026-12-30 |
| Service 范围 | payment、gateway、seckill；其他服务不在启动门禁名单，但不能获得 mock 支付能力 | author | closed | human | 2026-12-30 |
| Dev mock 是否保留 | 保留；现有 opt-in mock-pay route 与 seckill mock path 不变 | author | closed | human | 2026-12-30 |
| 是否新增 schema/proto/event/migration | 不新增；不改支付/退款/结算/恢复语义 | author | closed | human | 2026-12-30 |

## 决策

1. **本 build 没有真实 production payment provider。** `payment`、`gateway`、
   `seckill` 在非 `dev` 环境启动时 MUST fail-fast，并在任何 listener/ready/
   DB/NATS/Redis/worker 初始化、支付 intent 创建之前失败。若设置
   `CONFIG_ETCD_PATH`，现有 etcd overlay 客户端读取可先于门禁，但它不是
   服务资源，且不能借此绕过门禁或启动服务。失败必须是非零退出并给出
   明确错误：无可用真实 production payment provider，mock 仅 dev 可用。
   本 change 不提供任何非 dev override 或隐藏的成功路径。
2. **启动服务身份不可被配置覆盖。** 启动门禁与既有 payment/seckill 服务
   范围校验 MUST 以不可变的命令入口/`Load(service)` 实参为身份，错误也
   使用该入口服务名；etcd/配置 overlay 的 `service` 字段与可覆盖的
   `Config.Service` 只可作日志/展示标签，MUST NOT 改变启动门禁、错误入口
   名或 secret 校验范围。非 dev 进程不得以 overlay 设置 `service: order`
   等方式绕过；此规则与 `APP_ENV` 作为可信部署配置分开：`APP_ENV` 未设置/
   为空按既有默认解析为 `dev`，生产必须显式设置且不得错标。
3. **控制面是共享启动配置门禁，不是业务 route 的隐式推断。** 门禁在共享
   config/startup 层表达当前 build 的能力事实（只有 mock provider，且
   mock 是 dev-only），而不是根据“没有 mock-pay route”或“secret 已设置”推断
   生产可支付。`PaymentMockEnabled=true` 在非 dev 继续拒绝；payment 服务在
   mock 禁用时必须有 `PAYMENT_SECRET` 的既有检查继续保留，不能被新门禁掩盖
   或放宽。
4. **Dev 是唯一 mock 环境。** `dev` 的现有 mock payment 路径、opt-in mock-pay
   route、gateway checkout/worker mock intent 与 payment/refund/settlement/
   recovery 测试保持；本 change 不引入真实 SDK/provider 或非 mock channel。
5. **无生产占位 Provider。** 本 change 不新增 `PAYMENT_PROVIDER` /
   `PAYMENT_CHANNEL` 一类可把非 dev 变成“看起来可用”的用户配置。真实 provider
   接入必须另开经批准的 Spec/ADR，定义真实 provider、channel、回调签名/渠道
   校验、退款/结算及端到端验证，并明确更新或取代本 ADR 的门禁。任何非 dev
   的 mock 回退、占位 channel 或仅隐藏 route 的“半生产”状态都是不允许的。
6. **协议/所有权不变。** 不新增表、列、proto、事件、迁移；`payment_intents`/
   callbacks/refunds/outbox 的写入方与状态机不变。本变更只改变生产启动/
   配置事实与可观测错误；不改变 dev 的支付金额、幂等、签名、退款、结算或
   恢复协议。
7. **运维真实性。** 部署文档、runbook 与 Release record 必须明确写出：本
   build 没有真实 provider，非 dev 启动会 fail-fast，生产支付不可用；禁止把
   `APP_ENV=dev`、mock-pay route 或注释写成生产可用。启动门禁只阻止新
   进程，不追溯停止已在运行的非 dev 旧实例；非 dev 滚动更新前/随发布必须
   停止、排空并移除旧 `payment`/`gateway`/`seckill` 实例，否则旧实例仍可
   接受/创建 mock intent，而新 Pod 因 fail-fast 无法 ready。切换期间支付
   不可用是预期后果。回滚恢复旧代码的 mock-capable 启动，同样必须在经批准
   的运营控制下进行，不能借此在非 dev 重新暴露 mock 支付。

## 状态所有权与状态机

| 状态/字段 | 唯一写入方 | 允许迁移 | 终态 |
|---|---|---|---|
| payment provider 能力（本 build） | 本次构建/发布（代码能力事实） | 无运行时迁移；只有未来经批准的 provider change 可改变 | 本 change 中无真实 provider |
| `payment_intents` / `payment_callbacks` / refunds / outbox | Payment（既有） | 既有状态机 | 本 change 不改 |
| service startup/env 配置 | 部署 operator + config loader | `dev`→mock 可用；非 dev→fail-fast | 不持久化，不写业务表 |
| gateway/seckill 支付入口 | 既有 gateway/seckill | 非 dev 不再启动；dev 保留 mock | 本 change 不改 dev 语义 |

没有任何新增状态字段、表或“provider 状态”列。门禁不持久化、不通过 mock
支付路径传播；失败发生在任何 payment intent 写入之前。

## 5 个崩溃窗口

| 窗口 | 预期行为 | 恢复所有者 | 幂等/唯一约束 | 证据 |
|---|---|---|---|---|
| 本地提交后崩溃 | 不适用：本 change 不改持久化写或支付事务；启动门禁在资源初始化前返回 | operator/部署系统 | 无新增写 | 配置单元测试 |
| RPC 成功后崩溃 | 不适用：不新增/改变 RPC 调用；非 dev 没有启动到可调用 RPC 的状态 | 既有支付系统 | 无 | 非 dev 启动失败证据 |
| 重复/乱序/延迟 | 启动/配置校验为确定性纯校验；重复启动不会先进入服务再失败 | 部署系统 | 校验在资源初始化前 | 多服务配置测试/进程 smoke |
| 取消/确认竞态 | 不适用：不触及 payment/order 的取消/确认状态机 | 既有 owner | 无 | 既有 payment/refund/settlement 回归 |
| 外部重放缺失 | 不适用：不新增事件/consumer/outbox；dev mock 事件不变 | 既有 owner | 无 | 既有回归 |

## 备选与否决

- **只关闭 mock-pay route 或把 UI 隐藏**：否决。gateway/seckill 仍会创建
  mock intent，payment 仍接受/默认 mock channel；隐藏 route 不是生产能力
  边界。
- **允许非 mock channel 占位并继续启动**：否决。没有真实 provider/SDK 时，
  网络/回调/退款均无生产实现，会让服务“启动成功但不可支付”，形成虚假生产
  就绪信号；Human 选择的是启动 fail-fast。
- **只在请求时拒绝 mock intent**：否决为本次主门禁。Human 要求启动即 fail-fast；
  运行期拒绝会让服务已监听/暴露并需要额外保活；且没有真实 provider 时
  所有检查都应在启动阶段收敛。未来 provider change 仍可增加运行期校验。
- **立即接入真实支付 SDK/provider**：否决。需要 provider 选择、凭据、
  回调签名、对账/退款/结算和新的高风险 Spec/ADR；本 change 明确不接入。
- **新增可配置 `PAYMENT_PROVIDER` 作为“真实 provider”开关**：本 change 不新增；
  在没有真实实现时它只能是伪造的开启路径，违反 fail-capability 的边界。
  未来 provider change 可以引入 provider capability/config，但必须带真实实现
  与验证。

## 反模式自省

- 没有把多个业务状态揉进 `env`/`PaymentMockEnabled`：门禁只表达“当前 build
  无真实 production provider”，mock 开关/secret 仍是独立的既有安全约束。
- 没有留下可配置的永久 opt-out；本 change 的 fail-fast 是无条件、不可配置的
  能力门禁，直到未来 provider change 以新 Spec/ADR 替换。
- 没有把当前 mock 实现当设计：明确区分 dev mock 与 production capability，
  不把“secret 已设置”或“mock route 关闭”当真实支付。
- 没有半成品真实 provider 协议路径：不新增 provider/channel 配置、SDK、
  callback 或数据库字段。
- 兼容期无默认切换/收口日期：非 dev 直接 fail-fast；dev 继续历史默认。

## 假设与不确定性

- 当前仓库不存在真实支付 provider/SDK；该事实由代码/文档和本 ADR 明确记录。
  Human 已知并选择 fail-fast。
- operator 可能错误设置 `APP_ENV=dev`，或未设置/留空 `APP_ENV`（既有默认
  是 `dev`）。本门禁依赖可信部署配置；生产必须显式设置 `APP_ENV`，在非 dev
  机器上把环境伪装/错标成 dev 仍是配置/运营错误，runbook 必须警告，不能把
  它视为生产授权。
- etcd 等配置 overlay 可以覆盖 `Config.Service`；该字段是日志/展示标签，
  不是启动身份。启动门禁与既有 payment/seckill 安全校验以不可变的入口/
  `Load` 参数为准；overlay 的 `service` 值不能改变门禁结果或错误入口名。
- 本 change 不停止、排空、fence 或迁移已经运行的非 dev 旧实例；它们不
  受 `config.Load` 启动门禁影响。生产/HA 滚动更新必须由 operator 在发布前/
  随发布停止、排空并移除旧实例；不会自动完成，也不能声称门禁本身阻止了
  旧实例的 mock intent。
- 其他服务（admin/order/inventory 等）不在本 change 的启动失败名单；它们当前
  不是 payment intent 创建入口，不能因此获得 mock 支付能力。若未来发现新的
  payment 入口，必须纳入同类门禁并更新 Spec/ADR。
- 真实 provider 的平台、凭据、channel 名称、回调对账、退款和结算语义尚未
  确定；由未来 change 决定，不在本 ADR 中预判。
- UAT 使用 `APP_ENV=dev` mock 的现有约定不变；非 dev（production/HA/staging）
  的 payment/gateway/seckill 将在启动阶段失败，属于本 change 的预期后果。

## 兼容/回滚

- **兼容性**：这是有意的启动契约收紧。非 dev 环境中的 payment/gateway/
  seckill 从“能启动但仅 mock”变为 fail-fast；必须是部署变更的一部分。
  当前生产若没有真实 provider，会明确在启动失败，不能以 mock 继续。
  启动门禁只对新进程生效：旧的非 dev 实例仍可能在滚动更新中继续服务并
  接受/创建 mock intent。operator 必须在发布前/随发布停止、排空并移除旧
  payment/gateway/seckill 实例（或另行阻止其服务）；新 Pod 不能 ready 时
  不得仅等待标准 rollout。`dev` 和现有 mock 测试环境不变。
- **无数据回滚**：无 schema/数据/事件改动；启动门禁不写业务事实。
- **代码回滚**：回滚会恢复旧行为（非 dev 可启动 mock 路径），只允许在
  经批准的运维控制下进行；不得在非 dev 回滚后继续暴露 mock 支付。回滚时
  必须先停止/排空现有实例，不得用回滚恢复已停止的 mock-capable 服务；
  本 change 不为旧实例提供运行时开关或自动替代。回滚必须记录在
  Release/runbook，这不是本 change 的自动路径。
- **未来 provider**：未来真实 provider change 必须 supersede/修订本 ADR，
  添加真实 provider 能力、channel/回调/退款/结算设计、配置与真实测试，
  并先解除本门禁的设计前提；不得只翻转一个 flag。

## 验证

- **PAYCHAN-01**：配置/启动门禁在既有安全校验通过后的 otherwise-valid
  非 dev 组合全部 fail-fast；进程级 smoke（清空 etcd/环境干扰、不可达服务
  依赖）验证非零退出、明确 provider 错误、无监听/创建 intent。
- **PAYCHAN-02**：现有 mock/secret 检查保持其语义和优先级；etcd/配置
  `service` 标签不能改变启动身份或绕过门禁；不能通过环境/非 mock 占位配置
  绕过。
- **PAYCHAN-03**：dev 的 payment/gateway/seckill 现有 mock 与 payment/
  refund/settlement/recovery 回归。
- **PAYCHAN-04**：代码/ADR/配置明确“无真实 provider”；未来 provider 需新
  Spec/ADR；不新增 proto/schema/event/SDK。
- **PAYCHAN-05**：runbook/部署文档/Release 记录明确 fail-fast、不可生产支付、
  旧非 dev 实例必须停止/排空而启动门禁不追溯、回滚控制与后续 provider 边界，
  且不在旧实例清空前声称 mock intent 为零。
- 高风险流程：独立 PRE-REVIEW 与 CODE-REVIEW；AC 状态由审查者写，作者不自标记。

## 后果

- 生产/staging/HA 的 payment、gateway、seckill 将无法启动；这是 human 已在
  本 change 选择的显式失败，不是静默降级。平台在真实 provider 接入前不会
  接受生产支付；其他服务是否继续启动不代表支付可用。
- dev 开发、UAT（`APP_ENV=dev`）和现有 mock/退款/结算/恢复测试保持不变。
- 运维必须更新部署/runbook/告警和对失败的错误解释；不能把 APP_ENV=dev 或
  mock route 当生产可用。非 dev 滚动更新会因新 Pod fail-fast 停在旧实例上；
  operator 必须主动停止/排空/移除旧 payment/gateway/seckill 实例，期间支付
  不可用是预期结果，直到单独的 provider change 提供真实能力。
- 无 schema/数据迁移；无真实 SDK 成本。未来真实 provider 接入需要独立
  Spec/ADR 和完整验证。
- 取代关系：新增 ADR-0054，不取代其他 ADR；未来真实 provider ADR 应
  supersede 本 ADR 或明确修订其门禁与能力假设。
