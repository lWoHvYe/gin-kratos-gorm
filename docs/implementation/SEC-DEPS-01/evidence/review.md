# review — SEC-DEPS-01（R3，代码阶段；依赖漏洞清零 + AI provider 适配）

> 本文件保留 **R3 1/2 FAIL**（§1–§8）；**R3 2/2 修复验证见文末 §9–§13（PASS，B1 关闭）**。

| 项 | 值 |
|---|---|
| change_id | `SEC-DEPS-01` |
| 级别 | 实现变更（依赖安全 + AI provider 适配） |
| 阶段 | 代码 |
| 风险层 | **R3**（作者声明；审查者不升级，理由见 §2） |
| base | `9815e3f` |
| head | `916e1c9`（code `9009505`；`916e1c9` 仅 evidence/docs） |
| 审查者 | `reviewer-sec-deps-01`（独立；未参与写作；只读；只新增本报告、更新台账，未改代码/go.mod/plan/evidence） |
| 裁决 | **FAIL（R3 1/2；1 blocker B1）** |
| release_status | **NOT RELEASE** |
| AC 位移 | **无**（无 Spec/AC；`AI_PROVIDER=deepseek` 对外语义按作者声明不变） |

## review_scope

- 变更：`git diff 9815e3f..916e1c9 --name-status` = `.github/workflows/go.yml`、`go.mod`、`go.sum`、`internal/services/ai/provider.go` + 本 change 的 plan/tasks/evidence。
- 范围核对：无 proto/DB/迁移/AC/其他生产代码变更；`internal/services/ai` 只改 `provider.go`；mock 路径未改。
- 审查对象：`govulncheck ./...` 是否在 Go 1.27.4 下 0 可达；ollama/deepseek-go 是否完全移除；`go.mod` 升级是否只含修复所需；provider 语义（endpoint/model/key/timeout/MaxTokens/BaseURL/mock）；CI 安全门禁是否未被弱化；R3 证据/回滚/AI 行为风险/已知限制。
- 不审：真实 DeepSeek live（无凭据，作者已声明）、`eino-ext/openai` 与旧适配器的流式/工具细节 live 对比、完整 `make test-integration`（Redis auth/无 DSN）、真实 GitHub Actions 复跑、Docker 镜像构建。
- 只读；不改代码/测试/plan/evidence；不给补丁；不提交 git。

## 1. 独立事实与复跑（HEAD `916e1c9`；code `9009505`）

环境：仓库内 `.tmp/*` cache；`GOPROXY=off`、`GOFLAGS=-mod=readonly`、`GOSUMDB=sum.golang.org`、`GOTOOLCHAIN=go1.27.4`；Go `go1.27.4 darwin/amd64`；无 MySQL/NATS/Redis DSN。`916e1c9` 相对 `9009505` 只有 evidence/docs，`internal/`、`go.mod`、`go.sum`、workflow 未变，故下列结果可绑定 code HEAD `9009505`。

| 检查 | 结果 |
|---|---|
| `govulncheck ./...` | **VULN_EXIT=0**；“No vulnerabilities found”；“Your code is affected by 0 vulnerabilities”；另有 3 个 imported-package/3 个 required-module 漏洞不可达 |
| `go test ./... -count=1 -p 1` | **TEST_EXIT=0**；无 FAIL；所有有测试包 `ok` |
| `go test -race ./internal/services/ai -count=1` | **RACE_EXIT=0**；`ok ... 2.302s` |
| `go test ./internal/services/ai -run TestDeepSeekAdapter -v` | **PASS** `TestDeepSeekAdapterContract` 0.02s；`TestDeepSeekAdapterMissingKey` PASS |
| `make lint` | **LINT_EXIT=0**；`0 issues.` |
| `go vet ./...` | **VET_EXIT=0** |
| `go build ./...` | **BUILD_EXIT=0** |
| `go mod tidy -diff` | **TIDY_DIFF_EXIT=0**（无差异） |
| `go mod why -m github.com/ollama/ollama` | `(main module does not need module ...)` |
| `go mod why -m github.com/cohesion-org/deepseek-go` | `(main module does not need module ...)` |
| `go.sum` 中 ollama/deepseek-go 条目 | **0** |

