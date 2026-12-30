# Implementation Plan: 支付通道生产校验：非 dev mock 禁用与启动 fail-fast

**Branch**: `0037-payment-channel-production-validation` | **Date**: 2026-12-30 | **Spec**: [spec.md](./spec.md)
**ADR**: [ADR-0054](../../docs/adr/0054-payment-production-provider-gate.md)（ACCEPTED 2026-12-30；Release `PAYMENT-CHANNEL-PROD-VALIDATION-01-R1`）
**Risk**: 高风险（payment/security 入口与生产可用性；作者建议，human 确认）。按高风险流程做实施前 PRE-REVIEW、实施后 CODE-REVIEW；不能以“只是配置检查”跳过。

## Summary

当前 payment 实现是 mock-only，仓库没有真实支付 provider/SDK。非 dev 配置虽已拒绝 `PAYMENT_MOCK_ENABLED=true`，payment 服务也已要求 `PAYMENT_SECRET`（mock 禁用时），但 gateway checkout、seckill worker 仍固定发送 `MOCK` channel，payment 默认 channel 仍是 `mock`，服务可以在非 dev 启动并保留 mock intent 创建路径。Human 已明确选择“启动即 fail-fast”：本 change 在共享配置/启动层增加无真实生产 provider 的显式门禁，使非 dev 的 payment、gateway、seckill 在服务资源初始化/监听/创建支付 intent 前失败；可选 etcd overlay 的读取仍可能先于门禁，但门禁不触碰 DB/Redis/NATS/worker/payment intent。启动服务身份以不可变的命令入口/`Load` 参数为准，etcd/overlay 的 `service` 标签不能改变门禁或既有 payment/seckill 安全校验。dev 继续 mock；不新增真实 SDK/provider、非 mock channel 或数据/proto/事件变更。门禁是本次构建的确定性 fail-closed 能力事实，不是可由 operator 打开的非 dev 开关。未来真实 provider 接入必须另开 Spec/ADR，替换/扩展该门禁并提供真实实现与验证。

## Technical Context

**Language/Version**: Go 1.27.0；Vue/TS 不在本次改动范围（无 admin/storefront 变化）。
**Primary Dependencies**: `internal/platform/config`（`Config`/`load`/`applyEnv`/`validateSecrets`），`cmd/payment`、`cmd/gateway`、`cmd/seckill` 的 `config.Load` 启动入口，`internal/services/payment`、`internal/services/gateway`、`internal/services/seckill` 的既有 dev mock/回归测试，`internal/platform/mq`/`db`/`redis` 的现有 client seams（仅用于回归，不在门禁中初始化）。
**Storage**: 不新增/修改表、列、索引、迁移或持久化状态。`payment_intents`、`payment_callbacks`、refunds、outbox 与 seckill 资格数据保持不变。
**Testing**: `go test` config unit tests（服务/环境矩阵、错误优先级、etcd service 标签不能绕过）；真实二进制启动 smoke（清空 etcd/环境干扰，使用不可达 DB/Redis/NATS 配置，只验证 provider 门禁在资源初始化前失败）；payment/gateway/seckill 既有 dev 真实依赖回归；限定 `-race`、`go vet`、`gofmt`、`governance_check`。不新增前端测试。
**Target Platform**: Linux Go services（payment/gateway/seckill）；dev/compose/UAT（`APP_ENV=dev`）保持 mock；production/staging/HA 非 dev 启动失败。
**Project Type**: 多服务 Go 后端（web services/BFF）+ 既有部署文档。
**Performance Goals**: 启动配置校验为 O(1)，无新增运行时请求/网络调用；失败发生在服务级资源初始化之前（etcd overlay 读取可先于门禁，但不依赖它）。无吞吐/延迟变化。
**Constraints**:
- 本 change 不实现真实 provider/SDK、不新增非 mock channel 或 `PAYMENT_PROVIDER`/`PAYMENT_CHANNEL` 开关。
- 门禁 MUST 在 `config.Load` 阶段拒绝非 dev 的 payment/gateway/seckill，且在 `config.Load` 返回前不创建 listener、DB/Redis/NATS client、worker 或 payment intent；命令的 config.Load 必须先于 service 初始化/监听。若设置 `CONFIG_ETCD_PATH`，etcd overlay 客户端读取可先于门禁，但其 `service` 字段和其余配置不能绕过启动身份校验。
- 启动服务身份 MUST 固定来自命令入口传入的不可变 `Load(service)` 参数（以及错误文案），不得从可被 etcd/overlay 改写的 `Config.Service` 推断；既有 payment/seckill 服务范围校验也要使用同一不可变身份，避免 overlay 同时绕过新旧校验。
- 现有非 dev 安全校验（`PAYMENT_MOCK_ENABLED=true` 拒绝、payment 服务 mock 禁用时 `PAYMENT_SECRET` 必需）必须保留，错误不可被新门禁掩盖或放宽。无真实 provider 错误只在既有安全校验通过、otherwise-valid 的非 dev 配置到达新门禁时产生。
- 其他服务不在该门禁名单（当前不是 payment intent 创建入口）；不能因此获得 mock 支付。
- dev mock path、mock-pay route 的 opt-in、付款/退款/结算/恢复语义和全部既有 dev 测试保持。
- 不得把 `APP_ENV=dev` 当作生产授权；runbook 必须明确警告该配置边界。
- 不新增 schema/proto/event/migration；不改 payment/refund/settlement/outbox/callback 语义。

