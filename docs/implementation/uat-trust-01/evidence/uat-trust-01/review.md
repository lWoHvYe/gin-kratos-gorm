# UAT-TRUST-01 独立 R2 代码审查（review）

> 状态：round 1 FAIL（§1–§10 保留原记录）；round 2 复审 **PASS（2/2）**，见文末「Round 2 复审」。

| 项 | 值 |
|---|---|
| change_id | `UAT-TRUST-01` |
| 级别 / 阶段 / 风险层 | 实现变更 / 代码 / R2（作者声明；审查者未升级） |
| base..head | `3491701..59a1d4f`（证据提交 `a44e1e9`；`git diff 59a1d4f..HEAD -- deploy scripts` 为空，HEAD 的 chart 与脚本即被审代码） |
| Spec/ADR | 无 active Spec（AI）；[ADR-0001](../../../adr/0001-internal-trust.md) §Compensating controls / §What actually enforces it；[ext-review-1123](../../../ext-review-1123.md) §0/H5（人类 2026-11-23 批准） |
| 审查者 | `reviewer-uat-trust-01`（独立实例，未参与写作；只读查询 + `scripts/check-ai-mesh.sh` + 只读 GET） |
| 裁决 | **FAIL** |
| 轮次 | 1/2 |

## 1. 结论

**FAIL。** 本 change 把已提交但从未落地的 H5 收窄应用到 `mall-uat`，release 修复和 AI/RAG 开关的大部分声明成立；但“收窄后完整矩阵 + 补上回归”没有成立：存在 2 个 blocker，都是**收窄后失去 ALLOW 的合法调用方**。

- **B1**：`admin-web` 仍以 `default` SA 运行，其 Nginx 的 `/api/v1/* → gateway:8080`、`/api/admin/v1/* → admin:8081` 是服务端代理；`allow-ingress` 收紧到 `istio-system` 后没有为它补 ALLOW。live 复现 403 `RBAC: access denied`。这不是 SCOPED-PASS 可放过的项：同一 chart 的 `docs/access.md` 把 admin-web port-forward 作为 dev 的可用直连路径，下一次 dev 升级就会同样 403。
- **B2**：`allow-aftersales` 只允许 `gateway-sa`/`admin-sa`；`inventory` 以 `inventory-sa` 调用 `AfterSalesService/VerifyRestockAuthorization`（跨仓回库授权），收窄后被 403。该路径当前没有 BFF 入口设置 `origin_warehouse_id`（latent），但代码与启动接线存在，且与本 change“完整矩阵”的声明矛盾。

其余重点项经独立复跑**成立**：rev 7 deployed、`allow-ingress` 仅 `istio-system`、`deny-ai-writes` 82 条且与 chart 渲染/证据文件逐条一致、`check-ai-mesh.sh` 4/4、storefront SSR 200 且 SSR HTML 含 API 返回的真实商品名、AI env/CronJob/RAG build 正常。未发现镜像/端口/探针的非预期变更（`helm template | kubectl diff` 为空）。

## 2. 审查范围

- 代码：`git diff 3491701..59a1d4f` 的 `deploy/k8s/charts/mall/templates/frontend.yaml`、`deploy/k8s/charts/mall/values.yaml`、`deploy/k8s/uat/values-mall.yaml`、`scripts/check-ai-mesh.sh`。
- 文档：`a44e1e9` 的 `docs/implementation/uat-trust-01/{plan,tasks}.md`、`evidence/uat-trust-01/**`、`docs/review-tracking.md` 顶部条目。
- live：`mall-uat`（`helm -n mall-uat status/list/history/get`、`kubectl get/-o yaml/-o json`、`kubectl diff` 的 server dry-run、`kubectl logs`、`kubectl port-forward` + 只读 GET）。
- 未覆盖：写路径（下单/支付/TCC/退款/回库）的 live 端到端；RAG hit@5/crash/rollback（属 `AI-RAG-LIVE-01`）；`mall`/`mall-data`/`mall-uat-data` 的变更；AI 质量指标；UAT 多副本/HA/备份。未覆盖项不作为 PASS 依据。

## 3. 独立取证（命令与结果）