CI 失败摘要独立核对（GitHub API `runs/46528274053`）：run `conclusion=failure`，唯一失败 step 为 **19 Vulnerability scan**；Format/Lint/Vet/Unit/Race/Build/Wire/Architecture/DTM/Proto/Integration 全 success。日志接口需登录（403），但本地在 base `9815e3f` 用系统 Go `1.27.1` 复跑 `govulncheck ./...` 得 **23 条可达**（govulncheck 摘要：3 modules + Go 标准库；条目含 compress 1、x/net 5、quic-go 1、ollama 8，其中 5 条 x/net 与 stdlib `net/http/internal/http2` 共用受影响面），与 CI 的 23 一致；base 用 Go 1.27.4 复跑为 **15 条可达**。head 为 **0**。安全目标本身成立。

## 2. 风险层与模型

| 模型 | 触发 | 所有者/权威 | 后置条件 | 本次核实 |
|---|---|---|---|---|
| **D1 依赖图** | `go.mod`/`go.sum` 模块决策 | 仓库；人类 2026-12-01 批准 | 无 ollama/deepseek-go；x/net/compress/quic-go 到修复版；无未声明升级 | **不满足**：ollama/deepseek-go 已移除；但实际版本与 plan/evidence 不符，且含 19 个未声明、非修复必需的升级（B1） |
| **D2 CI Go 版本** | `setup-go` | CI workflow | `1.27.4`；stdlib 可达漏洞清零 | 满足：`.github/workflows/go.yml:47` 为 `1.27.4`；head `govulncheck` 0 |
| **D3 AI provider** | `AI_PROVIDER=deepseek` | `provider.go`；`provider_test.go` 契约 | 同 DeepSeek endpoint/model/key/timeout；OpenAI 兼容客户端；mock 不变 | 代码满足（endpoint 回退/`MaxTokens` 0 不传/model 透传/key/timeout/ mock 未改）；契约测试未断言 request model（N1） |
| **D4 安全门禁** | CI `govulncheck ./...` | CI | 0 可达；失败即失败；无抑制/`continue-on-error` | 满足：step 仍为 `govulncheck ./...`，无 `continue-on-error`/忽略；`govulncheck@latest` 未 pin 为既有观察项（N5） |
| **D5 配置/部署** | `AI_PROVIDER`、`DEEPSEEK_*`、Helm/compose | config/deploy | 变量名/默认值不变；无部署迁移 | 满足：`internal/platform/config/config.go:279/282` 仍只接受 `mock|deepseek`；compose/Helm 未改；`docs/ai-design.md` 的 `AI_PROVIDER` 文档无需改 |
| **D6 回滚** | 回滚 4 个文件 | 作者/人类 | 无 DB/迁移/协议变更 | 满足：diff 仅 workflow/go.mod/go.sum/provider.go；回滚到 `9815e3f` 可恢复 |
| **D7 AI 行为** | 真实 DeepSeek 调用 | 外部 endpoint | 流式/工具/usage 不回归 | **未覆盖**：无 live；契约测试只覆盖 Generate 的 auth/path/usage/content；作者已声明 owner/expiry（N2） |

**风险层结论**：作者声明 R3，审查者**不升级**。依赖升级 + AI provider 替换 + CI 安全门禁属 R3 安全/跨模块范围；R3 正确。

## 3. 阻断项（B1）与关闭判据

### B1 — plan/evidence/commit 的依赖版本与“仅三项升级”声明，与实际 `go.mod` 不符；diff 含 19 个未声明、非修复必需的模块升级

**事实（可复现）**：

- plan `plan.md:14`、evidence `evidence.md:15,40`、提交信息 `9009505` 都写：`x/net v0.61.0`、`compress v1.20.2`、`quic-go v0.59.1`。
- 实际 `go list -m`：`golang.org/x/net v0.61.0`（一致）、`github.com/klauspost/compress v1.20.3`（**不一致**）、`github.com/quic-go/quic-go v0.64.1`（**不一致**）。
- `git diff 9815e3f..9009505 -- go.mod` 还改了 19 个非修复必需模块：
  `buger/jsonparser`、`bytedance/gopkg`、`bytedance/sonic`、`sonic/loader`、`cloudwego/base64x`、`gabriel-vasile/mimetype`、`gin-contrib/sse`、`go-playground/locales`、`go-playground/universal-translator`、`go-playground/validator/v10`、`goccy/go-json`、`klauspost/cpuid/v2`、`leodido/go-urn`、`mattn/go-isatty`、`pelletier/go-toml/v2`、`ugorji/go/codec`、`go.mongodb.org/mongo-driver/v2`、`golang.org/x/arch`、`golang.org/x/mod`。