**Scale/Scope**: 三个支付能力服务的启动配置 + 现有配置测试/文档；无数据量、无后台任务、无多租户/性能容量变化。

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- **I.1 Spec 是行为契约**：SPEC-0037 是 change packet，canonical 是 SPEC-0013/SPEC-0021/SPEC-0004；Change delta 已列出影响，human 批准前不实现。
- **I.2 What/why 分层**：非 dev fail-fast、dev mock、无真实 provider 与 docs truthfulness 属 Spec；共享 config guard 落点、验证顺序、测试和部署细节属 plan/ADR。
- **I.3 AC**：`PAYCHAN-01..05` 初始未验证，状态由独立审查者写；作者不得自标记。
- **I.4 契约与所有权**：不改 payment intent/callback/refund/outbox 的协议或写入方；门禁只改变启动可用性；错误使用既有 config error/fail-fast，不新增 gRPC 错误语义。
- **I.5 ADR**：ADR-0054 记录“本 build 无真实 provider、非 dev 启动 fail-fast、没有非 mock 占位、dev mock 保留、未来 provider 需新 Spec/ADR”的高风险/不可逆决策。
- **II.6 人类决定**：Spec/ADR、范围（启动即 fail-fast）和 Release 由 human；不伪造 approval。
- **II.7 高风险独立审查**：实施前 PRE-REVIEW、实现后 CODE-REVIEW；作者不自审。
- **II.8 审查证据**：以原始 Spec/ADR/plan/tasks/analyze、精确 base/head diff、真实配置测试/进程 smoke 与回归结果为准。
- **III C1**：不新增跨服务写、outbox、幂等或事务；门禁在服务级资源/监听/DB/Redis/NATS/worker/payment intent 创建前（etcd overlay 读取可先于门禁）。
- **III C2**：不改 PaymentCaptured/OrderSettled/InventoryReady/FulfillmentAllowed 或 refuses/refund/fulfillment 语义。
- **III C3**：不跨服务包引用；不改 schema/迁移/生成物；config 负责启动策略，服务保持各自 owner。
- **III C4**：不改 AI/身份/权限；不新增管理入口；安全边界是不允许非 dev mock 支付启动。
- **IV 验证**：真实 config/startup paths、进程 smoke、dev 真实依赖回归、race/负例/无副作用；不只用 helper 测试。
- **V 提交边界**：仅提交本 change 的 Spec/ADR/config/tests/docs/indexes/Makefile；`.tmp` 审查证据不提交。

## Project Structure

### Documentation (this feature)

```text
specs/0037-payment-channel-production-validation/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── contracts/production-payment-gate.md
├── quickstart.md
├── checklists/requirements.md
└── tasks.md                  # /speckit-tasks（不是本命令创建）
docs/adr/0054-payment-production-provider-gate.md
docs/runbooks/payment-production-validation.md
docs/runbooks/README.md
```

### Source Code (repository root)

