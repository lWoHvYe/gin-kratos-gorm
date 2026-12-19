# LINT-BASELINE-01 binding

| 项 | sha |
|---|---|
| code head（工具/CI/配置） | `221ec806980519f018582a02a77a78f27dc77436` |
| evidence/docs head（本目录 rebind） | `85a4e9e` |
| pre-C5 base（new-hit gate） | `01b2db13230620c6698dc9e7bf1c943412f8ff25` |

- baseline/lint 日志绑定 **code head 221ec80**；`85a4e9e` 只改 docs/evidence，不改代码/配置，所以代码绑定仍是 221ec80。
- `lint-baseline.txt`/`version.txt`/`lint-new.txt` 的 `HEAD:` 行是 code head 221ec80，不是 evidence commit 85a4e9e；不再声称“baseline 头 HEAD=85a4e9e”。
- new-hit gate 用 pre-C5 base `01b2db1`，0 issues；CI 未实跑。