- 独立最小化仿真（base `9815e3f` + 仅 openai 适配器 + `x/net v0.61.0` + `compress v1.20.2` + `quic-go v0.59.1` + `x/crypto v0.58.0`，其余保持 base）在 Go 1.27.4 下 `go mod tidy` 后：上述 19 个模块全部保持 base 版本；`govulncheck ./...` 仍为 **0 可达**；`go test ./internal/services/ai` PASS。即 19 个升级**不是** provider 切换或三个修复版本所需。
- 这些额外升级中，绝大多数只由主模块 `gin-kratos-gorm` 自己要求该精确版本（`go mod graph` 中无其他依赖要求该版本），属于 `go get -u` 式整体上浮，而非 MVS 被迫升级；`leodido/go-urn v1.5.0` 由本 change 一并上浮的 `validator v10.30.5` 要求，根因仍是 validator 的额外上浮，而不是 base 图被迫升级。
- 该 diff 直接影响 gin 的 JSON/SSE/validator 路径、mongo-driver、toml、quic-go、compress 等间接依赖；plan/evidence 未声明、未给理由、未覆盖其行为风险。`evidence.md:38-40` 的“before/after”表也只列 3 个模块，事实不完整。

**关闭判据（满足才算修好）**：

1. `plan.md`/`evidence.md`/提交信息中的模块版本与 `go list -m` 实际一致；`go.mod` 中除 provider 切换所需模块、`x/net`/`compress`/`quic-go` 修复版及其 MVS 强制后果（`x/crypto`/`x/sys`/`x/text` 等）外，不存在未声明的模块版本变更；或
2. 每个额外升级在 plan/evidence 中有明确理由、风险与相应覆盖/豁免；R3 模型 D1 能解释这些升级，且证据“before/after”表完整。

## 4. 非阻断注记（按 §9 唯一去向）

- **N1（hardening：test/evidence）**：`evidence.md:30,59` 称 `TestDeepSeekAdapterContract` 覆盖 `auth/path/model/usage`，实际测试只断言 Bearer auth、`chat/completions` path、content、usage；**未断言 request body 的 `model`**，也未覆盖本次新增的 `BaseURL` 空回退与 `MaxTokens=0` 分支。审查者用 overlay 临时测试独立确认：request body 含 `"model":"deepseek-chat"`、`max_tokens` 在 0 时缺失/64 时存在、`temperature=0.2`（该 overlay 测试不进入仓库，仅作审查 oracle）。因此未发现实际行为缺陷，但 evidence 覆盖声明应修正或补断言。去向：hardening（test/evidence），owner `lead`/2026-12-31。
- **N2（known limitation）**：live DeepSeek 未验证；作者已在 plan/evidence 声明 owner `lead`/2026-12-31，但未写明**范围**与**受影响不变量**，也未记录人类接受。范围建议明确为“真实 DeepSeek OpenAI 兼容 endpoint 的 auth/path/model/usage/流式/工具调用”；受影响不变量为“AI provider 契约与 `AI_PROVIDER=deepseek` 配置语义”。去向：known limitation（owner `lead`/2026-12-31；人类接受待定）。
- **N3（不适用：证据格式/完备性）**：`static.txt` 的 `--- lint/vet/build` 段只记录了 `golangci-lint` 输出，未记录 `go vet`/`go build` 的命令与输出，虽 `STATIC_EXIT=0` 合并退出码为 0；`checks.txt` 未列命令/环境，且“无 DSN 的 `go test ./...`”中集成测试按设计 SKIP（SKIP≠PASS），evidence 的“PASS”不应读作所有测试已执行。审查者已独立复跑 vet/build 均为 0，事实成立。去向：不适用（证据格式注记，不阻断）。
- **N4（不适用：未改文本措辞）**：`docs/ai-design.md:32` 仍把 provider 画成 “DeepSeek ChatModel (eino-ext)”；现在实际是 `eino-ext/openai` 适配 DeepSeek endpoint。该行仍可成立（都是 eino-ext，且 provider 仍是 DeepSeek），属措辞观察，不在本 diff 内，不要求本 change 修改。去向：不适用（未改文本措辞）。
- **N5（hardening：supply-chain）**：CI 的 `go install golang.org/x/vuln/cmd/govulncheck@latest` 未 pin 版本（既有，不在本 diff）；`Dockerfile:11` 使用浮动 `golang:1.27-alpine`，`go.mod:7` 的 `toolchain go1.27.1` 仍是旧的建议工具链（CI 显式 1.27.4，故本 change 的 CI 目标满足；只在“非 CI 本地/镜像重建”时可能取到旧 patch）。去向：hardening/backlog（owner `lead`/2026-12-31）。