```text
internal/platform/config/config.go                 # shared startup guard after existing security checks
internal/platform/config/config_ha_test.go        # update existing production expectations
internal/platform/config/payment_production_test.go  # new service/environment/error-priority matrix
scripts/payment-production-guard-smoke.sh          # build/run real binaries in non-dev; assert fail-fast
Makefile                                           # test-payment-production-guard target, invoked by test-integration (CI)
cmd/payment/main.go / cmd/gateway/main.go / cmd/seckill/main.go  # verify/keep config.Load before resource init; no service-logic change expected
internal/services/payment/*_test.go                # only regression runs; no production semantics change expected
internal/services/gateway/*_test.go                # only regression runs; no production semantics change expected
internal/services/seckill/*_test.go                # only regression runs; no production semantics change expected
docs/services/payment.md                           # production status; no real provider
docs/services/gateway.md / docs/services/seckill.md  # concise production-startup-block pointers
docs/production-ha.md                              # HA/production startup now intentionally blocked
docs/ops.md                                        # env/security note if needed
deploy/k8s/charts/mall/values-ha.yaml              # comment only if needed; do not hide the guard
```

**Structure Decision**: 沿用现有平台层/服务三分层。门禁放在共享 `internal/platform/config`，因为它必须在每个服务进入 DB/Redis/NATS 初始化前执行，且不能引入服务间包引用；payment/gateway/seckill 的业务实现、proto/schema 和 dev mock 路径不重构。真实 provider 能力不在本 change 中创建。

## Design

### 1. Production payment gate (fail closed)

- 在 `internal/platform/config/config.go` 的 `Load` 流程中，在 `validateSecrets` 之后、`validateAI`/服务级资源初始化之前增加私有校验（例如 `validatePaymentProduction`）。`Load(service)` 的入口实参是不可变的启动服务身份；`validateSecrets` 和新的门禁都必须接收并按该实参判断，错误文案使用该实参；不得用可被 etcd/config overlay 改写的 `Config.Service` 判断启动范围。`Config.Service` 仍可作为日志/展示标签并可被 overlay 设置，但不得作为启动安全依据。将现有 `validateSecrets`/`validateAI` 调用收拢为私有 `validateStartup(service string)`（保持 `validateSecrets(service) -> validatePaymentProduction(service) -> validateAI` 的顺序）供 `Load` 使用；该函数是 `Load` 实际调用的校验入口，也是不依赖活 etcd 的 overlay 负例测试所调用的真实校验 seam。
- 仅当 `c.Env != "dev"` 且 immutable startup identity 属于 payment、gateway、seckill 时，返回明确错误，例如：
  `no production payment provider is available for <service> in APP_ENV=<env>; mock payments are dev-only`
  （确切文案由 contract 固定；必须包含“no production payment provider”、服务名和环境）。
- 门禁是本次构建的固定 fail-closed 能力事实：本 build 没有真实 provider；不提供 `PAYMENT_PROVIDER`/`PAYMENT_CHANNEL` 或环境变量来解除。不能仅以 `!PaymentMockEnabled`、secret 存在或 mock-pay route 是否注册推断生产可支付。未来真实 provider 接入需新 Spec/ADR，在引入真实 provider 实现时替换/扩展该检查。
- 门禁必须在 listener、DB/Redis/NATS connection、worker、payment intent 创建之前失败。当前三个 cmd 都在 `initialize`/`NewApp` 之前调用 `config.Load`；若设置 `CONFIG_ETCD_PATH`，etcd overlay 的客户端读取可先于门禁（这是现有配置加载路径），但门禁及校验不依赖其成功后的服务资源，也不得把门禁移到 provider/HTTP handler 之后。
- 既有的 `validateSecrets` 顺序保留：非 dev `PAYMENT_MOCK_ENABLED=true` 继续被拒绝；payment 服务 mock 禁用且缺 `PAYMENT_SECRET` 继续被拒绝；这些错误不能被新门禁吞掉/放宽。用配置测试逐项锁定错误顺序。
- 不改 `payment` 的 `defaultChannel`、gateway 的 `defaultPaymentChannel`/mock-pay route 和 seckill worker 的 `MOCK` 常量：它们在本 change 后仍是 dev mock 路径；非 dev 服务根本无法启动。未来真实 provider change 必须显式替换这些 dev-only 假设；本 change 不制造半成品实渠道。

