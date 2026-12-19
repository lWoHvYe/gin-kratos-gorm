#!/usr/bin/env python3
"""Refuse to continue R3-high-risk work while clarify_decisions has open items.

The spec must contain a "## Clarifications" (or legacy "## Clarify decisions")
section with a six-column decision table:

    | question | decision | owner | status(open/closed) | approved_by | date |

Rows whose status is not `closed`, or whose approved_by is empty/placeholder,
fail.  A section with no data rows is allowed when the author recorded that
there were no open questions.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import re
import sys
from pathlib import Path

HEADING = re.compile(r"^##\s+(?:[0-9]+[.)]\s*)?(clarifications|clarify decisions)(?:\b|（|\().*$", re.IGNORECASE)
NEXT_HEADING = re.compile(r"^##\s+")
SEPARATOR = re.compile(r"^\s*\|?\s*:?-{3,}")


def table_rows(section_lines: list[str]) -> list[list[str]]:
    """Return data rows of the first markdown table in a Clarifications section."""
    rows: list[list[str]] = []
    saw_separator = False
    for line in section_lines:
        stripped = line.strip()
        if not stripped.startswith("|"):
            if saw_separator:
                break
            continue
        cells = [c.strip() for c in stripped.strip("|").split("|")]
        if SEPARATOR.match(stripped):
            saw_separator = True
            continue
        if not saw_separator:
            continue  # header row
        if cells:
            rows.append(cells)
    return rows


def find_section(text: str) -> list[str] | None:
    lines = text.splitlines()
    for i, line in enumerate(lines):
        if HEADING.match(line.strip()):
            section = []
            for body in lines[i + 1:]:
                if NEXT_HEADING.match(body.strip()):
                    break
                section.append(body)
            return section
    return None


def read_section(spec_path: Path) -> tuple[list[str], str]:
    try:
        text = spec_path.read_text(encoding="utf-8")
    except OSError as exc:
        return [], f"spec unreadable: {spec_path}: {exc}"
    section = find_section(text)
    if section is None:
        return [], f"no Clarifications section in {spec_path}"
    return section, ""


def read_rows(spec_path: Path) -> tuple[list[list[str]], str]:
    section, error = read_section(spec_path)
    if error:
        return [], error
    return table_rows(section), ""


def validate_rows(rows: list[list[str]]) -> list[str]:
    errors: list[str] = []
    for cells in rows:
        if len(cells) < 6:
            errors.append(f"malformed clarify row (need 6 columns): {cells!r}")
            continue
        question, _decision, _owner, status, approved_by, date = cells[:6]
        if status.strip("` ").lower() != "closed":
            errors.append(f"clarify item not closed: {question} (status={status!r})")
            continue
        if not approved_by or approved_by.startswith("["):
            errors.append(f"clarify item lacks human approver: {question}")
        if not date or date.startswith("["):
            errors.append(f"clarify item lacks approval date: {question}")
    return errors


def check(spec_path: Path) -> tuple[list[str], str]:
    rows, error = read_rows(spec_path)
    if error:
        return [], error
    return validate_rows(rows), ""


def decision_digest(section_lines: list[str]) -> str:
    """Stable digest of the whole human-confirmed Clarifications section.

    This covers the decision table (all columns) and any prose in the section,
    not only the six displayed columns. Whitespace is collapsed per line so
    formatting-only edits do not break the record; every substantive edit,
    added line, or removed line changes it.
    """
    normalized = [" ".join(line.strip().split()) for line in section_lines if line.strip()]
    return hashlib.sha256("\n".join(normalized).encode("utf-8")).hexdigest()


def write_approval(spec_path: Path, approval_path: Path, change_id: str = "") -> tuple[list[str], str]:
    errors, error = check(spec_path)
    if error or errors:
        return errors, error
    section, _ = read_section(spec_path)
    data = {
        "schema_version": 1,
        "algorithm": "sha256",
        "digest": decision_digest(section),
        "row_count": len(table_rows(section)),
    }
    if change_id:
        data["change_id"] = change_id
    try:
        approval_path.parent.mkdir(parents=True, exist_ok=True)
        approval_path.write_text(json.dumps(data, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    except OSError as exc:
        return [], f"clarify approval record unreadable: {approval_path}: {exc}"
    return [], ""


def verify_approval(spec_path: Path, approval_path: Path) -> tuple[list[str], str]:
    errors, error = check(spec_path)
    if error or errors:
        return errors, error
    try:
        data = json.loads(approval_path.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as exc:
        return [], f"clarify approval record unreadable: {approval_path}: {exc}"
    if not isinstance(data, dict) or data.get("schema_version") != 1 or data.get("algorithm") != "sha256":
        return [], f"unsupported clarify approval record: {approval_path}"
    section, _ = read_section(spec_path)
    digest = decision_digest(section)
    if data.get("row_count") != len(table_rows(section)) or data.get("digest") != digest:
        return ["clarify_decisions changed since human confirmation; re-confirm the changed text and record a new approval"], ""
    return [], ""


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description="Check closed clarify decisions and their human-confirmed digest")
    parser.add_argument("spec", help="path to spec.md")
    parser.add_argument("--approval", help="verify against a prior approval JSON record")
    parser.add_argument("--record-approval", help="write an approval JSON record for the current table")
    parser.add_argument("--change-id", default="", help="optional change id to include in the approval record")
    args = parser.parse_args(argv[1:])
    spec_path = Path(args.spec)
    errors, error = check(spec_path)
    if error:
        print(error, file=sys.stderr)
        return 2
    if errors:
        for item in errors:
            print(item, file=sys.stderr)
        return 1
    if args.record_approval:
        errors, error = write_approval(spec_path, Path(args.record_approval), args.change_id)
        if error:
            print(error, file=sys.stderr)
            return 2
        if errors:
            for item in errors:
                print(item, file=sys.stderr)
            return 1
    if args.approval:
        errors, error = verify_approval(spec_path, Path(args.approval))
        if error:
            print(error, file=sys.stderr)
            return 2
        if errors:
            for item in errors:
                print(item, file=sys.stderr)
            return 1
    print("clarify_decisions: no open items")
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
