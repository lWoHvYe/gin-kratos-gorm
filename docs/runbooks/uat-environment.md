# UAT environment in k3s

A second, isolated UAT stack for production-like validation without touching
the dev `mall`/`mall-data` releases.

| Plane | Namespace | Release |
|---|---|---|
| application | `mall-uat` | `uat` |
| data (MySQL/Redis/NATS) | `mall-uat-data` | `uat-infra` |
| ingress | shared `mall-gateway` | HTTPRoute host `uat.mall.local` |

The app namespace is ambient and uses `mall-waypoint`; the existing gateway is
reused (`ingress.createGateway=false`) so no second node-port/LoadBalancer is
required.

## Install

```bash
kubectl create namespace mall-uat-data
kubectl create namespace mall-uat
kubectl label namespace mall-uat \
  istio.io/dataplane-mode=ambient istio.io/use-waypoint=mall-waypoint --overwrite

helm upgrade --install uat-infra deploy/k8s/charts/infra -n mall-uat-data \
  -f deploy/k8s/charts/infra/values-single-node.yaml \
  -f deploy/k8s/uat/values-infra.yaml --wait --timeout 10m

kubectl -n mall-uat-data exec -i mysql-0 -- mysql -uroot -proot \
  --default-character-set=utf8mb4 < deploy/compose/init/mysql/03-dev-seed.sql
kubectl -n mall-uat-data exec -i mysql-0 -- mysql -uroot -proot \
  --default-character-set=utf8mb4 < deploy/seed/catalog-demo.sql

helm upgrade --install uat deploy/k8s/charts/mall -n mall-uat \
  -f deploy/k8s/charts/mall/values-single-node.yaml \
  -f deploy/k8s/uat/values-mall.yaml --wait --timeout 10m
```

`values-mall.yaml` enables split for this UAT only, enables the optional AI
(mock chat + hash embeddings, per `AI-READY-UAT-01`), and points MySQL/Redis/NATS
at `mall-uat-data`. It uses the dev secret/mock payment profile; it is **not** a
production security profile.

## Access

The shared gateway exposes `uat.mall.local`:

```bash
curl --resolve uat.mall.local:80:10.211.55.29 http://uat.mall.local/healthz
```

For API scripts, port-forward the UAT services:

```bash
kubectl -n mall-uat port-forward svc/gateway 18090:8080 &
kubectl -n mall-uat port-forward svc/admin 18091:8081 &
BASE_URL=http://127.0.0.1:18090 ADMIN_URL=http://127.0.0.1:18091 \
  ./scripts/e2e-phase15.sh
```

## Refresh application images

Build only the services you changed (the Dockerfile selects the binary).
For the full set, use the canonical `make k8s-images IMAGE_REGISTRY=mall IMAGE_TAG=dev`.

```bash
docker build --platform linux/amd64 \
  --build-arg SERVICE=order \
  --build-arg GOPROXY="$(go env GOPROXY)" \
  -t mall/order:dev .
docker build --platform linux/amd64 \
  --build-arg SERVICE=inventory \
  --build-arg GOPROXY="$(go env GOPROXY)" \
  -t mall/inventory:dev .
```

Canonical import to the k3s node (requires SSH key for `root@10.211.55.29`):

```bash
# all images (if you built the full set)
make k8s-import K8S_REMOTE=root@10.211.55.29
# or one image
docker save mall/order:dev | ssh root@10.211.55.29 \
  "k3s ctr -n k8s.io images import -"
```

If SSH to the node is unavailable, import through a short-lived privileged pod
with the host root mounted (same mechanism used for local UAT validation).
**UAT only; never do this on a shared/production cluster.** The loader image
must already exist on the node (use the currently deployed `mall/order:dev`,
and check `kubectl get pod -n mall-uat -l app.kubernetes.io/name=order`). This
fallback cannot bootstrap a fresh cluster; on a fresh node use SSH +
`make k8s-import`.

