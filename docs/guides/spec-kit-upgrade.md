# Spec Kit / DSH 集成升级与模板维护

> 按需读，非规范。适用于升级 `specify` CLI、DSH 集成、bundle，或重新生成模板时。
> 当前基线：`specify 1.5.1`；DSH integration `1.5.1`；preset `gin-kratos-spec 0.5.0`；只保留官方 `speckit`/`bugfix` workflow；bugfix bundle `1.0.3`（workflow `1.0.1` / extension `1.0.2`）。

## 1. 先理解三层，不要混

| 层 | 位置 | 谁维护 | 升级风险 |
|---|---|---|---|
| CLI + 官方模板/脚本 | `~/.local/bin/specify`、`.specify/scripts`、`.specify/templates` | Spec Kit | 会覆盖/漂移 |
| DSH 集成 | `.dsh/skills/speckit-*`、`.specify/integrations/dsh.manifest.json`、`.specify/integration.json` | Spec Kit integration | 会重生成 skills |
| 项目定制 | `.specify/presets/gin-kratos-spec/**`、本仓 core 文件 | 本项目 | 必须保留/重放 |

升级到 1.5.1 并重置模板后，`specify integration status` 应为 **OK**（managed template delta 为 0）。`.specify/.gitignore` 已恢复上游；transient 规则（workflow lock/caches）在根 `.gitignore`，不属于 managed delta。项目规则现在放在 preset 与 workflow overlay，不再改上游 managed 模板。

## 2. 升级前（必须）

1. 工作区干净：`git status --porcelain` 应为空。
2. 建分支/备份：`git switch -c chore/speckit-upgrade-YYYYMMDD`。
3. 记录当前状态：

```sh
specify --version
specify integration status
specify preset list
specify bundle list
sha256sum .specify/templates/*.md .specify/presets/gin-kratos-spec/*
```

4. 导出本地差异，保存到仓库外或临时分支：

```sh
git diff 6ee05df..HEAD -- .specify/templates .specify/presets > /tmp/speckit-local.patch
```

5. 确认当前本地模板/preset delta（见 §5）；不要直接 `--force`。

## 3. 升级 specify CLI

```sh
specify self check
specify self upgrade --dry-run
specify self upgrade
specify --version
specify check
```

- `self upgrade` 只升级 CLI；不会自动处理本项目的模板/集成。
- 要固定版本用 `specify self upgrade --tag vX.Y.Z`。
- 不要用 `pip install -U` / `uv tool upgrade` 绕过 `specify self`，否则安装路径可能与当前 `specify` 不一致。

## 4. 升级 DSH 集成

```sh
specify integration status
specify integration upgrade dsh
```

- 默认是 **diff-aware**：发现本地模板修改会阻断；先看 findings。
- 只有确认已备份/已导出 patch 后，才考虑：

```sh
specify integration upgrade dsh --force
```

- `--force` 会覆盖 modified/unowned 文件，可能冲掉 §5 的本地模板 delta；不要把它当“重试”按钮。
- 升级后检查 `.dsh/skills/speckit-*` 是否重新生成；这些是生成物，不手改。
- `.specify/integrations/dsh.manifest.json` / `speckit.manifest.json` 是工具维护的 hash 清单，不手改；以 `integration status` 为准。

## 5. 本地定制（1.5.1 升级/模板重置后）

- `.specify/templates/*.md` 是上游 1.5.1，managed delta 为 0；不要恢复旧的 4 个模板本地修改。
- 项目规则只放在 `.specify/presets/gin-kratos-spec/**`（preset 0.5.0：spec 只追加 AC/状态所有权/ADR 约定；plan 只追加 ADR/状态/测试约束；tasks 追加测试与 ADR traceability）。项目不覆盖上游 checklist，也不维护自有 workflow/overlay。
- GOV-SPECKIT-REALIGN-01 已收敛本地覆盖：不要重放旧 spec YAML frontmatter/Appendix A、plan 的交付合同或“不走 Phase 0/1”、tasks 垂直切片、checklist 的 author self-check 改写；保留上游 checklist 的 reviewer-owned 语义。
- 后续规则变更优先写在 preset append / workflow overlay / docs；只有确需整文件替换才用 `.specify/templates/overrides/`，不手改 managed core。
- 若升级后 preset 丢失，从 git 历史恢复 `.specify/presets/gin-kratos-spec`；不要改 `.dsh/skills/**` 或 `.specify/integrations/*.manifest.json`。

> 项目不维护自有 workflow。GOV-SPECKIT-REALIGN-01 已移除 `gov-speckit` 及两个项目 overlay；默认使用原生命令逐步执行（见 [spec-guide.md](spec-guide.md)）。需要自动化时使用官方 `speckit`/`bugfix` workflow；高风险独立审查按 [high-risk-review.md](high-risk-review.md) 另行执行，不再由自定义 workflow 强制。若未来确需 overlay，先走治理审批并保持小增量。

原则：**能放 preset/overlay 的放那里，核心模板不写本地 delta**；每次升级后重跑 `specify integration status` 与模板解析。

## 6. 升级 preset / bundle

```sh
specify preset list
# 注意：update 会先删除已安装目录；不要把安装目录本身作为 --dev 来源
tmp=$(mktemp -d) && cp -R .specify/presets/gin-kratos-spec/. "$tmp"/
specify preset update gin-kratos-spec --dev "$tmp"
rm -rf "$tmp"
# 或从发布包：
# specify preset update gin-kratos-spec --from <url>

specify bundle list
specify bundle update bugfix
specify bundle validate
```

- 如果 preset 更新会覆盖本地 append，先备份 `.specify/presets/gin-kratos-spec/`。
- bundle 只更新其贡献的 extension/workflow；不要让它改写 `AGENTS.md`/宪法/Specs。

## 7. 升级后验证

```sh
specify integration status          # 期望只剩已知 delta；不应有 missing/manifest error
specify preset resolve spec-template
specify preset resolve plan-template
specify preset resolve tasks-template
specify preset list
specify bundle validate
git diff --check
```

再检查：

- `specify integration status` 应为 OK（modified 0）；如出现 modified，先查是否误改 managed core；
- `.dsh/skills/speckit-*` 是否齐全；
- `specs/README.md` 仍是唯一 active index；`docs/specs/` 仍只有重定向；
- 新 Spec 模板渲染含项目验收状态表/状态所有权/ADR 约定，仍保留上游 `## Clarifications`；不再含 Author Pre-Check、checklist 覆盖或交付合同字段；
- `specify workflow list` 只列出官方 `speckit`/`bugfix`，没有 `gov-speckit`；`specify workflow overlay list speckit` 无项目 overlay；
- `specify preset resolve spec-template/plan-template/tasks-template` 不含 checklist 覆盖、Clarify 双确认或交付合同字段；
- 不出现 `docs/specs/0001|0002` 的 live normative 引用。

## 8. 回滚

- 升级前已有分支/commit；失败直接 `git switch` 回原分支。
- 已 `--force` 但未提交：`git restore .specify .dsh`；不要手工改 manifest。
- 已提交：revert 升级 commit，保留本地模板 patch。

## 9. 禁止事项

- 不手改 `.specify/integrations/*.manifest.json`。
- 不在 dirty worktree 上 `--force`。
- 不把 `.dsh/skills/**` 当项目源文件修改；如必须改，按本地 delta 记录并在升级后重放。
- 不要把 `docs/guides/**` 当验收依据；checklist 可生成、可提交，由 reviewer/human 判断，`[x]` 不是 AC 状态或实现完成。
