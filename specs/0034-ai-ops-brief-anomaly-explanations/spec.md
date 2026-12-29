---
id: SPEC-0034
title: AI Ops Brief 的取消与退款异常解释
status: approved
version: 1.0.0
updated_at: 2026-12-29
owner: lead
approved_by: human
approved_at: 2026-12-29
change_id: AI-OPS-EXPLAIN-01
domain: ai
supersedes: []
superseded_by: null
adr: [0023]
---

# Feature Specification: AI Ops Brief 的取消与退款异常解释

**Feature Branch**: `0034-ai-ops-brief-anomaly-explanations`
**Created**: 2026-12-29
**Status**: Approved 1.0.0（human 2026-12-29）
**Input**: 2026-12-29 从 open-work P2-4 / AI hardening #4 选出：`docs/ai-hardening-review.md` 的 “Phase 9 richer cancellation/refund anomaly explanations”，起点是既有人类决定 AI-READY-UAT-01 与 roadmap Phase 9。现有 [SPEC-0010](../0010-ai-ops-brief/spec.md) / [ADR-0023](../../docs/adr/0023-ai-ops-brief.md) 规定 admin-only、确定性的 OpsBrief：所有数字来自订单/售后/库存聚合，AI 不生成数字，也不进入业务写入链路。本 change 只扩展管理员简报对取消/退款异常的解释与可操作下钻，不重新定义这些基线。

## Change delta

| operation | canonical reference | 变化 | 结果 |
|---|---|---|---|
| MODIFIED | [SPEC-0010](../0010-ai-ops-brief/spec.md) §3.1 | 在既有窗口、聚合与失败语义不变的前提下，为取消订单和退款/售后补充管理员可见解释；沿用 summary/exception_links，不新增响应字段 | merged `AI-OPS-EXPLAIN-01-R1`；SPEC-0010 v1.1.0 §3.1 |
| ADDED | SPEC-0010 §4 | 新增 AC-AIO-09..13（取消/售后解释、各自下钻、基线保持）与 INV-AIO-EX-01/02 的验证归属；状态保持未验证 | merged `AI-OPS-EXPLAIN-01-R1`；SPEC-0010 v1.1.0 §4.1（AC-AIO-09..13 已验证） |
| ADDED | admin-web 订单/售后列表（无独立 admin UI canonical；遵循 SPEC-0022 的 admin 权限边界） | 订单/售后列表打开时读取并应用 `status` 查询参数，支持 OpsBrief 下钻；不改 admin BFF API 或权限 | 无 admin UI canonical；保留在 SPEC-0034 change record；AC-AIO-10/12 已验证 |

## Clarifications

### Session 2026-12-29

- Q: 窗口内哪些取消/退款活动会触发管理员可见的异常解释？ → A: 窗口内有活动即触发：取消订单数 > 0 时给出取消异常解释；售后活动存在时给出售后/退款解释，不设额外阈值。
- Q: 异常解释以什么载体呈现？ → A: 扩展现有 summary 与 exception_links；不新增结构化响应字段。
- Q: 是否需要下钻，若需要是否把后台列表的筛选参数支持纳入本 change？ → A: 需要；链接落在预筛选的订单/售后列表（取消订单按 CANCELLED，售后按对应状态），admin-web 列表读取并应用查询参数纳入本 change。

## User Scenarios & Testing *(mandatory)*

### User Story 1 - 管理员能识别并追查取消/退款异常 (Priority: P1)

管理员查看所选窗口（默认 1 天、最长 30 天）的 AI 运营简报时，不仅看到订单、支付、售后和低库存总量，还能看到取消订单及退款/售后异常的简要解释，并能在需要时进入对应后台列表核查。解释中的数字必须能对应到同一窗口的聚合结果；简报不暴露用户或单笔订单身份，也不产生业务写入。

**Why this priority**: 现有简报只有低库存链接；管理员看到有取消或退款时仍需手工切换多个页面，无法快速判断是否要追查。Phase 9 的剩余硬化项正集中在这里。