## 5. 独立 oracle 与可达性

- **安全 oracle**：`govulncheck ./...` 退出码 0 + “No vulnerabilities found”；base 1.27.1 的 23 条与 CI 一致，base 1.27.4 的 15 条，head 0。该 oracle 不依赖作者自述。
- **依赖图/可达性**：`go mod why` 确认 ollama/deepseek-go 不再被任何包需要；`go.sum` 无残留；`go mod tidy -diff` 0。base 的 ollama 可达链为 `ai → eino-ext/deepseek → deepseek-go → ollama`（plan 声明），head 该链已断。
- **provider 契约 oracle**：`TestDeepSeekAdapterContract`（auth/path/usage/content）+ 审查者 overlay request-body 测试（model/max_tokens/temperature）；BaseURL 空回退为代码常量 `https://api.deepseek.com`，与旧适配器默认值一致，但无 live/HTTP 断言。
- **AI provider 语义**：`AI_PROVIDER` 仍只接受 `mock|deepseek`；`DEEPSEEK_API_KEY` 必填检查保留；`DeepSeekBaseURL`/`AIModel`/`AITimeout`/`AIMaxTokens` 默认值与传递路径未变；mock 分支未改。
- **CI 门禁**：`Vulnerability scan` 仍为 `govulncheck ./...`，无 `continue-on-error`/忽略/抑制；Go 1.27.4 生效。

## 6. 未覆盖范围

- 真实 DeepSeek OpenAI 兼容 endpoint（无凭据）；流式、工具调用、错误码、usage 的 live 对比。
- 完整 `make test-integration`（Redis auth 限制；无 MySQL/NATS/Redis DSN）；`go test ./...` 的集成测试 SKIP；真实 GitHub Actions 复跑（push 后由 CI 验证）。
- 全仓 `-race`（本 change 只按任务书跑 `-race ./internal/services/ai`）；Docker 镜像构建；19 个额外升级的行为风险未单独覆盖。
- `eino-ext/openai` 与 `deepseek-go` 的细节差异（作者已列 known limitation）。

## 7. 改动文件（本审查者）

- 新增 `docs/implementation/SEC-DEPS-01/evidence/review.md`（本报告）。
- 更新 `docs/review-tracking.md` 顶部 SEC-DEPS-01 R3 台账条目。
- 未改代码/go.mod/go.sum/plan/tasks/evidence 原文；未提交 git。

## 8. 结论

**FAIL（R3 1/2；1 blocker B1）**。安全目标（head `govulncheck ./...` 0 可达、CI Go 1.27.4、ollama/deepseek-go 移除、测试/lint/vet/build/tidy 通过）经审查者独立复现成立；但 B1 表明依赖变更范围与 plan/evidence 声明不一致，且包含 19 个非修复必需、未声明的升级，R3 模型 D1 与证据事实不符，按 §8/§9 阻断。`release_status: NOT RELEASE`。

# R3 2/2 修复验证 — SEC-DEPS-01（`f62d0ef`；PASS）

| 项 | 值 |
|---|---|
| 本轮代码 | `a871211`（`f62d0ef` 仅 evidence/docs：`checks.txt`/`evidence.md`/`review.md`；`git diff a871211..f62d0ef -- internal/ go.mod go.sum` 空） |
| 轮次 / 裁决 | **R3 2/2 — PASS（0 blocker；B1 关闭）** |
| B1 | **关闭（根因消除）** |
| release_status | **NOT RELEASE** |
| AC 位移 | **无**（无 Spec/AC；`AI_PROVIDER=deepseek` 语义不变） |

## 9. B1 关闭判据逐项核对（全部满足）

