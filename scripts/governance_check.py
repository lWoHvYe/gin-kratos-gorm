#!/usr/bin/env python3
"""治理文档客观项检查（GOV-HEALTH-01 01b；checkpoint 0650e37；R2 复审中）。

相对初版脚本的改动：
- 链接：同时按“文件相对”和“仓库根相对”解析；剥 <...>/title/反引号；报行号。
- check ref：只看“测试”类型；跳过 historical；剥反引号、:TestName、:line、::；
  拆分多引用；优先仓库根路径，裸文件名只接受唯一 basename；歧义只告警。
- 硬限：70/75/65（AGENTS 70 是更严格的本仓限；60 未实现）；角色引用监控 A≤130、R3 作者≤200、R3 B≤250，超限仅告警。
- 禁用路径：用 --base 或 BASE_SHA，diff-filter=AMR（允许删除/重命名）；检查 evidence/
  qc-reports/review/threads/MEMORY/ACTIVE.md；checklists 是 Spec Kit 主体可提交；
  git 失败不再静默通过。
- 默认跳过 docs/implementation|collab|lead、*/evidence/、*/qc-reports/、archive、tmp。
"""
import argparse
import os
import re
import subprocess
import sys
import pathlib
from urllib.parse import unquote

ROOT = pathlib.Path(__file__).resolve().parents[1]
FAILS = []
WARNS = []
BASELINE = set()
BASELINE_SEEN = set()

SCAN = [
    "AGENTS.md", "README.md", "Spec.md",
    ".specify/memory/*.md", ".specify/templates/*.md",
    "docs/**/*.md", "specs/**/*.md",
]
EXCLUDE = re.compile(
    r"(docs/archive/|docs/implementation/|docs/collab/|docs/lead/|"
    r"/evidence/|/qc-reports/|\.tmp/|review-tracking[^/]*\.md$)"
)
FORBIDDEN = re.compile(
    r"(^|/)(evidence|qc-reports|review|threads|MEMORY)/|"
    r"(^|/)ACTIVE\.md$"
)
HARD_BUDGET = {
    "AGENTS.md": 70,
    ".specify/memory/constitution.md": 75,
    ".specify/memory/review-task.md": 65,
}
TARGET_BUDGET = {}
CONTEXT_BUDGET = {
    "A": {
        "limit": 130,
        "files": ["AGENTS.md", ".specify/memory/constitution.md"],
    },
    "R3-author": {
        "limit": 200,
        "files": [
            "AGENTS.md", ".specify/memory/constitution.md",
            "docs/guides/r3-flow.md",
            "docs/guides/delivery-contract.md", "docs/guides/preflight-r3-high-risk.md",
            "docs/guides/spec-short-path.md",
        ],
    },
    "R3-B": {
        "limit": 250,
        "files": [
            "AGENTS.md", ".specify/memory/constitution.md",
            ".specify/memory/review-task.md",
            "docs/guides/r3-flow.md",
            "docs/guides/delivery-contract.md", "docs/guides/preflight-r3-high-risk.md",
        ],
    },
}

LINK = re.compile(r"(?<!!)\[([^\]]*)\]\(([^)]+)\)")


def md_files():
    for pat in SCAN:
        for f in ROOT.glob(pat):
            if not f.is_file():
                continue
            rel = str(f.relative_to(ROOT)).replace("\\", "/")
            if not EXCLUDE.search(rel):
                yield f


def md_lines(text):
    """逐行去掉 fenced code block 和 inline code，保留物理行号。"""
    in_fence = False
    for i, line in enumerate(text.splitlines(), 1):
        if line.lstrip().startswith("```"):
            in_fence = not in_fence
            yield i, ""
            continue
        if in_fence:
            yield i, ""
            continue
        yield i, re.sub(r"`[^`]*`", "", line)