**Independent Test**: 用一个含取消订单和已退款售后的窗口生成 OpsBrief，核对解释与同一窗口的聚合值一致；再切到没有取消/退款的窗口，核对没有新增异常解释、原有摘要仍正确。

**Acceptance Scenarios**:

1. **Given** 窗口内至少有一笔取消订单，**When** 管理员请求该窗口的运营简报，**Then** 简报给出该窗口取消订单数量的可读说明，并提供打开按 CANCELLED 预筛选订单列表的链接。
2. **Given** 窗口内至少有一笔售后活动，**When** 管理员请求该窗口的运营简报，**Then** 简报给出该窗口售后总笔数、已退款笔数和退款金额的可读说明，并提供按非零的申请/通过/已退款状态预筛选的售后列表链接（以及通用售后入口）。
3. **Given** 窗口内没有取消订单且没有售后活动，**When** 管理员请求简报，**Then** 不出现取消/售后异常解释或对应链接，原有摘要、低库存链接和读取语义保持不变。

### User Story 2 - 简报保持只读、确定性和既有失败语义 (Priority: P2)

简报生成或读取失败时，管理员得到与现有行为一致的失败结果，不会看到伪造的异常解释，也不会产生新的持久化数据或业务副作用。已保存的“最新简报”保留生成时的解释内容，读取时不重新计算或重新措辞。

**Why this priority**: 这是 admin-only 的只读能力；任何由 AI 侧新增的写入、未来源数字或对既有失败语义的改变，都会超出本次 hardening 的边界。

**Independent Test**: 注入聚合失败、空窗口、旧版已保存简报和重复读取，核对失败、空值、缓存读取和原摘要均保持基线行为。

**Acceptance Scenarios**:

1. **Given** 任一聚合依赖失败，**When** 生成简报，**Then** 返回既有 Unavailable 语义且不写入 latest/done，不返回部分编造的取消/退款解释。
2. **Given** 已保存的 latest 简报来自旧版本且不含新增解释，**When** 管理员读取 latest，**Then** 读取成功或按既有语义返回，不因缺少解释而报错，不编造内容。
3. **Given** 同一简报被重复读取，**When** 窗口未重新生成，**Then** 解释与生成时的聚合结果一致，不重新计算、不改变业务状态。

### Edge Cases

- 窗口内取消订单为零但存在售后；存在售后申请或通过但尚无退款；取消与售后同时发生；售后只有 RETURNING/REFUNDING 等非 REQUESTED/APPROVED/REFUNDED 状态。
- 聚合返回的计数为 0、金额为 0、窗口边界为空或 days 被默认/截断到上限。
- OrderStats、AfterSaleStats 或 ListLowStock 之一失败；latest 不存在、解码失败、或为旧版本结构。
- 多个管理员并发读取、生成；读取不应写入，生成/保存仍由既有 scheduler/latest 机制负责。
- 管理员旧缓存或旧客户端忽略/不识别新增展示内容时，既有摘要和低库存链接仍可用。

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: 管理员针对窗口请求 OpsBrief 时，窗口内取消订单数 > 0 MUST 触发取消异常解释；窗口内售后活动存在（任一状态）MUST 触发售后/退款异常解释；对应活动为 0 时 MUST NOT 出现该类异常解释。不设额外阈值。
- **FR-002**: 取消异常解释 MUST 包含该窗口取消订单数量；售后/退款异常解释 MUST 包含该窗口售后总笔数、已退款笔数和退款金额。所有数字 MUST 来自同一窗口的现有聚合结果，MUST NOT 由模型生成、估计或从单笔记录拼接。
- **FR-003**: 解释 MUST 通过现有管理员可见的 summary 文本与 exception_links 呈现；MUST NOT 新增 OpsBriefReply 字段、BFF 响应结构或结构化解释字段。既有 OpsBrief 的确定性、admin-only 权限与失败语义不变。
- **FR-004**: 窗口内存在取消订单时，exception_links MUST 提供打开 admin 订单列表的链接（部署路径为 `/admin/orders?status=CANCELLED`）。窗口内存在售后活动时，MUST 提供通用 admin 售后入口（`/admin/aftersales`），并对数量大于 0 的 REQUESTED、APPROVED、REFUNDED 状态分别提供 `/admin/aftersales?status=<STATE>` 预筛选链接。admin-web 的订单列表和售后列表 MUST 在打开时读取并应用 `status` 查询参数；该 admin UI 行为属于本 change。既有低库存链接按 AC-AIO-13 保持不变。
- **FR-005**: 当没有异常解释触发时，现有 OpsBrief 摘要、低库存 exception_links、LatestOpsBrief 读取、scheduler/webhook/feedback 语义 MUST 保持不变。新增解释不得改变既有字段含义。
- **FR-006**: 简报 MUST 继续保持只读：不新增业务写入、写 RPC、事件、持久化 key、调度任务或审批权限；不得暴露用户级或单笔订单级标识。新增内容属于管理员只读可视化。
- **FR-007**: 保存后的 latest 简报 MUST 固定生成时的解释内容和数字；读取 latest 时 MUST NOT 根据读取时刻重新计算或改写解释。

