# UAT Release record — 2026-12-13

> **范围：仅 UAT（`mall-uat`），不是生产 Release。** 生产 cutover/secret/告警 receiver 未做；不得据此声称生产已发布。

| 项 | 值 |
|---|---|
| release_id | `UAT-RELEASE-2026-12-13` |
| 环境 | `mall-uat` + `mall-uat-data` |
| candidate commit | `f1da0da` |
| 批准人/日期 | 人类 2026-12-13（“Release 到 UAT”） |
| scope | order / gateway / storefront-web（AC-61/AC-72/AC-27 关闭批次）；其他服务保持既有 dev 镜像 |
| images | `mall/order:dev` `sha256:a50b97f9…`；`mall/gateway:dev` `sha256:0bf33ade…`；`mall/storefront-web:dev` `sha256:b796b0b9…` |
| migrations | 本批无新增 schema/migration |
| known limitations | 见下；UAT 不是生产安全/容量/值班证明 |

## Gate

| Gate | UAT 结论 |
|---|---|
| AC verified/waiver | **PASS for UAT**：SPEC-0002 baseline + AC-61/72 已验证；AC-27 historical SCOPED + NOWB/LIVE waiver；refund/AI/seckill 按 UAT waiver（见下） |
| build | `go build ./...` PASS；frontend typecheck/build PASS |
| contract/arch | `make contract-check` PASS；proto-guard PASS |
| UAT deploy | order/gateway/storefront-web rollout success；images imported |
| smoke | storefront `/`=200；gateway `/healthz`=200；BFF order review marker：G1 `true/RVW:...`，G2 `false` |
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
