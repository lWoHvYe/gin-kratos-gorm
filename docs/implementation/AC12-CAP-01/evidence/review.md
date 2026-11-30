# review — AC12-CAP-01（R3，代码阶段；R3 1/2）

| 项 | 值 |
|---|---|
| change_id | `AC12-CAP-01` |
| 级别 / 阶段 | 实现变更 / 代码 |
| 风险层 | **R3（作者声明；审查者不降级）** |
| base / head | `5f043ff` / `444008d`（代码 `bb7e55c`；`444008d` 为 evidence docs） |
| Spec / ADR | `specs/0001-fulfillment-quantity-split/spec.md` AC-12（historical）；`specs/0002-payment-settlement-admission/spec.md` AC-50/55；`docs/adr/0007-payment-settlement-admission.md` §5.2 |
| 审查者 | `reviewer-ac12-cap-01`（独立；未参与写作） |
| 裁决 | **FAIL（R3 1/2；1 blocker B1）** |
| 未覆盖 | Order 侧真实准入集成（测试用 fake Order client）；3+ 行/多组部分 captured 组合；比例分摊（设计上不做）；全包 `-race`；Redis（本包不需要） |
| release_status | **NOT RELEASE** |
| AC 位移 | **无**（AC-12 为 SPEC-0001 historical，状态不变；SPEC-0002 AC-50/55 无位移、未改验收表） |

## review_scope

- 代码：`git diff 5f043ff..444008d`，仅 2 个 Go 文件：`internal/services/aftersales/workers.go`（+20）、`internal/services/aftersales/refund_admission_request_test.go`（重写）；其余 4 个文件为 `docs/implementation/AC12-CAP-01/{plan,tasks,evidence/evidence.md,evidence/checks.txt}`。`444008d` 只改 docs（`git diff --name-status` 已核对）；代码 HEAD 为 `bb7e55c`。
- 已读：宪法 v5.0.0、AGENTS v4.4.1、review-task v1.6.1（§3 C4、§5、§6、§9）、`docs/development.md` 全文、台账顶部、SPEC-0001 AC-12/§17、SPEC-0002 AC-50/55、ADR-0007 §5.2、plan/tasks/evidence、`order/refund_composition.go`、`order/refund_admission.go`、`aftersales/{workers,refund_lines,shortage_consumer,settlement,service}.go` 及本包测试。
- 只读；未改代码/测试/plan/evidence；未提交 git。base 用 `git archive 5f043ff` 解到 `.tmp/ac12-base`（不进工作树），HEAD 用当前工作树。

## 1. 独立复跑与事实

环境：仓库内 `.tmp/{bin,gocache,gotmp,modcache,gopath,golangci-cache}`；`GOFLAGS=-mod=readonly GOPROXY=off GOSUMDB=off`；`go1.27.1 darwin/amd64`；`TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/mall_integration_test?parseTime=true&loc=UTC'`；MySQL 3306 可连；包间串行执行。

| # | 检查 | 结果 |
|---|---|---|
| 1 | base `5f043ff`（`.tmp/ac12-base`）单跑 `TestAC12RefundCappedByCapturedRemaining` | **FAIL**：`settlement_integration_test.go:765: UNAVAILABLE: refund queued for retry: FAILED_PRECONDITION: after-sale refund lines exceed the effective amount`；exit 1 —— base 既有失败成立（只读复现） |
| 2 | HEAD `go test -p 1 ./internal/services/aftersales -count=1` | **ok 35.715s，exit 0**（含本包 59 个测试；含 zero/freight hold 测试） |
| 3 | HEAD 聚焦 `TestAC1[0-3]|TestBuildRefundAdmissionRequestCapsLines -v` | **PASS**：CapsLines 3/3 子测试、AC10、AC12、AC11、AC13；3.100s，exit 0 |
| 4 | HEAD 聚焦同集合 `-race` | **ok 4.598s，exit 0**（审查者补跑；作者 evidence 未含 `-race`） |
| 5 | `make lint` / `go vet ./...` / `go build ./...` | **0 issues / exit 0 / exit 0** —— 与 `checks.txt` 一致 |
| 6 | 证据绑定核对 | `checks.txt:1` 为 `HEAD: bb7e55c...`；HEAD 工作树代码与 `bb7e55c` 一致；`444008d` 仅 docs；三节（测试/未覆盖/取舍）齐备，不触发 §5 退回 |
| 7 | base 纯函数测试（`.tmp/ac12-base`，无 DSN） | 5/5 PASS（`TestBuildRefundAdmissionRequest`、`LegacyAmountOnly`、`RejectsOverAmount`、`HoldsUndeterminedFreight`、`NormalizesResponsibility`）—— 证明 HEAD 测试重写删掉了 base 中仍通过的 4 个有效测试 |
| 8 | Redis | 本包测试不依赖 Redis，未跑；作者“本包不需要 Redis”成立 |

