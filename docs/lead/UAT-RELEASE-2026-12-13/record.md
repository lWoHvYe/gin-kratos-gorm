# UAT Release record — 2026-12-13

> **范围：仅 UAT（`mall-uat`），不是生产 Release。** 生产 cutover/secret/告警 receiver 未做；不得据此声称生产已发布。

| 项 | 值 |
|---|---|
| release_id | `UAT-RELEASE-2026-12-13` |
| 环境 | `mall-uat` + `mall-uat-data` |
| candidate commit | `96ba285`（code `475cbd2`；docs `96ba285`） |
| 批准人/日期 | 人类 2026-12-13（“Release 到 UAT”） |
| scope | 全部 UAT 应用镜像（14 个 Go 服务 + admin-web/storefront-web + migrate）；本批变更集中在 order/gateway/payment/admin/frontend |
| images | `mall/order:dev` `sha256:a62031e3…`；`mall/gateway:dev` `sha256:1240d085…`；`mall/payment:dev` `sha256:5313a946…`；`mall/admin:dev` `sha256:f4c1e78b…`；`mall/admin-web:dev` `sha256:940b9d9e…`；`mall/storefront-web:dev` `sha256:b796b0b9…`；其余服务同 `dev` tag 重建/导入 |
| migrations | 本批无新增 schema/migration |
| known limitations | 见下；UAT 不是生产安全/容量/值班证明 |

## Deploy method / docs consistency

- Canonical docs: `make k8s-images IMAGE_REGISTRY=mall IMAGE_TAG=dev` → `make k8s-import K8S_REMOTE=...` → `kubectl -n mall-uat rollout restart/status`.
- This run: **all 14 Go images** via `make k8s-images` with explicit `HTTP_PROXY`/`HTTPS_PROXY`/`GOPROXY` (no Docker Desktop manual proxy), frontends via their Dockerfiles; import via the documented **no-SSH privileged loader fallback** (SSH to `root@10.211.55.29` is not available in this environment), then `kubectl rollout restart deployment` for all.
- Deviation: no `make k8s-import` SSH path; fallback is documented in `docs/runbooks/uat-environment.md` and is UAT-only. Not a production deployment method.

## Gate

| Gate | UAT 结论 |
|---|---|
| AC verified/waiver | **PASS for UAT**：SPEC-0002 baseline + AC-61/72 已验证；AC-27 historical SCOPED + NOWB/LIVE waiver；refund/AI/seckill 按 UAT waiver（见下） |
| build | `go build ./...` PASS；frontend typecheck/build PASS |
| contract/arch | `make contract-check` PASS；proto-guard PASS |
| UAT deploy | 全部 deployment rollout success；17 images imported（14 Go + migrate + 2 web） |
| smoke | storefront `/`=200；gateway `/healthz`=200；payment `/readyz` `{"status":"ready"}`；admin ready；BFF order review marker：G1 `true/RVW:...`，G2 `false` |
| rollback | 旧 dev 镜像 digest 保留；`kubectl -n mall-uat rollout undo deployment/<svc>` |

## UAT AC waiver

- SPEC-0002 AC-61：ADR-0034 waiver（TCC batch/capture/legacy/REVIEW abandoned/release replay/cross-service）。
- SPEC-0002 AC-72：告警投递/值班 `REVIEW-REQUIRED-ALERTS-01` human waiver 2026-12-13；入口段 SCOPED（无前端 E2E）。
- SPEC-0001 AC-27：historical SCOPED-PASS；NOWB/LIVE waiver 2026-12-13（ops/AfterSales，2026-12-31）。
- SPEC-0013/0015/0016 refund：AC 仍 `有引用`，UAT 仅 SCOPED-PASS；`REFUND_ORCHESTRATOR_ENABLED` 默认关；**不进入生产 Release**。
- AI：Phase 6/8/9 partial；按 `AI-READY-UAT-01` 以 UAT 为 readiness，不作为生产完成。
- Seckill：S4 partial；UAT 保留，不作为 Release verified。

## 非目标 / 生产阻塞

- 生产 refund cutover、生产 secret、Alertmanager receiver/值班、生产 Release record。
- 全仓不是 production Release；上述 UAT waiver 不得写成 AC-VERIFIED 或生产已发布。