| # | 判据 | 证据（code `a871211`） | 结果 |
|---|---|---|---|
| 1 | 实际版本与 plan/evidence 一致 | `go list -m`：`golang.org/x/net v0.61.0`、`github.com/klauspost/compress v1.20.2`、`github.com/quic-go/quic-go v0.59.1`；`evidence.md` §0/§1/§2 与 `plan.md:14` 同值 | **PASS** |
| 2 | 无 19 个额外升级 | `git diff 9815e3f..a871211 -- go.mod` 只含 provider 切换、三个修复版、五个 MVS 强制项与 `genproto/rpc` 分类；sonic/gin JSON/validator/mimetype/sse/goccy-json/mongo-driver/toml/ugorji/cpuid/go-urn/isatty/x/arch/x/mod 均保持 base（`go list -m` 逐一核对）；**新 `go.mod` 与审查者 round 1 独立最小化仿真的 `go.mod` 逐字节一致**（`diff -u` exit 0） | **PASS** |
| 3 | MVS 强制项已列且成立 | `go mod graph`：`x/net@v0.61.0` 要求 `x/crypto@v0.58.0`/`x/sys@v0.49.0`/`x/text@v0.43.0`；`x/text@v0.43.0` 要求 `x/sync@v0.24.0`/`x/tools@v0.51.0`；与 `evidence.md:17` 一致 | **PASS** |
| 4 | provider 所需模块 | `go.mod:10` `eino-ext/openai v0.1.13`、`:50` `eino-ext/libs/acl/openai v0.1.17`、`:59` `evanphx/json-patch v0.5.2`、`:90` `meguminnnnnnnnn/go-openai v0.1.2`；均在新 `go.mod` 中且为 provider 依赖链所需 | **PASS** |
| 5 | 移除 deepseek-go/ollama/godotenv | `go.mod`/`go.sum` 无三模块；`go mod why -m` 均 `(main module does not need module ...)`；`go.sum` 计数 0 | **PASS** |
| 6 | `genproto/googleapis/rpc` 仅分类变化 | base/head 版本同为 `v0.0.0-20260928230214-8a89bd6388cc`；仅从 indirect 移到 direct（`internal/platform/apperr` 等直接 `errdetails` 导入，tidy 纠正分类） | **PASS** |
| 7 | `go mod tidy` 幂等 | `go mod tidy -diff` **EXIT 0**（无差异） | **PASS** |

**B1 结论：关闭（根因消除）**——初版 `compress v1.20.3`/`quic-go v0.64.1` 与 19 个未声明升级已从 base 重建移除；实际 `go.mod` 与 round 1 审查者独立最小化仿真完全一致；版本/范围声明与 `go list -m` 一致；MVS 强制项均有图证据。

## 10. 本轮复跑（HEAD `f62d0ef`；code `a871211`）

环境同 round 1：仓库内 `.tmp/*` cache；`GOPROXY=off`、`GOFLAGS=-mod=readonly`、`GOSUMDB=sum.golang.org`、`GOTOOLCHAIN=go1.27.4`；无 DSN。

| # | 检查 | 结果 |
|---|---|---|
| 1 | `govulncheck ./...` | **EXIT 0**；“No vulnerabilities found”；“Your code is affected by 0 vulnerabilities” |
| 2 | `go test ./... -count=1 -p 1` | **EXIT 0**；0 FAIL；所有有测试包 `ok` |
| 3 | `go test -race ./internal/services/ai -count=1` | **EXIT 0**；`ok ... 1.154s` |
| 4 | `go test ./internal/services/ai -run TestDeepSeekAdapter -v` | **PASS** `TestDeepSeekAdapterContract` / `TestDeepSeekAdapterMissingKey` |
| 5 | `make lint` / `go vet ./...` / `go build ./...` | **0 issues / 0 / 0** |
| 6 | `go mod tidy -diff` | **0** |
| 7 | 证据绑定 | `checks.txt:1` = `HEAD: a871211...`；`evidence.md:8` code HEAD `a871211`；`f62d0ef` 仅 evidence/docs；`internal/`、`go.mod`、`go.sum` 在 `a871211..f62d0ef` 无变化 |
| 8 | 依赖指纹 | `git diff 9815e3f..a871211 -- go.mod` 变更项仅第 9 节所列；无 sonic/validator/mongo/toml 等额外升级 |

## 11. provider 语义/CI 门禁再核对