## 2. 模型（变更 + 相邻）

| # | 对象 | 所有者 | 触发 | 后置条件 | 权威 | AC |
|---|---|---|---|---|---|---|
| M1 | `AdmitRefundRequest.Lines` / `FreightRefundableCent`（`workers.go:736-781`） | AfterSales | `processRefundTask` 构建正金额准入请求（`workers.go:501`） | 未封顶：`Σline.goods+freight==amount` 原样；`goods>amount`：按 line 顺序封顶到 `amount`，`Σgoods==amount`、`freight=0`；`amount<0` 仍 fail-closed；空 lines 走 amount-only | `effectiveAmountCent`（`workers.go:688-696`） | AC-12 |
| M2 | Payment 实退额 / `after_sale_line_ledger`（`workers.go:592-616`、`:630-665`） | AfterSales | 同一次 `processRefundTask` | `refundCent=min(Σgoods+freight, effective)`；若超封顶再按同一 line 顺序封顶，Payment 金额=refundCent，ledger 按同一组 refunds 记账 | line ledger / Payment | AC-12/10/55 |
| M3 | Order `AdmitRefund` 组成校验（`order/refund_composition.go:39-177`） | Order | M1 请求 | `Σgoods+freight==amount`、逐行 `goods≤remaining`、`freight≤group remaining`；本 change 未改 Order | ADR-0007 §5.2 | AC-50 |
| M4 | 其他调用方 | AfterSales | 零元 / 缺货 / TCC | 零元 `processZeroRefundTask` 直接构造 amount=0 请求（`workers.go:804-830`），不经 M1；缺货 `createSystemRefund` 先 `reserveAmountTx(effective)`，`effective≥Σgoods`，M1 封顶不触发；TCC 由支付侧直接调 Order，不经 AfterSales 本函数 | `refundAdmissionSource`/source | AC-67/51/52 |

**一致性核对（代码 + 复跑）**：

- 两个封顶循环都是 **line 顺序**：`loadRefundLines` 与 `loadItems` 均 `ORDER BY i.line_no, i.id`（`workers.go:703-713`、`service.go:977-981`）。
- `goods>amount` 时 M1 封顶，M2 的 `refundCent` 也等于 `amount`（`effectiveAmountCent` 上限），两者对每行分配相同；`goods≤amount` 时 M1 不封顶，M2 的逐行循环不会削减行金额（因 `Σlines≤refundCent`，每步 `remaining` 不小于后续行）。故 **准入组成 = Payment breakdown = ledger 行金额**。
- AC12 集成断言 Payment `refundAmount[0]==300` 与 line ledger `refunded_amount_cent==300`（`settlement_integration_test.go:767-777`），是 DB 事实 oracle，不依赖实现自述；未发现 over-refund（未退 1000）或 under-refund（未退 0）。
- 未封顶路径（`goods<amount`，freight=amount-goods）代码未改；AC10/11/13 在 HEAD 均 PASS；zero/freight hold 测试在全包 PASS 中执行。
- 调用方审计：`buildRefundAdmissionRequest` 仅被 `refundAdmissionRequest`（`workers.go:697`）和测试调用（`grep` 全仓）；零元/TCC 不复用；缺货路径因预留约束不触发封顶。未发现封顶误伤零元/TCC/缺货。

## 3. Blocker

### B1（blocker；§3 C4 负例/未覆盖路径 + 宪法 10；证据缺口）

- 位置：
  - `internal/services/aftersales/refund_admission_request_test.go:11-73`（新测试只有 3 个 happy path：未封顶 freight=0、单行封顶、两行部分封顶）。
  - 被本 diff 删除/替换的 base 测试：`5f043ff:internal/services/aftersales/refund_admission_request_test.go:11-65`（`TestBuildRefundAdmissionRequest` 的 freight=200 未封顶断言、`LegacyAmountOnly`、`HoldsUndeterminedFreight`、`NormalizesResponsibility`；仅 `RejectsOverAmount` 因本 change 有意改语义而应废弃）。
  - 变更代码：`workers.go:759-774` 的封顶块；其输入边界（amount=0 / 负数 / 多行 remaining 耗尽）没有任何测试。
