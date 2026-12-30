---
id: SPEC-0037
title: 支付通道生产校验：非 dev mock 禁用与启动 fail-fast
status: approved
version: 1.0.0
updated_at: 2026-12-30
owner: lead
approved_by: human
approved_at: 2026-12-30
change_id: PAYMENT-CHANNEL-PROD-VALIDATION-01
domain: payment
supersedes: []
superseded_by: null
adr: [0054]
---

# Feature Specification: 支付通道生产校验：非 dev mock 禁用与启动 fail-fast

**Feature Branch**: `0037-payment-channel-production-validation`
**Created**: 2026-12-30
**Status**: Approved 1.0.0（human 2026-12-30 approved SPEC-0037+ADR-0054+high-risk；PRE-REVIEW R1 FAIL → R2 PASS；CODE-REVIEW R1 FAIL → R2 PASS；merged 2026-12-30 Release `PAYMENT-CHANNEL-PROD-VALIDATION-01-R1`）
**Input**: Human objective 2026-12-30 要求完成 `per_user_limit` 后的“支付通道生产校验” change。当前仓库的 payment 是 mock-only（`docs/services/payment.md`）：非 dev 已禁止 `PAYMENT_MOCK_ENABLED`、payment 服务在 mock 禁用时要求 `PAYMENT_SECRET`，但 gateway checkout 与 seckill worker 仍固定使用 `MOCK` channel，payment 默认 channel 为 `mock`，且没有真实 provider/SDK。Human 于 2026-12-30 明确选择：**启动即 fail-fast**——本 change 不接入真实 SDK；非 dev 的 payment/gateway/seckill 支付能力启动因 mock 禁用且无真实 provider 而失败，绝不创建 mock intent；dev 继续 mock；生产支付在后续真实渠道 change 前明确不可用。

## Change delta

| operation | canonical reference | 变化 | 结果 |
|---|---|---|---|
| MODIFIED | [SPEC-0013](../0013-payment-core/spec.md) §2/§7 | 增加支付生产模式门禁：只有 `dev` 可以使用 mock provider；本 change 不实现真实 provider，非 dev 的 payment 服务因“mock 禁用且无真实 provider”在启动时 fail-fast；启动身份以不可覆盖的入口/二进制为准（etcd/overlay 的 service 标签不能绕过），已有旧非 dev 实例不受启动门禁控制、需运维停止/排空；现有 mock flag、`PAYMENT_SECRET` 和回调签名约束不削弱；dev mock/支付/退款/结算语义不变 | merged 2026-12-30 in Release `PAYMENT-CHANNEL-PROD-VALIDATION-01-R1`; SPEC-0013 v1.2.0 §2/§3.1/§7/§8/§9/§11 |
| MODIFIED | [SPEC-0021](../0021-gateway/spec.md) §2/§3 | 非 dev gateway 同样受生产支付门禁约束，启动时不提供 checkout/mock-pay 支付能力；mock-pay route 仍是 dev-only opt-in；本 change 不允许通过配置把固定 `MOCK` channel 带入非 dev | merged 2026-12-30 in Release `PAYMENT-CHANNEL-PROD-VALIDATION-01-R1`; SPEC-0021 v1.2.0 §2/§3/§5/§6 |
| MODIFIED | [SPEC-0004](../0004-seckill/spec.md) §3.3 | 非 dev seckill（worker 使用 Payment.CreateIntent）同样受生产支付门禁约束并 fail-fast；dev 的 seckill mock 支付/恢复路径保持 | merged 2026-12-30 in Release `PAYMENT-CHANNEL-PROD-VALIDATION-01-R1`; SPEC-0004 v1.5.0 §3.3/§8/§9/§10/§11/§14 |
| ADDED | SPEC-0013 验收表（新增生产支付门禁 AC） | 新增 `PAYCHAN-01..05`，覆盖非 dev 启动失败、mock 边界、dev mock 回归、无真实 provider/无隐式渠道、runbook/Release 说明 | merged 2026-12-30 in Release `PAYMENT-CHANNEL-PROD-VALIDATION-01-R1`; canonical §3.1 |

