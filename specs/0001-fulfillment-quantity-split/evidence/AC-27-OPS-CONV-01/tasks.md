# tasks — AC-27-OPS-CONV-01

- [x] T1 新增 `TestOpsReplayNowbRearmConvergesToPre`（NOWB ①：REVIEW → re-arm → CANCELLED → PRE → 组关闭；`orders.status` 不变；无 Payment）。
- [x] T2 复用 OPS-P5b：真 consumer/DLQ（D1）与 TCC re-arm 重驱到 PRE/POST（D5）在 HEAD 复跑。
- [x] T3 验证：`go build ./...`、`go vet ./internal/services/order`、定向 4 用例（MySQL+NATS）、order 全包（MySQL+NATS）。
- [x] T4 证据：`evidence.md` 绑定 `8040776`，写【测试范围】【未覆盖范围】【取舍】【KL-1】。
- [x] T5 独立 reviewer T5 补审 **SCOPED-PASS @8040776**（`reviewer-ac27-ops-conv-01`，2026-11-29）；KL-1 待人类接受；AC-27 仍 有引用。