- 事实（可达性已核对）：
  1. **可达且无断言**：未封顶 `Σgoods<amount` 且 freight>0 的路径（如 `MERCHANT_WAREHOUSE` 且 group freight_share>0 时 `createAfterSale` 的 effective=goods+freight）在 HEAD 无直接测试；base `TestBuildRefundAdmissionRequest`（amount=1200/line=1000/freight=200）已删，现测试唯一“未封顶”用例是 amount=1000/600+400 → freight=0，**没有覆盖 freight>0**。全包集成测试会执行该路径，但 `fakeOrderService` 不检查 `FreightRefundableCent`/`Lines`，不构成断言。
  2. **可达且无断言**：legacy amount-only（`after_sale_items` 无 line 金额/空 lines）走 `buildRefundAdmissionRequest` 的 `len(lines)==0` 早返回（`workers.go:745-747`）；base `LegacyAmountOnly` 已删，HEAD 无直接测试。
  3. **可达但未覆盖 cap 耗尽**：两行用例只测 remaining=200 的部分封顶；`remaining=0` 后后续行 goods 归 0（并保留 quantity）的分配未测。
  4. **不可达/防御性边界未测**：`amount=0` 且有 lines 时，HEAD 封顶循环把全部行置 0、`freight=0` 并**返回成功**（base 同一输入会走 `freight=-goods<0` 失败）；`amount<0` 仍返回错误。审查者核对 `refundAdmissionRequest`（`workers.go:688-700`）与 `effective_amount_cent` 写入点，正常正金额路径中带 items 的行 effective>0，故 amount=0 目前不可达；但该输入语义已被本 change 改变且无测试钉住。
  5. **负例被删**：`HoldsUndeterminedFreight` 断言 `UNDETERMINED`+freight>0 必须拒绝（`workers.go:779-784` 的 fail-closed 守卫）；经 `freightRefundFor` 默认分支，`UNDETERMINED` 在正金额创建时 freight 为 hold、effective=goods（`responsibility.go:246-250`），故该守卫对生产调用是防御性的，但它是该函数唯一的 fail-closed 负例，base 通过、HEAD 仍保留守卫却无测试。按 C4“有 happy path 无负例算缺负例”，本 change 改动的资金路径没有负例，且无人类书面豁免。
- 影响：实现本身在已测范围一致，但高资金路径的 fail-closed/边界证据被本 change 的测试重写删除，且未声明；按宪法 10/review-task §3 C4，高危未覆盖且无人类书面豁免不得 PASS/SCOPED-PASS。
- 关闭判据（满足即关闭，不写怎么改）：
  - HEAD 存在并通过以下测试（或给出等价 oracle）：①未封顶且 freight>0（`Σgoods<amount`，`freight=amount-Σgoods`）；②`amount=0` 且有 lines 的明确期望（fail-closed 拒绝，或经人类批准的“零组成”语义并测试）；③负 amount / 负 goods 被拒绝；④多行封顶到 `remaining=0`（后续行为 0，`Σ+freight==amount`）；⑤空 lines 的 legacy amount-only 不变；⑥`UNDETERMINED`+freight>0 仍拒绝；
  - 任一项不做，须有人类书面豁免（范围/owner/expiry/受影响不变量），并在 evidence §4 如实列明；
  - 修复前会失败的检查：本 review.md §1 #1（base AC12）证明修复前失败；上述边界用例在 HEAD 目前不存在（作者需在 plan 说明为何没有可失败的既有检查，或补测试）。

## 4. 非阻断注记（§9 唯一去向）

- **N1（证据完整性；去向：本 change 修，evidence 文字）**：`evidence.md:9,60` 声称 base `ae5e330`/`5f043ff` 单跑 AC12 FAIL，但 `checks.txt` 只有 HEAD 日志，没有 base 失败日志/ref。审查者已在 `5f043ff` 独立复现（§1 #1），事实成立；建议在 evidence 附该日志或精确 ref（不影响本次事实判定）。
- **N2（记录一致性；去向：本 change 修，plan 文字）**：`plan.md:7` 写 base `ae5e330`，任务书/`evidence.md:7` 写 `5f043ff`；实际代码父提交是 `5f043ff`。不影响评审范围/结果。
- **N3（读模型限制；去向：known limitation，作者声明 + 人类接受）**：封顶把某行 goods 降到 0 或低于其单价时，`processRefundTask` 仍按 item 的全量 quantity 记账（`workers.go:640-665` 的 refunds 循环 + `recordLineRefundTx`），line ledger 可能出现 `remaining_amount_cent>0` 而 `remaining_quantity=0` 的读模型状态；审查者未发现该场景造成订单级 over/under-refund（订单级总额仍受 captured 约束，释放出的额度可由仍有 quantity 的行/新售后承接），但 `plan.md:52`/`evidence.md:64` 的 known limitation 只写“剩余 goods 不在本次退款”，未写 quantity 记账后果；应补齐并交人类接受。
- **N4（文档措辞；去向：本 change 修，plan/evidence 文字）**：`plan.md`/`evidence.md` 称 `buildRefundAdmissionRequest` 为“纯函数”，但新增封顶会原地改写入参 `*pb.RefundLine.GoodsCent`（`workers.go:770`）；当前唯一生产调用方每次新加载 lines，不构成共享状态缺陷，但“pure”描述不再准确。

