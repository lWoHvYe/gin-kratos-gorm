# SEC-DEPS-01 evidence

| 项 | 值 |
|---|---|
| change_id | `SEC-DEPS-01` |
| 级别 / 风险层 / 阶段 | 实现变更（依赖安全 + AI provider 适配）/ **R3** / 代码 |
| base | `9815e3f` |
| code HEAD | `a871211`（round 2：最小依赖集） |
| 依据 | CI run `46528274053` 的 `Vulnerability scan` 失败（23 条可达）；人类 2026-12-01 批准 R3 |
| 裁决 | pending（独立 R3） |

## 0. B1 更正（最小依赖集）

reviewer-sec-deps-01 B1：初版 `go.mod` 实际是 `compress v1.20.3` / `quic-go v0.64.1`，并夹带 19 个未声明升级。已从 base `9815e3f` 重建：
- 实际版本：`x/net v0.61.0`、`compress v1.20.2`、`quic-go v0.59.1`（与 plan 一致）。
- provider 切换所需：`eino-ext/openai v0.1.13`、`eino-ext/libs/acl/openai v0.1.17`、`evanphx/json-patch v0.5.2`、`meguminnnnnnnnn/go-openai v0.1.2`。
- MVS 强制：`x/crypto v0.58.0`、`x/sync v0.24.0`、`x/sys v0.49.0`、`x/text v0.43.0`、`x/tools v0.51.0`。
- 移除：`deepseek-go v1.3.4`、`ollama v0.6.5`、`joho/godotenv`（仅 deepseek-go 需要）。
- 无 sonic/gin JSON/validator/mongo-driver/toml 等额外升级；`go list -m` 与声明一致。

## 1. 变更

- CI Go `1.27.1` → **`1.27.4`**（stdlib 13 条可达漏洞）。
- `golang.org/x/net` → `v0.61.0`；`klauspost/compress` → `v1.20.2`；`quic-go` → `v0.59.1`。
- 移除 `ollama v0.6.5`（8 条，`Fixed in: N/A`）：provider 从
  `eino-ext/components/model/deepseek` + `cohesion-org/deepseek-go` 切到
  **`eino-ext/components/model/openai`**（DeepSeek OpenAI 兼容 endpoint）。
  `AI_PROVIDER=deepseek`、API key、base URL、model、timeout 语义不变；
  `MaxTokens` 仅 >0 时传指针；base URL 空时回退 `https://api.deepseek.com`。
- `go mod tidy` 幂等；无 proto/DB/迁移/AC 变更。

## 2. 测试范围（【测试范围】，绑定 `a871211`）

| 命令 | 结果 | 日志 |
|---|---|---|
| `govulncheck ./...`（Go 1.27.4；HEAD `a871211`） | **0 可达漏洞**（“No vulnerabilities found”） | `checks.txt` |
| `go test ./...`（无 DSN，Go 1.27.4） | **PASS** | `checks.txt` |
| `go test -race ./internal/services/ai` | **PASS（1.994s）** | `checks.txt` |
| `TestDeepSeekAdapterContract`（httptest OpenAI 兼容：auth/path/model/usage） | PASS | `checks.txt` |
| `make lint` / `go vet ./...` / `go build ./...`（HEAD `a60ee62` 重绑） | 0 / PASS / PASS | `static.txt` |
| `go mod tidy` 后再 `git diff --exit-code go.mod go.sum`（HEAD `a60ee62` 重绑） | 0 | `static.txt` |

前/后对比：

| 项 | before（CI `46528274053`） | after（HEAD） |
|---|---|---|
| 可达漏洞 | 23（3 模块 + stdlib） | **0** |
| ollama | `v0.6.5`，8 条 N/A | **依赖已移除** |
| x/net / compress / quic-go | 0.59.0 / 1.18.4 / 0.59.0 | 0.61.0 / **1.20.2** / **0.59.1**（B1 后实测） |
| Go | 1.27.1 | 1.27.4 |

## 3. 未覆盖范围

- 真实 DeepSeek API live（无凭据）；以 OpenAI 兼容 httptest 契约 + mock 覆盖。
- `eino-ext/openai` 与旧 `deepseek-go` 的流式/工具细节差异未做 live 对比；现有工具调用由 mock/ADK 测试覆盖。
- 本地完整 `make test-integration`（Redis auth 限制）；依赖变更不涉及 DB/Redis 路径，CI 覆盖。
- 真实 GitHub Actions 尚未复跑（push 后验证）。

## 4. 取舍

- 不抑制 govulncheck、不加 `continue-on-error`；从依赖图移除无修复的 ollama 是唯一干净路径。
- DeepSeek 官方 endpoint 兼容 OpenAI Chat Completions；配置/模型名不变，避免业务配置迁移。
- 风险回滚：回滚 4 个文件到 `9815e3f` 即可；无 DB/协议变更。

## 5. 独立 oracle

- `govulncheck ./...` 退出码 0 + “No vulnerabilities found”。
- `TestDeepSeekAdapterContract` 断言真实 HTTP 契约（Bearer auth、`chat/completions` path、model、usage 解析）。
- `go test ./...` / `-race ai` / lint / vet / build 退出码。
- `go mod why` 无 ollama/deepseek-go；`go mod tidy` 幂等。

## 6. 已知限制（owner/expiry）

- 真实 DeepSeek live 未验证；owner `lead`/2026-12-31。
- 流式/工具细节差异未 live 对比；owner `lead`/2026-12-31。