```bash
kubectl apply -f - <<'YAML'
apiVersion: v1
kind: Pod
metadata: { name: image-loader, namespace: default }
spec:
  restartPolicy: Never
  containers:
    - name: loader
      image: mall/order:dev
      imagePullPolicy: IfNotPresent
      command: ["/bin/sh", "-c", "sleep 3600"]
      securityContext: { privileged: true, runAsUser: 0 }
      volumeMounts: [{ name: host, mountPath: /host }]
  volumes:
    - name: host
      hostPath: { path: / }
YAML
docker save -o /tmp/order.tar mall/order:dev
kubectl wait -n default --for=condition=Ready pod/image-loader --timeout=60s
kubectl cp /tmp/order.tar default/image-loader:/tmp/order.tar
kubectl exec -n default image-loader -- sh -c '
  CTR=$(find /host/home/k3s/data -maxdepth 3 -path "*/bin/ctr" | sort -V | tail -1)
  $CTR -a /host/run/k3s/containerd/containerd.sock -n k8s.io images import /tmp/order.tar'
kubectl delete pod image-loader -n default
```

Then restart only the affected deployments and wait:

```bash
kubectl -n mall-uat rollout restart deployment/order deployment/inventory deployment/pricing
kubectl -n mall-uat rollout status deployment/order deployment/inventory deployment/pricing --timeout=180s
```

`IfNotPresent` plus a same `dev` tag means a pod will not pick up a re-imported
image without this restart. The UAT data plane (`mall-uat-data`) is unchanged.

## Split validation

Create two fresh SKUs instead of relying on demo seed:

```bash
BASE=http://127.0.0.1:18090 ADMIN=http://127.0.0.1:18091 \
  FIXTURE_ENV=/tmp/uat-split-fixture.env ./scripts/create-split-fixture.sh
. /tmp/uat-split-fixture.env
```

`create-split-fixture.sh` creates product A stocked in warehouse 1 and product B
stocked in warehouse 2, then publishes both. Publishing now checks available
stock across all warehouses, not only warehouse 1.

Then run the split checks:

```bash
BASE=http://127.0.0.1:18090 ADMIN=http://127.0.0.1:18091 \
  SPLIT_SKU_A=$SPLIT_SKU_A SPLIT_SKU_B=$SPLIT_SKU_B \
  ./scripts/e2e-warehouse-split.sh
BASE=http://127.0.0.1:18090 ADMIN=http://127.0.0.1:18091 \
  SPLIT_SKU_A=$SPLIT_SKU_A SPLIT_SKU_B=$SPLIT_SKU_B \
  ./scripts/check-split-concurrency.sh
```

Browser:

```bash
cd frontend
WEB_BASE_URL=http://uat.mall.local \
API_BASE_URL=http://127.0.0.1:18090 \
ADMIN_API_BASE_URL=http://127.0.0.1:18091 \
SPLIT_SKU_A=$SPLIT_SKU_A SPLIT_SKU_B=$SPLIT_SKU_B \
pnpm exec playwright test --config=e2e/playwright.config.ts e2e/warehouse-split.spec.ts
```

### Shortage C-end E2E (D-01)

Seed a `NOTIFIED` shortage case for a paid/unshipped order in the UAT order DB
(`mall_order.order_shortage_cases`, `choose_deadline_at` in the future,
`restock_eta` non-empty), then run the storefront spec with that order:

```bash
cd frontend
WEB_BASE_URL=http://uat.mall.local SHORTAGE_ORDER_NO=<order_no> \
  pnpm exec playwright test --config=e2e/playwright.config.ts e2e/shortage.spec.ts
```

Without `SHORTAGE_ORDER_NO` the spec skips; the UAT job must set it (or fail),
otherwise the D-01 browser path is not covered.

### 48h default-refund fixture (AC-30)

`scripts/seed-shortage-default-fixture.sh` rewrites one demo order's G1
shortage case to `RESOLVED_REFUND` / `refund_state=NONE` (the 48h fail-safe
default). The Go integration test owns the worker path; the browser spec
`e2e/shortage-default.spec.ts` owns the C-end visibility. It outputs
`SHORTAGE_DEFAULT_ORDER_NO`; the CI job reads `UAT_SHORTAGE_DEFAULT_ORDER_NO`.

### AUTO_T7 copy E2E (AC-37)

