# UAT-TRUST-01 plan（R2；让 `mall-uat` 重新成为可信 UAT）

| 项 | 值 |
|---|---|
| change_id | `UAT-TRUST-01` |
| 级别 | 实现变更（部署配置 + 授权规则 + 门禁脚本；无业务代码） |
| 风险层 | R2（权限矩阵 / UAT 部署状态） |
| base | `3491701`（AI-READY-UAT-01 记录后） |
| 依据 | [ADR-0001](../../adr/0001-internal-trust.md)；[ext-review-1123](../../ext-review-1123.md) §0/H5；[review-tracking](../../review-tracking.md) `AC-27-OPS-CONV-01`（H5 stopgap）；`deploy/k8s/charts/mall/{values.yaml,templates/authorizationpolicy.yaml,templates/frontend.yaml}`；[open-work](../../open-work.md) P1-4 |

## 问题陈述（2026-11-29 实测）

`mall-uat` 被 `AI-READY-UAT-01` 定义为"生产就绪口径"，但它现在不可信：

1. **helm release `uat` = failed**（rev 6，2026-11-22 10:54，`deny-ai-writes.spec.rules` 与 kubectl client-side apply 冲突），此后任何 UAT 部署都会被卡住。
2. **`deny-ai-writes` 是 kubectl 旧版**：只 deny `CatalogService/CreateProduct` 一条；chart 版本是 82 条。实测 `ai-sa` 可调 `PricingService/LockCoupon`、`OrderService/MarkPaid`（返回业务校验错误，不是 `PermissionDenied`）。
3. **`allow-ingress` 仍是旧版**（含 `mall-uat` 命名空间），`ai-sa` 因此继承 namespace-wide ALLOW；chart 已提交的 H5 收窄（`bd96e7a`）从未落地。
4. **H5 收窄有两个回归**：`storefront-web`（Nuxt SSR → `gateway:8080`）与 `admin-web`（Nginx 代理 `/api/v1/`、`/api/admin/v1/`）都以 `default` SA 运行，收窄后没有任何 ALLOW 覆盖它们的服务端调用（review round 1 实测 403）。
5. **`allow-aftersales` 缺 `inventory`**：`inventory` → `AfterSalesService/VerifyRestockAuthorization` 已接线（`cmd/inventory/main.go`），收窄后被 403（latent：仓内暂无设置 `origin_warehouse_id`/`restock_auth_no` 的调用方）。
6. **AI/RAG 在 UAT 是关的**：`ai.enabled=false`、`ragEnabled=false`、`ragBuild.enabled=false`，无 `ai-rag-build` CronJob；`ai` pod `AI_ENABLED=false`。

## 目标

1. 修好 rev 6：helm 重新拥有 `deny-ai-writes`，release = deployed。
2. 落地 H5 收窄后的完整矩阵：`allow-ingress` 只允许 `istio-system`；`deny-ai-writes` = 82 条；`ai-sa` 写面全部 `PermissionDenied`。
3. 补上收窄的回归：`storefront-web-sa` + `allow-storefront`；`admin-web-sa` + `allow-admin-web`；`allow-aftersales-inventory`（只放行 `VerifyRestockAuthorization`）。
4. UAT 真开 AI/RAG（`mock` + `hash`，UAT 口径）：`ai` pod `AI_ENABLED=true`、`ai-rag-build-scheduled` CronJob 建立并成功。
5. 复跑 `scripts/check-ai-mesh.sh` 四项全绿。

## 非目标

- 不改 Go 代码、migrations、SPEC/ADR 正文、AC 状态。
- 不动 `mall`/`mall-data`（dev）与 `mall-uat-data`。
- 不做 Release、不声称 AC-VERIFIED；不把 AI 评估指标升级为硬门槛（`AI-READY-UAT-01`）。

## 模型表

