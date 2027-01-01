# Development environment and test commands

This is the durable entry point for developers running code and tests locally.
It is **not only a code-stage document**: read §1 before any command that uses
Go caches/proxies or writes evidence, including review and governance work.
It is not a session snapshot. Current state is in each Spec §15 (AC) and
ADR Release record
(2026-12-02, GOV-THIN-CORE-01), not current authority. `roadmap-status.md` is a
2026-11-22 roadmap snapshot.

Operations/deployment (compose, Helm, production runbooks) remain owned by
[`ops.md`](ops.md). Use the [runbook index](runbooks/README.md) to pick the
task-specific procedure; UAT is in
[`runbooks/uat-environment.md`](runbooks/uat-environment.md).

## 1. Toolchain and local Go environment

Use the repository-local caches; do not rely on the global Go cache. The
default is **offline** so a build cannot silently change `go.mod`/`go.sum`.

### 1.1 Offline build/test (default)

```bash
cd /Users/lWoHvYe/IdeaProjects/gin-kratos-gorm
source scripts/dev-env.sh
```

`scripts/dev-env.sh` is the single source of truth for these paths: it creates
the canonical directories, prepends `.tmp/bin` to `PATH`, sets the Go cache
variables and keeps the default offline mode (`GOSUMDB=off`,
`GOFLAGS=-mod=readonly`, `GOPROXY=off`). Scripts, Specs and docs must use the
same canonical paths instead of setting their own variants.

A local `make` invocation (outside CI) also injects and creates the same
canonical cache paths automatically, so `make build/test/vet/lint/test-race`
do not depend on the caller having sourced the script; direct `go` commands
still need `source scripts/dev-env.sh`.

| Path | Purpose |
|---|---|
| `.tmp/bin` | prebuilt tools on `PATH` (e.g. `golangci-lint`) |
| `.tmp/gocache` | `GOCACHE`; largest cache (multi-GB after race/builds) |
| `.tmp/modcache` | `GOMODCACHE`; the only module cache |
| `.tmp/gopath` | `GOPATH` for `go install` |
| `.tmp/golangci-cache` | `GOLANGCI_LINT_CACHE` |
| `.tmp/gotmp` | `GOTMPDIR` |

`.tmp/` is gitignored local scratch, not a committed artifact. Keep the Go
caches in the canonical paths above and avoid per-agent variants such as
`gocache2`, `gocache-review`, `go-cache`, `gomodcache`, `modcache2` or
`golangci-lint-cache`; add a new cache path only by changing both
`scripts/dev-env.sh` and this section first. The legacy repo-root `.gocache`
and `.gotmp` paths are not part of this layout. There is no automatic `.tmp`
layout check: CI cannot see `.tmp`, so a local-only whitelist would not gate
anything there.

Go module changes require an explicit decision; `GOFLAGS=-mod=readonly` is
intentional. `GOPROXY=off` is also intentional: it prevents a build/test from
fetching a new module. Do not run `go get`/`go mod tidy` in a normal change.

### 1.2 Tool install (needs a proxy)

`GOPROXY=off` blocks `go install`; override it **only** for a tool install, not
for repository dependencies:

```bash
GOPROXY=https://goproxy.cn,direct GOSUMDB=off \
  GOCACHE="$PWD/.tmp/gocache" GOMODCACHE="$PWD/.tmp/modcache" GOPATH="$PWD/.tmp/gopath" \
  go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0
```

CI uses the same `GOPROXY` (`https://goproxy.cn,direct`) in the lint step. If
you already have the prebuilt binary in `.tmp/bin`, no install is needed.

### 1.2.1 Docker build / image pull proxy

Set the standard proxy environment **explicitly**; do not rely on Docker
Desktop's system-proxy mode.

```bash
export HTTP_PROXY=http://127.0.0.1:7890
export HTTPS_PROXY=http://127.0.0.1:7890
export NO_PROXY=localhost,127.0.0.1,10.211.55.0/24,10.42.0.0/16,10.43.0.0/16,.svc,.cluster.local
export GOPROXY=https://goproxy.cn,direct
make k8s-images
```

- Docker CLI uses `HTTP_PROXY`/`HTTPS_PROXY` for the daemon/base-image pull
  (`golang:1.27.5-alpine`, `alpine:3.20`).