| # | 命令 | 结果 |
|---|---|---|
| 1 | `helm -n mall-uat status uat` / `history uat` | deployed，REVISION 7；rev 6 `failed`（`deny-ai-writes` 与 `kubectl-client-side-apply` 冲突），rev 7 `Upgrade complete` |
| 2 | `kubectl -n mall-uat get authorizationpolicy allow-ingress -o yaml` | `namespaces: [istio-system]`，generation 2，status Accepted |
| 3 | `kubectl -n mall-uat get authorizationpolicy deny-ai-writes -o json` | 1 条 rule、82 条 path（82 unique，无重复）；与 `ap-after/deny-ai-writes.yaml` **集合相等** |
| 4 | `helm template uat deploy/k8s/charts/mall -n mall-uat -f deploy/k8s/uat/values-mall.yaml > /tmp/uat-render.yaml; kubectl diff -f /tmp/uat-render.yaml` | 0 差异（exit 0，空输出）；live == chart 渲染 |
| 5 | 渲染的 `deny-ai-writes` vs live | 82 vs 82，`only live=[]`、`only render=[]` |
| 6 | `bash scripts/check-ai-mesh.sh` | `AI read allowed` / `AI write denied` / `AI pricing write denied` / `AI order write denied`，exit 0；事后无 `ai-mesh-*` pod / `ai-mesh-protos` ConfigMap 残留 |
| 7 | `curl -H 'Host: uat.mall.local' http://10.211.55.29/api/v1/products` | 200 |
| 8 | `curl -H 'Host: uat.mall.local' http://10.211.55.29/` | 200；SSR HTML 中命中 12 个 API 返回的真实商品名（如 `Split Fixture SPLIT-B-1795319545`） |
| 9 | `curl -H 'Host: uat.mall.local' http://10.211.55.29/admin/` / `/api/admin/v1/products` | 200 / 401（应用层 `UNAUTHENTICATED`，非 RBAC） |
| 10 | `kubectl port-forward svc/admin-web` 后 `GET /api/v1/products`、`/api/admin/v1/products` | **403 `RBAC: access denied`（两条都是）** |
| 11 | `kubectl port-forward svc/storefront-web` 后 `GET /api/v1/products` | 200（`allow-storefront` 生效） |
| 12 | `kubectl -n mall-uat get deploy -o custom-columns=NAME,SA` | `admin-web` 的 SA 为空（`default`）；`storefront-web` = `storefront-web-sa` |
| 13 | `kubectl -n mall-uat get authorizationpolicy allow-aftersales -o yaml` | principals 仅 `gateway-sa`、`admin-sa`，paths `/mall.v1.AfterSalesService/*` |
| 14 | `kubectl -n mall-uat get cronjob` / `get jobs` / `logs deploy/ai` | `ai-rag-build-scheduled` 存在、未 suspend；scheduled Job `ai-rag-build-scheduled-29932080` Complete 1/1；ai 日志 `ai rag follower loaded current version`（`ai_kb_current` → `ai_kb_v1795924742976298530:`） |
| 15 | `kubectl -n mall-uat get deploy ai -o jsonpath=...env` | `AI_ENABLED=true`、`AI_RAG_ENABLED=true`、`AI_PROVIDER=mock`、`EMBEDDING_PROVIDER=hash`、`EMBEDDING_DIM=256` |
| 16 | `kubectl -n mall-uat logs deploy/ai --previous` | 首次启动 `ERROR connect redis: EOF` 后重启；当前健康（瞬时依赖失败，非 blocker） |
| 17 | proto RPC（179 个）vs `aiDenyPaths`（82） | 29 个 RPC 不在 DENY：其中含 AI 只读方法（预期）与 `OrderService/AdmitRefund`、`SettleZero`、`ReportGroupShortage`、`ChooseShortageResolution`、`ResolveLegacyResolution`、`ResumeLegacyResolution`、`AfterSalesService/AuthorizeCrossWarehouseRestock` 等写/管理方法（见 §6 N5）；AI 只读路径均不在 DENY 中 |
| 18 | `git show 3491701:deploy/k8s/charts/mall/templates/frontend.yaml` / `git show 3491701:deploy/k8s/uat/values-mall.yaml` | 基线 chart 无任何 `serviceAccountName`（admin-web/storefront-web 都是 `default`）；UAT `ai.enabled/ragEnabled/ragBuild.enabled=false` |

## 4. 变更切片模型（R2）

