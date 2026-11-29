# SPEC-FORMAT-01 — R1 审查（Spec 头部格式）

- change_id: `SPEC-FORMAT-01`; 级别: 契约变更; 阶段: Spec; 风险层: R1; 轮次: 1/1
- base: `0a01576`（HEAD）; head: 工作树; 审查者: `rev-spec-format`（独立）; 日期: 2026-11-30
- 结论: **PASS**（仅声明范围；非批准/Release）

## 证据

1. `git diff --unified=0` 三个 Spec 各 `2+/2-`：`specs/0001-fulfillment-quantity-split/spec.md:1,14`、`specs/0002-payment-settlement-admission/spec.md:1,16`、`specs/0003-business-error-codes/spec.md:1,16` 仅将开头 ```yaml 改为 `---`、结尾 ``` 改为 `---`；frontmatter 字段/值、Spec 正文、AC、status、version 无改动。
2. 三个文件均以 `---` 开头，闭合 `---` 在首个 H1 之前；剥离 frontmatter 后 `yaml.safe_load` 成功（12/14/14 键），frontmatter 字节与 HEAD 一致。
3. `specs/sdd-struct-align-01/spec.md`（无 frontmatter）、`.specify/templates/spec-template.md`（`:1-10` 本就为 `---`）、`docs/collab/ac-coverage.tsv` 均不在 `git diff`。
4. 四份指南已统一为“头部统一用 `---` frontmatter（不用 YAML 围栏）”：`docs/checklists/author.md:25`、`docs/guides/spec-writing.md:75`、`docs/guides/mode-prompts.md:85`、`docs/guides/modes.md:86`。`git grep -E "YAML 围栏|沿用目标 Spec|不混用"` 未发现旧指令（唯一他处命中 `docs/adr/0007-...:1488` 的“四事实不混用”无关）。
5. 无代码/工具/测试改动；`git diff --check` exit 0。

## 判定说明

- 版本未升：可接受。变更仅涉及 frontmatter 容器语法，无契约/AC/正文/字段变更；宪法 3“已批准 Spec 不得静默改写”约束内容改写，且 `specs/README.md` 的版本权威未被改动。
- 范围外（不阻断）：工作树另有 `docs/review-tracking.md`（ADR-0014 round 3 台账更新）与未跟踪 `docs/adr/0014-dispute-resolved-group-scope.review.md`，不属本 change 声明范围，未纳入裁决；如与本变更一并提交须拆分。
- 未覆盖：代码/测试/运行时（R1 不适用）；`docs/po/drafts/**` 旧草稿仍用 yaml 围栏，属历史草稿而非 active Spec，不在本范围。
- release_status: **NOT RELEASE**。
