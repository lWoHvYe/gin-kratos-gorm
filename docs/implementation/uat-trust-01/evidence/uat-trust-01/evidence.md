# evidence — UAT-TRUST-01

| 项 | 值 |
|---|---|
| change_id | `UAT-TRUST-01` |
| 级别 | 实现变更（部署配置 + 授权规则 + 门禁脚本；无业务代码） |
| 关联 | [ADR-0001](../../../adr/0001-internal-trust.md) §Compensating controls / §What actually enforces it；[ext-review-1123](../../../ext-review-1123.md) §0/H5；`AI-READY-UAT-01` |
| base | `3491701` |
| head | `a8fd9ee`（round 2 实现提交；round 1 为 `59a1d4f`） |
| 阶段 | 代码 |
| 结论 | round 1 **FAIL** 的两个 blocker 已修复并复验；**待 round 2 复审**；不声称 AC-VERIFIED、不是 Release |

## 1. 变更前实测问题（`3491701` 时点）

| # | 事实 | 证据 |
|---|---|---|
| 1 | `helm -n mall-uat list` = **failed**（rev 6，2026-11-22 10:54，AP `deny-ai-writes` conflict） | `helm-list-before.txt`、`helm-status-before.txt` |
| 2 | live `deny-ai-writes` 只有 1 条 path（`CatalogService/CreateProduct`） | `ap-before/deny-ai-writes.yaml` |
| 3 | live `allow-ingress` sources = `[istio-system, mall-uat]`（namespace-wide） | `ap-before/allow-ingress.yaml` |
| 4 | `ai-sa` 实测可调 `PricingService/LockCoupon`、`OrderService/MarkPaid`（返回业务校验错误，非 PermissionDenied） | 探针在修复前的一次性 pod 中执行；**原始输出未归档**（审查已记），修复后由 `gate-after.txt` 覆盖（两项均 PermissionDenied） |
| 5 | UAT `ai.enabled/ragEnabled/ragBuild.enabled=false`，无 `ai-rag-build` CronJob | `workloads-before.txt` |
| 6 | 两个前端都以 `default` SA 运行（`kubectl get pod -o jsonpath` 实测：`storefront-web`、`admin-web` 的 `serviceAccountName` 为空） | `workloads-before.txt`；`frontend-template-before.txt`（`3491701` 的模板无 `serviceAccountName`）；`sa-storefront-before.txt` 只证明 SA 当时不存在 |
| 7 | admin-web Nginx 服务端代理 `/api/v1/`→gateway、`/api/admin/v1/`→admin | `frontend/apps/admin-web/nginx.conf:12-25` |

## 2. 变更范围

| 文件 | 变更 |
|---|---|
| `deploy/k8s/charts/mall/templates/frontend.yaml` | 新增 `admin-web-sa`、`storefront-web-sa`；两个 Deployment 使用各自 SA |
| `deploy/k8s/charts/mall/values.yaml` | `authz.rules` 新增 `storefront`（`/api/v1/*`）、`admin-web`（`/api/v1/*`、`/api/admin/v1/*`）、`aftersales-inventory`（`VerifyRestockAuthorization`）；纠正 denylist 注释措辞 |
| `deploy/k8s/uat/values-mall.yaml` | `ai.enabled/ragEnabled/ragBuild.enabled=true` |
| `scripts/check-ai-mesh.sh` | 用 repo proto 替代 gRPC reflection（收窄后 reflection 不再被 ALLOW，避免为此扩大权限面）；新增 Order 写探针；清理临时 ConfigMap |
| `docs/runbooks/uat-environment.md` | 更新 UAT 的 AI 开关描述 |
| `docs/implementation/uat-trust-01/{plan,tasks}.md`、本 evidence | 本 change 文档 |

## 3. 执行（live UAT）

```bash
# rev 7：所有权接管 + 收窄 + 开 AI
helm -n mall-uat upgrade uat deploy/k8s/charts/mall -f deploy/k8s/uat/values-mall.yaml \
  --server-side=true --force-conflicts --take-ownership --wait --timeout 8m
# rev 8：round 1 blocker 修复（admin-web SA / aftersales-inventory）
helm -n mall-uat upgrade uat deploy/k8s/charts/mall -f deploy/k8s/uat/values-mall.yaml \
  --server-side=true --force-conflicts --take-ownership --wait --timeout 8m
```

两次升级前都用 `kubectl diff` 预演：rev 7 = 8 Deployment + CronJob + 5 AP + 1 SA（`kubectl-diff-preview.txt`）；rev 8 = `admin-web` + 2 AP + 1 SA。rev 7→8 的 `helm get manifest` delta 只有这 4 个对象（`helm-manifest-diff-r7-r8.txt`）。