本 change 不新增独立 canonical；SPEC-0013 仍是 payment 的长期权威，SPEC-0021 仍是 gateway 权威，SPEC-0004 仍是 seckill 权威。本 change 不实现真实支付渠道、provider SDK、非 mock channel 或支付流程可用性。

## Clarifications

### Session 2026-12-30（human 已确认范围；其余为作者提案，随 Draft 交 human 决定）

- Q: 非 dev 在只有 mock provider、没有真实支付渠道时如何处理？ → A: **启动即 fail-fast**。本 change 不新增真实 provider；非 dev 的 payment/gateway/seckill 支付能力启动失败，退出/错误明确，不监听/不服务（本 change 的实现以 config/startup gate 为准）。不创建任何 mock intent。dev 继续 mock。
- Q: 是否允许在非 dev 配置一个非 mock channel 作为占位？ → A: 不新增、不允许。没有真实 provider/SDK 时，任何“非 mock 配置”都不构成本 change 证明的支付能力；本 change 不提供生产支付。未来真实 provider 接入需新的 Spec/ADR，且必须显式定义 channel/provider/回调与验证。
- Q: `payment/gateway/seckill` 全进程是否都 fail-fast？ → A: 是。选择“启动即 fail-fast”意味着这三个支付能力入口在非 dev 不能以 mock-only 构建启动；不是只把 mock-pay 路由隐藏后继续启动。管理员、订单、库存等非支付入口不在本 change 的服务启动门禁名单内，但不得因此获得 mock 支付能力。
- Q: dev mock 是否保留？ → A: 保留。`dev` 仍可使用 mock payment（含现有 opt-in mock-pay route 与 seckill worker mock path）；本 change 不改变 dev 的支付/退款/结算/恢复语义，也不接入真实 SDK。
- Q: 是否新增 schema/proto/event 或改变支付协议？ → A: 不新增。仅新增/调整启动与配置校验、相关测试和运维文档；不新增支付状态、channel 字段、outbox 事件或数据库迁移。

## User Scenarios & Testing *(mandatory)*

### User Story 1 - 非 dev 不会在无真实 provider 时启动支付能力 (Priority: P1)

平台操作者在 production/staging 等非 dev 环境部署 payment、gateway 或 seckill。即使设置了 `PAYMENT_SECRET` 且把 `PAYMENT_MOCK_ENABLED` 设为 false，这些服务也不能在只有 mock provider 的构建上开始提供支付能力；启动过程应 fail-fast 并给出明确原因，且不创建任何 mock intent。

**Why this priority**: 当前生产可能表面关闭 mock 路由，却仍通过硬编码 `MOCK`/默认 `mock` channel 创建 mock 支付意图；这是支付/安全入口的静默误用。必须先让生产支付能力显式不可用，而不是继续半启用。

**Independent Test**: 对非 dev 环境启动 payment、gateway、seckill 的配置/启动路径（包括 etcd/配置覆盖试图改写 service 标签），验证均在监听或创建支付意图前失败，错误明确提到无真实 production payment provider/ mock 仅 dev；数据库中无 mock intent。

**Acceptance Scenarios**:

1. **Given** 非 dev 环境、`PAYMENT_MOCK_ENABLED=false` 且已提供 `PAYMENT_SECRET`，**When** 启动 payment/gateway/seckill，**Then** 启动失败、无支付服务开始服务、无 mock intent。
2. **Given** 仍处于非 dev，**When** 尝试用 mock channel、不存在的“非 mock 占位 channel”，或用 etcd/配置覆盖把 `service` 标签改成其他服务来绕过启动门禁，**Then** 仍不能启动；不能进入创建 mock intent 的路径。
3. **Given** 非 dev 且 `PAYMENT_MOCK_ENABLED=true` 或缺少 payment secret，**When** 启动/加载配置，**Then** 继续拒绝并保留明确错误，不因新的门禁而放宽。

