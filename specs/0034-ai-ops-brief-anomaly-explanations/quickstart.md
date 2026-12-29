# Quickstart — 验证 OpsBrief 取消/退款解释

## 前置

- Go 1.27.5；仓库根目录可运行测试。
- 前端依赖已安装；`pnpm` 可用（仓库使用 pnpm 12.16.x）。
- 真实浏览器验证需要一个运行中的 admin + AI/BFF 环境；登录账号见 [docs/access.md](../../docs/access.md)。

## 自动化验证

```bash
# 后端：AI OpsBrief 行为与失败语义
go test ./internal/services/ai -run 'TestOpsBrief|TestLatestOpsBrief' -count=1 -v

# 前端：admin 订单/售后列表读取 status 查询参数
cd frontend
pnpm --filter @mall/admin-web test
pnpm --filter @mall/admin-web build
```

期望：Go 测试覆盖无活动、仅取消、仅售后、售后含退款、售后无退款、聚合失败与 latest 读取；前端测试断言 `/orders?status=CANCELLED` 与 `/aftersales?status=REFUNDED` 对应的初始列表请求带 `status`；build/typecheck 通过。

## 真实浏览器验证（可选，但应记录是否运行）

1. 打开 `http://mall.local/admin/ai/quality`，以管理员登录。
2. 选择一个窗口，其中至少有一条取消订单和一条已退款售后记录；点击「运营简报」。
3. 核对摘要包含：
   - 取消订单数量（取消触发时）；
   - 售后总笔数、已退款笔数和退款金额（售后活动存在时）。
4. 核对 `exception_links` 出现：
   - `/admin/orders?status=CANCELLED`；
   - `/admin/aftersales`；
   - 对应非零状态的 `/admin/aftersales?status=REQUESTED|APPROVED|REFUNDED`。
5. 点击取消链接，确认打开 `/admin/orders?status=CANCELLED` 且订单列表按 `CANCELLED` 过滤；点击售后状态链接，确认售后列表按对应状态过滤。
6. 切换到没有取消、没有售后的窗口，确认原有摘要、低库存链接和空状态保持不变。

## 已知边界

- 现有低库存链接 `/inventory?sku_id=<id>` 缺少 admin 部署前缀，这是本次之前的既有问题；按 SPEC-0034 AC-AIO-13 本次不修改，验证新链接时不要把它当作本次回归。
- 本 change 不启动真实 AI 模型，也不新增聚合 RPC；真实模型与数据库聚合的数值不在本 quickstart 的自动化覆盖范围内。