### 2. Service scope and existing entry points

- 范围：`payment`、`gateway`、`seckill` 三个命令/服务。当前 `Payment.CreateIntent` 的生产调用入口是 gateway checkout 与 seckill worker；gateway 还暴露 opt-in mock-pay route；payment 服务是意图/回调/退款/结算的入口。其余服务不是当前 payment intent 创建入口，不在启动门禁名单，但不能获得 mock 支付能力。
- 不新增对其他服务的管理权限或检查；当前代码审计结果记录在 research/contract。未来新增支付入口必须纳入同类门禁并更新 Spec/ADR。
- 对 `admin` 的 mock-pay/支付入口若在实现审计中发现新的调用方，必须在 plan/tasks 中纳入门禁或明确阻塞；当前审计以 source grep 为准（research.md 记录证据）。

### 3. Dev behavior retained

- `APP_ENV=dev` 跳过生产门禁；现有 mock-pay 路由仍是 opt-in；`PaymentMockEnabled` 默认/dev 行为不变；`payment`/gateway/seckill 的 mock 测试、checkout、worker、callback、refund、settlement、seckill recovery 全部保持。`APP_ENV` 未设置/为空按现有默认解析为 `dev`，所以 runbook 必须要求生产部署显式设置 `APP_ENV` 并警告缺省/错标为 `dev` 的配置风险；这属于可信部署配置边界，不新增环境变量。
- `PaymentSecret` 在 dev 仍按既有规则（mock 禁用时 payment 服务需要）；不提升为生产安全要求之外的逻辑。
- 非 dev 服务即使设置了 secret 且关闭 mock，也因无真实 provider 失败；`dev` 是唯一 mock 环境。UAT 配置当前使用 `APP_ENV=dev` mock，不受本门禁影响；部署文档必须明确不能把 dev 环境标记用于生产。

### 4. Errors, observability and docs

- 启动错误直接由 `config.Load` 返回；命令现有 `panic`/`os.Exit` 行为产生非零退出。错误必须指出不可变的入口服务名、APP_ENV、没有真实 production provider、mock 仅 dev；不使用仅依赖默认值或 overlay `service` 标签的模糊信息。
- 无新增 metric/event；现有部署日志会显示启动失败原因。Runbook/ops 明确这是预期拦截，不得按“连接失败”重试直到误启动。
- 新增 `docs/runbooks/payment-production-validation.md`：当前无真实 provider；哪些服务在哪里 fail-fast；如何从错误确认原因（含 etcd/overlay `service` 标签不能绕过）；如何确认 UAT/dev 不受影响；生产/HA 被有意阻断；禁止以 APP_ENV=dev 或 mock route 绕过，并警告 `APP_ENV` 未设置/为空会默认 dev；非 dev 滚动更新前先停止/排空并移除旧实例（启动门禁不追溯旧进程）、切换期间支付不可用；回滚风险（回滚恢复旧代码的 mock-capable 启动，只在经批准的运维控制下允许）和未来真实 provider 接入前置条件。
- 更新 `docs/services/payment.md` 的生产状态说明，并在 `docs/services/gateway.md`/`docs/services/seckill.md` 加非 dev 启动阻断的指针；`docs/production-ha.md` 明确 HA/生产当前不可启动 payment/gateway/seckill，且旧非 dev 实例必须由运维停止/排空；更新 runbook/ADR/ops 索引。K8s HA 值文件的注释若需要，只加警告，不创建假 provider。
- Release record 必须写明这是有意的生产支付不可用（human selected fail-fast）、旧非 dev 实例不受启动门禁控制且需运维停止/排空、回滚的经批准运维控制边界，以及不能宣传“生产已可支付”。不能在没有旧实例处置证据时声称 mock intent 为零。

### 5. Test strategy (high-risk)