| 状态/事实 | 所有者 | 迁移/后置 | 触发 | 权威 | 审查结果 |
|---|---|---|---|---|---|
| helm release `uat` | helm | failed(rev6) → deployed(rev7)；AP 由 helm 接管 | `helm upgrade --server-side --force-conflicts --take-ownership` | 本 plan | ✅ `helm status` deployed rev 7；`kubectl diff` 空 |
| `allow-ingress` | chart | `[istio-system, mall-uat]` → `[istio-system]` | 同上 | ADR-0001 §Compensating controls | ✅ live generation 2，仅 istio-system |
| `deny-ai-writes` | chart | 1 → 82 path | 同上 | H5；ADR-0001 | ✅ live 82，且与 chart 渲染逐条一致 |
| `allow-storefront` + `storefront-web-sa` | chart | 新建；storefront pod 使用新 SA | 同上 | ADR-0001 §What actually enforces it | ✅ SA 存在于 pod；SSR 200；port-forward 代理 200 |
| `ai.enabled/ragEnabled/ragBuild.enabled`（UAT） | UAT values | false → true | 同上 | `AI-READY-UAT-01` | ✅ ai/admin/gateway env 与 CronJob 均反映 |
| `ai-rag-build-scheduled` | chart | 新建 CronJob；scheduled Job 成功 | 同上 | ai-roadmap Phase 6 | ✅ CronJob 存在；scheduled Job Complete；索引 42 docs |
| `check-ai-mesh.sh` | repo | reflection → repo proto；新增 Order 写探针 | 同上 | 本 change | ✅ 4/4 可复跑；无残留对象；见 §6 N6 |
| **admin-web 的服务端 `gateway`/`admin` 调用** | **未建模** | **无 ALLOW，收窄后 403** | 同上 | **ADR-0001 §Compensating controls（漏项）** | ❌ B1 |
| **inventory → aftersales（跨仓回库授权）** | **未建模** | **无 ALLOW，收窄后 403** | 同上 | **ADR-0001 §Compensating controls（漏项）** | ❌ B2 |

**模型矛盾清单**

1. chart 声称的“显式服务间 ALLOW”集合不覆盖代码调用图：`admin-web → gateway/admin`（HTTP，服务端代理）与 `inventory → aftersales`（gRPC）都被收窄后默认拒绝；两者在收窄前由 `allow-ingress` 的 `mall-uat` namespace 宽放行覆盖。
2. plan 的模型表/AC→检查只列了 storefront 的 SSR 回归，没有枚举全部调用方；因此“完整矩阵”的结论不成立。
3. 除上述两点外，未发现 release/AP/SA/CronJob/AI 开关的状态、所有者或后置条件矛盾。

## 5. Blockers

### B1（阻断）admin-web 的 `default` SA 服务端代理在收窄后被 403

- 违反：ADR-0001 §Compensating controls（“add a rule only for a service that must call another；不要 namespace-wide ALLOW”的前提是**调用方清单完整**）；本 change 的 plan 目标 3（“补上收窄的回归”）与 evidence 的“全部 Deployment ready”结论。
- 证据：
  - `deploy/k8s/charts/mall/templates/frontend.yaml:1-36`：admin-web Deployment 无 `serviceAccountName`（唯一 SA 在 `:87`，属 storefront）；live `kubectl get deploy admin-web -o jsonpath='{.spec.template.spec.serviceAccountName}'` 为空 ⇒ `default`；live pod 的 SA 列也显示 `default`。
  - `frontend/apps/admin-web/nginx.conf:13-25`：`/api/v1/` 服务端 `proxy_pass http://gateway:8080`，`/api/admin/v1/` `proxy_pass http://admin:8081`；注释明确“Direct pod/port-forward access still needs the same-origin BFF routes”。
  - `docs/access.md:66-93` 与 `scripts/show-access.sh:13` 把 `kubectl -n mall port-forward svc/admin-web 18082:8080` 列为可用直连路径；`docs/access.md:134` 的故障排查也依赖它。
  - live 复现（#10）：port-forward admin-web 后 `GET /api/v1/products` 与 `/api/admin/v1/products` 均 `403 RBAC: access denied`；正常 ingress 用户路径不经过 admin-web 的 nginx（浏览器同源 `/api` 直达 gateway/admin），故 `/admin/` 200、`/api/admin/v1/products` 401 不受影响（#9）。
  - 收窄前：`ap-before/allow-ingress.yaml` 的 `namespaces: [istio-system, mall-uat]` 覆盖 admin-web pod；`git show 3491701:...frontend.yaml` 证实基线无专用 SA ⇒ 按收窄前 AP，该代理应被 namespace ALLOW 放行；收窄后 live 403，属本 change 引入的回归。