Seed a `shipment_receipts` row with `source='AUTO_T7'` for a shipment whose
`delivery_source` is empty, then run:

```bash
cd frontend
WEB_BASE_URL=http://uat.mall.local AUTO_T7_ORDER_NO=<order_no> \
  pnpm exec playwright test --config=e2e/playwright.config.ts e2e/auto-confirm-copy.spec.ts
```

The page must show `已自动确认收货（无物流轨迹）` and must not contain `已签收`.

### Receipt dispute fixtures (AC-22)

`scripts/seed-receipt-dispute-fixture.sh` selects three demo-owned orders with
fulfillment groups and rewrites dedicated shipments for the AC-22 suite:

- `DISPUTE_ORDER_NO` / `DISPUTE_SHIPMENT_NO`: carrier DELIVERED, in window;
- `DISPUTE_WINDOW_ORDER_NO` / `DISPUTE_WINDOW_SHIPMENT_NO`: DELIVERED 25h ago
  (open must be 422);
- `DISPUTE_POST_RECEIPT_ORDER_NO` / `DISPUTE_POST_RECEIPT_SHIPMENT_NO`:
  `AUTO_T7` receipt CONFIRMED (post-receipt UPHELD trace);
- `DISPUTE_REJECTED_ORDER_NO` / `DISPUTE_REJECTED_SHIPMENT_NO`: REJECTED branch;
- `DISPUTE_ADMIN_ORDER_NO` / `DISPUTE_ADMIN_SHIPMENT_NO`: Admin UI resolve.

It clears old disputes/receipts on those shipments, so it is rerunnable:

```bash
./scripts/seed-receipt-dispute-fixture.sh > /tmp/receipt-dispute-fixture.env
set -a; . /tmp/receipt-dispute-fixture.env; set +a
```

The UAT CI job reads the matching `UAT_DISPUTE_*` variables; `scripts/e2e-uat.sh`
fails fast when they are absent.

### Storefront E2E in CI

`.github/workflows/frontend-e2e.yml` is the manual UAT job. It runs on a
self-hosted runner labelled `uat` and calls `scripts/e2e-uat.sh` (also exposed
as `make e2e-uat`). Configure:

- secrets: `UAT_WEB_BASE_URL`, `UAT_API_BASE_URL`, `UAT_ADMIN_API_BASE_URL`
  (the API URLs can be `kubectl port-forward` endpoints on the runner);
- variables: `UAT_SPLIT_SKU_A`, `UAT_SPLIT_SKU_B`, `UAT_SHORTAGE_ORDER_NO`,
  `UAT_AUTO_T7_ORDER_NO` (seed them as described above).

The wrapper fails fast when any of those is absent; the individual specs also
skip without their fixture so local runs stay usable.

## UAT evidence (2026-11-22)

- fresh `uat-infra` migration job completed; all services healthy;
- `e2e-phase15.sh` passed on UAT;
- split E2E reached `COMPLETED/RECEIVED` with G1/G2;
- UAT Playwright split UI passed (groups rendered, G2 receive -> PARTIALLY_RECEIVED);
- UAT group refund: G2 return/restock/refund, then G1 shipped successfully
  -> `SHIPPED/SHIPPED`, `refund=PARTIAL`;
- UAT admin G2 shipment Playwright passed;
- `scripts/check-split-concurrency.sh` passed: duplicate payment, concurrent
  G1/G2 ship, unshipped G2 refund cancels its draft parcel, G2 refund/ship race
  leaves G1 shippable;
- `scripts/fault-split-uat.sh` passed: Order outage fail-closed, NATS outage
  and Fulfillment outage recovered durable order.paid/auto-shipment flow;
- `scripts/fault-split-worker-uat.sh` passed: after-sales restock worker was
  stopped with a PROCESSING task, restarted, restock converged and G2 reached
  REFUNDED.

## Teardown

```bash
helm uninstall uat -n mall-uat
helm uninstall uat-infra -n mall-uat-data
kubectl delete namespace mall-uat mall-uat-data
```

This deletes the UAT PVCs as well; do not run it if the UAT data is needed.
