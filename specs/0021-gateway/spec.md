# Gateway — as-is BFF contract（draft，backfill）

| 项 | 值 |
|---|---|
| status | **approved 1.3.0（backfill + 2026-12-30 SPEC-0035/0037 + 2027-01-01 SPEC-0042 partial merge；human 2026-12-13/2026-12-30/2027-01-01）** |
| owner | lead |
| approved_by | human 2026-12-13 |
| version/base | 1.3.0 / `ee9b2e9` + SPEC-0035 + SPEC-0037 + SPEC-0042 |
| release | **AI-CONTEXT-ASSIST-01-R1**（human 2026-12-30；SPEC-0035 partial merge）；**PAYMENT-CHANNEL-PROD-VALIDATION-01-R1**（human 2026-12-30；SPEC-0037 partial merge） |
| scope | public C-end BFF routing/auth/active-user/user_id rewrite/downstream calls/errors/timeouts/readiness |
| non-goals | domain AC (order/payment/cart/after-sales); admin BFF; UI |
| ADR | ADR-0001 (BFF trust), ADR-0035 (identity auth), ADR-0054 (payment production gate) |

> **2026-12-30 partial merge（SPEC-0035 / Release `AI-CONTEXT-ASSIST-01-R1`）**：`POST /api/v1/ai/chat` 接受 optional `context`（`order`/`after_sale` + 公开 ref）；BFF 只校验形状并转发，`user_id` 仍只来自访问令牌，context 不构成授权；无 context 旧请求不变。详细上下文服务端行为/AC 在 [SPEC-0007](../0007-ai-chat/spec.md) §3.4/§4.3，change record 保留在 [SPEC-0035](../0035-order-context-assistant/spec.md)。

> **2026-12-30 partial merge（SPEC-0037 / Release `PAYMENT-CHANNEL-PROD-VALIDATION-01-R1`）**：本 build 无真实 payment provider；非 `dev` 的 gateway 在 `config.Load` fail-fast，不启动 checkout/mock-pay 等服务；`dev` 保留 mock（mock-pay 仍 opt-in）。启动身份为不可变入口/`Load` 参数，etcd/配置 `service` 标签不能绕过门禁或既有 payment/secret 校验。旧非 dev 实例不在启动门禁效果内，需运维停止/排空。PAYCHAN-01..05 canonical AC 在 [SPEC-0013](../0013-payment-core/spec.md) §3.1，Release record 见 SPEC-0013 §11；change record 保留在 [SPEC-0037](../0037-payment-channel-production-validation/spec.md)。

## 1. Trust boundary

- Gateway is the public auth boundary: parses HS256 JWT, requires user, revalidates active status/token_version; strict checks on checkout/payment.
- Handlers MUST overwrite downstream `user_id` with claims.UserID; body/query user_id is never authoritative.
- Gateway forwards Authorization to **all** downstream metadata. Identity validates JWT/status/token_version/admin/self (ADR-0035); other services still trust BFF fields per ADR-0001.
- Admin routes are owned by the separate admin BFF, not gateway.

## 2. Route classes

| Class | Auth | Examples |
|---|---|---|
| public | none | health/metrics/readyz/auth/catalog reads/seckill reads/`ai/status` |
| authed | JWT + active | addresses/cart/orders/after-sales/shipments/seckill reserve; AI authed routes (flag, non-strict) |
| authed+strict | JWT + strict active | checkout preview/place, payment mock |
| feature flag | auth + flag | AI authed (non-strict); payment mock (**strict+flag**) |

生产支付门禁（2026-12-30 SPEC-0037）：上表 `payment mock` 仅 `dev`、保持 opt-in；本 build 无真实 payment provider，非 `dev` gateway 在 `config.Load` fail-fast，故 mock-pay route 不在非 `dev` 暴露。`APP_ENV` 是可信部署配置，未设置/为空默认 `dev`，错标/误配不是生产授权。无真实 SDK/provider/占位 channel。

## 3. Invariants