- 影响：`mall-uat` 的 admin-web 直连/诊断路径不可用；对 `mall`（dev）而言，live `allow-ingress` 仍是 `[istio-system, mall]`，所以 `docs/access.md` 的路由**当前**仍可用，但下一次用本 chart 升级 dev 就会破。正常 ingress 用户路径（浏览器同源 `/api`）不受影响。
- 说明：本审查不给补丁；修复方式（补 SA+规则、或显式退役该直连路径并同步文档）由作者按 ADR-0001 决定。若选择退役，必须作为用户可见的行为变更记录，而不是让它静默 403。

### B2（阻断）`allow-aftersales` 缺 `inventory-sa`，跨仓回库授权调用被 403

- 违反：ADR-0001 §Compensating controls（服务清单必须覆盖真实调用方）；ext-review-1123 §0/§六（H5；“对 … AfterSales … 做全路径静态矩阵”，人类 2026-11-23 已批准）；plan 目标 2“落地 H5 收窄后的完整矩阵”。
- 证据：
  - `deploy/k8s/charts/mall/values.yaml:470-472`：`aftersales` 规则 `sources: [gateway, admin]`；`deploy/k8s/charts/mall/templates/authorizationpolicy.yaml:96-119` 只渲染这两个 principal。
  - live `allow-aftersales` principals 仅 `gateway-sa`、`admin-sa`（#13）。
  - `cmd/inventory/main.go:66-74` 启动时 dial `AFTERSALES_ADDR` 并 `SetAfterSalesClient`；`internal/services/inventory/restock.go:79-95` 在 `warehouseID != originWarehouseID` 时调用 `AfterSalesService/VerifyRestockAuthorization`。
  - 收窄前 `allow-ingress` 含 `mall-uat`，该调用可过；收窄后无匹配 ALLOW ⇒ 403，inventory 侧返回 `apperr.Failed("cross-warehouse restock authorization rejected")`（fail-closed，但合法操作被拒）。
- 可达性（如实记录）：仓内当前没有调用方设置 `origin_warehouse_id`/`restock_auth_no`（`grep -rn RestockAuthNo|OriginWarehouseId` 仅命中 inventory 自身与生成代码；`internal/services/aftersales/workers.go:142-145` 的 `Restock` 未设置 origin），因此今天没有 BFF 用户路径会触发；属于**收窄矩阵的 latent 缺口**。但 `cmd/inventory` 已接线、`Restock` 是公开 RPC、`AuthorizeCrossWarehouseRestock` 也存在，故不能把“矩阵完整”写成已达成。若作者/人类认为该路径按设计暂不启用，应作为有 owner/expiry 的 known limitation 明示（并明确 `restock.go:78-81` 注释与 `workers.go` 实际行为的矛盾），而不是让规则集与代码调用图不一致。

## 6. Non-blockers（不阻断，但应在本轮或合入前处理）