- `internal/services/ai/provider.go` 在 `9009505..f62d0ef` 无变化；round 1 的语义核实仍成立：`AI_PROVIDER=deepseek`、`DEEPSEEK_API_KEY` 必填、endpoint/model/timeout 透传、`MaxTokens=0` 不传、`BaseURL` 空回退 `https://api.deepseek.com`、mock 分支不变。
- `TestDeepSeekAdapterContract` 仍 PASS；其覆盖边界与 round 1 N1 相同（未断言 request model、未覆盖 `BaseURL` 空回退/`MaxTokens=0`；审查者 overlay 测试已确认行为）。
- CI `Vulnerability scan` 仍为 `govulncheck ./...`；无 `continue-on-error`/忽略/抑制；workflow 仅 `go-version` `1.27.1`→`1.27.4`。
- 配置/部署无变化：`AI_PROVIDER` 仍只接受 `mock|deepseek`，compose/Helm 未改。

## 12. 残留注记（非阻断，§9 唯一去向）

- **N1（沿用 round 1；hardening：test/evidence）**：`TestDeepSeekAdapterContract` 未断言 request body 的 `model`，未覆盖 `BaseURL` 空回退/`MaxTokens=0`；审查者 overlay 已确认行为无缺陷。去向：hardening（test/evidence），owner `lead`/2026-12-31。
- **N2（沿用 round 1；known limitation）**：真实 DeepSeek live/流式/工具调用差异未验证；owner `lead`/2026-12-31；范围/受影响不变量见 round 1 §4 N2；人类接受待定。去向：known limitation。
- **N3（本轮更新；证据 hygiene）**：`static.txt:1` 仍为 `HEAD: 9009505`，而 `evidence.md:31-32` 仍把它作为 lint/vet/build 与 tidy 的证据；`evidence.md:38` 的 race 时间仍为 round-1 的 1.994s，而 round-2 `checks.txt` 为 1.159s（PASS 事实不变）。round 2 的 `checks.txt:1` 已绑 `a871211` 且含 `--- lint/vet/build`（`STATIC_EXIT=0`），审查者亦在 `f62d0ef` 独立复跑 lint/vet/build/tidy 均为 0。事实成立，但作者证据文件/表指针/耗时未同步；**不构成行为/证据缺口**，作者下次 docs 提交把 `static.txt` 重绑 `a871211`（或删旧文件、表指针改 `checks.txt`）即可。去向：hardening/backlog（evidence hygiene），owner `lead`/2026-12-31。
- **N4（沿用 round 1；不适用：未改文本措辞）**：`docs/ai-design.md:32` “DeepSeek ChatModel (eino-ext)” 仍可成立（仍是 eino-ext、provider 仍是 DeepSeek）；未改文本，不要求本 change。
- **N5（沿用 round 1；hardening：supply-chain）**：CI `govulncheck@latest` 未 pin、`Dockerfile:11` 浮动 `golang:1.27-alpine`、`go.mod:7` `toolchain go1.27.1`；CI 显式 1.27.4，本 change 目标满足；非 CI 本地/镜像重建可能取旧 patch。去向：hardening/backlog，owner `lead`/2026-12-31。
- **观察（非阻断）**：`go test` 在本机 Go 1.27.4 + sonic v1.15.0 下打印 “sonic/ast ... fallback to encoding/json”；这是 base 既有依赖/Go 版本组合的安全回退，不是本 change 引入，也未导致测试失败；不新增门禁。

## 13. R3 2/2 结论

**PASS（R3 2/2；0 blocker）**。B1 关闭（根因消除）：`go.mod` 已回到最小依赖集，`go list -m` 与 plan/evidence 一致，19 个额外升级移除，MVS 强制项有 `go mod graph` 证据，且新 `go.mod` 与审查者独立最小化仿真逐字节一致；HEAD `f62d0ef`（code `a871211`）`govulncheck ./...` **0 可达**、`go test ./...` **0 FAIL**、`-race ai` **PASS**、lint/vet/build/tidy **0**；provider 语义/契约测试仍成立，CI 安全门禁无弱化。剩余 N1–N5 均为非阻断（hardening/known limitation/evidence hygiene），不影响本次 PASS；N3 的 `static.txt` 过期绑定建议下次 docs 提交修正。`release_status: NOT RELEASE`。AC 位移：无。