| 状态/事实 | 所有者 | 迁移/后置 | 触发 | 权威 | 检查 |
|---|---|---|---|---|---|
| helm release `uat` | helm | failed → deployed；AP 由 helm 接管 | `helm upgrade --take-ownership --force-conflicts` | 本 plan | `helm status uat` |
| `deny-ai-writes` | chart | 1 条 → 82 条 | 同上 | #38/H5；ADR-0001 §Compensating controls | `kubectl diff` 空；`ai-sa` 写面 PermissionDenied |
| `allow-ingress` | chart | sources `[istio-system, mall-uat]` → `[istio-system]` | 同上 | ADR-0001 §Compensating controls（"不要 namespace-wide allow"） | 渲染/live 一致 |
| SA `storefront-web-sa` + `allow-storefront` | chart | 新建；`/api/v1/*` | 同上 | ADR-0001 §What actually enforces it | SSR 200 |
| SA `admin-web-sa` + `allow-admin-web` | chart | 新建；`/api/v1/*`、`/api/admin/v1/*` | 同上 | 同上 | pod 代理 200 / 401（应用层） |
| `allow-aftersales-inventory` | chart | 新建；`inventory-sa` → `VerifyRestockAuthorization` | 同上 | ADR-0001 §Compensating controls | 规则存在且 path 精确 |
| `ai.enabled/ragEnabled/ragBuild.enabled`（UAT） | UAT 覆盖值 | false → true | 同上 | `AI-READY-UAT-01` | pod env / CronJob |
| `ai-rag-build-scheduled` | chart | 新建 CronJob | 同上 | [ai-roadmap](../../ai-roadmap.md) Phase 6 | `kubectl get cronjob` + Job 成功 |

## AC→检查

AI 无 active Spec，以 ADR-0001 与 H5 闸门为准：

| 检查 | 期望 |
|---|---|
| `ai-sa` 权限 | Catalog 读允许；Catalog / Pricing / **Order** 写均 `PermissionDenied`（`check-ai-mesh.sh` 4/4） |
| 无 namespace-wide ALLOW | `allow-ingress` 的 source namespaces 只有 `istio-system` |
| storefront SSR | `GET /api/v1/products` = 200 |
| admin-web 服务端代理 | `/api/v1/products` = 200；`/api/admin/v1/products` = 401（应用层，不是 403） |
| inventory → aftersales | `allow-aftersales-inventory` 只含 `VerifyRestockAuthorization` |
| AI 启用 | `ai` pod `AI_ENABLED=true`、`AI_RAG_ENABLED=true` |
| RAG build | CronJob 存在；Job `Succeeded`；`ai_kb_current` 可读 |
| release | `helm status uat` = deployed；`kubectl diff` 空 |

## baseline_impact

- 仅 `mall-uat`；`mall`/`mall-data`/`mall-uat-data` 不动。
- 两批重启：rev 7 = `admin`、`aftersales`、`ai`、`fulfillment`、`gateway`、`inventory`、`order`、`storefront-web`；rev 8 = `admin-web`（SA）。共 9 个 Deployment；UAT 短暂不可用可接受。
- 无数据迁移；无 schema 变更。

## 审查轮次

- R2 1/2：**FAIL**（blocker：admin-web 代理 403；`allow-aftersales` 缺 inventory）→ 本 plan 修订（rev 8）。
- R2 2/2：待审。

## stop_conditions

- `helm upgrade` 失败或 10 分钟内未 ready → 停；`helm rollback uat <prev>` 后记录。
- 任一前端服务端路径 ≠ 期望（SSR/代理 403）→ 停，回滚，补规则。
- `check-ai-mesh.sh` 任一项失败 → 停；**不得**在未通过时声称 AI UAT-ready。
- 任何 browse/checkout 5xx → 立即回滚。

## 允许/禁止路径

- 允许：`deploy/k8s/charts/mall/{values.yaml,templates/frontend.yaml,templates/authorizationpolicy.yaml}`、`deploy/k8s/uat/values-mall.yaml`、`scripts/check-ai-mesh.sh`、`docs/**`。
- 禁止：Go 代码、`migrations/**`、`specs/**/spec.md` 正文、ADR 正文、`mall`/`mall-data`、Release 动作。

## 已知限制（owner/expiry）

- `embeddingProvider=hash`（256d）、mock provider：按 `AI-READY-UAT-01` 的 UAT 口径可接受，不是语义检索质量证据。owner `lead`；expiry 2026-12-31。
- UAT 单节点 k3s；HA/backup 不在本 change。owner `lead`；expiry 2026-12-31。
- 授权仍是 path 级（ADR-0001 残余风险 2），且 ALLOW 不按目标服务限定；本 change 不解决。owner `lead`；expiry 2026-12-31。
- `aiDenyPaths` 是第二条防线，不枚举 proto 全部非只读方法；新增写方法默认被拒是因为没有 ALLOW 匹配，不是因为 denylist 完整。owner `lead`；expiry 2026-12-31。
