# File ownership

This file records path ownership for changes; it is **not** a permanent agent-role assignment. The default working model is one lead/active writer per change, with subagents used only for independent review, read-only investigation, or truly self-contained low-coupling tasks. Do not create standing "platform agent", "service agent", or other fixed role pipelines merely to parallelize work.

When parallel writing is genuinely needed, use explicit disjoint paths and worktrees/branches, one writer per repo/worktree, and one integrator. Contract or authority ambiguity must be raised to the lead/human instead of being resolved silently.

## Platform/shared paths

- `go.mod`, `go.sum`
- `Makefile`, `.github/**`
- `internal/platform/**`
- `internal/contracts/**`
- `api/proto/**`, `api/gen/**`
- `deploy/compose/infra.yml`, `deploy/compose/services.yml`
- root `README.md`, `docs/contracts.md`, `docs/ownership.md`, `docs/dtm.md`

Changes here need explicit scope and cross-service validation; they must not be silently mixed into a service task.

## Service paths

Each service's owner paths are:

- `cmd/<service>/**`
- `internal/services/<service>/**`
- `migrations/<service>/**`
- `deploy/compose/services.yml` service stanza
- `docs/services/<service>.md`

No writer edits `go.mod`, `internal/platform`, `api/proto`, or another service unless the task explicitly assigns that scope.

## Gateway/admin owner

- `cmd/gateway/**`, `cmd/admin/**`
- `internal/services/gateway/**`, `internal/services/admin/**`

## Infra owner

- `deploy/**` except `infra.yml` owned by platform
- `docs/ops.md` and `docs/runbooks/**`
- observability configs

## Contract changes

- **C-C / business contracts** (`api/` module, business proto/events): authority is this repository. If a service needs a change, report it to the lead/contract owner; the lead or explicitly assigned writer updates the contract, regenerates code, and runs the affected tests.
- **C-A/C-B / AI contracts** (`contracts/ai/` in mall-ai): authority is mall-ai, not this repository. Do not edit AI canonical or C-A/C-B here. If an AI contract change affects gin BFF/frontend, raise it to the workspace root/human and execute this repo's consumer adaptation under a cross-repo brief with the frozen contract version.
- **AI domain canonical specs**: owned by mall-ai; gin specs are historical pointers. C-C and BFF/frontend behavior remain owned here.
