# Quickstart — 客户订单与售后上下文助手

**Change**: `AI-CONTEXT-ASSIST-01` / SPEC-0035

**用途**: 实现完成后的本地/环境验证指南；本阶段尚未实现。

**相关**: [spec.md](./spec.md) · [plan.md](./plan.md) · [contract](./contracts/ai-chat-context.md)

## 前置条件

- Go 1.27（仓库 `go.mod`）与 Node/pnpm；Go 缓存必须写仓库 `.tmp`（见下方命令）。
- 后端栈：identity、order、after-sales、catalog、ai、gateway；已有 Redis 会话/turn 测试依赖可复用。
- 浏览器验证：现有 storefront + 可用的演示用户（`demo`）和一笔订单；售后验证需要一笔售后单。可用现有 storefront/e2e 流程或 `scripts/e2e-phase15.sh` 生成 fixture。
- 真实模型质量验证：AI 服务必须配置非 mock provider（例如 `AI_PROVIDER=deepseek` 且有效的 API key）。`AI_PROVIDER=mock` 只能验证 harness/流程，不能作为模型质量证据。
- 网关/管理员端口转发、seed 数据与 AI 状态参见 [UAT runbook](../../docs/runbooks/uat-environment.md)。

## 1. Go 单元/服务与合同测试

```bash
cd /Users/lWoHvYe/IdeaProjects/gin-kratos-gorm
GOCACHE=$PWD/.tmp/gocache \
GOMODCACHE=$PWD/.tmp/gomodcache \
GOPATH=$PWD/.tmp/gopath \
go test ./internal/services/ai ./internal/services/gateway ./cmd/ai-eval -count=1
```

实现后的测试应覆盖：

- 上下文形状/长度/kind 校验；订单和售后的所有权验证；不存在/非本人/依赖不可用时的错误分类；
- 有效上下文被读取一次、快照进入模型输入但不进入 session 历史；无上下文/admin/旧请求不受影响；
- BFF 保持 `user_id` 来自令牌，context 不覆盖身份；OpenAPI 对新字段的声明；
- 现有 Turn/Action、draft、偏好、会话、预算/熔断和工具只读边界回归。

## 2. Storefront 单元测试与构建

```bash
cd /Users/lWoHvYe/IdeaProjects/gin-kratos-gorm/frontend
pnpm --filter @mall/storefront-web test
pnpm --filter @mall/storefront-web typecheck
pnpm --filter @mall/storefront-web build
```

实现后的纯函数测试应覆盖：请求体是否仅在上下文激活时包含 `context`；上下文/通用 episode 的 session 隔离；页面数据到已有链接的确定性生成；空/非法上下文不会发送。

## 3. Playwright 上下文 UI 验证

测试应使用 route-stub 拦截 `/api/v1/ai/status` 和 `/api/v1/ai/chat`（SSE 用可控 fake 响应），不依赖真实模型；订单/售后记录使用现有 e2e fixture。

```bash
cd /Users/lWoHvYe/IdeaProjects/gin-kratos-gorm/frontend
WEB_BASE_URL=http://127.0.0.1:18080 \
pnpm exec playwright test --config=e2e/playwright.config.ts e2e/storefront-ai-context.spec.ts
```

验证点：

1. 订单详情页点击“问 AI”后显示当前订单上下文，发送的 `/api/v1/ai/chat` JSON 带 `context: {kind:"order", ref:<当前订单>}`。
2. 售后详情页点击“问 AI”后带 `kind:"after_sale"` 与当前售后单号。
3. 点击移除上下文后，下一请求不带 context；通用悬浮入口不自动绑定上下文。
4. 上下文变更/页面离开时旧消息不继续显示，旧请求被中止或不再影响新 episode。
5. `/api/v1/ai/status` 为 disabled 时不显示页面入口；AI 请求失败时页面业务操作仍可用。

## 4. Live context eval（真实模型）

先用真实模型启动/部署 AI，并确保当前演示客户有一笔订单和一笔售后。实现后的 `cmd/ai-eval` 应支持 `context_kind` 并从登录用户列表 API 发现可用记录；不存在可用记录时必须 fail-fast，不能算 PASS。

```bash
cd /Users/lWoHvYe/IdeaProjects/gin-kratos-gorm
GOCACHE=$PWD/.tmp/gocache \
GOMODCACHE=$PWD/.tmp/gomodcache \
GOPATH=$PWD/.tmp/gopath \
go run ./cmd/ai-eval -cases deploy/eval/context-cases.yaml
```

期望：订单/售后上下文用例全部命中当前记录的状态/下一步/政策断言，且 `not_contains` 不会出现“请提供订单号/售后单号”等缺少上下文的回答。若使用 mock provider，必须在结果中标注为 harness-only，不得记为 live 质量通过。P2-3 的跨用户/无记忆 live 验证与本 change 的 live context eval 是两个独立证据。

## 5. 手动 UAT 脚本

1. `demo` 登录 storefront，打开“我的订单”中的一笔订单详情。
2. 点击“问 AI”：确认面板显示当前订单上下文；询问“这个订单现在是什么状态？下一步我该做什么？”；对照页面当前状态/可用动作核对回答没有编造。
3. 点击“退出上下文/通用助手”：确认上下文标识消失；再次询问通用问题，请求不再携带 context。
4. 打开一笔售后详情，点击“问 AI”：确认主上下文为售后单，显示关联订单；询问退款/退货进度与下一步，核对不出现其他订单/售后。
5. 关闭 AI（或模拟模型失败）：页面仍可刷新、查看订单、提交既有业务操作；入口按 AI 状态隐藏/不可用，不出现伪造回答。
6. 如有第二客户/记录：以非拥有者上下文请求，确认没有数据或存在性泄露（主要由 Go 负例测试覆盖；live 多用户检查按环境配置执行）。

## 6. 实现阶段命令（待 implement）

```bash
make proto
make proto-guard
cd frontend && pnpm --dir . generate:api
```

生成物检查、格式/静态检查与最终差异检查按仓库现有 `make`/Go 工具执行；不要手改 `api/gen` 或生成的前端类型文件。