def check_links(f, text):
    rel = str(f.relative_to(ROOT)).replace("\\", "/")
    # Upstream template scaffolds use placeholder links such as ./spec.md;
    # they are not repository documentation links until instantiated.
    if rel.startswith(".specify/templates/"):
        return
    for lineno, line in md_lines(text):
        for m in LINK.finditer(line):
            target = m.group(2).strip()
            if target.startswith("<") and target.endswith(">"):
                target = target[1:-1]
            # [x](path "title")；路径本身含空格时应使用 %20
            if " " in target:
                target = target.split()[0]
            target = unquote(target.split("#")[0])
            if not target or re.match(r"^(https?|file|mailto|data):", target, re.I):
                continue
            if target.startswith("/"):
                target = target.lstrip("/")
            candidates = [f.parent / target, ROOT / target]
            if not any(p.exists() for p in candidates):
                key = f"{rel} -> {target}"
                if key in BASELINE:
                    BASELINE_SEEN.add(key)
                    WARNS.append(f"{rel}: 链接失效（baseline）-> {target}")
                else:
                    FAILS.append(f"{rel}:{lineno}: 链接失效 -> {target}")


def table_cells(line):
    return [c.strip() for c in line.strip().strip("|").split("|")]


def extract_paths(cell):
    toks = re.findall(r"`([^`]+)`", cell)
    if not toks:
        toks = re.split(r"[；;、,，]", cell)
    out = []
    for t in toks:
        t = t.strip().strip("`").strip()
        # 去掉 :TestName / :12-34 / :12 / ::
        t = re.split(r"::|:(?:Test[A-Za-z0-9_]+|\d+(?:-\d+)?)", t)[0].strip()
        t = t.lstrip("/")
        if not t:
            continue
        # 只认像文件路径的 token，避免把命令/散文当路径
        if not re.match(r"^(?:[A-Za-z0-9_.-]+/)*[A-Za-z0-9_.-]+\.(?:go|sh|sql|py)$", t):
            continue
        out.append(t)
    return out


_BY_NAME = None


def basename_index():
    global _BY_NAME
    if _BY_NAME is not None:
        return _BY_NAME
    _BY_NAME = {}
    skip_dirs = {".git", ".tmp", "node_modules", ".pnpm-store", "third_party"}
    skip_parts = {"archive", "implementation", "collab", "lead", "evidence", "qc-reports"}
    for dirpath, dirnames, filenames in os.walk(ROOT):
        dirnames[:] = [d for d in dirnames if d not in skip_dirs]
        for name in filenames:
            p = pathlib.Path(dirpath) / name
            rel = p.relative_to(ROOT)
            if any(part in skip_parts for part in rel.parts):
                continue
            _BY_NAME.setdefault(name, []).append(p)
    return _BY_NAME


def resolve_ref(p):
    # 包相对写法：payment/foo_test.go -> internal/services/payment/foo_test.go
    for prefix in ("", "internal/", "internal/services/"):
        if (ROOT / (prefix + p)).exists():
            return True
    if "/" in p:
        return False
    hits = basename_index().get(p, [])
    if len(hits) == 1:
        return True
    if len(hits) > 1:
        WARNS.append(f"check ref 歧义（跳过）-> {p} ({len(hits)} 个同名文件)")
        return True
    return False


def normalize_header(cell):
    """状态 (未验证/...) / 检查类型 (测试/...) -> 状态 / 检查类型."""
    return re.split(r"[(（]", cell.strip().lower(), maxsplit=1)[0].strip()