- **Config matrix (`payment_production_test.go`)**: non-dev payment/gateway/seckill with otherwise-valid env/config -> provider gate error naming the binary service; dev equivalents -> Load succeeds; non-payment production service (e.g. order with valid JWT) -> Load succeeds; mock flag true non-dev -> existing mock error; missing payment secret -> existing secret error; new gate does not rely on mock-pay route or secret presence.
- **Etcd/label override negative (`payment_production_test.go`)**: exercise the real `applyEtcd`/same validation seam used by `Load` without a live etcd: set the overlay's `service` to another service while `Load`'s immutable argument remains payment/gateway/seckill; assert the gate and the existing payment/seckill secret scope checks still use the binary identity and cannot be bypassed. The Load-level non-dev outcomes and error naming are covered by T004; this test proves the validation seam takes the immutable identity, and CODE-REVIEW must verify `Load` wires its argument into that seam. This is a required security regression, not a helper-only test.
- **Existing config tests**: update `TestProductionSeckillNeedsOwnTokenSecret`, `TestProductionPaymentRequiresSecretAndRejectsMock`, `TestProductionDefaultsMockPaymentsOff` to the new behavior, preserving assertions on missing/different secrets and mock flag rejection. Because the production gateway `Load` now returns the provider error and not a config, preserve the production mock-default-off assertion at a lower-level seam or through a non-gated production service load; do not simply delete that security assertion. Audit all tests invoking `config.Load` with production gateway/payment/seckill and update expected outcomes.
- **Real process smoke (`scripts/payment-production-guard-smoke.sh`)**: build `cmd/payment`, `cmd/gateway`, `cmd/seckill`; run each with a clean environment (clear `ETCD_ENDPOINTS`/`CONFIG_ETCD_PATH` and ambient config overrides), non-dev `APP_ENV`, otherwise valid distinct JWT/payment/seckill secrets, mock disabled, and intentionally unreachable DB/Redis/NATS endpoints so a connection error cannot be mistaken for the gate; assert non-zero exit and the provider error before any DB/NATS/Redis access. Add the dependency-free `test-payment-production-guard` Makefile target and invoke it from the existing `test-integration` target (which CI already runs). This is the end-to-end proof of the startup contract, not only a helper unit test.
- **Dev regression**: full `internal/services/payment`, `internal/services/gateway`, `internal/services/seckill` tests (with real MySQL/Redis/NATS as needed) plus existing mock-pay route/checkout/worker tests; `-race` for affected concurrency suites. No production code change expected in those services, so unchanged tests are intentional regression evidence.
- **No schema/proto/event**: run a scope diff check for `api/proto`, migrations, generated files, event registry and payment state; expect none. `go vet`, `gofmt`, `git diff --check`, `governance_check`.
- **High-risk gate**: PRE-REVIEW on Spec/ADR/plan/tasks/analyze before implementation; CODE-REVIEW on exact diff and test evidence before human Release. AC statuses only from reviewers.

### 6. Human gates and Release

- This plan was approved by human on 2026-12-30 together with SPEC-0037, ADR-0054, the high-risk classification and the explicit production-blocking consequence (including old non-dev instances needing operator stop/drain, and the etcd service-label cannot bypass). Implementation and independent CODE-REVIEW R2 are complete.
- Release is human-owned. On 2026-12-30 human authorized Release `PAYMENT-CHANNEL-PROD-VALIDATION-01-R1`, the canonical merges (SPEC-0013/0021/0004) and the scoped commit (no push). The production HA deployment is intentionally not usable under this build; the Release record records that old non-dev instances are not stopped by this startup gate and must be stopped/drained/removed, plus the rollback control boundary.
- Future real provider work is out of scope and requires its own approved Spec/ADR. Do not leave a non-dev enable flag or fake channel behind.

## Out of Scope

- Real payment SDK/provider, real channel URLs, webhook/callback integration, provider credentials or channel configuration.
- Allowing non-dev gateway/seckill/payment to start with a placeholder non-mock channel.
- Changing payment intent/refund/settlement/outbox/recovery semantics, proto/schema/event formats or existing mock-pay dev behavior.
- Making production payment available; this change intentionally blocks it until a separate provider change.
- Changing Kafka/NATS/Redis/DB deployment topology, HA, WAF, capacity or monitoring beyond documenting the startup block.
- Automatically stopping, draining, fencing or migrating already-running non-dev instances or their pods; this change documents the operator procedure and records the limitation.

## Complexity Tracking

No Constitution Check violation. No new data/protocol or service-to-service call path. The only added complexity is a shared fail-closed startup guard for three services and its test/docs; it is necessary to express the human-selected production unavailability and prevent silent mock use.