- No handler trusts client `user_id`; it is replaced from claims.
- AI chat 的可选 `context` 只是记录提示：BFF 不把它当身份/授权输入，`user_id` 仍只来自 claims；admin BFF 不发送/处理客户 context。
- `requireActive` cache TTL 5s on non-strict routes; strict bypasses cache on high-risk writes.
- Downstream errors map to stable HTTP status/code; exception: draft-confirm returns 200 with `draft_closed:false` when only the AI close step fails (cart already updated).
- Timeout: default requestTimeout; `/checkout/place` uses checkoutTimeout. AI chat/feedback intentionally detach from client cancellation (`context.WithoutCancel`) and may run to its own bound.
- `readyz` checks identity/order/payment; not a liveness substitute.
- No tables/events owned by gateway.
- 非 `dev` gateway 因本 build 无真实 payment provider 在 `config.Load` 拒绝启动；启动身份来自不可变入口/`Load` 参数，etcd/配置 `service` 标签只作标签，不能绕过门禁或既有 payment/secret 检查；dev mock 保留，旧非 dev 实例需运维停止/排空。详见 [SPEC-0013](../0013-payment-core/spec.md) §2/§3.1 与 [ADR-0054](../../docs/adr/0054-payment-production-provider-gate.md)。

## 4. APIs/errors

Route groups as §2; error mapping via apperr. Public auth login/register/refresh/logout; handlers may return 400/401/403/404/409/422/429/500/503. OpenAPI is the public contract; public operations MUST declare `security: []`.

- AI chat (`POST /api/v1/ai/chat`) 可在现有 JSON body 中带 optional `context = {kind: "order"|"after_sale", ref}`；BFF 校验 trim/长度/控制字符后转发为 `AIChatRequest.context`，缺省/null 保持旧行为。错误：形状非法 400；AI 通知的记录上下文不存在/非当前用户为泛化 404；依赖失败/Internal/Unknown 等为 503；既有配额/限流/错误语义不变。不新增 route/RPC。**SSE 事件集自 `AI-STREAM-V2-01-R1` 起为 v2 词汇（§5.1 SSE2 家族；产生端权威 mall-ai SPEC-0007 `AI-ST-01..03`，机器契约 `contracts/ai cb/` v1.1.0）：BFF 按冻结映射转发（`payload_json`→SSE `payload`），未知事件类型 skip+warn+metrics 不断流，`done`/`error` 终态唯一；v1 `tool` 退役并按未知类型降级处理。**

## 4.1 Orchestration

- Preview: empty `items` prices the selected cart lines; ensure stock; create quote. No selected lines → 400.
- Place: CreateOrder → Payment CreateIntent → best-effort Cart.ClearSelected; order is authoritative if clear fails. `stock_changed` 422 includes `next_preview` **when repricing succeeds**.
- Merge: aggregate existing+incoming quantities, one stock check, then sequential AddItem; merge is not atomic across lines.
- Draft confirm: AI GetCartDraft; already confirmed → 200 idempotent; revalidate SKU ENABLED/price and stock; Cart.ConfirmCartDraft; AI CompleteCartDraft; close failure → 200 `draft_closed:false`.

## 5. AC

| AC | 验收标准 |
|---|---|
| G1 | key authed routes reject missing token; health public |
| G2 | user_id rewritten from claims (body spoof ignored) |
| G3 | requireActive cache 5s/strict bypass; nil Identity fail-closed |
| G4 | downstream error → HTTP mapping |
| G5 | timeout/checkoutTimeout/context cancel |
| G6 | health/readyz presence |
| G7 | OpenAPI route/security/duplicate-param drift |
| G8 | preview empty→selected cart; no selected 400 |
| G9 | place order→intent→best-effort clear; stock_changed 422+next_preview when repricing succeeds |
| G10 | merge aggregates stock before Add; non-atomic lines |
| G11 | draft idempotent/price-stock revalidate/200 draft_closed:false |

生产支付启动门禁的 canonical AC 为 [SPEC-0013](../0013-payment-core/spec.md) §3.1 的 PAYCHAN-01..05（current，由 SPEC-0037 合入）；本 Spec 既有 G1–G11 状态与范围不变。

