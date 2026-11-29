# UAT-TRUST-01 tasks（R2）

> 生产就绪口径 = UAT（`AI-READY-UAT-01`）。本 change 只让 UAT 可信；不做 release，不声称 AC-VERIFIED。

- [x] T1 chart：`storefront-web` 专用 SA + `allow-storefront` 规则（`/api/v1/*`）
      `ADR: §Compensating controls`
- [x] T2 chart：`deny-ai-writes` 保持 82 条；`allow-ingress` 只保留 `istio-system`
      `ADR: §Compensating controls`
- [x] T3 UAT 覆盖值：`ai.enabled/ragEnabled/ragBuild.enabled=true`（mock + hash）
      `ADR: §What actually enforces it`
- [x] T4 预演：`helm lint` + `helm template` + `kubectl diff`，确认只有预期资源变化
      `ADR: §Decision`
- [x] T5 部署：`helm upgrade --take-ownership --force-conflicts`；release = deployed（rev 7）
      `ADR: §Decision`
- [x] T6 验证矩阵：`check-ai-mesh.sh` 4/4、SSR 200、AI env、CronJob/Job、无 kubectl 漂移
      `ADR: §What actually enforces it`
- [x] T7 evidence + 台账（`docs/implementation/uat-trust-01/evidence/uat-trust-01/`）
      `ADR: §Decision`
- [x] T8 独立 R2 审查 round 1：**FAIL**（admin-web 代理 403；`allow-aftersales` 缺 inventory）
      `ADR: §Compensating controls`
- [x] T9（round 2）admin-web 专用 SA + `allow-admin-web`；部署 rev 8
      `ADR: §Compensating controls`
- [x] T10（round 2）`allow-aftersales-inventory`（只放行 `VerifyRestockAuthorization`）
      `ADR: §Compensating controls`
- [x] T11（round 2）复验：admin-web 代理 200/401、SSR 200、gate 4/4、`kubectl diff` 空
      `ADR: §What actually enforces it`
- [ ] T12（round 2）独立 R2 复审；人类批准后合入

## 顺序与停止

T1–T4 纯本地（可回退）。T5 起是 live 变更；任一 `stop_conditions` 命中即停并回滚。
T6 不通过不得开始 `AI-RAG-LIVE-01`。
