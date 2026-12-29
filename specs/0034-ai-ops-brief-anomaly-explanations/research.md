# Research — AI Ops Brief 的取消与退款异常解释

**Date**: 2026-12-29
**Spec**: [spec.md](./spec.md)

## D1 — 沿用现有确定性 summary / exception_links，不新增字段

**Decision**: `OpsBrief` 继续用现有 `summary` 字符串和 `exception_links` 字符串列表承载新增解释与下钻；不新增 `OpsBriefReply` 字段、BFF 响应字段或 UI 展示组件。

**Rationale**: [spec.md](./spec.md) 的 Q2 已确定沿用现有载体；现有 [AiQualityView.vue](../../frontend/apps/admin-web/src/views/AiQualityView.vue) 已原样渲染 `brief.summary` 和 `brief.exception_links`。这样无需改 proto、OpenAPI、admin BFF 或新的展示组件，兼容性最小。

**Evidence**: [`internal/services/ai/ops_brief.go`](../../internal/services/ai/ops_brief.go) 构造当前 summary 与低库存 links；[`frontend/apps/admin-web/src/views/AiQualityView.vue`](../../frontend/apps/admin-web/src/views/AiQualityView.vue) 直接展示两者。

## D2 — 后台链接必须带 `/admin` 部署前缀

**Decision**: 新增链接生成为 `/admin/orders?status=CANCELLED`、`/admin/aftersales` 以及 `/admin/aftersales?status=REQUESTED|APPROVED|REFUNDED`。admin-web 的订单/售后列表读取初始 `status` 查询参数。

**Rationale**: admin-web 的 Vite 基路径默认是 `/admin/`；[`frontend/apps/admin-web/nginx.conf`](../../frontend/apps/admin-web/nginx.conf) 与 [`deploy/k8s/charts/mall/templates/gateway.yaml`](../../deploy/k8s/charts/mall/templates/gateway.yaml) 都将 admin SPA 挂在 `/admin`，`/orders` 会落到 storefront。`OrdersView` / `AfterSalesView` 当前初始化 `status` 为 `''`，不会读取路由查询参数；不补这一步，链接虽然存在但没有预筛选效果。

**Known pre-existing issue**: 现有低库存链接是 `/inventory?sku_id=<id>`，同样缺少 `/admin` 前缀。按已批准 AC-AIO-13，本次保持既有低库存链接不变；该基线问题作为 residual 记录，不在本 change 顺手修改（如需修复应另立 change 或重新批准范围）。

## D3 — 触发条件与聚合字段映射

**Decision**: 不设阈值、不增加配置：

| 触发 | 数据来源（同一窗口） | summary 增加的内容 |
|---|---|---|
| `OrderStats.CancelledOrders > 0` | 现有 `Order.GetOrderStats` | 订单段增加取消订单数量 |
| `AfterSaleStats.Total > 0` | 现有 `AfterSales.GetAfterSaleStats` | 售后段增加已退款笔数；保留售后总笔数和退款金额 |

**Rationale**: Q1 已确认“窗口内有活动即触发”。现有聚合已提供 `OrderStats.CancelledOrders` 和 `AfterSaleStats.Total/Requested/Approved/Refunded/RefundedCent`，无需新增 RPC 或数据源。

**Compatibility**: 两类都未触发时，summary 保持原格式（不出现新增的删除/已退款片段），低库存 links 保持原有内容；`LatestOpsBrief` 仍只读取已保存的 JSON，不重新计算。

## D4 — 测试缝与测试方式

**Decision**: 后端用现有 AI 包内的 fake clients；新增测试通过嵌入 `fakeOrders` / `fakeAfterSales` 的本地包装覆盖 stats 返回值，不改共享 fake 的默认行为。admin-web 用 Vitest + `@vue/test-utils`，mock 路由查询与 `adminApi`，断言初始 `status` 被传到列表 API。`LatestOpsBrief` 用嵌入 `redis.UniversalClient` 的 fake cache 覆盖有效/缺失/损坏 JSON，不引入 Redis 依赖。

**Rationale**: 这是普通风险的只读格式化与查询参数初始化；现有测试基建（Go testing + Vitest + `@vue/test-utils`）足够。无 schema/migration，真实数据库 seam 不是本次行为变化的必要证明。

## D5 — 被拒绝的方案

- **新增结构化异常字段**：会改变 proto、OpenAPI、BFF 和 UI 契约，Q2 已拒绝。
- **模型生成解释/数字**：违反 ADR-0023 的数字确定性，扩大 AI 故障面；本 change 保持确定性格式化。
- **阈值/配置化异常**：Q1 已确认为有活动即触发；阈值会给运维增加新契约和配置。
- **改 admin BFF**：现有 `/api/admin/v1/orders` 与 `/api/admin/v1/after-sales` 已支持 `status` 过滤，无需新接口。
- **修改 admin 入口或重做 OpsBrief UI**：Q2 只扩展已有 summary/exception_links；`AiQualityView` 已能展示链接。
