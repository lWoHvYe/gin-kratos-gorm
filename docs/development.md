# Development environment and test commands

This is the durable entry point for developers running code and tests locally.
It is **not only a code-stage document**: read §1 before any command that uses
Go caches/proxies or writes evidence, including review and governance work.
It is not a session snapshot. Current state is in each Spec §15 (AC) and
ADR Release record; `review-tracking.md` is a **retired historical ledger**
(2026-12-02, GOV-THIN-CORE-01), not current authority. `roadmap-status.md` is a
2026-11-22 roadmap snapshot.

Operations/deployment (compose, Helm, production runbooks) remain owned by
[`ops.md`](ops.md); UAT is in
[`runbooks/uat-environment.md`](runbooks/uat-environment.md).

## 1. Toolchain and local Go environment

Use the repository-local caches; do not rely on the global Go cache. The
default is **offline** so a build cannot silently change `go.mod`/`go.sum`.

### 1.1 Offline build/test (default)

```bash
cd /Users/lWoHvYe/IdeaProjects/gin-kratos-gorm
mkdir -p "$PWD/.tmp/gotmp" "$PWD/.tmp/gopath" "$PWD/.tmp/gocache"
export PATH="$PWD/.tmp/bin:$PATH"
export GOCACHE="$PWD/.tmp/gocache"
export GOTMPDIR="$PWD/.tmp/gotmp"
export GOMODCACHE="$PWD/.tmp/modcache"   # 与 scripts/drill-ops-replay.sh 一致
export GOPATH="$PWD/.tmp/gopath"
export GOLANGCI_LINT_CACHE="$PWD/.tmp/golangci-cache"
export GOSUMDB=off GOFLAGS=-mod=readonly GOPROXY=off
```

| Path | Purpose |
|---|---|
| `.tmp/bin` | prebuilt tools on `PATH` (e.g. `golangci-lint`) |
| `.tmp/gocache` | `GOCACHE`; largest cache (multi-GB after race/builds) |
| `.tmp/modcache` | `GOMODCACHE` used by the scripts; `.tmp/gomodcache` is an ad-hoc variant, do not fill both |
| `.tmp/gopath` | `GOPATH` for `go install` |
| `.tmp/golangci-cache` | `GOLANGCI_LINT_CACHE` |
| `.tmp/gotmp` | `GOTMPDIR` |
| `.gocache` | legacy cache; removed 2026-11-30; safe to delete if no process uses it |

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

Docker Desktop's daemon proxy and the **build-time** proxy are different; do not
rely on the Docker Desktop setting for build `RUN` steps.

Docker Desktop is currently on `ProxyHTTPMode=system` (with empty override
fields) on this host. That is **not** an explicit daemon proxy; a build can still
fail at `auth.docker.io/token` or a `FROM` pull even though the host browser uses
the system proxy. Set it explicitly:

- **Docker Desktop → Settings → Resources → Proxies → Manual**:
  - HTTP: `http://host.docker.internal:7890`
  - HTTPS: `http://host.docker.internal:7890`
  - Exclude: `localhost,127.0.0.1,10.211.55.0/24,10.42.0.0/16,10.43.0.0/16,.svc,.cluster.local`

  Then `docker pull golang:1.27.5-alpine` must succeed before `make k8s-images`.
  This is the daemon/base-image path; build args cannot replace it.

- **Build-time proxy (explicit)**: pass it to the build so Go modules/git inside
  `RUN` use it. `make k8s-images` does this when `DOCKER_PROXY` is set:

  ```bash
  DOCKER_PROXY=http://host.docker.internal:7890 \
  GOPROXY=https://goproxy.cn,direct \
    make k8s-images
  ```

  Manual equivalent:

  ```bash
  docker build --build-arg SERVICE=order \
    --build-arg GOPROXY=https://goproxy.cn,direct \
    --build-arg HTTP_PROXY=http://host.docker.internal:7890 \
    --build-arg HTTPS_PROXY=http://host.docker.internal:7890 \
    --build-arg NO_PROXY=localhost,127.0.0.1,.svc,.cluster.local \
    -t mall/order:dev .
  ```

  `host.docker.internal` is Docker Desktop; on Linux use the bridge gateway/host
  IP. `GOPROXY` only covers Go modules; `HTTP_PROXY`/`HTTPS_PROXY` cover other
  build downloads.

- **`FROM` base image pulls** are performed by the Docker daemon, not by build
  args. `--build-arg HTTP_PROXY` cannot fix `golang:1.27.5-alpine` pull failures.
  Either configure the daemon proxy, pre-pull the base image, or load it from a
  proxy-aware pull. Example with `skopeo`/`crane` (if installed):

  ```bash
  HTTPS_PROXY=http://127.0.0.1:7890 \
    crane pull golang:1.27.5-alpine /tmp/golang-1.27.5.tar
  docker load -i /tmp/golang-1.27.5.tar
  ```

  Setting Docker Desktop to Manual only covers the daemon pull; it is not a
  substitute for the explicit build args above. Conversely, build args do not
  make `FROM` pulls work.

