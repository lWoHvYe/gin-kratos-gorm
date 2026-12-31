# AI Runtime v2 —— 独立仓 2A 试点顶层方案

> **状态**：Proposed（2027-01-01）。本文件即权威稿 L1.3 所说“人类批准一次的跨仓顶层方案/骨架方向”，不逐条进入 SDD、不定义 AC；批准后生效范围为“载体与协作路径”，AI v2 各行为变更仍按提案 §8/§12 走各自 SPEC/ADR。
> **决策输入**：human 2027-01-01 指示——AI 模块重做（[ai-runtime-v2-design.md](ai-runtime-v2-design.md) rev 0.4）按 B 方案执行：新 AI 服务落独立仓，作为本组织第一例路径 2A（同团队跨仓联调）真实验证；并确认三仓形态：**增设中心治理仓，契约权威、执行闭环与治理载体分离，才构成完整 2A**。
> **权威依据**：[polyrepo-governance-design-overview.md](../polyrepo-governance-design-overview.md) L1.3/L1.5/L2.2；本方案不改其条款，只是首个应用。
> **双目标**：(a) 完成 AI Runtime v2；(b) 产出 2A 机制的真实任务端到端证据，供未来新项目群继承。两目标缺一不可，验收时分别报告。

## 1. 范围与证据声明（先说清能验证什么、不能验证什么）

- **同团队**：两仓均由 human + 同一组 Agent 控制，走 2A 而非 2B；不引入 SLA、InnerSource 谈判等 2B 机制。
- **非生产**：本仓定位为流程验证载体，不部署生产。依赖“线上在跑版本事实源”（D1 未关闭）的环节——生产放量组合核验、Draft Snapshot 生产门禁、金丝雀切流——记 **N/A 或以 dev/UAT 模拟**，试点结论按权威稿证据分级如实标注，不得声称为端到端生产验证。
- 本方案批准 ≠ 组织 L0 升格，≠ 修改本仓 Constitution/AGENTS。

## 2. 拆仓边界与权限（三仓）

| 仓 | 内容 | 权限归属 |
|---|---|---|
| `mall-ai`（新仓，名待 human 定） | ai 服务（`cmd/ai`、`internal/services/ai`、eval 基建）、ai 域 canonical、`contracts/ai/` 契约域 | Contract DRI=human；契约草稿 Orchestrator（唯一写入者）=lead agent；Service Code Owner / Release Owner=human |
| gin-kratos-gorm（本仓） | gateway/admin BFF、业务服务、frontend、api 契约发布方 | 维持现行 Constitution v9 / AGENTS v7.2 |
| `mall-governance`（中心治理仓，新） | 治理权威稿、跨域所有权矩阵（指针）、跨仓 ADR、本试点方案与出口总结；后续 L0 规则包落点 | 人类=治理 Owner（D8 升格前的实操形态）；变更走 PR + 人类批准，Agent 不得自批 |

- **Single-Writer 按契约所有权域成立**（权威稿 L1.3）：ai 域草稿由 Orchestrator 单写；本仓既有业务契约权威不变；不设全局写入者。
- Orchestrator 单写授权只含草稿维护权，不含契约语义批准、契约仓合入审批或放量权。
- **中心仓内容红线**（权威稿 L1.8）：`mall-governance` 只放规则与指针——所有权矩阵指向各域 owner 仓，不存契约本体副本、不建执行台账、不成为额外审批中枢；契约权威仍在 owner 域仓（C-A/C-B→mall-ai，C-C→本仓）。某域权威不属于任一服务仓时，按 D7 另立契约仓，不由中心仓代收。
- 本地工作区为三仓**并列**目录（非 git 容器）：`ai-2a/{gin-kratos-gorm, mall-ai, mall-governance}`；A、B 不得嵌套进任何仓的工作树，避免污染落点校验（L2.2）。
- **工作区路由**（按写入落点选根目录，环境即控制）：
  - 单仓任务（服务代码/测试/本仓 specs、governance 矩阵与 ADR 更新）只开对应仓工作区，由沙箱把写边界收窄到本仓——L2.2 最小授权由机制而非纪律保证；
  - 仅 Orchestrator 角色开 `ai-2a` 多根工作区：契约草稿与正式 PR、Draft Snapshot 绑定/重绑、跨仓联调验证、试点记录归集；
  - 派发的子 Agent 以对应仓（或其 worktree 目录）为会话根；
  - 反模式：单仓任务习惯性挂多根（扩大误写面与上下文噪音）；跨仓契约任务拆成两个单仓会话接力（丢失同时可见性，逼出草稿搬家）。
  - 本路由本身是验证点：记录真实任务中“沙箱收窄 vs 提示词纪律”各自的失效案例。