---

### User Story 2 - 开发环境的 mock 支付能力保持可用 (Priority: P1)

开发者继续在 `dev` 使用 mock 支付，执行现有 checkout、seckill worker、mock-pay route、payment callback/refund/settlement 测试；不引入真实 SDK，不改变支付状态/退款/结算语义。

**Why this priority**: 该 change 是生产 fail-fast 边界，不应破坏现有开发与测试路径；否则会影响支付/退款/结算和 seckill 恢复的日常验证。

**Independent Test**: 在 `APP_ENV=dev`、mock payment 开启的开发配置下运行现有 payment/gateway/seckill 测试与 mock-pay/checkout 回归，全部保持通过；原有签名、金额、幂等、退款、结算、恢复行为不变。

**Acceptance Scenarios**:

1. **Given** `dev` 与 mock 开启，**When** 创建 mock intent、执行 mock-pay/checkout 或 seckill worker 支付，**Then** 现有 dev mock 路径保持成功，不要求真实 provider。
2. **Given** 现有 payment/refund/settlement/seckill 恢复回归，**When** 运行真实依赖测试，**Then** 语义与测试结果不因本 change 改变。

---

### User Story 3 - 运维和发布材料明确“生产支付不可用”边界 (Priority: P2)

操作者/审查者可以从错误信息、runbook 与 Release 记录明确知道：本 change 没有真实支付渠道，非 dev 的支付能力启动会被 fail-fast；已经运行中的旧非 dev 实例不会被这个启动门禁停止，必须在发布前/随发布停止、排空并移除；未来真正接入 provider 需要新 Spec/ADR，不能把当前构建宣称为生产可支付。

**Why this priority**: 该决定会让非 dev 的支付能力不可用；必须让部署、回滚、事故处理与后续 provider 接入边界显式、可审计，避免文档暗示生产已可用。

**Independent Test**: 运行 runbook/配置检查，核对每种失败条件（缺 provider、mock 开启、缺 secret、非 dev 环境、旧实例仍在运行）都有明确操作说明、回滚说明和不能宣称生产就绪的声明；Release 记录如实记录该限制。

**Acceptance Scenarios**:

1. **Given** 运维阅读 runbook，**When** 尝试在非 dev 启动 payment/gateway/seckill，**Then** 能据此识别 fail-fast 是预期行为，知道需在发布前/随发布停止、排空并移除旧的非 dev 实例，并知道如何回滚/升级到未来 provider change。
2. **Given** 发布材料，**When** 阅读 changelog/Release record，**Then** 不出现“真实支付已接入/生产可支付”的错误声明，并记录旧实例处置限制。

### Edge Cases