- `make k8s-images` also passes them as build args for `RUN` steps, rewriting
  loopback to `host.docker.internal` so the build container reaches the host
  proxy. `GOPROXY` is passed separately for Go modules.
- Manual build equivalent:

  ```bash
  HTTP_PROXY=http://host.docker.internal:7890 \
  HTTPS_PROXY=http://host.docker.internal:7890 \
    docker build --build-arg SERVICE=order \
      --build-arg GOPROXY=https://goproxy.cn,direct \
      --build-arg HTTP_PROXY=http://host.docker.internal:7890 \
      --build-arg HTTPS_PROXY=http://host.docker.internal:7890 \
      -t mall/order:dev .
  ```

- If `docker pull golang:1.27.5-alpine` still fails, the proxy address is wrong
  for the daemon; check `curl -x "$HTTP_PROXY" https://auth.docker.io/token`.
  The k3s VM pull proxy is separate:
  [`deploy/k8s/install/debian-k3s.md`](../deploy/k8s/install/debian-k3s.md) §2.

### 1.3 Cache size and cleanup

Caches are gitignored (`.tmp/`) and are not part of the repo:

```bash
du -sh .tmp/* 2>/dev/null | sort -h
rm -rf .tmp/gocache .tmp/gotmp .tmp/gopath .tmp/modcache .tmp/golangci-cache
```

A canonical cache directory may be cleared when disk is tight; the next build
is slower and module downloads may need a proxy, but the source tree is
unchanged. Because `.tmp/` is local-only, stray log/probe files there neither
fail CI nor get committed. Clean old change evidence from `.tmp/review/` after
the change closes.

A multi-GB `GOCACHE` is normal for this repo after repeated `go test -race`
and multi-service builds; it is not source size. On 2026-11-30 before cleanup
the local `.tmp` was ~9 GB (`.tmp/gocache` ~6.3 GB) and `.gocache` ~1.4 GB;
after cleanup `.tmp` is ~2 GB (`.tmp/modcache` + `.tmp/bin`); source
`api/ cmd/ internal/ migrations/ specs/` is only a few MB. Clean when it grows
past your disk budget; the next build is slower, not wrong.

### 1.4 Lint

`make lint` runs the full `golangci-lint` baseline and may report existing
hits; `make lint-new BASE_SHA=<sha>` gates only new hits. `make verify` does
not include lint; `make verify-ci` does (BASE_SHA defaults to `origin/main`).
Keep `GOLANGCI_LINT_CACHE` inside `.tmp`.

## 2. Build and unit tests

```bash
go build ./...
go test ./... -count=1
make verify
```

`make verify` runs the normal build/test/contract checks. Do not describe a
retired machine gate as “passed”; G-1…G-4 are manual checklists only.

`make verify` = fmt/vet/test/race/build/arch/dtm/migrations/proto; it does
**not** include lint, Wire/protobuf freshness, the full CI gofmt range,
governance docs checks or integration tests.

`make verify-ci` is the core local gate before commit/push: `ci-fmt` (gofmt
over `cmd internal api/gen`), `vet`, `test` (`go test ./...`, which also
compiles every `cmd` package) and `lint-new`. `lint-new` defaults BASE_SHA to
`origin/main`; fetch first and pass `BASE_SHA=<sha>` explicitly when the base
is not `origin/main`. It is intentionally **not** a mirror of all CI.

Run the remaining checks on demand when touching the relevant area:
`make test-race` (concurrency/shared state), `make wire-fresh` after DI/wire
changes, `make proto-fresh` and `make proto-guard` after `api/proto` changes,
`make api-check` after `api/` changes, `make contracts-ai-check` after
`go.mod` or contract-binding changes, `make migrations-check` after migration
changes, `make dtm-contract` after order/DTM wiring changes, and
`make governance-check` / `make governance-check-test` after docs or checker
changes. `make verify` remains the fuller local bundle (race tests, binary
build and repo guards). Integration tests (MySQL/NATS/Redis), UAT E2E and
govulncheck need external services or the network and stay CI/risk-based;
temporary CI-only failures are acceptable, so do not treat `verify-ci` as
full-CI proof.

## 3. Integration tests (real MySQL / NATS / Redis)

Local compose or port-forwards must be up first; see
[`ops.md`](ops.md). The test DSN is the base; each package derives its own
schema via `scripts/test-dsn.sh`:

```bash
export TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_integration_test?parseTime=true&loc=UTC'
export TEST_NATS_URL='nats://127.0.0.1:4222'
export TEST_REDIS_ADDR='127.0.0.1:6379'
make test-integration
```

Do not point two packages at the same schema when tests DROP/CREATE tables;
use the per-package DB helper. Integration tests skip without
`TEST_MYSQL_DSN`; a SKIP is not a PASS.

For a focused package:

```bash
TEST_MYSQL_DSN="$TEST_MYSQL_DSN" go test ./internal/services/order -count=1
TEST_MYSQL_DSN="$TEST_MYSQL_DSN" go test -race -p 1 ./internal/services/order -count=1
```

## 4. Frontend

```bash
cd frontend
pnpm typecheck
pnpm build
pnpm test:e2e
```

## 5. Migrations

- Applied migration files are immutable (checksum ledger); never edit them.
- Add a **new** migration for schema changes; use `migrations/<service>/NNNN_name.sql`.
- The runner uses a lease/attempt ledger: a failed `0012`-style attempt must be
  repaired explicitly; do not rely on “run Helm again”.
- Validate on a fresh/disposable MySQL 8.4 database, not only inline test DDL.
- The migration scope is per service; check `migrations/<service>/` and the
  service's migration runner.

## 6. Async and environment pitfalls

- Projections are asynchronous (order status, shipment, group refund, stock).
  Poll/await in tests; a single immediate read can be stale.
- Port-forward only after deployments report rolled out.
- Dev/UAT are single-node; do not run 100k/1M RPS.
- Production split stays **off** unless an explicit production rollout decision
  and the ADR-0003 runbook are executed.
- UAT uses the dev secret/mock payment profile; it is not production security.

## 7. Evidence rules

- Bind every test claim to the exact HEAD.
- Money, inventory, permissions and cross-service recovery need `-race` or
  fault-injection evidence; a happy path is not enough.
- AC 只定义行为；旧 Spec 的 AC 验证表已按 ADR-0055 清理，历史记录见 Git。
  Verification responsibility is in Tasks and Review.
- Evidence is proof, not contract: default **not committed**; put it in
  `.tmp/review/<change_id>/` or a PR/CI artifact. Include `【测试范围】` and
  `【未覆盖范围】` while it is live.
- 测试函数/路径、命令、CI 和运行结果留在测试、CI、PR 或 Review；不复制进 AC，
  不要求逐 AC evidence 矩阵。

## 8. Canonical pointers

| Need | Canonical |
|---|---|
| Current behavior / gaps | [canonical inventory](../specs/README.md) 指向的 active Spec 行为/known gaps；验证判断见 Tasks/Review，不读旧 AC 状态当当前结论 |
| Roadmap / deferred work | [`roadmap-status.md`](roadmap-status.md) |
| Contracts | [`specs/`](../specs/), [`adr/`](adr/) |
| Operations baseline / compose | [`ops.md`](ops.md) |
| Task-specific operations runbooks | [`runbooks/README.md`](runbooks/README.md) |
| UAT | [`runbooks/uat-environment.md`](runbooks/uat-environment.md) |
| Session boundary | Spec + tasks + Review 结论 + 人类决定/Release record |

## 9. Governance docs check

```bash
BASE_SHA=<base> make governance-check       # links / AC history mapping / forbidden paths
make governance-check-test                  # checker fixtures
```

- CI runs the same check in `.github/workflows/docs.yml`; `BASE_SHA` comes from the PR base (push: `before`), with `HEAD~1` fallback.
- Mechanical checks only: Markdown relative link existence (anchors are not validated), `supersedes`/AC history/canonical inventory structure, and forbidden paths in the diff when `BASE_SHA` is provided. It no longer parses AC status/check type/check refs.
- All Specs use 2-column behavior AC tables and 3-column supersession history mappings. The checker accepts only 3-column history mappings; the repository test rejects legacy AC tables.
- Scanner scope: current `docs/**` + `specs/**` + AGENTS/README/Spec + `.specify/memory|templates`; it excludes `docs/implementation|collab|lead|archive`, `*/evidence/`, `*/qc-reports/`, `.tmp/`, `review-tracking*`.
- No `BASE_SHA`: forbidden-path check is skipped with a warning; overall checker may still print PASS. Anchors, semantics, and whether verification was actually performed are not covered.
- Passing this check is not review approval: use `/speckit-analyze`, tests, and independent review for semantic judgment.