## 5. 未覆盖范围

- **Order 侧真实准入集成**：AC12 测试用 `fakeOrderService`（`settlement_integration_test.go:199-218`），不对 `Lines/FreightRefundableCent/amount` 做校验；`order.validateRefundComposition` 的真实拒绝/接受路径未在本 change 复跑。作者已在 `evidence.md:45` 披露；本 change 未改 Order，`Σ+freight==amount` 由纯函数测试保证，但 AC-50/55 不因本 change 新增验证。
- **多行/多组 + captured 上限组合**：只有单/双行纯函数用例；3+ 行且 remaining 耗尽、跨组组合未覆盖（作者已披露多组端到端未新增）。
- **比例分摊**：设计上不做（行序封顶，`plan.md:26`），非缺陷。
- **全包 `-race`**：作者未跑；审查者只跑聚焦集合（PASS）；全包 race 未跑。
- **Redis**：本包不需要，未跑（与作者披露一致）。
- **base `ae5e330`**：任务 base 为 `5f043ff`，未重跑 `ae5e330`；LINT-DEBT-01 审查已记录该 base 单跑 AC12 FAIL，与本 change base `5f043ff` 的复现一致。

## 6. 结论

**FAIL（R3 1/2；1 blocker B1，证据缺口）**。实现侧的封顶语义、line-order 一致性、`Σ+freight==amount`、Payment/ledger 300、未封顶路径、AC10/11/13、zero/freight hold、调用方审计均未发现实际代码缺陷；base `5f043ff` 单跑 AC12 FAIL、HEAD 全包/聚焦/`-race` PASS、lint/vet/build 0 均已独立复现。阻断点是本 change 重写纯函数测试时删除了唯一的 fail-closed 负例与未封顶 freight 断言，且未覆盖 amount=0/负值/空 lines/remaining 耗尽，未声明、无人类书面豁免；按 C4/宪法 10 不得 PASS。

`release_status: NOT RELEASE`。AC 位移：无（AC-12 historical 不改；SPEC-0002 AC-50/55 无位移，验收表未改）。

---

# R3 2/2 修复验证 — AC12-CAP-01（`d279a44`；PASS）

| 项 | 值 |
|---|---|
| 轮次 / 裁决 | **R3 2/2 — PASS（0 blocker；B1 关闭）** |
| base / head | `5f043ff` / `55b900c`（本轮代码 `d279a44`；证据 `8516d9d`；`55b900c` 为 round-1 FAIL 台账） |
| 本轮范围 | `git diff 444008d..d279a44`：`workers.go`（+8）、`refund_lines.go`（+25）、`refund_admission_request_test.go`（+87）、`remaining_line_test.go`（+28）；docs `evidence.md`/`plan.md`；`444008d..d279a44` 与 `d279a44..HEAD` 的 `internal/` delta 均已核（后者为空，HEAD 仅 docs） |
| 审查者 | `reviewer-ac12-cap-01`（独立；未参与写作） |
| 未覆盖 | Order 侧真实准入（fake Order）；`ListLineRefunds` 端点/BFF 展示断言；3+ 行/多组 partial captured 组合；比例分摊（设计不做）；全包 `-race`；Redis（本包不需要） |
| release_status | **NOT RELEASE** |
| AC 位移 | **无**（AC-12 historical 不改；SPEC-0002 AC-50/55 无位移、未改验收表） |

## 7. B1 关闭判据逐项核对（全部满足）

