# PAY-T5-01 tasks（R2，test-only）

> 范围：`SPEC0002-CUT-01` 的 T5 只补证据。`FEATURE-GAP`/`BLOCKED` 不在本 change。

- [x] T0 审计基线：`docs/implementation/PAY-T5-01/audit.md`（HEAD `6896ced`；E7/T11/F9/B3）
- [x] T1（B0）E 证据绑定：AC-50/51/60/63/65/67/68 复跑 + `evidence_path`
      `ADR: §9`
- [x] T2（B1）AC-43：Callback 同事务 + 租约恢复（CANCELLED 分支=FEATURE-GAP）；AC-57：收货门禁（错误码按 message 承载）
      `ADR: §9`
- [x] T3a（B2a）AC-46 + AC-48：取消/支付 CAS、许可门禁
      `ADR: §9`
- [x] T3b-1（B2b-1）AC-54：整单全退阻断/单组隔离/已发货 refund-only（`398fba2`，2/2 PASS）
      `ADR: §9`
- [x] T3b-2（B2b-2）AC-52：缺货退款（未离仓 CancelIfCreated/已离仓只退款/freight_share 上限）（`190a8f2`）
      `ADR: §9`
- [x] T4（B3）AC-40/53/55：零元/资金投影/对账（证据绑定；无新测试）
      `ADR: §9`
- [x] T5（B4）AC-58/62：争议保留/释放矩阵（证据绑定；KL 保留）
      `ADR: §9`
- [ ] T6 证据矩阵 + `evidence/` 提交，绑定 HEAD
- [ ] T7 独立 R2 审查；Review 更新 §15（作者不标 AC-VERIFIED）

## 停止

任一测试暴露实现缺陷（非断言缺失）→ 停，记 `FEATURE-GAP`；需要新契约/proto → 停，记 PO 问题。