## 3. 契约域盘点（拆仓切什么）

| ID | 契约 | 现状 | 拆仓后权威 | 方向 |
|---|---|---|---|---|
| C-A | `AIService` gRPC（`Chat` server-stream 等 ~14 RPC，现嵌于统一 `mall.proto:1532`） | 两仓共用单 module 的 `api/gen` | **mall-ai** `contracts/ai/api/` | ai 提供，本仓 gateway/admin 消费 |
| C-B | SSE 事件契约 v2 / 中性契约词汇表（提案 D1/D2） | 尚不存在，阶段 2 定义 | **mall-ai** `contracts/ai/` | ai 提供，BFF+前端消费；首个真正的跨仓增量契约 |
| C-C | ai 作为消费者的业务 gRPC（catalog/order/cart/aftersales） | 同 module 直接引用 | **本仓**（不变） | 本仓发布 `api` 独立 module 正式版本，mall-ai 锁定消费 |

`contracts/ai/` 只承接机器接口与 scenarios，行为权威仍是 canonical spec（提案 §7 映射不变）。

## 4. 执行顺序

**P-0（中心治理仓建立，可与 P-1 并行）**：建 `mall-governance`（纯文档仓 + 分支保护/必需审查，先不建 CI 工具链）；迁入权威稿 [polyrepo-governance-design-overview.md](../polyrepo-governance-design-overview.md) 与本方案（`pilots/ai-2a/`），本仓与 mall-ai 各留指针不存副本；所有权矩阵、跨仓 ADR（含 2A 试点 ADR、SPEC-0039 收尾记录索引）落此仓。组织级 L0 的正式批准仍挂 D8，本仓即其预备载体。

**P-1（本仓，路径 0，可与 0038 并行）**：`api/` 从主 module 拆出为独立 Go module 并按 tag 发布首个正式契约版本；本仓自身改引该 module。行为等价，纯结构变更。目的：让“不可变正式契约版本”（L1.5 门禁的前提）成为可锁定的制品，而不是概念。

**P0（2A 正式启动——行为等价搬迁，第一圈闭环）**：
1. mall-ai 建仓；`AIService` proto 从 mall.v1 切出，草稿写在 mall-ai 的 `contracts/ai` feature 分支（语义与现契约等价，绑定 SHA 登记）。
2. 本仓 gateway 按草稿 SHA 联调（只用于开发验证，不进生产 main——L1.4/快照规则同规适用）。
3. 联调稳定 → 正式契约 PR 合入 mall-ai `main`，**随合入发布 contracts/ai v1.0.0**（契约包是 schema，不等服务 Release）。
4. 本仓切 v1.0.0、锁定依赖、重跑契约测试后独立合 main；mall-ai 迁移 ai 代码与测试，行为等价。
5. 各仓独立审查、独立合入，不做绑定的大合并；直接切换的在途状态处置沿用提案 §6 切换语义表（会话悬崖等披露照旧）。

**P0 附带的首个 D4 实战**：切出 AIService 消息会使本仓 proto 基线（`mall.proto.baseline.json`）条目移除——基线更新 PR 必须由基线 Owner（human）独立评审留痕，不得夹带在功能提交里。这是“业务变更 PR 不得自改基线自证兼容”规则的第一次真实执行。

**P1+（AI v2 阶段 1–6 照提案顺序，主战场移到 mall-ai）**：SPEC-0040 起于 mall-ai specs/；每阶段中凡触及 C-A/C-B 契约面的，重复“草稿 → 正式 PR → 版本发布 → 本仓锁版本重测 → 各自合入”节奏。阶段 2（SSE v2 事件契约）是首个**增量契约谈判**演练，验证 SUPERSEDED-COMPATIBLE / INVALIDATED 分级与重绑通知；阶段 3/4 的键与 checkpoint 设计在 mall-ai 域内，不跨仓。

**0038 优先收口**：SPEC-0038（draft_cart 5s 预算）在本仓走完后其 AC 再迁 mall-ai canonical——先让新 AC 模型（宪法 v9/ADR-0055）在旧仓完成端到端验证，避免两个变量同时动。

## 5. canonical 与记录迁移

- 迁 mall-ai：SPEC-0006..0011、0032、（收口后的）0038，及新建的 0040+、`ai-runtime` canonical。
- 留本仓：SPEC-0021/0022（BFF 面）、0035（gateway 上下文契约）、0037；ADR 全部留本仓作历史，mall-ai 的 ADR 索引重新起册并回链。
- 本仓 `specs/README.md` canonical inventory 对已迁条目加“权威已迁至 mall-ai”指针行，不保留第二份正文。
- mall-ai 的 L2 起步模板 = 本仓 Constitution v9 / AGENTS v7.2 / spec-guide 按权威稿附录 D 移植，不做逐字复制，按其自身技术栈裁剪。