- 非 dev 使用任意 `APP_ENV`（production/staging 等）都必须 fail-fast；仅 `dev` 保留 mock。`APP_ENV` 未设置/为空时既有默认是 `dev`，因此生产部署必须显式设置 `APP_ENV`，不能把默认或错标 `dev` 当作生产授权；这是可信部署配置边界。
- 非 dev 设置 `PAYMENT_MOCK_ENABLED=false` 且有 `PAYMENT_SECRET`，仍因无真实 provider 失败；不能把“关掉 mock”当作“已配置真实 provider”。
- 非 dev 设置 `PAYMENT_MOCK_ENABLED=true` 继续被拒绝；缺少 `PAYMENT_SECRET` 继续被拒绝；新的 provider 门禁不能放宽已有安全校验。
- 既有 mock/secret 错误保留其既有错误语义和优先级；无真实 provider 错误发生在既有安全校验通过、otherwise-valid 的非 dev 配置到达新门禁时，不要求既有的安全错误改成 provider 文案。
- etcd/其他配置 overlay 的 `service` 字段（或环境变量/标签）即使能改变日志/展示用的 `Config.Service`，也 MUST NOT 改变启动门禁的服务身份、错误中的入口服务名或既有 payment/seckill 安全校验的范围；启动身份只来自不可变的命令入口/`Load` 参数。
- 非 dev 下的 `gateway`/`seckill` 不得通过固定 `MOCK` 常量或默认 `mock` channel 进入创建 intent 的路径；服务必须在启动阶段失败。
- 开发环境使用 mock 的现有 mock-pay route 仍是 opt-in；未 opt-in 时不暴露。
- 其他非支付入口（order/inventory/catalog/等）不在本 change 的启动门前置名单内；它们不能在非 dev 凭空获得 mock 支付能力。
- 直接 gRPC/HTTP 调用者不能绕过服务启动门禁；非 dev 不存在可调用的 mock payment 入口。
- 启动门禁只阻止新进程，不会追溯停止已运行的非 dev 旧实例；这些实例仍可能接受/创建 mock intent。非 dev 滚动更新中，新 Pod 因 fail-fast 无法 ready，标准滚动更新可能停在旧实例上继续服务；运维必须在发布前/随发布停止、排空并移除旧 `payment`/`gateway`/`seckill` 实例，并预期切换期间支付不可用。旧实例未清空前不能声称 mock intent 为零；Release/rollback 指南必须说明该限制和后续 provider change。
- 代码回滚会恢复旧代码的 mock-capable 启动，只能在经批准的运维控制下进行；不得以代码回滚在非 dev 重新暴露 mock 支付，启动门禁本身不提供旧实例的运行时关闭开关。
- 不改变支付回调签名、金额校验、幂等、退款/结算、seckill 恢复或不引入真实 SDK/渠道回调。

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: 在非 `dev` 环境，本 change 不提供真实 payment provider 时，`payment`、`gateway`、`seckill` 的支付能力启动 MUST fail-fast；进程 MUST 在监听/服务或创建任何支付 intent 之前退出/报告配置错误。
- **FR-002**: 当既有 mock/secret 安全校验通过、otherwise-valid 的非 dev 配置到达无真实 provider 门禁时，fail-fast 错误 MUST 明确说明：mock 仅 dev 可用、没有可用的真实 production payment provider；不得静默降级到 mock、不得仅打印警告后继续。既有 `PAYMENT_MOCK_ENABLED`/`PAYMENT_SECRET` 错误 MUST 保留其既有语义和优先级，不要求改成 provider 文案。
- **FR-003**: 非 dev 的 mock-pay route/无签名 mock callback 路径 MUST 不可暴露；`PAYMENT_MOCK_ENABLED=true` 拒绝、`PAYMENT_SECRET` 在 mock 禁用时必需的既有校验 MUST 保持；不得通过任何环境变量组合或 etcd/配置覆盖改变启动服务身份绕过 provider 门禁。门禁与既有服务范围校验 MUST 以不可变的启动入口身份为准，不得使用可被 overlay 改写的 `Config.Service` 标签作为安全依据。
- **FR-004**: `dev` 环境 MUST 保留现有 mock payment 能力：checkout/seckill worker 的 mock intent、opt-in mock-pay route、回调/退款/结算/恢复语义不变；本 change 不要求真实 provider 才能运行 dev 测试。
- **FR-005**: 门禁 MUST 表达“是否有可用的真实 provider/channel”，而不是仅以“没有 mock-pay route”或“secret 已设置”推断生产可支付。本 change MUST NOT 新增真实 provider、SDK、非 mock channel 或任何可据以宣称生产可支付的配置。
- **FR-006**: 不新增表、列、proto、事件或迁移；不改变既有支付状态机、金额、幂等、退款、结算、outbox 或恢复协议。
- **FR-007**: runbook/部署文档与 Release 记录 MUST 明确记录本 change 的生产支付不可用边界、fail-fast 行为、已有旧非 dev 实例必须在发布前/随发布停止、排空并移除（启动门禁不追溯阻止旧实例）、回滚方式（回滚只允许在经批准的运维控制下恢复旧代码，不能借此在非 dev 重新暴露 mock 支付）和后续真实 provider 接入需要新 Spec/ADR；不得声称真实支付已接入或生产可支付，也不得在旧实例未清空时声称 mock intent 为零。
- **FR-008**: 真实依赖/真实启动配置测试 MUST 覆盖 payment/gateway/seckill 的非 dev fail-fast、etcd/配置覆盖 service 标签不能绕过、已有 mock/secret 校验及其优先级、dev mock 回归与“不创建 mock intent/不暴露 mock route”；不能只靠单元 helper 代替服务/配置入口验证。
- **FR-009**: 该门禁 MUST 同样适用于 `gateway` checkout 与 `seckill` worker 的支付 intent 入口；固定 `MOCK`/默认 `mock` 不得在非 dev 成为可执行生产路径。未来真实 provider 接入必须重新评估并替换/扩展此门禁。