- **N1 evidence 引用错**：`evidence.md:58` 用 `workloads-after.txt` 证明 CronJob 存在，但该文件实际是 `kubectl get sa,cronjob storefront-web-sa` 的失败输出（`Error from server (NotFound): cronjobs.batch "storefront-web-sa" not found`），不含 `ai-rag-build-scheduled`。事实本身由 `helm-status-after.txt` 与 live 证实（#14），不构成 live 不一致；但引用必须改正。
- **N2 evidence 缺原始探针**：`evidence.md:20` 的“ai-sa 实测可调 LockCoupon/MarkPaid”只写“对话记录”，无归档输出；`ap-before/` + chart 可证明机制，但该条断言不可独立复现。
- **N3 evidence 与断言不匹配**：`evidence.md:22` 用 `sa-storefront-before.txt`（仅证明 `storefront-web-sa` 不存在）证明“storefront-web 以 default SA 运行”，该文件不显示 pod 的 SA；`git show 3491701:...frontend.yaml` 才能真正证明（无 `serviceAccountName`）。
- **N4 SSR 证据过薄**：`ssr-after.txt` 只有一行 `SSR status 200`，无命令；本审查独立复现 200 且 SSR HTML 含 API 商品名（#8），结论成立，但证据应补命令/关键输出。
- **N5 denylist 注释不实（非安全洞）**：`values.yaml:334-336` 声称“every current non-read method on a service the AI may reach is listed explicitly”，但 proto 179 RPC 中 29 个不在 DENY（含 `OrderService/AdmitRefund`、`SettleZero`、`ReportGroupShortage`、`ChooseShortageResolution`、`ResolveLegacyResolution`、`ResumeLegacyResolution`、`AfterSalesService/AuthorizeCrossWarehouseRestock` 等）；`evidence.md:75` 的“新增写方法不会被自动拒绝”也不准确。**但 AI 的写面实际由 allowlist 关闭**：`ai` 只出现在 `allow-*-ai-read` 的精确只读 path 中，没有任何 `sources: [ai]` 的 `/*` 规则；新增写方法默认无 ALLOW ⇒ 拒绝。DENY 是第二道防线。结论：非 blocker，但注释/known limitation 的措辞应纠正，且应把“新增写方法默认拒绝靠 ALLOW 矩阵”写清。
- **N6 `check-ai-mesh.sh` 小问题**：`set -euo pipefail`/`trap EXIT INT TERM`/清理可靠，失败路径 fail-closed，断言能区分 `PermissionDenied` 与业务 `InvalidArgument`（已复跑）。残留问题：`kubectl run` 失败时 `mktemp` 的 JSON 不会删除；探针 Pending 超时后 `kubectl logs` 为空，脚本会打印“was not denied”（误导性文案，但仍 exit 非零）；read 探针依赖 `products` 非空（空目录会误报）；同名 pod 若上次残留会 `kubectl run` 失败（有 trap 清理，但无重试）。均非阻断项。
- **N7 无 checkout/TCC live 冒烟**：证据只覆盖 AI 探针 + SSR；本次升级把 `allow-payment`/`allow-fulfillment` 的 `order-sa` 落地（收窄后 checkout 的关键边），静态矩阵看这些边齐全（order→payment/fulfillment/inventory/pricing/dtm 均有 ALLOW），但没有任何下单/支付/TCC 的负例或正向冒烟。不是本次 blocker（未发现 checkout 边缺失），但建议修复轮补一条 live checkout/TCC 证据。
- **N8 plan 自身不一致**：`plan.md:75` 的允许路径不含被修改的 `scripts/check-ai-mesh.sh`；`plan.md:53` 的 AC→检查仍只列 3 项（Order 写探针未列）；`plan.md:63` 的预期重启只列 6 个 Deployment，实际 8 个（含 `admin`/`gateway` 的 `AI_ENABLED`）。属自检/文档缺口，不阻断。
- **N9 runbook 过时**：`docs/runbooks/uat-environment.md:38` 仍写 `values-mall.yaml`“disables optional AI”，与现状（`ai.enabled/ragEnabled/ragBuild.enabled=true`）矛盾。
- **N10 硬化未入 plan/tasks**：根因（kubectl apply 到 helm 管理对象）只记在台账待办，plan/tasks 无 hardening 项。按 AGENTS 2.1 / review-task §7 属观察项、不阻断；但有一个具体的复发面：live `deny-ai-writes` 仍带旧的 `kubectl.kubernetes.io/last-applied-configuration`（内容还是 1 条 path 的弱策略），未来一次 client-side `kubectl apply` 可把它改回去。“禁止对 helm 管理对象 kubectl apply + live AP 与 chart 渲染 diff”的硬化应覆盖这个残留 annotation。
- **N11 admin-web 的 pod 安全**：`admin-web` 以 `default` SA、无 `securityContext`、未关闭 token 自动挂载；与 ADR-0001 §Compensating controls 的“no service-account token mounted / non-root”不一致。这是 diff 之外的既有问题，本 change 未触及，记录为观察项（不在本 change 阻断）。
- **N12 `allow-ingress` 仍是 namespace 级**：`istio-system` 整命名空间而非 `mall-gateway-istio` SA。符合本 change 声明（H5 的预期就是只留 `istio-system`），不是缺陷；但若目标是 ADR 的“显式服务间 ALLOW”，SA 级会更窄。作为注记，不作为 blocker。
- **N13 evidence 缺【测试范围】【未覆盖范围】【取舍】**：宪法 13 要求的三段在 `evidence.md` 中没有显式标题（内容散落在验证矩阵/已知限制）。属完整性/格式问题，非阻断。

## 7. 硬化与 denylist 判断（回答重点项）

