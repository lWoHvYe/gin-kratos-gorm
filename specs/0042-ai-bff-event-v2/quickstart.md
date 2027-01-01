# Quickstart: SPEC-0042 消费切片验证指南

前置：`source scripts/dev-env.sh`（Go 离线缓存环境）；前端在 `frontend/` 下 `pnpm install`。

## 1. 后端单点 + 场景 CDC

```bash
source scripts/dev-env.sh
go test ./internal/platform/bff/... -run 'ProxyAIStream|CBSce' -count=1
go test -race ./internal/services/gateway/... ./internal/services/admin/... -run 'AIChat|AI' -count=1
```

预期：v2 帧映射/未知降级（warn+metrics 恰一次、不断流）/终态唯一/mid-stream turn_id 回归全绿；场景 CDC 7/7（harness 经 `go list -m` 读 `contracts/ai@e52bc1c` 模块内 yaml，不依赖 mall-ai 进程）。

## 2. 真实 seam（实现后同 head 连跑两次）

```bash
go test ./internal/platform/bff/ -run 'CBSce|TestProxyAIStream' -count=2   # CDC+帧级 场景双跑（场景测试在 bff 包）
go test ./internal/services/gateway/ -run TestAIChatGatewayToDraftContractGRPCSeam -count=2
```

## 3. 版本闸门

```bash
scripts/check-contracts-ai.sh                 # 默认模式：登记伪版本 e52bc1c → PASS + 披露行（联调分支可绿）
scripts/check-contracts-ai.sh --require-tag   # main-merge 口径：当前伪版本 → FAIL + "合 main 前锁 v1.1.0" 指引（SSE2-AC-11）
```

判定矩阵（research R5）：tag=两模式 PASS；登记伪版本=默认 PASS/require-tag FAIL；其他形态=双 FAIL。脚本自测 fixture 覆盖两形态。

## 4. 前端

```bash
cd frontend
pnpm typecheck && pnpm test          # 两 app + @mall/api：解析/降级/坏帧用例绿
pnpm exec playwright test --config=e2e/playwright.config.ts storefront-ai-context  # v2 route mock 同 head×2
pnpm exec playwright test --config=e2e/playwright.config.ts admin-ai-              # admin v2 剧本
node packages/api/scripts/gen-cb-events.mjs && git diff --exit-code packages/api/src/generated/cb-events.ts  # drift=0（脚本经仓库根 go list 解析模块目录，环境需 Go，N7）
```

预期：typecheck/vitest/build 全绿；E2E 覆盖 v2 工具环、未知类型/坏帧降级 UI、断流提示；生成物与绑定 schema 无 drift。

## 5. 全量回归

```bash
go vet ./... && go test -race ./internal/... -count=1
source scripts/dev-env.sh && scripts/check-contracts.sh   # openapi drift 既有门保持绿
```

## 6. 证据

red 先行截图/输出、双跑记录、guard 用例输出写 `.tmp/review/AI-STREAM-V2-01-consumer/`（不提交）。
