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
go test ./internal/services/gateway/ -run TestAIChatGatewayToDraftContractGRPCSeam -count=2
go test ./internal/services/gateway/ -run 'CBSce|V2' -count=2
```

## 3. 版本闸门

```bash
scripts/check-contracts-ai.sh            # 联调分支（pseudo-version）应 PASS-on-feature-branch/FAIL-on-main 判定并给出指引
scripts/check-contracts-ai.sh --require-tag   # 模拟 pre-main：当前 pseudo-version → FAIL + 指引（SSE2-AC-11 测试形态）
```

预期：guard 对 `-0.` pseudo-version/replace FAIL；对 `v1.1.0` 形态 PASS（脚本自测用例）。

## 4. 前端

```bash
cd frontend
pnpm typecheck && pnpm test          # 两 app + @mall/api：解析/降级/坏帧用例绿
pnpm exec playwright test --config=e2e/playwright.config.ts storefront-ai-context  # v2 route mock 同 head×2
pnpm exec playwright test --config=e2e/playwright.config.ts admin-ai-              # admin v2 剧本
node packages/api/scripts/gen-cb-events.mjs && git diff --exit-code packages/api/src/generated/cb-events.ts  # drift=0
```

预期：typecheck/vitest/build 全绿；E2E 覆盖 v2 工具环、未知类型/坏帧降级 UI、断流提示；生成物与绑定 schema 无 drift。

## 5. 全量回归

```bash
go vet ./... && go test -race ./internal/... -count=1
source scripts/dev-env.sh && scripts/check-contracts.sh   # openapi drift 既有门保持绿
```

## 6. 证据

red 先行截图/输出、双跑记录、guard 用例输出写 `.tmp/review/AI-STREAM-V2-01-consumer/`（不提交）。
