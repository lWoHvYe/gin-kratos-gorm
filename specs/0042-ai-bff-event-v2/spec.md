---
id: SPEC-0042
title: AI BFF/前端事件协议 v2 消费切片（阶段 2 consumer）
status: draft
version: 0.1.0
updated_at: 2027-01-01
owner: lead
approved_by: null
approved_at: null
change_id: AI-STREAM-V2-01-consumer
domain: gateway-admin
supersedes: []
superseded_by: null
adr: []
---

# SPEC-0042（骨架）：AI BFF/前端事件 v2 消费切片

**来源**：mall-ai `specs/0041-ai-stream-v2/`（SPEC-0041 approved 1.0.0，T011 已冻结契约 **e52bc1c**，BINDING 见 mall-ai `contracts/ai/cb/BINDING.md`）。本 packet 是同一阶段变更在 gin 侧的消费切片；**事件语义与载荷结构权威在 mall-ai C-B（`cb/events.schema.json` + `cb/wire-mapping.md`），本仓只写 BFF/前端行为条款，不复制契约本体**。

## Change delta（draft；条款级替代清单随本仓 clarify/plan 定稿，Release 合并回 0021/0022 canonical）

| operation | canonical reference | 变化 | 结果 |
|---|---|---|---|
| MODIFIED | [SPEC-0021](../0021-gateway/spec.md) §4/§6 | BFF SSE 转发事件集 → v2（9 类 + `payload_json`→SSE `payload` 映射，权威在 mall-ai `contracts/ai/cb/` @frozen e52bc1c）；未知事件类型正式 AC：skip + warn/metrics + 不断流；mid-stream error 合成复用 last known turn_id（回归保持） | pending |
| MODIFIED | [SPEC-0022](../0022-admin/spec.md) | admin Chat UI 路由/事件显示对 tool_call/tool_result/usage 的断言更新（AC ID 保留，属断言措辞/测试更新，非语义替代——对齐 mall-ai SPEC-0041 TA-07/12 分类） | pending |
| ADDED | storefront/admin-web 消费行为 | 事件解析重做 + 降级 UI 容忍 + TS 生成链切版本（提案 §11 风险 2；验收 typecheck/vitest/E2E 同 head×2） | pending |
| UNCHANGED | C-C api、业务服务、AI 域 canonical | 不触碰；引用 mall-ai 权威 | pending |

> 映射位注：SPEC-0021/0022 现无 §4.1 history 节；定稿时决定新增映射节或条款行注记（本包 0042 为登记位）。

## 范围（对应 mall-ai tasks T023–T028，具体化归本仓会话）

1. **SPEC-0021/0022 delta**（从各自 canonical 起步，`## Change delta`）：SSE 转发 v2 事件集（9 类，`payload_json`→SSE `payload` 映射）；**未知事件类型降级 = skip + warn/metrics + 不断流**（正式 AC 化）；mid-stream error 合成复用 last known turn_id（AI-TA-01 回归）；切换窗口披露（排空 + 新旧互读不假设）。
2. **consumer CDC**：跑 mall-ai 冻结场景源（7 个 yaml，含 unknown-type-degradation/turn-identity），gateway/admin/bff 断言；red seam 先行。
3. **storefront/admin-web**：事件解析重做（v1 `tool`→`tool_call`/`tool_result`、usage 展示、降级 UI 容忍）；typecheck/vitest/build；E2E 同 head 两次（提案 §11 风险 2）。
4. **前端 TS 生成链**（Q6 裁入）：C-B 落地时消费源切到契约版本，列入 tasks。
5. **pre-main guard**：合 main 前 go.mod `contracts/ai` 必须正式 tag；联调分支允许绑定 e52bc1c（pseudo-version），在 mall-ai BINDING.md consumer 行更新状态。
6. 正式版锁定（`contracts/ai v1.1.0` tag 后）重测全链，随后独立 human 合门。

## 边界

不改 C-C/api 契约；不改业务服务；不改 AI 域 canonical（引用即可）。SPEC-0021/0022 现无 §4.1 history 节——本 packet 定稿时决定映射位（新增节或条款行注记），Release 时回写。

**会话起点（live §4 起点声明）**：分支 `0042-ai-bff-event-v2`，起点 `5b63abf5`；开工先 `git fetch` 核对远端 ≥ 该点，随后**驻留本分支至合门**（main checkout 看不到本 packet 属正常）。绑定契约冻结点：mall-ai `0041-ai-stream-v2` 上的 `e52bc1c`（`contracts/ai/cb/BINDING.md` FROZEN 行）。
**下一步**：本仓工作区会话按 gin AGENTS 原生路径细化（clarify 若需→ plan → tasks → analyze → implement → converge），批准后进入 mall-ai tasks 的 T023+ 实现；合 main 前 `contracts/ai` 必须锁正式 tag（v1.1.0，T031 后）。
