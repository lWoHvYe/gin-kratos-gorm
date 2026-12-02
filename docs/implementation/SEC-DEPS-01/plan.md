# SEC-DEPS-01 plan（R3；清除 CI 可达依赖漏洞）

| 项 | 值 |
|---|---|
| change_id | `SEC-DEPS-01` |
| 级别 / 风险层 | 实现变更（依赖安全 + AI provider 适配）/ **R3**（安全/依赖/跨模块） |
| base | `9815e3f`（PAY-FB-01 记录） |
| 目标 | `govulncheck ./...` 在 CI（Go 1.27.4）下 **0 可达漏洞**，且不改 AI 功能语义 |
| 依据 | CI run `46528274053` 的 `Vulnerability scan` 失败（23 条可达）；人类 2026-12-01 批准开 R3 依赖安全 change |

## 变更

1. **Go 1.27.4**（CI `setup-go`）：修复标准库 13 条（net/http、crypto/tls、x509、html/template 等）。
2. 模块升级：`golang.org/x/net v0.61.0`、`github.com/klauspost/compress v1.20.2`、`github.com/quic-go/quic-go v0.59.1`（修复对应可达漏洞）。
   依赖 diff 只保留 provider 切换所需模块与 MVS 强制后果
   （`x/crypto v0.58.0`、`x/sync v0.24.0`、`x/sys v0.49.0`、`x/text v0.43.0`、`x/tools v0.51.0`）；
   其余 `go get` 曾带出的 19 个升级已移除（B1）。
3. **移除 ollama**：`ollama v0.6.5` 的 8 条 `Fixed in: N/A`，来源链
   `ai → eino-ext/deepseek → cohesion-org/deepseek-go → ollama/api`（indirect，无修复版本）。
   将 provider 从 `eino-ext/components/model/deepseek` 切到 **`eino-ext/components/model/openai`**
   （DeepSeek 提供 OpenAI 兼容 endpoint，配置不变：API key/base URL/model/timeout），
   `go mod tidy` 后删除 `deepseek-go`/`ollama`；`AI_PROVIDER=deepseek` 对外语义不变。
4. `provider.go`：`MaxTokens` 仅在 >0 时传指针；`BaseURL` 空时回退 `https://api.deepseek.com`。

## 模型

| # | 对象 | 所有者 | 触发 | 后置条件 | 权威 | AC |
|---|---|---|---|---|---|---|
| D1 | `go.mod`/`go.sum` | 仓库 | 依赖决策 | 无 ollama/deepseek-go；x/net/compress/quic-go 到修复版 | 人类 2026-12-01 批准 | — |
| D2 | CI Go 版本 | CI | build/test/scan | `1.27.4`，stdlib 漏洞清零 | CI workflow | — |
| D3 | AI provider adapter | AI | `AI_PROVIDER=deepseek` | 同一 DeepSeek endpoint/model/API key；OpenAI 兼容客户端；mock 不变 | `provider_test.go` 契约 | — |
| D4 | 安全门禁 | CI | `govulncheck ./...` | 0 可达漏洞 | govulncheck | — |

## 非目标

- 不改 AI 功能/提示词/工具/ADK；不新增模型供应商。
- 不做 govulncheck 漏洞抑制/豁免；不给 CI 加 `continue-on-error`。
- 不用真实 DeepSeek API key 跑 live（无凭据）；用 OpenAI 兼容 httptest 契约测试。

## 检查

| 检查 | 期望 |
|---|---|
| `govulncheck ./...`（Go 1.27.4） | **0 可达漏洞** |
| `go test ./internal/services/ai`（含 `TestDeepSeekAdapterContract`） | PASS |
| `go test ./...`（无 DSN）/ `-race ./internal/services/ai` | PASS |
| `make lint` / `go vet ./...` / `go build ./...` | 0 |
| `go mod tidy` 后再构建 | 无差异 |

## 回滚

- 回滚 `go.mod`/`go.sum`/`provider.go`/workflow 到 `9815e3f` 即可恢复；无 DB/迁移/协议变更。
- 若真实 DeepSeek endpoint 与 OpenAI 兼容层不兼容：回退 provider 切回 `deepseek` 并接受 ollama 漏洞（需人类另批），不静默放宽扫描。

## 已知限制（owner/expiry）

- 未用真实 DeepSeek API key 验证 live；以 `TestDeepSeekAdapterContract`（httptest OpenAI 兼容：auth/path/model/usage）为契约证据。owner `lead`/2026-12-31。
- `eino-ext/openai` 与 `deepseek-go` 的流式/工具细节差异未做 live 对比；工具调用由 mock/现有测试覆盖。owner `lead`/2026-12-31。