### Key Entities

- **Payment provider capability**：本 change 的真实 provider 集合为空；唯一可用的是 `dev` mock provider。它不是用户可自由配置的非 mock channel。
- **Payment intent**：现有 `payment_intents` 及 channel/order/amount/status 语义不变；本 change 不新增字段或状态。
- **Payment-capable services**：`payment`、`gateway`、`seckill` 是当前会创建/接受/呈现支付能力或支付 intent 的服务入口；本 change 对其非 dev 启动设置门禁。
- **Configuration/startup error**：非 dev 的 fail-fast 结果必须可诊断、可回滚、可审计；不得变成静默警告。

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 对本 change 之后启动的每个非 dev payment/gateway/seckill 进程（包括 mock 关闭、secret 已设置、mock-pay route 关闭），100% 在监听/服务或创建支付 intent 前 fail-fast；旧的非 dev 实例不属于该启动门禁的效果，必须按 FR-007 停止/排空；在旧实例清空后不应有新的 mock intent。
- **SC-002**: dev mock 支付路径（payment/gateway/seckill 及 payment/refund/settlement/recovery 回归）100% 保持通过，不因本 change 被禁用。
- **SC-003**: 非 dev 的 `PAYMENT_MOCK_ENABLED=true`、缺少 `PAYMENT_SECRET`、mock channel、默认 channel/pay route、任何“非 mock 占位 channel”或 etcd/配置 service 标签覆盖组合均不能启动成功；100% 被拒绝且错误明确。
- **SC-004**: 本 change 不新增真实支付 SDK/provider、schema/proto/event/migration；Release/runbook 明确记录生产支付不可用边界，不出现生产可支付的虚假声明。
- **SC-005**: 操作者能依据错误/runbook 区分“配置缺失”与“本 change 无真实 provider”，能按文档停止/排空旧实例并处置回滚；后续真实 provider 接入仍需独立 Spec/ADR。

## Assumptions

- 本 change 不接入真实支付渠道/SDK；在后续真实 provider change 之前，非 dev 的 payment/gateway/seckill 支付能力明确不可用，这是 human 选择的 fail-fast 结果。
- `dev` 是唯一可使用 mock payment 的环境；UAT 如使用 `APP_ENV=dev` 继续走 mock，非 dev 环境不允许 mock。
- 现有仓库没有真实 provider；`PAYMENT_MOCK_ENABLED`/`PAYMENT_SECRET`/mock-pay route 的现有约束保留且不削弱。
- etcd 等 overlay 的 `service` 字段只是可覆盖的配置标签；启动门禁与既有 payment/seckill 安全校验以不可变的命令入口/`Load` 参数为准，不把该标签当启动身份。
- 当前会创建/暴露支付 intent 的服务入口是 payment、gateway、seckill；其他服务不在本 change 的启动门禁名单内，但不能因此获得 mock 支付能力。
- 本 change 不改变 payment 的金额、幂等、回调签名、退款、结算、outbox 与 seckill 恢复协议；真实 provider 的 URL/回调/签名/退款将在后续 change 中定义。
- 生产部署配置若已有 `APP_ENV=production`/mock 禁用配置，本 change 会让相关服务在部署阶段失败；这被视为显式暴露缺口，而不是运行期 mock 降级。