## 6. 2A 验证点 ↔ 真实事件映射（试点出口清单）

| 权威稿机制 | 本方案中的验证事件 | 证据 |
|---|---|---|
| 契约草稿 Single-Writer | P0 步骤 1 | mall-ai feature 分支提交记录 |
| 子 Agent 独立 worktree、发现契约缺口停下上报 | P0/P1 各阶段实现期 | 任务记录与上报留痕 |
| Draft Snapshot SHA 登记、重绑 | P0 步骤 2、阶段 2 | 本仓联调 PR 绑定记录 |
| 草稿分支直接长成正式契约 PR（无搬家） | P0 步骤 3 | PR 历史 |
| 契约包随合入发布正式版本 | P0 步骤 3、每次增量 | module tag |
| 消费方锁正式版重测后独立合 main | P0 步骤 4、阶段 2 | 本仓 PR + CDC 结果 |
| SUPERSEDED-COMPATIBLE / INVALIDATED 分级 | 阶段 2 事件契约演进 | mall-ai PR 评论/状态检查 |
| 3 轮收敛、设计缺陷首轮回上游 | 全程（发生即记录，未发生记 N/A 并说明） | 试点总结 |
| D4 基线独立评审 | P0 附带项 | 基线更新 PR |
| 治理载体与契约权威分离（L1.8 红线） | P-0 起持续 | mall-governance 结构：无契约副本、矩阵仅指针 |
| 工作区路由：沙箱收窄 vs 提示词纪律 | P-0/P0 各任务 | 任务记录：误写拦截案例、多根/单根选择与返工情况 |
| 规则可锁定版本与分发（L1.8） | P1+ 两仓引用中心仓锁定版本 | 引用 tag/commit + 更新记录 |
| 各仓独立上线 | P0 步骤 5 后各阶段 Release | Release record |

试点结束产出一页总结（问题、假设、实际证据级别、未覆盖项），写回本文件末尾或 mall-ai 的 ADR-0001，不另建台账。

## 7. 需要人类确认的事项

1. **D-7a**：批准本顶层方案（拆仓、契约域切分、P-1/P0/阶段顺序、N/A 范围）。
2. **D-7b**：mall-ai 与 mall-governance 的仓名、托管位置；P-0 执行后权威稿迁入中心仓，本仓 `docs/` 只留指针（替换现“载体暂不迁移”条款）。
3. **D-7c**：提案 §12 决定 1–6 与新增“决定 7（载体变更）”一并分批批准，不捆绑。
4. **D-7d**：0038 收口节奏（建议：先收口再启动 P0）。

## 8. 已知风险

- **统一 mall.v1 切分**：AIService 消息与业务消息存在共享类型（如 `CartDraftReply` 复用 cart 语义）——切分需逐类型定归属，P0 第 1 步先做类型清单，属契约设计缺陷则回上游，不留实现补丁。
- **前端 TS 生成链**：`frontend` 的 API 类型现从本仓 OpenAPI 生成；C-B 落地时前端消费源要随契约版本切换，列入阶段 2 tasks。
- **双仓 CI 时差**：行为等价搬迁期两仓版本配对窗口变长，是本方案主动引入的验证成本，按提案“直接切换”指示不设长期并行。
- **中心仓双源漂移**：迁入后若本仓/各仓残留权威稿副本或第二份所有权表，即违背“唯一权威”。P-0 迁移必须同 PR 删除源副本并留指针；mall-governance 的机械 guard（禁契约副本目录、链接检查）在其首个内容 change 中补建。

## 9. 迁移盘点与交接记录（2027-01-01 实测，供新工作区直接使用）

> 事实来源：对当前 main（`ac582ca`）的只读盘点；数量为当日实测。P0 执行时以此起步、以实际 diff 为准。

### 9.1 迁往 mall-ai（行为等价搬迁面）

