# Observability, metrics and alert routing

> Part of the [operations runbooks](README.md). Baseline local guide: [Operations guide](../ops.md).

## Observability

Core metrics are exposed by each service on `/metrics`; Prometheus scrapes:

- the gRPC services on `9101`–`9111` (including seckill and ai);
- the gateway/admin BFFs on `8080`/`8081`;
- DTM on `dtm:36789/api/metrics`;
- NATS on `nats:8222/metrics`;
- itself on `localhost:9090`.

Gateway/admin expose `/metrics` on their HTTP port next to `/healthz`.

```bash
make run-observability
# Prometheus http://localhost:9090
# Grafana    http://localhost:3000  (admin/admin by default)
```

Grafana provisions Prometheus (default) and Tempo datasources. Tempo is
optional and is not started by `make run-observability`; enable it with:

```bash
docker compose -f deploy/compose/infra.yml -f deploy/compose/services.yml \
  --profile tracing up -d tempo
```

The Go services now export OTLP spans when `OTEL_EXPORTER_OTLP_ENDPOINT` is set
(for example `tempo:4317` with the tracing profile above). Sampling defaults to
100%; set `OTEL_TRACES_SAMPLER_ARG` (0–1) to reduce it. Instrumented hops:

- HTTP (both BFFs) and gRPC servers/clients;
- SQL statements through `otelsql` (each query is a child span);
- NATS publishes carry `traceparent` in the message headers and durable
  consumers continue the trace.

Asynchronous events keep the trace: `outbox.Append` stores the producing
`traceparent` on the row, the relay opens a producer span linked to it, and the
consumer continues from the message header. DTM transactions carry the context
in `BranchHeaders`, which DTM forwards to every saga/TCC branch call.

With the endpoint empty the tracer stays a no-op, so local runs need no
collector. The database pool is exported regardless of tracing:

```text
mall_db_pool_open_connections / in_use / idle / max_open
mall_db_pool_wait_count_total / wait_duration_seconds_total
```

CORS only reflects origins listed in `CORS_ALLOWED_ORIGINS`; unset means no
cross-origin browser access (same-origin and server-side calls are unaffected).
Request bodies are capped at 1 MiB and `page` is capped at 1000 per call.

The outbox relay claims batches under a lease (20 rows; 4-minute lease) and
exports `mall_outbox_pending_events` / `mall_outbox_oldest_pending_seconds` and publishes outside the
database transaction. Failures back off exponentially, dead-letter after 20
attempts (`mall_outbox_dead_lettered_total`), and terminal rows are pruned after
7 days; dead-letter rows are first copied to `outbox_dead_letters` so payloads
remain auditable.

Durable consumers share one policy (`internal/platform/consumer`): a 10s
per-message timeout, bounded retries, and dead-lettering to `<subject>.dlq`
after `MaxDeliver`. Outcomes are counted by
`mall_consumer_messages_total{subject,result}`. Inspect/replay a DLQ only after
confirming the business state and the handler's idempotency:

```bash
nats -s nats://nats:4222 stream info MALL
nats -s nats://nats:4222 consumer info MALL <durable>
nats -s nats://nats:4222 sub shop.order.paid.v1.dlq --limit 1
```

Logs are JSON (`slog`) on stdout and are capped by the compose `json-file`
driver (10 MB × 3 per container):

```bash
docker compose -f deploy/compose/infra.yml -f deploy/compose/services.yml logs -f --tail=200 order
```

## Business metrics

Each service exposes `/metrics` from the default Prometheus registry:

- `mall_http_requests_total{method,path,status}` — BFF traffic.
- `mall_http_request_duration_seconds{method,path}` — BFF latency histogram.
- `mall_outbox_published_total` — successfully published outbox events.
- `mall_outbox_publish_errors_total` — publish failures pending retry.
- Plus Go/process metrics from the Prometheus client.

Suggested alerts: outbox error rate, outbox publish stall, HTTP 5xx ratio, and
order/payment readiness failures.

## Split/after-sale observability

The after-sales worker exports:

- `mall_aftersale_restock_backlog`
- `mall_aftersale_restock_oldest_seconds`
- `mall_aftersale_refund_backlog`
- `mall_aftersale_refund_oldest_seconds`

Alert when backlog is non-zero for longer than the restock/refund SLO or when
the oldest task age grows without draining. The rules live in
`deploy/compose/observability/alerts.yml`. `make alerts-check` runs the
structural registry and, when Docker is available, `promtool test rules` in a
disposable Prometheus image. `REQUIRE_PROMTOOL=1` makes promtool mandatory
instead of falling back to structural-only; the **Alerts** CI workflow sets it
and pins `v2.54.1` to match the deployed Prometheus. `alerts_test.yml` currently
firing-tests all 23 rules in `alerts.yml`, and the structural registry in
`scripts/check-alerts.sh` covers all 23 with expected expression, `for` and
severity. The check also fails when a rule has no positive firing test (an
empty `exp_alerts` alone does not count), when an unknown alertname appears in
the tests, or when a registered expectation drifts. These are durable task queues, not status scanners.
