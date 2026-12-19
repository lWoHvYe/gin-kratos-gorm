#!/usr/bin/env python3
"""Check changed files against the delivery contract's plan allowed/forbidden paths.

Usage:
    python3 scripts/check_allowed_paths.py <plan.md> --base <sha> [--head <sha>]
    python3 scripts/check_allowed_paths.py <plan.md> --base <sha> --files a b

Without --head (or with --head WORKTREE) this checks the current worktree and
includes untracked files.  The plan's scope.allowed_paths / forbidden_paths
come from the yaml block under "## 0. 交付合同"; trailing "/" means a prefix.
Exit 0: all changed files are allowed and none forbidden.
Exit 1: a changed file is outside allowed_paths or in forbidden_paths.
Exit 2: invalid plan/scope or git command.
"""

from __future__ import annotations

import argparse
import fnmatch
import re
import subprocess
import sys
from pathlib import Path

import yaml


def load_scope(plan_path: Path) -> tuple[list[str], list[str], str]:
    try:
        text = plan_path.read_text(encoding="utf-8")
    except OSError as exc:
        return [], [], f"plan unreadable: {plan_path}: {exc}"
    match = re.search(r"^##\s+0\.\s*交付合同.*$", text, re.MULTILINE)
    if not match:
        return [], [], f"no delivery contract section in {plan_path}"
    rest = text[match.end():]
    next_heading = re.search(r"^##\s+", rest, re.MULTILINE)
    section = rest[:next_heading.start()] if next_heading else rest
    fence = re.search(r"```ya?ml\s*\n(.*?)```", section, re.DOTALL | re.IGNORECASE)
    if not fence:
        return [], [], f"no yaml delivery contract block in {plan_path}"
    try:
        contract = yaml.safe_load(fence.group(1))
    except yaml.YAMLError as exc:
        return [], [], f"delivery contract yaml invalid: {exc}"
    scope = contract.get("scope") if isinstance(contract, dict) else None
    if not isinstance(scope, dict):
        return [], [], "delivery contract has no scope mapping"
    allowed = scope.get("allowed_paths")
    forbidden = scope.get("forbidden_paths")
    if not isinstance(allowed, list) or not all(isinstance(v, str) for v in allowed):
        return [], [], "scope.allowed_paths must be a list of strings"
    if forbidden is None:
        forbidden = []
    if not isinstance(forbidden, list) or not all(isinstance(v, str) for v in forbidden):
        return [], [], "scope.forbidden_paths must be a list of strings"
    return [v.strip() for v in allowed if v.strip()], [v.strip() for v in forbidden if v.strip()], ""


def matches(pattern: str, path: str) -> bool:
    pattern = pattern.strip().replace("\\", "/")
    path = path.strip().replace("\\", "/")
    if pattern.endswith("/"):
        return path.startswith(pattern)
    if any(ch in pattern for ch in "*?["):
        return fnmatch.fnmatchcase(path, pattern)
    return path == pattern or path.startswith(pattern + "/")


def parse_name_status(output: str) -> list[str]:
    """Return both paths for rename/copy entries, not only the destination."""
    paths: list[str] = []
    for line in output.splitlines():
        parts = line.split("\t")
        if len(parts) < 2:
            continue
        status = parts[0].strip()
        if status.startswith(("R", "C")) and len(parts) >= 3:
            paths.extend([parts[1], parts[2]])
        else:
            paths.append(parts[1])
    return paths


def changed_files(base: str, head: str | None) -> tuple[list[str], str]:
    try:
        if head and head != "WORKTREE":
            result = subprocess.run(["git", "diff", "--name-status", "-M", f"{base}..{head}"], capture_output=True, text=True)
            paths = parse_name_status(result.stdout)
        else:
            result = subprocess.run(["git", "diff", "--name-status", "-M", base], capture_output=True, text=True)
            paths = parse_name_status(result.stdout)
            untracked = subprocess.run(["git", "ls-files", "--others", "--exclude-standard"], capture_output=True, text=True)
            if untracked.returncode != 0:
                return [], f"git ls-files failed: {untracked.stderr.strip()}"
            paths += [p for p in untracked.stdout.splitlines() if p not in paths]
        if result.returncode != 0:
            return [], f"git diff failed: {result.stderr.strip()}"
    except OSError as exc:
        return [], f"git unavailable: {exc}"
    return sorted({p for p in paths if p.strip()}), ""


def check_changes(allowed: list[str], forbidden: list[str], paths: list[str]) -> list[str]:
    errors: list[str] = []
    for path in paths:
        if any(matches(pattern, path) for pattern in forbidden):
            errors.append(f"forbidden path changed: {path}")
        elif not any(matches(pattern, path) for pattern in allowed):
            errors.append(f"path outside plan allowed_paths: {path}")
    return errors


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description="Check changed files against plan allowed_paths/forbidden_paths")
    parser.add_argument("plan")
    parser.add_argument("--base", required=True)
    parser.add_argument("--head", default="WORKTREE")
    parser.add_argument("--files", nargs="*")
    parser.add_argument("--require-changes", action="store_true", help="fail instead of OK when no files changed")
    args = parser.parse_args(argv[1:])
    allowed, forbidden, error = load_scope(Path(args.plan))
    if error:
        print(error, file=sys.stderr)
        return 2
    if args.files is not None:
        if not args.files:
            print("--files requires at least one path (refusing an empty check)", file=sys.stderr)
            return 2
        paths = list(args.files)
    else:
        paths, error = changed_files(args.base, args.head)
        if error:
            print(error, file=sys.stderr)
            return 2
    if not paths and args.require_changes:
        print("allowed_paths: no changed files; refusing an empty check (--require-changes)", file=sys.stderr)
        return 1
    errors = check_changes(allowed, forbidden, paths)
    if errors:
        print("\n".join(errors), file=sys.stderr)
        return 1
    print(f"allowed_paths: OK ({len(paths)} changed files)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
