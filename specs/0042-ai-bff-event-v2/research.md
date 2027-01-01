# Research: SPEC-0042 消费切片设计决策

## R1 场景源绑定（双侧 CDC 的同源机制）

- **Decision**: 测试 harness 运行时用 `go list -m -f '{{.Dir}}' github.com/lWoHvYe/mall-ai/contracts/ai` 解析模块目录，直接读 `cb/scenarios/*.yaml`（`gopkg.in/yaml.v3`，已在依赖树）。
- **Rationale**: 同源零复制（brief 同步清单要求"跑同一 scenarios 源"）；绑定版本即 go.mod 声明，天然与 BINDING 登记一致；离线可跑（模块缓存）。已实测：绑定 `e52bc1c` pseudo-version 成功、`go list -m` 返回模块目录、7 yaml 在模块内。
- **Alternatives**: ① 复制 yaml 进本仓——第二事实源，否决；② mall-ai 加 `go:embed` 包——跨仓写所有权在对方会话（单写会话规则），且把测试便利变成契约模块的负担，否决；③ 提交路径依赖 mall-ai checkout——破坏可复现性，否决。

## R2 未知事件观测注入点

- **Decision**: `bff.ProxyAIStream` 增加最小观测参数（`OnUnknown(eventType, kind string)`，kind∈{unknown-type,bad-payload,interrupt-reserved}），gateway/admin 各自接线：logger warn + `metrics.AIUnknownEvents`（Prometheus 平铺名 `mall_ai_unknown_events_total`，labels `service`,`kind`，对齐仓内 `mall_*_total` 惯例）。
- **Rationale**: `bff` 包保持无全局单例可测（现有测试用 gin test context + fake stream）；metrics 基建已有注册模式（`AIRequests` 等虽未消费但注册齐备，本变更成为首个真实消费点，顺带闭环死指标面）；warn 走各服务既有 logger，不引新框架。
- **Alternatives**: 包级全局计数器——两服务 label 归属混乱且测试污染，否决；在 handler 层包一层事件过滤——复制 switch 语义、破坏单点收敛，否决。

## R3 前端 TS 生成链

- **Decision**: 自写轻量生成脚本 `frontend/packages/api/scripts/gen-cb-events.mjs`（Node ≥22，无新依赖）：读模块内 `cb/events.schema.json`，按 `type` enum + `allOf[].if/then.required` 生成判别联合 `CBEvent`（9 类 + `{type: string}` 兜底支）；产物头写 `contracts/ai` 绑定版本（go.mod 行/pseudo SHA）；`scripts/check-contracts-ai.sh` 重生成字节比对（同 openapi-typescript drift 模式）。
- **Rationale**: schema 语义核心在 `allOf if/then`——`json-schema-to-typescript` 对 if/then 收窄支持弱（生成扁平化可选字段联合，丢掉 per-type required 与 payload 细分），达不到"类型即契约"的目的；自写脚本 ~150 行、语义可控、drift 可检。生成物提交入库（评审可见、CI 可查 drift），两 app 共用 `@mall/api` 导出。
- **模块目录解析（PRE-REVIEW N7）**: schema 输入路径 MUST 经仓库根 `go list -m -f '{{.Dir}}' github.com/lWoHvYe/mall-ai/contracts/ai` 取得（GOMODCACHE 路径含大小写转义，如 `l!wo!hv!ye`，禁止手拼）；脚本经 `execFileSync('go', ...)` 解析，drift 检查运行环境需 Go 可用（quickstart 注明）。
- **Alternatives**: ① `json-schema-to-typescript`——per-type 收窄丢失，否决；② 手写 interface + 版本注释——即 v1 被低估的根因，否决；③ `quicktype`——重依赖且同样弱于 if/then，否决。

## R4 v2 转发帧与 `payload_json` 重封装

- **Decision**: `aiEvent` v2 形态：`{type,turn_id,delta?,error?,draft_json?,action_id?,action_type?,attribution_json?,payload?}`；`payload json.RawMessage` 仅在 `tool_call/tool_result/usage`（及保留 `interrupt`）上由 `payload_json` 解析结果写入；解析失败=该事件走未知降级路径（skip+warn/metrics）。
- **Rationale**: `cb/wire-mapping.md` 是映射单一声明处，本仓只做重封装不做字段再定义（`RawMessage` 原样承载，避免 BFF 复述 schema）；与场景 expected_events 逐字段可比对。
- **Alternatives**: BFF 内建 struct 反序列化再序列化——等于在 gin 复刻 C-B schema（第二权威 + summary 截断等校验越权），否决。

## R5 pre-main guard 形态

- **Decision**: `scripts/check-contracts-ai.sh` 双模式判定矩阵（PRE-REVIEW M2 定死）：

  | go.mod 引用形态 | 默认模式（dev/verify） | `--require-tag`（main-merge 门） |
  |---|---|---|
  | 正式 semver tag（`vX.Y.Z`） | PASS | PASS |
  | **登记**草稿伪版本（SHA=绑定登记值，当前 `e52bc1c`） | PASS（打印绑定披露行） | FAIL + 指引（"合 main 前锁 v1.1.0"） |
  | 其他伪版本 / replace / 缺失 | FAIL + 指引 | FAIL + 指引 |

  登记 SHA 值以脚本内常量（与 BINDING FROZEN 同步，随 T023 锁 tag 移除）；自测 fixture 两形态分别钉"默认 PASS/require-tag FAIL"与"双 FAIL"断言。接入 `make verify`（默认模式，联调分支可绿）与 main-merge 检查清单（`--require-tag`），docs/contracts.md 加一行说明。
- **Rationale**: 与 mall-ai T019 同型（对方是 provider 侧）；本仓已有 `scripts/check-contracts.sh` openapi drift 先例；草稿 SHA 进 main 是唯一红线，判定必须机器化（AGENTS §0.1 机制优先）。
- **Alternatives**: CI-only Go 测试——本地 `make verify` 覆盖不到时留洞，脚本更通用；两者其实同构，取 shell + make 目标。

## R6 UAT/切换窗口（Q1 裁决落地）

- **Decision**: 本会话 E2E 全部 route mock（fulfill v2 SSE 流：正常环/降级夹带/断流三种剧本），同 head×2；`admin-ai-turn-action.spec.ts` 的真 UAT 依赖在文件头注记 + spec Out of Scope 披露，留给 T029 联合阶段。
- **Rationale**: human 2027-01-01 Q1 裁决"本地全绿即交接"；route mock 覆盖前端行为面，真栈覆盖提供方剧本形态，职责分离。
- **Alternatives**: 等 mall-ai Phase 4——并行会话节奏不可控，否决（即 Q1 选项 2）。

## R7 契约绑定可达性（前置事实，非选择）

- mall-ai `0041-ai-stream-v2` 远端 tip `43a1a4b` 含祖先 `e52bc1c`；`go get ...@e52bc1c` 经 `GOPROXY=direct` + ssh insteadOf 成功 → `v1.0.1-0.20270101073409-e52bc1ceb10b`；`go build ./...` 绿。dev-env `GOPROXY=off` 下模块已入缓存，后续全部离线可用。合 main 前须换 `v1.1.0` tag（guard 兜底）。
