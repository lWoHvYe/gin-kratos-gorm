# PROTO-GEN-01 evidence

| 项 | 值 |
|---|---|
| change_id | `PROTO-GEN-01` |
| 级别 / 风险层 / 阶段 | 实现变更（generated artifact）/ **R2** / 代码 |
| base | `ba7a37a` |
| code HEAD | `e7bd7aa` |
| 依据 | CI run `46495741650`（`444008d`）在 `Generated protobuf is current` 失败；失败 diff 仅为 `CancelIfCreatedReply` 注释排版 |
| 裁决 | pending（独立 R2） |

## 1. 变更

用 CI 同版本生成器重生成 `api/gen/mall/v1/mall.pb.go`：
`protoc-gen-go v1.36.12` / `protoc-gen-go-grpc 1.5.1` / `libprotoc 36.2`。
diff 4 insertions / 9 deletions，全部是 `CancelIfCreatedReply.status` 的注释空行/缩进；无 proto、无业务代码、无行为变化。

## 2. 测试范围（【测试范围】，绑定 `e7bd7aa`）

| 命令 | 结果 | 日志 |
|---|---|---|
| `make proto` + `git diff --exit-code -- api/gen` | **0（生成幂等）** | `checks.txt` |
| `make proto-guard` | **OK（1002 baseline entries）** | `checks.txt` |
| `make lint` | **0 issues** | `checks.txt` |
| `go vet ./...` / `go build ./...` | PASS | `checks.txt` |
| `go test ./...`（无 DSN） | **PASS** | `unit.txt` |

## 3. 未覆盖范围

- 真实 GitHub Actions：本地用同版本生成器与 `make proto` 复现；push 后由 CI 验证。
- 未改 proto 源/生成器版本，无 proto 演进语义。

## 4. 取舍

- 只提交生成物，不改 proto 源或 CI 配置：CI 的 `make proto` 现在幂等。
- 注释排版差异来自生成器输出，不改意义。

## 5. 独立 oracle

- `git diff --exit-code -- api/gen`（幂等）。
- `make proto-guard` 的 1002 baseline entries。
- 生成器版本（本地与 CI 相同的 pinned 版本）。
