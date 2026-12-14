# Delivery contract（规范性引用）

> 本文件由 `AGENTS.md` §0 引入，是 AGENTS §8 的执行细则；与宪法/AGENTS 冲突时以二者为准。

## WIP 与 outcome

- 一个作者一个 active change；`next outcome`/`done_when` 由人类或人类书面指定的非作者 lead 确认（或 AC 客观决定）；只有 blocker 可插队，且写阻塞哪个 outcome。
- 只做 outcome/blocker；follow-up（索引/格式/文档/边角测试/额外重构）记录但不做、不计进度；升 blocker 须人类/reviewer 书面；不得拆同一 outcome 规避上限，拆分需非作者批准。

## 审计与时间盒

- 人类或书面指定的非作者 lead 在 1-turn checkpoint 看 diff 是否缩小 outcome 差距（代码/测试/接线），记 `.tmp/review/<change_id>/PROGRESS.md`（不提交）；不采用作者自报。
- 时间盒：R0/R1 1 turn；R2 1–2；R3 2–3、上限 4；R2 连续 2 turn 无代码/测试 → 停；R3 超 3 turn 无 caller switch → 人类；任何 2 turn 只有边角 → 停；到上限/无人类裁决默认停/降级；>2 服务/3 AC 组需人类例外，否则拆。
- 看“到首个有效代码/测试的 turn”和“outcome 差距是否缩小”，不只看 turn 数。

## 暗发布与 2-FAIL

- 暗发布：默认关、无用户路径、下一批切换允许；B 核验无用户路径；半接线线上可达不算完成。
- 2-FAIL：人类一次裁决；无裁决默认停/缩范围；重开最多 1 次；不自动 reset。
- 代码 B 首个 `design` blocker 的冻结/重计划规则见 `docs/guides/r3-high-risk.md`。
