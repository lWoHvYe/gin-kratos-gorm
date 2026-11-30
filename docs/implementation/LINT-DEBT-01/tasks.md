# LINT-DEBT-01 tasks

- [x] T1 关闭 linter 输出上限，枚举真实 210 条
- [x] T2 errcheck 181（base）：Close 显式忽略/无返回值保持原样
- [x] T3 rowserrcheck 20 + sqlclosecheck 9（base）：defer + rows.Err（循环用闭包/helper）
- [x] T4 vet：ac44_test 不再复制含锁 proto
- [x] T5 `make lint` / `go vet` / 全包测试 / evidence
- [ ] T6 独立 R3 审查
