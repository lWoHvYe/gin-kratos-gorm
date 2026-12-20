#!/usr/bin/env python3
"""治理文档客观项检查：链接、AC check ref、禁用提交路径。

只做机械可判定的事实检查；不衡量语义质量，不替代 analyze、测试或独立审查。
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


def _frontmatter(text):
    m = re.match(r"^---\s*\n(.*?)\n---\s*\n", text, re.S)
    if not m:
        return {}
    out = {}
    for line in m.group(1).splitlines():
        if ":" in line:
            k, v = line.split(":", 1)
            out[k.strip()] = v.strip()
    return out


def _bracket_values(raw):
    """Parse the small JSON-ish supersedes list used by spec frontmatter."""
    raw = raw.strip()
    if raw in ("", "[]", "null", "~"):
        return []
    if raw.startswith("["):
        import json
        try:
            value = json.loads(raw)
        except ValueError:
            return [raw]
        return value if isinstance(value, list) else [raw]
    return [raw]


def _markdown_tables(text):
    lines = text.splitlines()
    i = 0
    while i + 1 < len(lines):
        if lines[i].startswith("|") and re.match(r"^\s*\|?[\s:|-]+\|", lines[i + 1]) and "---" in lines[i + 1]:
            header = table_cells(lines[i])
            rows = []
            i += 2
            while i < len(lines) and lines[i].startswith("|"):
                rows.append(table_cells(lines[i]))
                i += 1
            yield header, rows
        else:
            i += 1


def check_spec_supersession(root=ROOT):
    """Check the small, machine-readable supersedes -> historical AC chain.

    This deliberately does not try to understand prose or review semantic
    correctness; it only checks the table/field pointers required by ADR-0047.
    """
    specs = {}
    for f in sorted(root.glob("specs/*/spec.md")):
        fm = _frontmatter(f.read_text(encoding="utf-8"))
        # Legacy canonical specs (0013/0015/0016/0017/0019-0023) have no
        # frontmatter id; the numeric directory prefix is their stable id.
        sid = fm.get("id")
        if not sid and re.match(r"^\d{4}-", f.parent.name):
            sid = "SPEC-" + f.parent.name.split("-", 1)[0]
        if sid:
            specs[sid] = f
    for f in specs.values():
        text = f.read_text(encoding="utf-8")
        fm = _frontmatter(text)
        if "supersedes" in fm and not fm["supersedes"].strip():
            FAILS.append(f"{f.relative_to(root)}: supersedes 必须是单行 JSON-ish 列表，不能是 YAML block list")
            continue
        supersedes = _bracket_values(fm.get("supersedes", "[]"))
        if not supersedes:
            continue
        rel = f.relative_to(root)
        if "## Change delta" not in text:
            FAILS.append(f"{rel}: supersedes change packet 缺 ## Change delta 表")
        for raw in supersedes:
            m = re.match(r"^(SPEC-\d+)\s+([A-Za-z0-9_.-]*AC[A-Za-z0-9_.-]*)$", str(raw).strip(), re.I)
            if not m:
                FAILS.append(f"{rel}: supersedes 格式无法校验（应为 'SPEC-#### AC-...'）-> {raw}")
                continue
            target_id, old_ac = m.groups()
            target = specs.get(target_id)
            if target is None:
                FAILS.append(f"{rel}: supersedes 目标 spec 不存在 -> {target_id}")
                continue
            target_text = target.read_text(encoding="utf-8")
            target_rel = target.relative_to(root)
            old_status = None
            old_found = False
            history_row = None
            for header, rows in _markdown_tables(target_text):
                is_history = any("被替代 ac" in c.lower() for c in header)
                status_idx = next(
                    (i for i, c in enumerate(header)
                     if c.strip().lower().startswith(("状态", "status"))),
                    None,
                )
                for row in rows:
                    if not row:
                        continue
                    if is_history:
                        if row[0].strip("* ") == old_ac:
                            history_row = row
                        continue
                    if status_idx is None or status_idx >= len(row):
                        continue
                    if row[0].split()[0].split("(")[0].strip("* ") == old_ac:
                        old_found = True
                        old_status = row[status_idx]
            if not old_found:
                FAILS.append(f"{rel}: supersedes 旧 AC 在 {target_rel} 不存在 -> {old_ac}")
            elif old_status is None or "historical" not in old_status.lower():
                FAILS.append(f"{rel}: supersedes 的旧 AC 未标 historical -> {target_id} {old_ac}")
            if history_row is None:
                FAILS.append(f"{rel}: {target_rel} 缺 AC supersession history 行 -> {old_ac}")
                continue
            cells = [c.strip("* ") for c in history_row]
            if len(cells) < 3 or "historical" not in cells[1].lower() or not cells[2]:
                FAILS.append(f"{rel}: AC history 行须为 historical + superseded_by -> {old_ac}")


def check_canonical_inventory(root=ROOT):
    """Check inventory links and the pending-merge owner/expiry obligation."""
    readme = root / "specs" / "README.md"
    if not readme.exists():
        FAILS.append("specs/README.md 不存在，无法检查 canonical inventory")
        return
    text = readme.read_text(encoding="utf-8")
    # Only the inventory section is structural; older index tables are not.
    start = text.find("## Canonical inventory")
    if start < 0:
        FAILS.append("specs/README.md 缺 Canonical inventory 段")
        return
    section = text[start:]
    canonical_seen = False
    for header, rows in _markdown_tables(section):
        if any("canonical spec" in c.lower() for c in header):
            canonical_seen = True
            for row in rows:
                if not row:
                    continue
                m = re.search(r"\]\(([^)]+\.md)\)", row[1] if len(row) > 1 else "")
                if m and not (readme.parent / m.group(1)).exists():
                    FAILS.append(f"specs/README.md: Canonical inventory 链接失效 -> {m.group(1)}")
        if any("canonical 目标" in c.lower() for c in header):
            for row in rows:
                if "pending" in " ".join(row).lower() and ("owner" not in " ".join(row).lower() or "expiry" not in " ".join(row).lower()):
                    FAILS.append("specs/README.md: pending change packet 缺 owner/expiry -> " + (row[0][:80] if row else ""))
    if not canonical_seen:
        FAILS.append("specs/README.md: Canonical inventory 未找到 Canonical spec 表")


def check_spec_authority(root=ROOT):
    check_spec_supersession(root)
    check_canonical_inventory(root)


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
    args = ap.parse_args()
    if args.base and set(args.base) == {"0"}:
        args.base = None

    for f in md_files():
        text = f.read_text(encoding="utf-8")
        check_links(f, text)
        if f.name == "spec.md":
            check_refs(f, text)
    check_forbidden(args.base)
    check_spec_authority()

    for w in WARNS:
        print(f"WARN: {w}")
    if FAILS:
        print("\n".join(FAILS))
        print(f"governance-check: FAIL ({len(FAILS)} 项，{len(WARNS)} 警告)")
        sys.exit(1)
    print(f"governance-check: PASS（{len(WARNS)} 警告）")


if __name__ == "__main__":
    main()