### Key Entities

- **OpsBrief 窗口**：管理员请求的统计窗口；默认 1 天、上限 30 天，是本次所有聚合与解释的同一口径。
- **订单聚合**：现有 OpsBrief 使用的订单总量、已支付量、金额与取消量；本 change 只读其现有语义。
- **售后/退款聚合**：现有 OpsBrief 使用的售后总量与退款金额；本 change 只读其现有语义。
- **异常解释**：面向管理员的可读说明，描述取消或退款/售后的异常概况；不包含用户身份，不产生业务写入。
- **管理员下钻列表**：取消订单列表和售后/退款列表；两处列表均需在打开时应用 `status` 查询参数，作为解释的可操作入口。

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 对任一存在取消订单或售后活动的窗口，管理员能在一次 OpsBrief 响应中看到对应解释；取消解释包含取消订单数量，售后/退款解释包含售后总笔数、已退款笔数和退款金额。解释中的每个数字都能与同一窗口的聚合结果一一核对。
- **SC-002**: 取消链接可在一次跳转后打开按 CANCELLED 预筛选的订单列表；售后链接可打开通用售后列表或对应 REQUESTED/APPROVED/REFUNDED 状态的预筛选列表，筛选行为与跳转目标一致。
- **SC-003**: 对任一没有取消且没有售后活动的窗口，原摘要中的订单、支付、售后、退款金额和低库存信息、低库存链接保持原有行为；不新增错误或误导性异常文本。
- **SC-004**: 聚合失败、latest 不存在或解码失败时，管理员得到与现有实现一致的 Unavailable/NotFound/Internal 语义；不出现由解释功能引入的伪造数据、部分结果或业务写入。

## Assumptions

- 本 change 的 v1 不引入模型生成的解释或数字；解释由现有聚合值确定性格式化。模型叙事或新数据源不在本 change 内，若需要须另立 ADR 并扩大范围。
- 现有 OpsBrief 的 days 默认 1、上限 30，聚合失败为 Unavailable，latest/done 只由既有 scheduler 成功生成后写入，这些基线不变。
- 现有 OrderStats/AfterSaleStats 已提供本次所需的取消量、售后量、申请/通过/已退款笔数和退款金额；不新增聚合 RPC。触发不设阈值，因此不需要新的配置项或历史基线。
- 管理员已经可以访问订单、售后、退款后台列表；本 change 不扩大管理权限，也不向非管理员暴露任何信息。
- 本 change 不新增 ADR；沿用 ADR-0023 的确定性、失败隔离和只读边界。admin-web 列表的查询筛选是本次下钻的必要支持，不改 admin BFF 的权限或 API。

## 项目验收与契约约定