def check_refs(f, text):
    lines = text.splitlines()
    i = 0
    while i < len(lines):
        if not lines[i].startswith("|"):
            i += 1
            continue
        header = [normalize_header(c) for c in table_cells(lines[i])]
        ref_idx = next(
            (j for j, c in enumerate(header)
             if c == "check ref" or c.startswith("检查引用")),
            None,
        )
        if ref_idx is None:
            i += 1
            continue
        type_idx = next(
            (j for j, c in enumerate(header) if c in ("检查类型", "check type")),
            None,
        )
        status_idx = next(
            (j for j, c in enumerate(header) if c in ("状态", "status")),
            None,
        )
        i += 1
        while i < len(lines) and lines[i].startswith("|"):
            row = table_cells(lines[i])
            if len(row) <= ref_idx or not re.match(r"^\**AC-", row[0]):
                i += 1
                continue
            if type_idx is not None and type_idx < len(row):
                typ = row[type_idx].lower()
                if "测试" not in typ and "test" not in typ:
                    i += 1
                    continue
            if status_idx is not None and status_idx < len(row):
                if "historical" in row[status_idx].lower():
                    i += 1
                    continue
            status = row[status_idx].lower() if status_idx is not None and status_idx < len(row) else ""
            for p in extract_paths(row[ref_idx]):
                if resolve_ref(p):
                    continue
                if any(x in status for x in ("未验证", "historical", "draft", "unverified")):
                    continue  # 计划中的测试，未验证不要求已存在
                if "有引用" in status:
                    WARNS.append(f"{f.relative_to(ROOT)}:{i}: check ref 未落地（有引用）-> {p}")
                else:
                    FAILS.append(
                        f"{f.relative_to(ROOT)}:{i}: check ref 路径不存在 -> {p}"
                    )
            i += 1


def check_context_budget():
    """Advisory context monitoring by role; referenced guides are counted, not free.

    Overruns are warnings (monitoring), not merge blockers. Missing referenced
    files remain failures because the manifest would be structurally wrong.
    """
    for role, spec in CONTEXT_BUDGET.items():
        n = 0
        for rel in spec["files"]:
            path = ROOT / rel
            if not path.exists():
                FAILS.append(f"context {role}: missing {rel}")
                continue
            n += sum(1 for line in path.read_text(encoding="utf-8").splitlines() if line.strip())
        if n > spec["limit"]:
            WARNS.append(f"context {role}: {n} > 监控目标 {spec['limit']}（不阻断）")


def check_budget():
    for rel, limit in HARD_BUDGET.items():
        path = ROOT / rel
        n = sum(1 for l in path.read_text(encoding="utf-8").splitlines() if l.strip())
        if n > limit:
            FAILS.append(f"{rel}: 非空行 ({n}) > 硬限 ({limit})")
        target = TARGET_BUDGET.get(rel)
        if target and n > target:
            WARNS.append(f"{rel}: 非空行 ({n}) > 观察目标 ({target})")


def check_forbidden(base):
    if not base:
        WARNS.append("未提供 --base/BASE_SHA，跳过禁用路径检查")
        return
    r = subprocess.run(
        ["git", "diff", "--name-only", "--diff-filter=AMR", f"{base}...HEAD"],
        capture_output=True, text=True, cwd=ROOT,
    )
    if r.returncode != 0:
        FAILS.append(f"git diff 失败（base={base}）：{r.stderr.strip()[:200]}")
        return
    for p in r.stdout.splitlines():
        if FORBIDDEN.search(p):
            FAILS.append(f"禁用路径出现在 diff: {p}")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--base", default=os.environ.get("BASE_SHA"))
    default_baseline = ROOT / "scripts" / "governance_baseline.txt"
    ap.add_argument(
        "--baseline",
        default=str(default_baseline) if default_baseline.exists() else None,
    )
    args = ap.parse_args()
    if args.base and set(args.base) == {"0"}:
        args.base = None
    if args.baseline:
        bp = pathlib.Path(args.baseline)
        if bp.exists():
            for line in bp.read_text(encoding="utf-8").splitlines():
                line = line.strip()
                if line and not line.startswith("#"):
                    BASELINE.add(line)
        else:
            WARNS.append(f"baseline 文件不存在 -> {bp}")

    for f in md_files():
        text = f.read_text(encoding="utf-8")
        check_links(f, text)
        if f.name == "spec.md":
            check_refs(f, text)
    check_context_budget()
    check_budget()
    check_forbidden(args.base)
    for key in sorted(BASELINE - BASELINE_SEEN):
        WARNS.append(f"baseline 未再失败（可删）-> {key}")

    for w in WARNS:
        print(f"WARN: {w}")
    if FAILS:
        print("\n".join(FAILS))
        print(f"governance-check: FAIL ({len(FAILS)} 项，{len(WARNS)} 警告)")
        sys.exit(1)
    print(f"governance-check: PASS（{len(WARNS)} 警告）")


if __name__ == "__main__":
    main()