- **服务代码**：`internal/services/ai/`（约 56 个 .go，含测试；生产文件 import eino 的有 9 个）+ `cmd/ai`、`cmd/ai-eval`、`cmd/ai-pref-eval`、`cmd/ai-rag-eval`；连同 AI 域合计 **~11.6k 行 Go**。
- **评测资产**：`deploy/eval/{ai-cases,context-cases,pref-cases,rag-cases}.yaml`；Make 目标 `ai-eval`（:265）、`ai-pref-eval`（:259）、`ai-rag-eval`（:262）；`scripts/check-ai-mesh.sh`。
- **契约 C-A**：`api/proto/mall/v1/mall.proto:1529-1532+`（`AIService`，`Chat` server-stream 及同段 AI 消息）。⚠ P0 步骤 1 的类型归属清单须从该段逐消息核引用关系（共享类型风险见 §8，如 `CartDraft*` 复用 cart 语义）。
- **Redis 键面（27 个命名空间，迁“键所有权清单”不迁数据——悬崖披露照旧）**：`ai:sess:*`、`ai:turn:{user}:active/done:*`、`ai:action:*`、`ai:cart:draft/done/recent:*`、`ai:hitl:cp/meta/owner:*`、`ai:prefs:*`+`ai:prefs:applied:*`、`ai:feedback:*`、`ai:ops:brief/lock/latest/feedback*`、`ai:rag:current/q:/sem:/versions`、`ai:rl:*`、`ai:usage:*`。
- **配置面**：`AI_*`/`EMBEDDING_*`/`RAG_*`/`OPS_BRIEF_WEBHOOK_*` env 表（现居提案与 [ai-design.md](../ai-design.md) §Configuration）。
- **canonical specs**：SPEC-0006..0011、0032、（收口后）0038 迁入；本仓 `specs/README.md` 加“权威已迁至 mall-ai”指针（§5 既定）。

### 9.2 留本仓（mall-ai 成为消费方/被消费方）

- **BFF 消费面**：`internal/services/gateway/ai_handlers.go`（SSE/120s 预算/context 转发）、`internal/services/admin/{ai_handlers,ai_hitl,ai_ops,ai_quality,ai_rag}.go`；SPEC-0021/0022/0035/0037 留本仓。
- **前端**：`frontend/apps/admin-web/src/views/ai/AiChatView.vue`、`views/AiQualityView.vue`、`views/promotions/CampaignDraftView.vue`、storefront AI widget（SSE 解析 `utils/sse.ts`）；e2e `admin-ai-turn-action.spec.ts`、`storefront-ai-context.spec.ts`、`adminAiStream.spec.ts`。C-B 落地时前端 TS 生成链切换（§8 既定）。
- **部署与观测**：compose `ai` + `ai-rag-build` 服务；chart templates `ai-rag-build.yaml`/`deployments.yaml`/`networkpolicies.yaml`/`authorizationpolicy.yaml`/`pdb.yaml`；`deploy/compose/observability/alerts.yml` 的 `mall_ai_*` 规则；`docs/openapi/{gateway,admin}.yaml` AI 路由。
- **业务 RPC（C-C 权威不变）**：catalog/order/cart/aftersales/promotion(`EvaluateDraft`)/inventory 聚合读口；NATS `shop.catalog.product.changed.v1` 由 mall-ai 侧 consumer 订阅（订阅方迁、事件权威不迁）。

### 9.3 过程记录指针（新工作区开干前必读的既有状态）

- **SPEC-0039**：已停止并经 merge `a604219` 保留记录（ADR-0056 已入册）；**supersede 处置未做**——按提案 §7a 六步执行，随 §12-2 的人类决定走；注意 specs/README 主表本就缺 SPEC-0039 行（§7a-5 已列补录）。
- **两轮独立评审原始报告**：`.tmp/review/AI-RUNTIME-V2-DESIGN/DESIGN-REVIEW-{ARCH,GOV}.md`（含 ROUND2 节）。按治理规则不提交、不入库；新工作区与本机并列目录同文件系统，需要细节直接读该路径；结论浓缩已入提案 §13。
- **待人类批准清单**：提案 §12-1..6 + 本文件 §7 D-7a..d。批准前两个新仓都不建。

### 9.4 新工作区建议动作序（收到批准后）

1. P-0：建 `mall-governance`（按 §2 红线：规则+指针；先不建 CI），权威稿与本文件迁入 `pilots/ai-2a/`，本仓留指针。
2. P-1：本仓 `api/` 拆独立 Go module + 首 tag（行为等价，路径 0）。
3. P0：mall-ai 建仓 → C-A 草稿（`contracts/ai` feature 分支，含 §9.1 类型归属清单）→ 本仓按草稿 SHA 联调 → 正式 PR 合入随发 v1.0.0 → 本仓锁版本重测 → 代码/测试搬迁（行为等价，D4 基线独立评审实战）。
4. SPEC-0040（P1+ 阶段 1）起于 mall-ai specs/：输入=提案 rev 0.5 + 本文件；**clarify 必须覆盖**提案 D4 五问、§7 风险、本文件 §8；高风险阶段 2/3/4 按提案 §6 门执行。
5. P0 搬迁完成后在本文件末尾（或 mall-ai ADR-0001）记第一圈闭环的 2A 证据行（对照 §6 出口清单，未发生项记 N/A）。