## 4. 验证矩阵（round 2，rev 8 实测）

| 检查 | 期望 | 实际 | 证据 |
|---|---|---|---|
| release | deployed | deployed rev 8 | `helm-status-after.txt` |
| `allow-ingress` | sources 只有 `istio-system` | `["istio-system"]` | `ap-after/allow-ingress.yaml` |
| `deny-ai-writes` | 82 条 path | 82 | `ap-after/deny-ai-writes.yaml` |
| `allow-storefront` | `storefront-web-sa` → `/api/v1/*` | 已建 | `ap-after/allow-storefront.yaml` |
| `allow-admin-web` | `admin-web-sa` → `/api/v1/*`、`/api/admin/v1/*` | 已建 | `ap-after/allow-admin-web.yaml` |
| `allow-aftersales-inventory` | `inventory-sa` → `VerifyRestockAuthorization` | 已建，path 精确 | `ap-after/allow-aftersales-inventory.yaml` |
| `ai-sa` 读 Catalog | 允许 | `"products"` 返回 | `gate-after.txt` |
| `ai-sa` 写 Catalog | PermissionDenied | PermissionDenied | `gate-after.txt` |
| `ai-sa` 写 Pricing | PermissionDenied | PermissionDenied | `gate-after.txt` |
| `ai-sa` 写 Order | PermissionDenied | PermissionDenied | `gate-after.txt` |
| storefront SSR 页面 | 200 | 200（219359 bytes，含商品名） | `frontend-paths-after.txt` |
| storefront SSR → gateway API | 200 | 200（JSON 647 bytes） | `frontend-paths-after.txt` |
| admin-web → gateway | 200 | 200 | `frontend-paths-after.txt` |
| admin-web → admin | 401（应用层） | 401 | `frontend-paths-after.txt` |
| AI 开关 | `AI_ENABLED/AI_RAG_ENABLED=true` | true/true | `ai-env-after.txt` |
| CronJob | 存在 | `ai-rag-build-scheduled` | `cronjobs-after.txt` |
| RAG build | Job Succeeded，index 建立 | Complete 1/1；42 docs；`ai_kb_v1795924742976298530` | `rag-build-job.txt`、`rag-build-job-status.txt` |
| alias/pointer | `ai_kb_current` + `ai:rag:current` 一致 | 一致 | `redis-alias-after.txt` |
| 集群漂移 | `helm template \| kubectl diff` 空 | 空 | 复审可复跑 |

## 5. 审查记录

- **R2 round 1：FAIL**（`review.md`）。blocker：
  1. admin-web 以 `default` SA 做服务端代理，收窄后 `/api/v1/`、`/api/admin/v1/` 均 403（live 复现）。
  2. `allow-aftersales` 缺 `inventory`，`VerifyRestockAuthorization` 收窄后 403（latent）。
- **修复**：`admin-web-sa` + `allow-admin-web`；`allow-aftersales-inventory`（只放行该方法）；rev 8 部署并复验（上表）。
- 非阻断项处理：纠正 denylist 注释（不是"枚举全部非只读方法"）、补 `scripts/check-ai-mesh.sh` 到 plan 允许路径、AC 表加 Order 探针、更新 `uat-environment.md`、重采正确的 `workloads-after.txt`/`cronjobs-after.txt`/`serviceaccounts-after.txt`。

## 6. 已知限制（owner/expiry）

- `embeddingProvider=hash`（256d）、mock provider：UAT 口径可接受，不是语义检索质量证据。owner `lead`；expiry 2026-12-31。
- 本次只验证 RAG **build** 链路；hit@5 / crash-restart / rollback 属 `AI-RAG-LIVE-01`。owner `lead`；expiry 2026-12-31。
- 授权仍是 path 级且 ALLOW 不按目标服务限定（ADR-0001 残余风险 2）；`aiDenyPaths` 是第二条防线，不枚举全部非只读方法。owner `lead`；expiry 2026-12-31。
- 未做：UAT 多副本 HA、备份/恢复、真实 embedding、浏览器 E2E、checkout/TCC live 冒烟。

## 7. 证据文件

`ap-before/`、`ap-after/`、`helm-*-before/after.txt`、`helm-manifest-diff-r7-r8.txt`、`workloads-before.txt`、`workloads-after.txt`、`serviceaccounts-after.txt`、`cronjobs-after.txt`、`kubectl-diff-preview.txt`、`gate-after.txt`、`frontend-paths-after.txt`、`frontend-template-before.txt`、`ai-env-after.txt`、`rag-build-job*.txt`、`redis-alias-after.txt`、`sa-storefront-before.txt`、`head-before.txt`、`review.md`（审查者）。
