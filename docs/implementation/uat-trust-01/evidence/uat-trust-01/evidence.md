# evidence — UAT-TRUST-01

| 项 | 值 |
|---|---|
| change_id | `UAT-TRUST-01` |
| 级别 | 实现变更（部署配置 + 授权规则 + 门禁脚本；无业务代码） |
| 关联 | [ADR-0001](../../../adr/0001-internal-trust.md) §Compensating controls / §What actually enforces it；[ext-review-1123](../../../ext-review-1123.md) §0/H5；`AI-READY-UAT-01` |
| base | `3491701` |
| head | `59a1d4f`（实现提交；`git rev-parse HEAD`） |
| 阶段 | 代码 |
| 结论 | 实现完成，**待独立 R2 审查**；不声称 AC-VERIFIED、不是 Release |

## 1. 变更前实测问题（`3491701` 时点）

| # | 事实 | 证据 |
|---|---|---|
| 1 | `helm -n mall-uat list` = **failed**（rev 6，2026-11-22 10:54，AP `deny-ai-writes` conflict） | `helm-list-before.txt`、`helm-status-before.txt` |
| 2 | live `deny-ai-writes` 只有 1 条 path（`CatalogService/CreateProduct`） | `ap-before/deny-ai-writes.yaml` |
| 3 | live `allow-ingress` sources = `[istio-system, mall-uat]`（namespace-wide） | `ap-before/allow-ingress.yaml` |
| 4 | `ai-sa` 实测可调 `PricingService/LockCoupon`、`OrderService/MarkPaid`（返回业务校验错误，非 PermissionDenied） | 本 change 前的探针输出（对话记录）；修复后 `gate-after.txt` 为 PermissionDenied |
| 5 | UAT `ai.enabled/ragEnabled/ragBuild.enabled=false`，无 `ai-rag-build` CronJob | `workloads-before.txt` |
| 6 | `storefront-web` 以 `default` SA 运行；`check-ai-mesh.sh` 第 3 项在修复前失败 | `sa-storefront-before.txt` |

## 2. 变更范围

| 文件 | 变更 |
|---|---|
| `deploy/k8s/charts/mall/templates/frontend.yaml` | 新增 `storefront-web-sa`；storefront Deployment 使用它 |
| `deploy/k8s/charts/mall/values.yaml` | `authz.rules` 新增 `storefront`（`storefront-web` → `/api/v1/*`） |
| `deploy/k8s/uat/values-mall.yaml` | `ai.enabled/ragEnabled/ragBuild.enabled=true` |
| `scripts/check-ai-mesh.sh` | 用 repo proto 替代 gRPC reflection（收窄后 reflection 不再被 ALLOW，避免为此扩大权限面）；新增 Order 写探针 |
| `docs/implementation/uat-trust-01/{plan,tasks}.md`、本 evidence | 本 change 文档 |

## 3. 执行（live UAT）

```bash
helm -n mall-uat upgrade uat deploy/k8s/charts/mall -f deploy/k8s/uat/values-mall.yaml \
  --server-side=true --force-conflicts --take-ownership --wait --timeout 8m
# → STATUS: deployed, REVISION: 7, Upgrade complete
```

预演（升级前）`kubectl diff` 只涉及：8 个 Deployment（env/SA）、`ai-rag-build-scheduled` CronJob（新增）、5 个 AuthorizationPolicy、`storefront-web-sa`（新增）。见 `kubectl-diff-preview.txt`。

## 4. 验证矩阵（升级后实测）

| 检查 | 期望 | 实际 | 证据 |
|---|---|---|---|
| release | deployed | deployed rev 7 | `helm-status-after.txt` |
| `allow-ingress` | sources 只有 `istio-system` | `["istio-system"]` | `ap-after/allow-ingress.yaml` |
| `deny-ai-writes` | 82 条 path | 82 | `ap-after/deny-ai-writes.yaml` |
| `allow-storefront` | principal `storefront-web-sa` → `/api/v1/*` | 已建 | `ap-after/allow-storefront.yaml` |
| `ai-sa` 读 Catalog | 允许 | `"products"` 返回 | `gate-after.txt` |
| `ai-sa` 写 Catalog | PermissionDenied | PermissionDenied | `gate-after.txt` |
| `ai-sa` 写 Pricing | PermissionDenied | PermissionDenied | `gate-after.txt` |
| `ai-sa` 写 Order | PermissionDenied | PermissionDenied | `gate-after.txt` |
| storefront SSR | 200 | `SSR status 200` | `ssr-after.txt` |
| AI 开关 | `AI_ENABLED/AI_RAG_ENABLED=true` | true/true | `ai-env-after.txt` |
| CronJob | 存在 | `ai-rag-build-scheduled` | `workloads-after.txt` |
| RAG build | Job Succeeded，index 建立 | Complete 1/1；42 docs；`ai_kb_v1795924742976298530` | `rag-build-job.txt`、`rag-build-job-status.txt` |
| alias/pointer | `ai_kb_current` + `ai:rag:current` 一致 | 一致 | `redis-alias-after.txt` |

`check-ai-mesh.sh` 修复后 4/4：

```
AI read allowed
AI write denied (PermissionDenied)
AI pricing write denied (PermissionDenied)
AI order write denied (PermissionDenied)
```

## 5. 已知限制（owner/expiry）

- `embeddingProvider=hash`（256d）、mock provider：UAT 口径可接受，不是语义检索质量证据。owner `lead`；expiry 2026-12-31。
- 本次只验证 RAG **build** 链路；hit@5 / crash-restart / rollback 属 `AI-RAG-LIVE-01`。owner `lead`；expiry 2026-12-31。
- 授权仍是 path 级（ADR-0001 残余风险 2）；`aiDenyPaths` 是 denylist，新增写方法需同步。owner `lead`；expiry 2026-12-31。
- 未做：UAT 多副本 HA、备份/恢复、真实 embedding、浏览器 E2E。

## 6. 证据文件

`ap-before/`、`ap-after/`、`helm-*-before/after.txt`、`workloads-*-before/after.txt`、`kubectl-diff-preview.txt`、`gate-after.txt`、`ssr-after.txt`、`ai-env-after.txt`、`rag-build-job*.txt`、`redis-alias-after.txt`、`sa-storefront-before.txt`、`head-before.txt`。
