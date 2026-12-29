# Research — 客户订单与售后上下文助手

**Date**: 2026-12-29

**Feature**: [spec.md](./spec.md)

**Plan**: [plan.md](./plan.md)

## 目标

在不改变所有权、写入边界和现有 AI 行为的前提下，把客户当前查看的订单/售后记录作为一次 Chat 请求的可选上下文，使助手能基于该记录回答状态、下一步、政策和已有入口。

## 现有代码事实

- 客户 Chat 入口是 `POST /api/v1/ai/chat`；BFF 从访问令牌派生 `user_id`，转发 `AIChatRequest`，并代理 SSE。
- AI `Service.Chat` 已有服务端身份绑定、Turn lease、会话、偏好、预算/熔断和只读工具；工具通过请求上下文中的 `user_id` 读取当前用户数据。
- 现有工具 `get_my_order` 使用带 `user_id` 的 `GetOrder`；`get_my_after_sale` 在工具内检查返回记录的 `user_id`。
- 现有 `orderSummary`/`afterSaleSummary` 没有完整呈现订单可用动作、履约分组/动作、退款/回库状态等，因此仅给模型一个订单号并要求它调用现有工具，不能保证回答具备足够的“下一步”事实。
- 前端 AI 助手是全局组件，当前请求只带 `session_id` + `message`；`session_id` 存在 `sessionStorage`，聊天历史不按业务上下文隔离。
- 前端已有 Pinia；OpenAPI 定义了公开 Chat 请求字段并设置 `additionalProperties: false`。
- 现有 AI 评测工具 `cmd/ai-eval` 支持 YAML cases、SSE 断言和 tool 事件，但不支持记录上下文。

## 决策

### D1 — 上下文通过可选的 Chat 请求字段传递

- **Decision**：扩展 `AIChatRequest`/公开 BFF 请求，增加可选的记录上下文 `{kind, ref}`；`kind` 只允许订单/售后，`ref` 是页面公开单号。无此字段的请求完全保持原行为。上下文在每次请求中显式携带，不写入长期记忆或新业务状态。
- **Rationale**：显式字段可以让 UI、BFF 和 AI 服务对“当前记录”达成一致；additive 字段兼容旧客户端；不依赖自然语言提示来猜记录。
- **Alternatives considered**：
  - 只在用户消息中预填“帮我看看订单 XXX”：无法区分普通提问和活动上下文，也无法统一注入安全提示与权威快照；不采用。
  - 在服务端长期保存“当前页面上下文”：引入新状态、TTL 和恢复问题，且会跨页面静默复用；不采用。

### D2 — 服务端验证所有权并生成安全快照

- **Decision**：AI 服务在模型调用前使用现有订单/售后只读客户端读取客户端提供的记录，使用请求身份做所有权校验，并从返回的权威记录生成一个精简的只读快照，作为本次请求的 system message 注入。上下文校验失败时不调用模型。
- **Rationale**：记录引用本身不是事实或授权。服务端校验可以避免把未验证输入当作授权；快照可以用现有数据提供状态、金额、履约/动作、退款等字段，不要求模型必须额外出一次工具调用才能得到基础事实。使用现有读取客户端不新增 RPC、工具或业务状态。
- **Alternatives considered**：
  - 只把记录号加入提示词，依赖模型主动调用工具：不能保证基础事实已读取，且现有 tool summary 信息不足；不采用。
  - 直接把完整 `Order`/`AfterSale` 对象序列化进提示词：包含收货人姓名/电话/地址及自由文本，超出回答所需，增加隐私和提示词注入风险；不采用。
  - 新增一个面向上下文读取的 AI 工具/RPC：会改变工具 allowlist，需扩展 SPEC-0006/ADR；本 change 不需要，不采用。

### D3 — 只注入安全投影，不包含收货 PII 或自由文本

- **Decision**：订单快照包含单号、状态、支付/退款金额、退款状态、履约/发货状态、可用动作、商品名称/数量（有界）、履约分组状态及组级动作；售后快照包含售后单号、关联订单号、类型、状态、申请/批准/已退金额、退款状态、退款单号、金额/回库状态。排除收货人姓名/电话/地址、售后原因、用户填写的退货物流文本、原始促销 JSON 等。
- **Rationale**：这些字段足以支撑状态/下一步/退款进度回答，并避免将不必要 PII 与用户自由文本放入模型 system message。现有工具已有用户自由文本暴露面；本 change 不扩大它。
- **Alternatives considered**：把页面显示的全部字段传入（包括收货信息和退货物流）：提升上下文丰富度，但隐私/注入风险不值得；不采用，作为后续已知缺口。

### D4 — 上下文校验失败时 fail-closed，不静默退回通用助手