| AC | 状态 | 检查类型 | 检查引用 | 审查者/日期 |
|---|---|---|---|---|
| AC-AIO-09 取消异常解释：窗口内取消订单数 > 0 时，管理员 OpsBrief 的 summary 包含该窗口取消订单数量的可读说明；取消为 0 时不出现取消异常解释 | 已验证 | test | `internal/services/ai/ops_brief_test.go::TestOpsBriefAddsCancellationAndAfterSaleExplanations` | reviewer-ai-ops/2026-12-29 |
| AC-AIO-10 取消下钻：窗口内取消订单数 > 0 时，exception_links 包含打开取消订单列表的链接，打开后订单列表按 CANCELLED 预筛选；取消为 0 时不出现取消链接 | 已验证 | test | `internal/services/ai/ops_brief_test.go::TestOpsBriefAddsCancellationAndAfterSaleExplanations`；`frontend/apps/admin-web/src/__tests__/adminListStatusQuery.spec.ts` | reviewer-ai-ops/2026-12-29 |
| AC-AIO-11 售后/退款异常解释：窗口内售后活动存在（任一状态）时，OpsBrief 的 summary 包含该窗口售后总笔数、已退款笔数和退款金额；无售后活动时不出现这类解释 | 已验证 | test | `internal/services/ai/ops_brief_test.go::TestOpsBriefAddsCancellationAndAfterSaleExplanations` | reviewer-ai-ops/2026-12-29 |
| AC-AIO-12 售后下钻：窗口内售后活动存在时，exception_links 包含通用售后入口，以及按非零 REQUESTED/APPROVED/REFUNDED 状态预筛选的售后列表链接；打开链接后售后列表按对应状态筛选；无售后活动时不出现售后链接 | 已验证 | test | `internal/services/ai/ops_brief_test.go::TestOpsBriefAddsCancellationAndAfterSaleExplanations`；`frontend/apps/admin-web/src/__tests__/adminListStatusQuery.spec.ts` | reviewer-ai-ops/2026-12-29 |
| AC-AIO-13 基线保持：除新增解释与链接外，现有订单/支付/售后/退款金额/低库存摘要字段含义、低库存链接、LatestOpsBrief 读取与既有失败语义保持不变；本次不新增业务写入或事件 | 已验证 | test; contract | `internal/services/ai/ops_brief_test.go::TestOpsBriefAddsCancellationAndAfterSaleExplanations`；`internal/services/ai/ops_brief_test.go::TestOpsBriefKeepsAggregateFailuresUnavailable`；`internal/services/ai/ops_brief_test.go::TestLatestOpsBriefReadsStoredExplanation`；`internal/services/ai/ops_brief_test.go::TestLatestOpsBriefPreservesReadErrors`；`internal/services/ai/ops_brief_test.go::TestOpsBriefAggregatesAndClampsDays`；`specs/0034-ai-ops-brief-anomaly-explanations/contracts/ops-brief-exceptions.md` | reviewer-ai-ops/2026-12-29 |

## 状态所有权与不变量

- 订单聚合仍由 Order 拥有，售后聚合仍由 AfterSales 拥有，低库存仍由 Inventory 拥有；AI 只消费同一窗口的既有聚合结果并生成管理员可见的解释，不成为任何业务状态或数据的写入方。
- 简报内容仍由 AI OpsBrief 生成，latest 的写入仍只由既有 scheduler/保存路径负责；描述性解释不产生新的持久化状态。
- **INV-AIO-EX-01**：解释中的数量与退款金额必须等于同一 `from_unix`/`to_unix` 窗口的聚合值；不得使用用户级/单笔订单级数据，不得由模型编造或估计。验证归属：AC-AIO-09/11 + 契约/测试检查。
- **INV-AIO-02**：OpsBrief 与 LatestOpsBrief 保持只读；不新增业务写入、事件、权限或调度行为，既有失败语义不变。验证归属：AC-AIO-13 + 既有测试/契约检查。

## 接口 / 事件 / 错误