| # | 判据 | 证据（HEAD `d279a44`） | 结果 |
|---|---|---|---|
| 1 | 未封顶且 freight>0：`Σgoods<amount`，`freight=amount-Σgoods` | 恢复的 `TestBuildRefundAdmissionRequest`（amount=1200/line=1000/freight=200，`refund_admission_request_test.go:9`） | **PASS** |
| 2 | `amount=0` 且有正行明确期望 | `TestBuildRefundAdmissionRequestRejectsZeroAmountWithLines`（`:142`）+ 代码 `workers.go:759-762` 拒绝；`amount<0` 由 `:738-742` 拒绝 | **PASS（拒绝）** |
| 3 | 负 amount / 负 goods 被拒绝 | `TestBuildRefundAdmissionRequestRejectsNegativeAmount`（`:149`）、`...RejectsNegativeLine`（`:155`）；代码 `workers.go:738`、`:752-756` | **PASS** |
| 4 | 多行封顶到 `remaining=0` | `CapsLines/later_line_capped_to_zero`（amount=300，300+400 → 300+0，`refund_admission_request_test.go:106-115`） | **PASS** |
| 5 | 空 lines 的 legacy amount-only 不变 | 恢复的 `TestBuildRefundAdmissionRequestLegacyAmountOnly`（`:22`）；早返回 `workers.go:745-747` | **PASS** |
| 6 | `UNDETERMINED`+freight>0 仍拒绝 | 恢复的 `TestBuildRefundAdmissionRequestHoldsUndeterminedFreight`（`:43`）+ `NormalizesResponsibility`（`:50`）；守卫 `workers.go:788-791` | **PASS** |
| 7 | 修复前会失败/新语义 oracle | base `5f043ff` 单跑 AC12 FAIL（round 1 复现）；`CapsOverAmount`（`:32`）在 base 会因“拒绝超 amount”失败、HEAD PASS | **PASS** |

**B1 结论：关闭（根因消除）**——被删除的 base 5 个测试已恢复（`CapsOverAmount` 按新语义改写），cap 边界/负例新增，`Σ+freight==amount` 由 `CapsLines` 每例断言；无人类豁免需求。

## 8. 本轮复跑与受影响状态

环境同 round 1（仓库内 `.tmp/*` cache、`GOPROXY=off`、MySQL 3306 串行）。HEAD 工作树代码等于 `d279a44`（`git diff d279a44..HEAD -- internal/` 为空）。

| # | 检查 | 结果 |
|---|---|---|
| 1 | `go test -p 1 ./internal/services/aftersales -count=1` | **ok 35.652s，exit 0**（含全部 60+ 测试；zero/freight hold/AC10/11/12/13 在包内） |
| 2 | 聚焦 `TestAC1[0-3]|TestBuildRefundAdmissionRequest|TestRemainingLineFacts -v` | **PASS 2.535s**：恢复 5 个 + CapsLines 4 子例 + 3 负例 + RemainingLineFacts 5 子例 + AC10/11/12/13 |
| 3 | 同集合 `-race` | **ok 3.653s，exit 0** |
| 4 | `make lint` / `go vet ./...` / `go build ./...` | **0 issues / exit 0 / exit 0** |
| 5 | 证据绑定 | `checks.txt:1` = `HEAD: d279a441...`；`evidence.md` 表格行 HEAD d279a44；`8516d9d` 为 evidence docs、`55b900c` 仅台账；三节齐备 |
| 6 | AC12 金额事实 | `TestAC12RefundCappedByCapturedRemaining` PASS：Payment `refundAmount[0]==300`、line ledger `refunded_amount_cent==300`（`settlement_integration_test.go:767-777` 未改） |
| 7 | 读模型（人类选定“修读模型”） | `remainingLineFacts`（`refund_lines.go:186-196`）：qty≤0 → 0/0；qty>0 时 `linePaid-refundedCent` 负值归 0。`TestRemainingLineFacts` 覆盖 partial/exhausted/nothing/over-refunded/negative 5 例，PASS |
| 8 | `computeLineRefunds` 归一化 | `refund_lines.go:77-80`：`remainingQty==0` 时 `remainingCent=0`；其后 `item.Quantity>remainingQty` 必先报错，故对合法 item 为无行为变化的防御性归一化；全包回归 PASS |
| 9 | 调用方/受影响状态再审计 | `buildRefundAdmissionRequest` 仍仅 `refundAdmissionRequest` 调用；零元 `processZeroRefundTask` 直构 amount=0 请求、TCC 不经本函数、缺货 `reserveAmountTx(effective)` 保证 `effective≥Σgoods`，封顶不触发；未发现新回归 |