## 项目验收与契约约定

| AC | 状态 | 检查类型 | 检查引用 | 审查者/日期 |
|---|---|---|---|---|
| PAYCHAN-01 非 dev 的 payment/gateway/seckill 在既有 mock/secret 校验通过、otherwise-valid 配置下因无真实 provider 启动 fail-fast；在监听/服务/创建 mock intent 前退出；错误明确说明 mock 仅 dev、无真实 production provider | 已验证 | test | `internal/platform/config/payment_production_test.go:TestPaymentProductionNonDevFailsClosed`；`internal/platform/config/config_ha_test.go` 的 production tests；`scripts/payment-production-guard-smoke.sh`（`make test-payment-production-guard`） | reviewer-payment-codereview / 2026-12-30 |
| PAYCHAN-02 非 dev 不暴露 mock-pay/unsigned mock callback；PAYMENT_MOCK_ENABLED=true 拒绝、PAYMENT_SECRET 既有要求及优先级保持；任何环境变量组合或 etcd/配置 service 标签覆盖都不能绕过 provider 门禁 | 已验证 | test; contract | `internal/platform/config/payment_production_test.go:TestPaymentProductionGatePreservesExistingSecurityErrors/TestPaymentProductionGateIgnoresProviderChannelBypass/TestPaymentProductionGateIgnoresEtcdServiceLabel/TestPaymentProductionEtcdLabelDoesNotBypassExistingSecretScopes`；`internal/platform/config/config.go:validateStartup/validateSecrets/validatePaymentProduction`；`internal/services/gateway/router_test.go:TestMockPayRouteIsOptIn` | reviewer-payment-codereview / 2026-12-30 |
| PAYCHAN-03 dev mock 支付路径、mock-pay opt-in、seckill worker 与 payment/refund/settlement/recovery 回归保持通过 | 已验证 | test | `internal/platform/config/payment_production_test.go:TestPaymentProductionDevKeepsMock`；`internal/services/gateway` full PASS；`internal/services/payment` full `-race`（真实 MySQL+NATS）；`internal/services/seckill` full `-race`（真实 MySQL+Redis+NATS）；`internal/services/gateway/router_test.go:TestMockPayRouteIsOptIn` | reviewer-payment-codereview / 2026-12-30 |
| PAYCHAN-04 门禁表达真实 provider 能力；本 change 不新增真实 provider/SDK、非 mock channel、schema/proto/event/migration；未来真实 provider 须新 Spec/ADR | 已验证 | test; contract | `internal/platform/config/payment_production_test.go` matrix/etcd/override negatives；diff audit 无 SDK/provider/channel/schema/proto/event/migration；`docs/adr/0054-payment-production-provider-gate.md`；`docs/runbooks/payment-production-validation.md` | reviewer-payment-codereview / 2026-12-30 |
| PAYCHAN-05 runbook/部署文档/Release 记录明确生产支付不可用、fail-fast、旧非 dev 实例必须停止/排空、回滚和后续 provider 接入边界；不宣称生产可支付 | 已验证 | contract | `docs/runbooks/payment-production-validation.md`；`docs/production-ha.md`；`docs/ops.md`；`docs/etcd-config.md`；`docs/services/{payment,gateway,seckill}.md`；`specs/0013-payment-core/spec.md` §11；`specs/0004-seckill/spec.md` §14 | reviewer-payment-codereview / 2026-12-30；Release record/canonical merge 已写入并经 post-Release 确认 |