- 现有管理员接口：`OpsBrief`、`LatestOpsBrief`，以及 admin BFF 的 `/ai/ops/brief`、`/ai/ops/latest`。本 change 不新增 RPC、不新增响应字段；新增内容只进入现有 summary 和 exception_links。
- 不新增事件、Outbox 或 webhook payload 语义；既有 scheduler/webhook/feedback 不变。
- 错误语义保持：聚合依赖失败 -> Unavailable；latest 不存在 -> NotFound；latest 解码失败 -> Internal。不得把依赖失败转换成成功的空/猜测解释。

## 异常 / 恢复 / 回滚

- 任一聚合失败时，不生成或发布包含部分异常的“成功”简报；沿用先失败、不写 latest/done 的既有语义。
- 旧版已保存简报没有新增解释时，读取与既有摘要继续可用；不把旧 summary/links 解释为“没有异常”，也不编造内容。
- 回滚可移除新增解释文本、链接和 admin 列表查询读取，保留既有摘要/低库存链接；无数据迁移、无状态回滚。latest 中的旧数据不作破坏性清理。

## Known Gaps

基线（SPEC-0010 v1.0.0）中 OpsBrief 的 summary 仅格式化总量，exception_links 仅由低库存 SKU 生成；本 change 交付了窗口内取消/售后数量、已退款笔数/金额解释及 admin 下钻（`AI-OPS-EXPLAIN-01-R1`）。根因分析、单笔订单解释、模型叙事、新的聚合数据源或超出管理员只读视图的写作能力仍不在本 change 范围。admin links 仅按 status 筛选、不携带时间窗口；既有低库存链接的 `/admin` 前缀与同 SKU 多仓重复问题保留为既有 residual；真实浏览器/真实聚合 seam 未在本 change 运行。

## ADR

- [ADR-0023](../../docs/adr/0023-ai-ops-brief.md)：OpsBrief 确定性、只读、失败隔离与 webhook 边界；本 change 沿用。
- 无新增 ADR。若 clarify 选择模型生成解释、新增聚合数据源、改变权限或写入路径，需先立 ADR，不能作为本 change 的默认实现。

## Release record — AI-OPS-EXPLAIN-01-R1

| 项 | 值 |
|---|---|
| release_id | `AI-OPS-EXPLAIN-01-R1` |
| approved_by | human |
| approved_at | 2026-12-29 |
| source | SPEC-0034 / 沿用 ADR-0023；human 2026-12-29 批准 Spec，并在本轮指示完成 Release |
| scope | AI OpsBrief 窗口内取消/售后异常解释、admin 订单/售后下钻 links；admin-web 订单/售后列表读取并应用 `status` 查询参数；不新增 RPC/proto/响应字段/事件/写入/权限 |
| merged canonical | SPEC-0010 v1.1.0 §3.1、§4.1、§9（新增 residual 5/6）、§11；`specs/README.md`；旧 AC-AIO-01..08 未 supersede；admin UI 行为无独立 canonical，保留在本 change record |
| AC | AC-AIO-09..13 已验证（reviewer `reviewer-ai-ops`，2026-12-29）；首轮 code review PASS（0 blocker / 4 non-blocking，均 author_preventable），N1–N4 在 `434001d` 修复，re-review PASS；旧 AC-AIO-01..08 状态不变 |
| test evidence | Go `TestOpsBrief|TestLatestOpsBrief` targeted、AI 包全量、targeted `-race`、`go vet`、`gofmt`；admin-web Vitest 7/7、`vue-tsc`、`vite build`；`git diff --check` / governance check；无真实浏览器 E2E、无真实 MySQL 聚合 seam（见 residual） |
| known_limitation | `human_spot_check=not_run`；admin links 仅按 `status` 筛选、不带时间窗口，列表可能含窗口外记录；既有 `/inventory?...` 低库存 links 的 `/admin` 前缀缺失与同 SKU 多仓重复问题未在本 change 修复；未跑真实浏览器/真实聚合；无新 ADR |
| rollback | 移除 summary 新增片段、admin links 与 admin 列表 query 初始化；保留既有摘要/低库存 links；无表/列/存储迁移，latest 旧数据不作破坏性清理；如需回滚须另立 human 批准 change |
