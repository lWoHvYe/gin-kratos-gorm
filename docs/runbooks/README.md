# Operations runbooks

[Operations guide](../ops.md) is the baseline for the local Compose stack.
Use this index for task-specific procedures that were previously buried in the
same large guide.

| Task | Runbook |
|---|---|
| Docker / Kubernetes builds, deploy, UAT verification, HA, scaling, migration and rollout | [Kubernetes build, deploy, migration and HA operations](k8s-build-deploy.md) |
| Install or refresh the shared UAT stack (incl. image import) | [UAT environment](uat-environment.md) |
| Fulfillment settlement consumer switch and its rollout guardrails | [Payment settlement consumer switch](payment-settlement-switch.md) |
| Refund review queue, SLAs and settlement/refund alert routing | [Payment refund review queue and alerts](payment-refund-review.md) |
| Manual payment operations (DLQ replay, NOWB re-arm/abandon, D1–D11 drills) | [Payment manual ops runbook](payment-manual-ops.md) |
| Production payment startup fail-fast, old-instance rollout and real-provider boundary | [Payment production startup validation](payment-production-validation.md) |
| Legacy PAID resolution queue (T2.4) | [Legacy PAID resolution queue](legacy-paid-queue.md) |
| Metrics, dashboards, alert checks, split/after-sales observability | [Observability, metrics and alert routing](observability.md) |
| C-migration and rollback rehearsal | [C migration rollback](c-migration-rollback.md) |
| Seckill qualification recovery, DLQ replay and legacy audit | [Seckill qualification recovery operator runbook](seckill-qualification-recovery.md) |
| Seckill activity `per_user_limit` legacy audit and single-item disposition | [Seckill per_user_limit audit and disposition runbook](seckill-per-user-limit.md) |

The moved sections keep their original heading names so old section links can
be found. References of the form `docs/ops.md:NNN` predate this split; use the
task column above (or search the repository for the quoted heading) to locate
the current runbook.

The baseline [Operations guide](../ops.md) keeps prerequisites, Compose quick
start, configuration, database lifecycle, startup order, DTM basics,
promotion/coupon checks, ingress, troubleshooting and security notes. Its
Prerequisites -> File map also lists `docs/runbooks/`.