**读模型一致性（N3 消失）**：quantity 耗尽时读模型返回 `remaining_quantity=0`、`remaining_amount=0`，与 `computeLineRefunds` 的“qty 耗尽即拒绝”一致；未捕获部分按人类 2026-12-01 决定不可退，0/0 **不隐藏可退金额**（captured 已耗尽；若为其他售后预留后释放，释放额度由仍有 quantity 的行/新售后承接，订单级退款总额仍受 captured 约束）。未发现订单级 over/under-refund。

## 9. N1–N4 状态与残留注记（非阻断）

- **N2 关闭**：`plan.md:7` 已改 base `5f043ff`（LINT-DEBT-01 最终记录）。
- **N4 关闭**：`plan.md`/`evidence.md` §6.1 已声明 `buildRefundAdmissionRequest` 原地修改传入 `lines`；调用方 `loadRefundLines` 每次新建，无共享状态。
- **N3 关闭**：按人类决定修读模型（非 known limitation）；`remainingLineFacts` + `TestRemainingLineFacts` + `computeLineRefunds` 归一化；evidence §7 不再把它列为 known limitation。
- **N1 实质关闭、文字残留**：base `5f043ff` AC12 FAIL 的事实已由审查者 round 1 复现并写入本 review §1；`evidence.md` §6.1 有记录，但仍无原始 base 日志/精确 ref，且 §6 写 `ae5e330`、§6.1 自称“§4 记录”而 §4 未列。非阻断（事实成立、已独立复现），建议作者下一 docs 提交把 §6/§6.1 指针改为 §6 并补 ref。
- **N5（新，非阻断，文档/绑定标签）**：`evidence.md:24` 节标题仍写“绑定 `bb7e55c`”，而 `checks.txt:1` 与 §3 表格行均绑定 `d279a44`；`evidence.md` §2 模型表 R2 未列本轮新增的读模型（`plan.md` R2 已列）。实际证据日志绑定正确，**不构成证据失效/不退回**；建议随 N1 一并改标题/模型表。
- **N6（新，非阻断，注释）**：`refund_lines.go:180-185` 的 `// ListLineRefunds is the read model...` 注释块现在紧贴 `remainingLineFacts`，`ListLineRefunds` 本身失去该 doc 注释；仅文档放置，不影响行为。

以上 N1/N5/N6 均为文字/注释，不要求新一轮；若人类把“证据绑定标签错误”视为证据失效，可按 §5 由作者做一次纯 docs 修正后重绑，但实际日志已绑 `d279a44`。

## 10. 未覆盖范围（本轮）

- **Order 侧真实准入集成**：仍用 fake Order（不校验 `Lines/FreightRefundableCent`）；本 change 未改 Order，`Σ+freight==amount` 由纯函数测试保证；AC-50/55 不因本 change 新增验证。
- **`ListLineRefunds` 端点/BFF 展示**：只有 `remainingLineFacts` 单测，未新增订单详情页/BFF 断言（`evidence.md` §4 已披露）。
- **多行/多组 + captured 上限组合**：纯函数覆盖 1/2 行与后行归零；3+ 行、跨组、多售后交互未覆盖。
- **比例分摊**：设计不做（行序封顶）。
- **全包 `-race`**：作者未跑；审查者聚焦集合 `-race` PASS；全包 race 未跑。
- **Redis**：本包不需要，未跑。
- **base `ae5e330`**：未重跑；任务 base `5f043ff` 的 FAIL 已在 round 1 复现。

## 11. R3 2/2 结论

**PASS（R3 2/2；0 blocker）**。B1 六项关闭判据全部满足（恢复 base 5 测试、CapsOverAmount 新语义、4 个 caps 子例、3 个负例、amount=0/负值拒绝、空 lines/UNDETERMINED 恢复、remaining=0 覆盖）；`go test -p 1 ./internal/services/aftersales` **35.652s PASS**、聚焦 **2.535s PASS**、聚焦 `-race` **3.653s PASS**、`make lint` **0**、`go vet`/`go build` **0**。封顶仍按 line 顺序，`Σ+freight==amount`，AC12 Payment/ledger 300，AC10/11/13 与 zero/freight hold 未回归；读模型 qty 耗尽 → 0/0 且未隐藏可退金额；`buildRefundAdmissionRequest` 调用方未变，零元/TCC/缺货未受误伤。N1/N5/N6 为文字残留（非阻断），未覆盖面已列。

`release_status: NOT RELEASE`。AC 位移：无（AC-12 historical 不改；SPEC-0002 AC-50/55 无位移，验收表未改）。