- **Decision**：格式非法（kind 未知、ref 空/超长/控制字符）返回 `InvalidArgument`；服务端验证后不存在或不属于当前用户统一返回泛化的 `NotFound`（不区分原因、不暴露单号是否存在）；读取依赖不可用返回 `Unavailable`。带上下文请求在这些情况下不调用模型；用户可移除上下文或改用通用入口。
- **Rationale**：静默退回会让用户误以为回答看过当前订单；泛化错误避免存在性探测；保持 AI 失败不影响页面本身。
- **Alternatives considered**：把无效上下文忽略后允许通用回答：用户体验和安全证据都不清晰；不采用。

### D5 — 前端使用按记录隔离的会话 episode

- **Decision**：上下文助手从页面入口打开时绑定当前记录；每次上下文变更/移除都中止在途请求、清空可见消息并开始新的会话 ID。通用悬浮入口始终打开无上下文会话；上下文面板显示活动记录、可移除并提供由页面当前记录数据推导的已有页面链接（不由模型生成 URL）。页面卸载时清理本页上下文。
- **Rationale**：直接满足“不静默复用上一记录”，避免同一会话历史中旧记录影响新记录；模型不生成 URL 可避免幻觉链接。对现有通用会话只在用户明确切到上下文或返回通用时重置，符合本次上下文边界。
- **Alternatives considered**：复用 `sessionStorage` 的全局 session ID 并只改变请求上下文字段：服务端历史可能仍包含上一记录，无法提供清晰的用户可见隔离；不采用。服务端额外持久化上下文状态：超出“无新状态”边界；不采用。

### D6 — BFF 做形状校验，所有权校验在 AI 服务

- **Decision**：BFF 只校验可选字段形状/长度并原样转发；`user_id` 继续只从令牌派生。AI 服务使用自己的现有订单/售后只读客户端和请求 `user_id` 做权威记录读取与所有权校验。
- **Rationale**：网关不新增业务数据读取依赖；保护逻辑集中在 AI 服务实际使用数据的位置；两条防线都不信任客户端引用。
- **Alternatives considered**：BFF 先查记录再转发：重复下游调用、扩大网关依赖；不采用。

### D7 — 管理端不接收客户上下文

- **Decision**：admin Chat 请求中携带上下文时 MUST 忽略，admin BFF 不发送；admin agent 行为不变、不读取客户记录。管理端个案能力不在本 change。
- **Rationale**：上下文只面向客户订单/售后详情页；admin agent 有独立的聚合/工具边界。
- **Alternatives considered**：对 admin 也解析客户上下文：扩大权限面且无产品需求；不采用。

### D8 — 评测拆分正例和负例

- **Decision**：扩展 `cmd/ai-eval` 支持可选 `context_kind`，通过登录客户的列表 API 发现一笔订单/售后（无记录 fail-fast），并从被发现的记录注入请求/变量断言；正例用 `deploy/eval/context-cases.yaml` 做真实模型 smoke，负例（越权/不存在/格式错误/失败分类）由 AI 服务 Go 测试覆盖。前端 UI 用 Vitest 纯逻辑 + Playwright route-stub SSE 测试，不依赖真实模型。
- **Rationale**：live eval 需要有真实拥有者记录且不硬编码环境中不存在的单号；负例需要可控的 fake 所有权边界和错误分类。真实模型 live 结果仍是待跑项，不能用 fake 结果替代。
- **Alternatives considered**：把第二用户跨用户 live 检查并入本 change：会与 P2-3 的既有 cross-user harness/账号依赖重复；本 change 在 Go 测试里验证所有权负例，live 多用户验证留作后续环境工作。

### D9 — 无新 ADR、无新业务状态、无新写路径

- **Decision**：不新增 ADR、工具、RPC、SSE 事件、Redis 业务状态或数据库迁移；沿用 ADR-0001、ADR-0020 和现有只读工具/客户端。若实现发现需要新增领域工具/RPC 或持久化上下文，必须停止并回到 Spec/ADR。
- **Rationale**：上下文是请求级元数据 + 每次读取的安全快照；现有基础设施足以承载。风险为普通风险（不改变权限模型/资金/库存/跨服务状态机），但跨用户边界按安全敏感测试加强。
- **Alternatives considered**：为“更好体验”加入上下文持久化/多轮记忆：超出本 change，且需要清理/恢复/TTL 设计；不采用。

## 未决项

- 真实模型 live 结果尚未运行；需要非 mock provider、可用的演示订单/售后和 port-forward。spec 的 AC-AIC-21 与 P2-3 的 live 条件都要求在此之前不宣称验证完成。
- 现有页面数据是否总能提供“下一步”字段：快照只包含 Order/AfterSale 已返回的字段；缺失时回答必须 unable-to-confirm，不补造。实现时必须按 proto 字段核对。
- 前端现有 AI 组件没有组件测试依赖；UI 逻辑用纯函数单测 + Playwright route-stub，避免引入新的测试库或依赖。
