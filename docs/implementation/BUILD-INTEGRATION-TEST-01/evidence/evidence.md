# evidence — BUILD-INTEGRATION-TEST-01（R2）

| 项 | 值 |
|---|---|
| change_id | `BUILD-INTEGRATION-TEST-01` |
| 级别 | 实现变更（构建/Makefile；无生产代码） |
| 风险层 | R2（Plan → Implement） |
| base | `2cd5ea5` |
| head | `a682e89` |
| 结论 | 实现完成，**待独立 R2 审查**；不是 Release |

## G2 / G3

- [x] plan/tasks（G2）已写
- [x] Makefile 步骤（`test-integration:257`）
- [x] 证据绑定 HEAD（`make-step.txt`，-race 1/1）
- [x] 无生产代码/迁移/Spec/ADR
- [x] 已知限制有 owner/expiry

## 变更

```make
	@echo ">> cross-service AC-58 chain (MySQL, two disposable DBs)"
	TEST_MYSQL_DSN="$$($$PWD/scripts/test-dsn.sh "$$TEST_MYSQL_DSN" chain)" $(GO) test -race ./internal/integration -run 'TestAC58' -count=1
```

- 复用既有 `scripts/test-dsn.sh` 约定：基 DSN 必须含 `/mall_integration_test`；
- 不新增 DSN 变量；不改 CI；`test-integration` 顶部缺 DSN 的前置检查保持不变。

## 验证

| 检查 | 结果 |
|---|---|
| 步骤可发现 | `grep -n 'internal/integration' Makefile` → `:257` |
| 步骤可执行 | 用基 DSN → **1 RUN / 1 PASS / 0 SKIP / 0 FAIL**（-race） |
| 无回归 | 其他步骤未改；`make help` 仍列 `test-integration` |

证据：`make-step.txt`。

## 已知限制（owner/expiry）

- 只接线到 `test-integration`；本地/CI 仍需自备 MySQL 与基 DSN（`/mall_integration_test`）。owner `lead`；expiry 2026-12-31。
- 未跑完整 `make test-integration`（其余套件耗时且与本 change 无关），只验证新增步骤。owner `lead`；expiry 2026-12-31。