- **k3s VM pull proxy** is separate: see
  [`deploy/k8s/install/debian-k3s.md`](../deploy/k8s/install/debian-k3s.md)
  §2 (`mihomo` on `127.0.0.1:7890`).

### 1.3 Cache size and cleanup

Caches are gitignored (`.tmp/`, `.gocache/`) and are not part of the repo:

```bash
du -sh .tmp/* .gocache 2>/dev/null | sort -h
GOCACHE="$PWD/.tmp/gocache" go clean -cache       # 清 Go build cache
rm -rf .tmp/gopath .tmp/modcache .tmp/gomodcache  # 清已装工具/模块（下次重下）
rm -rf .gocache                                    # legacy；确认无进程使用再删
```

A multi-GB `GOCACHE` is normal for this repo after repeated `go test -race`
and multi-service builds; it is not source size. On 2026-11-30 before cleanup
the local `.tmp` was ~9 GB (`.tmp/gocache` ~6.3 GB) and `.gocache` ~1.4 GB;
after cleanup `.tmp` is ~2 GB (`.tmp/modcache` + `.tmp/bin`); source
`api/ cmd/ internal/ migrations/ specs/` is only a few MB. Clean when it grows
past your disk budget; the next build is slower, not wrong.

### 1.4 Lint

`make lint` runs the full `golangci-lint` baseline and may report existing
hits; `make lint-new BASE_SHA=<sha>` gates only new hits. `make verify` does
not include lint. Keep `GOLANGCI_LINT_CACHE` inside `.tmp`.

## 2. Build and unit tests

```bash
go build ./...
go test ./... -count=1
make verify
```

`make verify` runs the normal build/test/contract checks. Do not describe a
retired machine gate as “passed”; G-1…G-4 are manual checklists only.

`make verify` = fmt/vet/test/race/build/arch/dtm/migrations/proto; it does
**not** include lint or integration tests. Full CI additionally runs lint,
integration (MySQL/NATS/Redis), proto/migration guards and govulncheck. B must
choose checks by risk layer, not treat `make verify` as full CI.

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
- AC-REF is not AC-VERIFIED; AC 状态见
  [`SPEC-0002 §15`](../specs/0002-payment-settlement-admission/spec.md#15-验收状态表)。
- Evidence is proof, not contract: default **not committed**; put it in
  `.tmp/review/<change_id>/` or a PR/CI artifact. Include `【测试范围】` and
  `【未覆盖范围】` while it is live.
- AC check refs point to test/contract/metric/oracle, not to evidence logs.

## 8. Canonical pointers

| Need | Canonical |
|---|---|
| Current state / gaps | 各 active Spec 验收表（0002 §15/§15.2；0013/0015/0016 各自）+ ADR Release record |
| Roadmap / deferred work | [`roadmap-status.md`](roadmap-status.md) |
| Contracts | [`specs/`](specs/), [`adr/`](adr/) |
| Architecture baseline | [`architecture-baseline.md`](architecture-baseline.md) |
| Operations / compose / Helm | [`ops.md`](ops.md) |
| UAT | [`runbooks/uat-environment.md`](runbooks/uat-environment.md) |
| Session boundary | Spec §15 + ADR Release record；旧 ledger 为 historical |

## 9. Governance docs check

```bash
BASE_SHA=<base> make governance-check       # links / test check refs / budgets / forbidden paths
make governance-check-test                  # checker fixtures
```

- CI runs the same check in `.github/workflows/docs.yml`; `BASE_SHA` comes from the PR base (push: `before`), with `HEAD~1` fallback.
- Historical broken links are baselined in `scripts/governance_baseline.txt`; fix the link or delete its entry when resolved.
- `AGENTS.md` non-empty budget: hard limit 70 (constitution permits AGENTS 100; local stricter); 60 is not implemented.
- Check refs are only enforced for **test** rows; `未验证`/`historical` are skipped, `有引用` warns, `已验证` fails（但同名 basename 歧义只 warning，不保证绝对失败）。
- Scanner scope: current `docs/**` + `specs/**` + AGENTS/README/Spec + `.specify/memory|templates`; it excludes `docs/implementation|collab|lead|archive`, `*/evidence/`, `*/qc-reports/`, `.tmp/`, `review-tracking*`. Check refs are parsed only in `spec.md`.
- No `BASE_SHA`: forbidden-path check is skipped with a warning; overall checker may still print PASS. Anchors are not validated; contract/metric/oracle refs are skipped.
- Check refs recognize only `检查引用`/`check ref`; SPEC-0016 `planned ref` and mode-card/copy paths are not covered.
- Baseline is an allowlist; add a new entry only after B 核对 + 人类批准. New-branch push uses `HEAD~1` fallback, so a cumulative range is left to PR; GitHub has not been run yet.