- **硬化是否阻断**：不阻断。按 AGENTS 2.1 / review-task §7，硬化是观察项；本 change 的根因是“kubectl apply 到 helm 管理对象”，可机械化且会复发，作者已在台账记 backlog（helm 管理对象禁 kubectl apply、live AP 与 chart 渲染 diff）。建议（非要求）在修复轮把该检查扩到现有脚本/CI，而不是新增独立门禁；并把 `deny-ai-writes` 的旧 last-applied annotation 纳入检查。
- **denylist 脆弱性**：**不是本 change 的 blocker**，但 evidence 的表述需要修正。AI 的权限由“显式只读 ALLOW（精确 path）+ 无 ai 的 `/*` ALLOW”决定；新增写方法在没有新 ALLOW 的情况下默认被拒。DENY 只是第二道防线（H5 原意）。真正会复发的风险是“有人给 ai 加宽 ALLOW”或“新写方法被误加进某个 ai 规则”，应由静态矩阵/评审清单处理，而不是维护全量 denylist。`aiDenyPaths` 当前也并未覆盖全部非只读方法（见 N5），与其把 DENY 当控制，不如把“没有 ai 的宽 ALLOW”作为可检查不变量。

## 8. 与 `evidence.md` 的差异（以 live 为准）

| evidence 断言 | 独立结果 |
|---|---|
| `helm status` deployed rev 7 | ✅ 一致（rev 6 failed 的历史也在 `helm history`） |
| `allow-ingress` 仅 `istio-system` | ✅ 一致 |
| `deny-ai-writes` 82 条 | ✅ 一致；且证据文件、live、chart 渲染三者逐条相等 |
| `allow-storefront` 已建、SSR 200 | ✅ 一致；额外验证 SSR HTML 含真实商品名，port-forward 代理 200 |
| `check-ai-mesh.sh` 4/4 | ✅ 一致（复跑 exit 0，清理干净） |
| CronJob 存在（`workloads-after.txt`） | ⚠️ 引用文件错误；`helm-status-after.txt` + live 证实存在，scheduled Job 也已完成 |
| AI env true | ✅ 一致（`AI_ENABLED=true`、`AI_RAG_ENABLED=true`、mock/hash） |
| RAG build（42 docs、alias 一致） | ✅ 一致；额外看到 follower 已加载 `ai_kb_current` |
| “全部 Deployment ready” | ✅ 就绪；但 **admin-web 的 403 说明 ready 不等于合法调用方已覆盖**（B1） |
| “实现完成，待独立 R2 审查” | ❌ 审查裁决 FAIL（B1/B2）；其余声明范围内成立 |
| “本次只验证 RAG build 链路” | ✅ 没有把 build 写成“RAG 已就绪”；但 `ai` 在索引就绪前（03:54）曾把 catalog 变更消息 dead-letter，build（03:59）覆盖了全量 catalog；该瞬时 DLQ 未记录，建议 `AI-RAG-LIVE-01` 关注 |
| “只读 catalog 允许；写 catalog/pricing/order 拒绝” | ✅ 一致 |
| `aiDenyPaths` 是 denylist、新增写方法需同步 | ⚠️ 前提不准确：新增写方法默认被 ALLOW 矩阵拒绝；DENY 非主控制（见 §7/N5） |

未发现“证据与 live 数值不一致”的条目（除上述引用文件错误）；FAIL 的依据是**收窄后遗漏的合法调用方**（B1 可 live 复现，B2 为 latent 矩阵缺口），不是 evidence 的数值造假。

## 9. 交付三件事

- **【测试范围】**：`helm status/history`、`allow-ingress`/`deny-ai-writes`/`allow-storefront` live 读取、`kubectl diff`（chart 渲染 vs live）、`bash scripts/check-ai-mesh.sh` 复跑（4/4）、ingress 与 port-forward 的只读 GET（gateway API、storefront SSR、admin-web 代理）、ai env/CronJob/job/logs、`git show 3491701` 基线对照、proto RPC 与 denylist 的静态比对。
- **【未覆盖范围】**：写路径（下单/支付/TCC/退款/回库）的 live 端到端与负例；RAG hit@5/crash/rollback；AI 质量指标；`mall`/`mall-data` 的实际升级；多副本/HA/备份；`admin-web` 在 dev 升级后的实际 403（本审查只验证了 UAT live 与 dev 当前 AP 状态）。
- **【取舍】**：为保持只读，未创建除 `check-ai-mesh.sh` 自带探针之外的任何 pod/CM，未触发业务写；B2 的可达性因此只能静态判断（需要作者/人类确认是否按设计暂不启用）。对 `admin-web` 的结论以 live 403 为准，未用应用层 401 掩盖 RBAC 403。

