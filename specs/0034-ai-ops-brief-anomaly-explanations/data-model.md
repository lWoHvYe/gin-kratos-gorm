# Data Model — AI Ops Brief 的取消与退款异常解释

## 结论

**没有新增持久化实体、字段、表或迁移。** 本 change 只是在现有 `OpsBrief` 响应上增加可读文本与已有 `exception_links` 的内容，并让 admin-web 两个列表读取现有路由查询参数。

## 现有输入（只读）

| 来源 | 字段 | 用途 |
|---|---|---|
| OpsBrief 请求 | `days` | 默认 1、上限 30；同一窗口供订单/售后/低库存聚合使用 |
| `OrderStats` | `CancelledOrders` | 取消异常解释与取消链接的触发条件/数量 |
| `AfterSaleStats` | `Total`, `Requested`, `Approved`, `Refunded`, `RefundedCent` | 售后/退款解释与状态预筛链接的触发条件/数量/金额 |
| `StockList` | 低库存 SKU | 保持现有低库存 links；不改变其语义 |

## 现有输出（结构不变）

| 字段 | 变化 |
|---|---|
| `OpsBriefReply.summary` | 现有摘要基础上，仅在对应活动存在时补充取消数量、已退款笔数的可读信息 |
| `OpsBriefReply.exception_links` | 保持低库存链接；按触发条件追加 admin 订单/售后链接 |
| 其他数值字段 | 不变 |

### Summary 行为表

| 窗口条件 | summary | exception_links |
|---|---|---|
| 无取消、无售后 | 与基线完全一致，不出现新增取消/已退款片段 | 仅既有低库存 links |
| 取消 > 0、无售后 | 订单段增加取消数量 | 追加 `/admin/orders?status=CANCELLED` |
| 无取消、售后 > 0 | 售后段增加已退款笔数；保留售后总数和退款金额 | 追加 `/admin/aftersales` 和按非零 `REQUESTED`/`APPROVED`/`REFUNDED` 的预筛选 links |
| 取消 > 0、售后 > 0 | 同时包含两类信息 | 上述两类 links 按固定顺序追加 |

**稳定顺序**：保留现有低库存 links 在前；然后取消链接（若触发）；再 `aftersales` 通用入口，随后 `REQUESTED`、`APPROVED`、`REFUNDED` 中非零状态的预筛选链接。新增 admin links 不重复；既有低库存 links 保持原样，可能因同一 SKU 多仓而重复（AC-AIO-13）。

## Admin 列表查询状态

| 页面 | 路由查询 | 初始状态 |
|---|---|---|
| 订单列表 | `status` | 读取字符串 `status`；缺失或非字符串时为空（全部） |
| 售后列表 | `status` | 同上 |

路由在 admin 部署基路径 `/admin/` 下，因此生成链接包含 `/admin/` 前缀。列表仍使用既有 API `status` 过滤；无新查询参数、无新 BFF 路由。

## 不变量

- 所有解释数字必须来自同一窗口的 OrderStats / AfterSaleStats 聚合，不由模型生成。
- 订单、售后、低库存的数据 owner 和唯一 writer 不变；AI OpsBrief 仍只读。
- 不新增写入、事件、持久化 key、调度、审批或权限。
- 旧版已保存的 latest 摘要保持原始文本；读取不重算，不编造新解释。
