# Kubernetes build, deploy, migration and HA operations

> Part of the [operations runbooks](README.md). Baseline local guide: [Operations guide](../ops.md).

## Build, test and CI

```bash
make build        # ./bin/<service> for every cmd
make test         # unit tests only; no MySQL/NATS/DTM required
make e2e-phase15  # opt-in B-end/C-end/return E2E; running stack required
make e2e-warehouse-split # opt-in split E2E; two SKUs stocked in two warehouses
make rehearse-c-migration # disposable MySQL: pre-C dumps -> migrate -> restore
make test-migrate-runner # disposable MySQL: FAILED refusal + concurrent lease
make fault-split-uat # UAT only: Order/NATS/Fulfillment outage recovery
make fault-split-worker-uat # UAT only: after-sales worker restart recovery
make alerts-check # structure + positive firing coverage; REQUIRE_PROMTOOL=1 in CI
# UAT install/validation: docs/runbooks/uat-environment.md
make concurrency-phase15 # opt-in one-unit oversell race check
make create-split-fixture # self-seeding two-SKU split fixture (admin API)
make test-integration # per-package DBs derived from TEST_MYSQL_DSN
# base DSN must contain /mall_integration_test; target uses
# mall_integration_<package> via scripts/test-dsn.sh
make fmt-check    # gofmt gate
make vet          # go vet ./...
```

The Dockerfile builds a static binary (`CGO_ENABLED=0`) on
`golang:1.27.5-alpine`, running as UID 10001 on `alpine:3.20` with
`ca-certificates`, `tzdata` and `wget` for healthchecks. A missing `SERVICE`
build argument fails the build with a clear message.

Docker's build does **not** inherit the host `GOPROXY` or HTTP proxy. The
Makefile passes the host `go env GOPROXY` into `k8s-images`; in China the host
usually resolves to `https://goproxy.cn,direct`. Override explicitly if needed:

```bash
GOPROXY=https://goproxy.cn,direct make k8s-images
```

Set `HTTP_PROXY`/`HTTPS_PROXY`/`NO_PROXY` explicitly before `make k8s-images`;
Docker CLI uses them for base-image pulls and the Makefile passes them to build
`RUN` steps (loopback rewritten to `host.docker.internal`). `GOPROXY` is separate.
See [`development.md`](../development.md) §1.2.1. A build that fails at
`auth.docker.io/token` or `golang:1.27.5-alpine` means the daemon proxy did not
take effect, not a Go module proxy problem.

Module and Go-build cache mounts persist across source edits, so an incremental
service rebuild normally reuses dependencies (module download is sub-second;
the changed package and link step remain). `.dockerignore` excludes `.tmp` and
`frontend`, keeping the Go/migrate context small. `docker builder prune` can
reclaim old BuildKit layers if Docker reports a large reclaimable cache.

Building all 14 images in `make k8s-images` is intentionally not the fast path;
rebuild only the services you changed. A first-ever build (or after pruning)
must still download modules and populate the Go build cache.

To keep the Makefile flow and build only selected Go services, override
`SERVICES` on the command line (the target also builds the migrate image once):

```bash
make k8s-images SERVICES="admin gateway"   # gin services; the ai image is built from sibling ../mall-ai (override AI_REPO=...)
make frontend-images   # admin-web + storefront-web; or build just the changed frontend Dockerfile
```

