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

import re
import sys
from pathlib import Path

HEADING = re.compile(r"^##\s+(clarifications|clarify decisions)\s*$", re.IGNORECASE)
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


def check(spec_path: Path) -> tuple[list[str], str]:
    try:
        text = spec_path.read_text(encoding="utf-8")
    except OSError as exc:
        return [], f"spec unreadable: {spec_path}: {exc}"
    section = find_section(text)
    if section is None:
        return [], f"no Clarifications section in {spec_path}"
    rows = table_rows(section)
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
    return errors, ""


def main(argv: list[str]) -> int:
    if len(argv) != 2:
        print(f"usage: {argv[0]} <spec.md>", file=sys.stderr)
        return 2
    errors, error = check(Path(argv[1]))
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