## 10. 审查者声明

- 未修改任何代码/配置/集群对象；只写了本文件与 `docs/review-tracking.md` 中 UAT-TRUST-01 条目的 `Reviewed-by`/`结论`/`待办` 字段。
- 未给补丁；B1/B2 的修复机制由作者按 ADR-0001 决定，设计/范围问题回 ADR/人类。
- 本次为 R2 第 1/2 轮；按宪法 20，同一问题 2 次 FAIL 必须停止/分类/重置。

---

## Round 2 复审（2026-11-29，rev 8；最终裁决：PASS 2/2）

> 本节只复审 round 1 的失败项、新 diff 与 live rev 8；round 1 已确认成立的项不重审。PASS 不表示 AC-VERIFIED/Release；`release_status: NOT RELEASE`。

### R2-1 结论

**PASS（R2 2/2）**。round 1 的 B1/B2 均已关闭，未发现新的 blocker 或回归。rev 8 的 delta 与作者声明一致（1 个 Deployment + 2 个 AP + 1 个 SA），无镜像/端口/探针/其它 env 变更；`check-ai-mesh.sh` 仍 4/4，storefront SSR 仍 200，admin-web 服务端代理恢复为 200/401。

### R2-2 范围

- 新代码：`git diff a44e1e9..a8fd9ee -- deploy scripts` = `templates/frontend.yaml`（+`admin-web-sa`、admin-web `serviceAccountName`）与 `values.yaml`（+`allow-admin-web`、+`allow-aftersales-inventory`、denylist 注释纠正）；无 Go/迁移/其它 chart 变更。
- 文档：`d97f87a`（plan/tasks/evidence/runbook/台账 + round-2 evidence 文件）；round-2 code head `a8fd9ee`。
- live：`mall-uat` rev 8；只读查询 + `kubectl exec` 只读 GET + `bash scripts/check-ai-mesh.sh`；未创建其它 pod、未写对象。

### R2-3 命令与结果

| # | 检查 | 结果 |
|---|---|---|
| 1 | `helm -n mall-uat status uat` / `history` | deployed，REVISION 8；rev 7 superseded；rev 6 failed 历史不变 |
| 2 | `helm get manifest --revision 7` vs `--revision 8` | 仅 4 个对象：新增 `admin-web-sa` SA、`allow-admin-web` AP、`allow-aftersales-inventory` AP；`admin-web` Deployment 加 `serviceAccountName`。无镜像/端口/probe/env 变更 |
| 3 | `helm template ... > /tmp/uat-render8.yaml; kubectl diff -f /tmp/uat-render8.yaml` | 空（86 objects；exit 0） |
| 4 | `kubectl get deploy admin-web -o jsonpath=...` / pod SA | `admin-web-sa`；pod `admin-web-7d4844b47-mrqfw` SA=`admin-web-sa`，Running |
| 5 | `kubectl exec deploy/admin-web -- wget -S -O /dev/null http://127.0.0.1:8080/api/v1/products` | `HTTP/1.1 200 OK`（`Server: nginx/1.29.8`，`x-request-id` 来自 gateway） |
| 6 | 同上 `/api/admin/v1/products` | `HTTP/1.1 401 Unauthorized`（应用层，不是 403/RBAC） |
| 7 | host `port-forward svc/admin-web` 同样两条 | 200 / 401（与 pod 内一致） |
| 8 | live `allow-admin-web` | principal `admin-web-sa`；paths `/api/v1/*`、`/api/admin/v1/*`；target `mall-waypoint`；Accepted |
| 9 | live `allow-aftersales-inventory` | principal `inventory-sa`；唯一 path `/mall.v1.AfterSalesService/VerifyRestockAuthorization`；target `mall-waypoint`；Accepted |
| 10 | 代码接线 | `cmd/inventory/main.go:66-74` dial aftersales + `SetAfterSalesClient`；`internal/services/inventory/restock.go:88` 调用该方法；与 AP 的 principal/path 一致 |
| 11 | 全部 pod SA 扫描 | 17 个 Deployment + CronJob 均为专用 SA（`admin-web-sa`/`storefront-web-sa`/…），无 pod 使用 `default`；probe 用 `ai-sa` |
| 12 | `bash scripts/check-ai-mesh.sh` | 4/4，exit 0；无 `ai-mesh-*` pod/CM 残留 |
| 13 | ingress `/`、`/api/v1/products`、`/admin/` | 200（SSR 219989 bytes）、200、200 |
| 14 | `allow-ingress` / `deny-ai-writes` | 仍 `["istio-system"]` / 82（rev 8 未改；`kubectl diff` 空覆盖） |
| 15 | evidence head | `evidence.md` head=`a8fd9ee` ✓；round-2 表格除 §R2-6 两条外均可复现 |