For a single image, the per-service `docker build` commands in the
[UAT runbook](uat-environment.md#refresh-application-images) are the short path.

### Docker Desktop local-build troubleshooting (macOS)

If `docker context ls` shows Docker Desktop but a build fails with
`~/.docker/buildx/activity/...: operation not permitted` (for example in a
sandboxed agent shell), or says `buildx` is missing after you point
`DOCKER_CONFIG` elsewhere, use a writable config that still sees the Docker
Desktop socket and the bundled buildx plugin:

```bash
export DOCKER_CONFIG="$PWD/.tmp/dockerconfig"
mkdir -p "$DOCKER_CONFIG/cli-plugins"
ln -sf /Applications/Docker.app/Contents/Resources/cli-plugins/docker-buildx \
  "$DOCKER_CONFIG/cli-plugins/docker-buildx"
export DOCKER_HOST="unix://$HOME/.docker/run/docker.sock"  # confirm with: docker context ls
DOCKER_BUILDKIT=1 docker build --platform linux/amd64 --build-arg SERVICE=admin -t mall/admin:dev .
```

Without `DOCKER_BUILDKIT=1`, the legacy builder cannot use the Dockerfile's
`RUN --mount=type=cache` steps. This is a local Docker Desktop workaround, not
required for Linux/CI daemons.

## Phase 1.5 end-to-end check

The Phase 1.5 flow exercises the B-end product model (category, brand, SPU,
SKU, images, attributes, publish), C-end search, address book, cart stock
validation, DTM checkout, mock payment, shipment, return tracking, inventory
restock and partial refund projection.

With the Kubernetes stack running:

```bash
kubectl -n mall port-forward svc/gateway 18080:8080 &
kubectl -n mall port-forward svc/admin   18081:8081 &
BASE_URL=http://127.0.0.1:18080 \
ADMIN_URL=http://127.0.0.1:18081 \
make e2e-phase15
```

The script creates uniquely named data on every run (`E2E-<epoch>`), initializes
inventory before publishing, and asserts the refund and stock projections. It
leaves its test data in the database; use `make db-reset` for a disposable
Compose environment.

The complementary concurrency check creates a one-unit SKU and starts two
checkout requests at the same time. Exactly one order may succeed, and the
inventory row must end at `on_hand=1`, `reserved=1`, `available=0`:

```bash
BASE_URL=http://127.0.0.1:18080 \
ADMIN_URL=http://127.0.0.1:18081 \
make concurrency-phase15
```

## Ambient certificate rotation on the test VM

Istio workload certificates are short-lived. If the VM is left running past
their TTL, ztunnel logs show `CertificateExpired` and the ingress gateway
returns 503. Restart the data plane so new certificates are fetched, then
restart the application pods so their in-pod ztunnel proxies reconnect:

```bash
make ambient-recover
```

The script restarts ztunnel/istiod, recreates the waypoint, restarts the ingress
gateway and mall deployments, and waits for `Gateway PROGRAMMED=True`.

### AI model egress

The `ai` service calls DeepSeek and Qwen embedding endpoints over public HTTPS.
`allow-ai-egress` permits public addresses for AI pods only; k3s ignored
port-qualified ipBlock rules in this environment, so it has no port restriction.
Production should use a dedicated egress gateway with domain allow-listing
instead. Model keys live in the `mall-ai-secrets` Secret.

### AI RAG build and ops webhook

AI Pods are load-only: they re-read `ai:rag:current` every `RAG_ALIAS_REFRESH`
(default `1m`) and never embed the catalog. The `ai-rag-build` Job (Helm
`post-install,post-upgrade` hook) and `ai-rag-build-scheduled` CronJob own the
build; both run the same `mall/ai` image with `args: ["rag-build"]`. A current
version newer than `RAG_BUILD_MAX_AGE` (default `24h`) is reused, so hook
retries and repeated upgrades are cheap; `RAG_BUILD_FORCE=true` overrides the
check. A fresh pointer whose index was dropped is treated as stale, so the Job
rebuilds and self-heals pointer drift. Compose runs the one-shot
`ai-rag-build` service. A failed build logs the
error and exits 0 so the optional AI build cannot block a mall release; the
previous `_current` alias keeps serving and the 6-hour CronJob retries. Redis or
configuration errors still fail fast, and a failed build is visible in the Job
log.

The optional ops-brief webhook is authenticated: when
`OPS_BRIEF_WEBHOOK_URL` is set, `OPS_BRIEF_WEBHOOK_SECRET` is mandatory
(>=16 characters) and an unsigned request is refused rather than sent. Each
POST carries `X-Mall-Timestamp`, `X-Mall-Delivery`, `X-Mall-Event: ops.brief`
and `X-Mall-Signature: sha256=<hex HMAC-SHA256(secret, timestamp + "." + body)>`.
Receivers should reject timestamps outside their replay window. A non-2xx
response leaves the day pending so the scheduler retries.

### After draining the namespace

`kubectl -n mall scale deployment --all --replicas=0` also scales the Ambient
waypoint to zero; the mesh then reports `unknown waypoint` and gRPC calls reset.
Restore `deployment/mall-waypoint` to one replica, wait for the `Gateway` to be
`PROGRAMMED=True`, restart ztunnel, then roll the application deployments.

## Production HA profile

The opt-in production profile (Sentinel, NATS cluster, external MySQL) and its
runbook live in [production-ha.md](../production-ha.md). Validate the render with
`make k8s-ha-verify`; it needs no cluster.

## Seckill autoscaling

HPA and PDB manifests are opt-in in `deploy/k8s/charts/mall`:

```yaml
autoscaling:
  seckill:
    enabled: true
    minReplicas: 4
    maxReplicas: 40
    targetCPUUtilizationPercentage: 65
podDisruptionBudgets:
  seckill:
    enabled: true
    minAvailable: 1
```

HPA is a safety net, not a launch plan. Pre-scale the deployment before the
sale; reactive CPU scaling is too slow for a flash crowd. The current
single-node profile leaves these disabled.

## Integration checks

Run the seckill S1/S2/S3 checks against a running stack:

```bash
make seckill-integration
```

These cover activity/stock bucket/warmup, Redis admission/idempotency, and
JetStream order/payment. They are integration checks, not a capacity test.

## A/B settlement migration and production rollout

The dev cluster was migrated on 2026-11-21 with the Helm `mall-migrate` job:
`order/0010_settlement_protocol.sql`, `aftersales/0010_settlement_protocol.sql`,
`inventory/0014_remove_smoke_seed.sql` and `inventory/0015_inventory_operations.sql`.
Before the job, the same migrations were applied to clones of the real
`mall_order`/`mall_aftersales`/`mall_inventory` data and the affected databases
were dumped.

Production order:

1. Take a consistent backup of `mall_order`, `mall_aftersales`,
   `mall_inventory`, `mall_payment` and `mall_fulfillment`.
2. Rehearse the SQL on a clone and record row counts/backfill distributions.
3. Run the migration job before rolling new pods.
4. Roll Order, Payment, Inventory and AfterSales first; then Fulfillment
   (it calls `Order.AuthorizeShipment`); then Gateway/Admin and frontends.
5. Keep the old image digests. The new columns/tables are additive, but
   `after_sales.RECEIVED -> RETURN_RECEIVED` is a one-way data rename: old
   AfterSales code cannot resume new requests after a rollback. The supported
   rollback is restore-from-backup or roll forward; do not invent a down SQL.

UAT/dev use the single `WAREHOUSE_MODE=split` switch; the legacy
`WAREHOUSE_SPLIT_ENABLED`/`WAREHOUSE_ALLOCATION_SHADOW` pair remains supported
for older values files. The production values keep split off.
Phase 4/5/6 now have per-group shipments, permits, returns/refunds and
group-aware storefront/admin UI. The dev single-node values enable split; the
production defaults keep split off because there is no large-scale production
rollout. The [migration/rollback runbook](c-migration-rollback.md)
remains the gate for a future production change window. The disposable dev rehearsal is
`make rehearse-c-migration`; it uses the pre-C dumps in `/tmp/mall-predeploy`
by default.

The AI RAG build is not a release gate by default. `ai-rag-build-scheduled`
runs as a CronJob; `ai.ragBuild.hook=true` opts into the old blocking
post-upgrade Job. Trigger a build manually with:

```bash
kubectl -n mall create job --from=cronjob/ai-rag-build-scheduled ai-rag-build-manual
```
