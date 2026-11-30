# PROTO-GEN-01 plan（R2；generated protobuf 与 pinned 生成器同步）

| 项 | 值 |
|---|---|
| change_id | `PROTO-GEN-01` |
| 级别 / 风险层 | 实现变更（generated artifact）/ **R2**（代码/生成物不得 R0/R1） |
| base | `ba7a37a`（AC12-CAP-01 最终） |
| 目标 | 让 CI 的 `Generated protobuf is current` 步骤通过：`make proto` 后用 pinned `protoc-gen-go v1.36.12` / `protoc-gen-go-grpc v1.5.1` / `protoc 36.2` 重新生成的 `api/gen/mall/v1/mall.pb.go` 与提交一致 |
| 依据 | CI run `46495741650`（commit `444008d`）在 `Generated protobuf is current` 失败；diff 仅为 `CancelIfCreatedReply` 注释排版 |

## 变更

仅重新生成 `api/gen/mall/v1/mall.pb.go`：`CancelIfCreatedReply.status` 注释的 `//` 空行/缩进与 pinned 生成器输出对齐（4 insertions / 9 deletions，纯注释）。无 proto 源、无业务代码、无行为变化。

## 非目标

- 不改 `api/proto/**`、不改 proto 版本、不改生成器版本。
- 不改任何业务代码/AC/迁移。

## 检查

| 检查 | 期望 |
|---|---|
| `make proto` 后再 `git diff --exit-code -- api/gen` | 0（生成幂等） |
| `make proto-guard` | OK |
| `go build ./...` / `go vet ./...` / `make lint` | 0 |
| `go test ./...`（无 DSN） | PASS（生成物只影响注释） |

## 已知限制（owner/expiry）

- 无；生成器版本已 pinned 在 CI/本地 `.tmp/bin`。owner `lead`；2026-12-31。