### 5.1 AI v2 事件转发/消费 AC 家族（合入自 SPEC-0042，Release `AI-STREAM-V2-01-R1`，human 2027-01-01）

> 本段承接 consumer 侧行为（BFF/前端）；provider 词汇与时序权威在 mall-ai SPEC-0007 §4.3（`AI-ST-01..03`）与 `contracts/ai` C-B（schema + wire-mapping）。无旧编号 AC 被替代（v1 转发语义此前仅为 §4 叙述文本）；admin 侧交叉引用见 SPEC-0022 A10。

| AC | 验收标准 |
|---|---|
| SSE2-AC-01 | BFF 按冻结映射转发 v2 9 类事件：`payload_json` 重封装为 SSE `payload` 对象，字段承载与 `cb/wire-mapping.md` 一致；前端不见 `payload_json` |
| SSE2-AC-02 | 未知事件类型（词表外含 v1 `tool`）：skip 不转发 + warn 日志 + metrics 计数各恰一次，流不断、无 error 帧、后续事件照常（负例 0 副作用） |
| SSE2-AC-03 | 流中途上游传输失败时合成 `{type:"error",error:"assistant stream interrupted",turn_id}`：turn_id 复用本流最后非空值，无值不伪造；上游正常收尾（EOF）不合成 |
| SSE2-AC-04 | `done`/`error` 终态唯一：终态帧后本流无任何事件帧；断流合成 error 不追加 `done`（error-then-no-done） |
| SSE2-AC-05 | gateway `/api/v1/ai/chat` 与 admin `/api/admin/v1/ai/chat` 呈现与 AC-01..04 相同的转发语义，auth/flag 差异不改变事件行为 |
| SSE2-AC-06 | 以契约同源场景（7 yaml）驱动时，各场景的转发帧序列、降级计数与流完整性符合场景声明（转译规则见 SPEC-0042 data-model E4）；任何 consumer 输出流不出现 `interrupt` 帧 |
| SSE2-AC-07 | storefront：v2 事件流渲染正确；未知类型/坏帧单帧忽略 + 告警，会话与终止态不受影响；`turn_id` 进入事件类型 |
| SSE2-AC-08 | admin-web：v2 解析同 AC-07；`campaign_draft` action 判定与 HITL 入口行为与 v1 等值；断流兜底提示保持 |
| SSE2-AC-09 | 两前端事件 TS 类型来自 C-B schema 生成链，输入版本与 go.mod contracts/ai 绑定一致，drift 可被检查捕获 |
| SSE2-AC-10 | 切换披露：v1 `tool` 在切换后不再产生、按未知事件降级；排空窗口与新旧互读不假设写入 Release record |
| SSE2-AC-11 | 版本闸门判定：`contracts/ai` 引用为非登记伪版本/replace → FAIL + 指引；登记草稿伪版本 → 开发模式 PASS、main-merge 模式（`--require-tag`）FAIL；正式 semver tag → 两模式均 PASS |
| SSE2-AC-12 | 新默认 mock 剧本形态（无工具直答/单工具环/并行≥2）下，admin Chat 与 storefront 的可观察断言与新剧本一致且相对 v1 不放宽（执行口径按 SPEC-0042 Clarifications Q1） |

## 6. Known gaps

| Gap | owner/expiry |
|---|---|
| Full route/auth matrix still not covered; current tests are samples | Gateway, 2026-12-31 |
| No cross-handler user_id rewrite negative test | Gateway, 2026-12-31 |
| No timeout/error mapping matrix | Gateway, 2026-12-31 |
| OpenAPI drift test partial | Gateway, 2026-12-31 |
| ADR-0001 downstream trust residual | gateway/architect, accepted |
| 本 build 无真实 payment provider：非 `dev` gateway 不可启动（SPEC-0037）；旧非 dev 实例需运维停止/排空；真实 provider 需新 Spec/ADR | Gateway/human, future provider change |