### R2-4 B1/B2 关闭判定

- **B1（admin-web）关闭**：admin-web 已使用专用 `admin-web-sa`；`allow-admin-web` 精确放行其 Nginx 的两条服务端 proxy path；从 pod 内与 host port-forward 均 200/401（401 为 admin 应用层，非 RBAC 403）。round 1 的 403 不再出现；`docs/access.md` 的直连路径恢复。
- **B2（allow-aftersales-inventory）关闭**：live AP 只放行 `inventory-sa` 的 `VerifyRestockAuthorization` 一个方法，与 `cmd/inventory/main.go` / `restock.go` 的唯一调用一致；无其它 inventory→aftersales 调用需要放宽。未创建 probe pod 做 live gRPC 200（任务限制），但 principal/path/绑定与代码接线一致，且该 path 当前仍是 latent（无调用方设置 `origin_warehouse_id`），规则本身正确。

### R2-5 新 diff / 回归

- rev7→rev8 的 helm manifest delta 只有上述 4 个对象；`kubectl diff` 空；无镜像/端口/probe/env 变更。
- 调用方再扫描：所有 Deployment/CronJob 都有专用 SA，`default` SA 的对象无 pod 使用；round 1 的调用图（gateway/admin 全目标、order→payment/fulfillment/inventory/pricing/dtm、payment→order/inventory/pricing/dtm、aftersales→payment/inventory/order、seckill→inventory/order/payment、ai→只读、dtm→order/inventory/pricing、ingress→4 个前端）未变，两条新规则正好补上 round 1 的两个缺口；未发现新的遗漏调用方。
- 残余（非 blocker）：CLI Job（`catalog-stock-rebuild`/`order-legacy-backfill`/`refund-commitment-release`）不在本 release 部署，若在集群内以 `default` SA 手动运行仍会被拒；属运维入口，不在本 change 的 live 矩阵内。

### R2-6 非阻断（证据/文档，合入前修正即可）

- `frontend-paths-after.txt` 的 `SSR status 200, bytes 647`：status 200 可复现，但 `storefront-web` pod 内 `wget -qO- http://127.0.0.1:3000/ | wc -c` = **219989**，ingress `/` 也是 219989 bytes；647 不是 SSR 页面的实际大小（可能是另一请求/瞬时页）。请重采该行或记录命令。**不改变 SSR 200 的结论**（本审查独立验证，且 HTML 含 API 商品名）。
- `kubectl-diff-preview.txt` 仍是 rev 7 的预览；evidence §3 引用它说明 rev 8 = 4 个对象。该 delta 已由 `helm get manifest --revision 7/8` 独立证实，但未归档 rev 8 预览；建议补 `helm get manifest` 或新 preview。
- evidence #4（pre-change ai-sa 探针）仍只引台账背景、无原始输出；#6（default SA）引用的文件不显示 pod SA 列；`git show 3491701:...frontend.yaml` 可证。属证据细节，非 live 不一致。
- 无 checkout/TCC live 冒烟（round 1 已记；本 change 仍作为已知限制）。
- hardening（helm 管理对象禁 kubectl apply、live AP 与 chart diff、旧 last-applied annotation）仍为 backlog，按治理不阻断。

### R2-7 未覆盖

- 写路径（下单/支付/TCC/退款/回库）的 live 端到端；B2 的 live gRPC 200；RAG hit@5/crash/rollback；AI 质量；`mall`（dev）实际升级；HA/备份。
- 这些不改变本轮 PASS 的范围：PASS 只覆盖“round 1 两个 blocker 关闭 + rev 8 无回归 + 声明范围证据”。

### R2-8 声明

- 只改本文件与 `docs/review-tracking.md` 的 UAT-TRUST-01 条目字段；未改代码/配置/集群对象；未创建除 `check-ai-mesh.sh` 自带探针之外的 pod；该脚本对象已清理。
- 本次为 R2 第 2/2 轮（最后一轮）；按宪法 20，不再有第三轮局部补丁。
