#!/usr/bin/env python3
"""Fail a workflow step unless a B report's last machine verdict is not FAIL.

A B report is written by the independent reviewer prompt step.  A normal
prompt-step exit only means the reviewer ran; it does not mean it passed.
This helper requires an explicit, unambiguous final verdict line:

    B_VERDICT: PASS | SCOPED-PASS | FAIL

Exit 0 for PASS/SCOPED-PASS, 1 for FAIL, 2 for a missing/malformed report.
The report remains under .tmp/review/<change_id>/ and is not committed.
"""

from __future__ import annotations

import re
import sys
from pathlib import Path

VERDICT_RE = re.compile(r"^B_VERDICT:\s*(PASS|SCOPED-PASS|FAIL)\s*$")
ALLOWED = {"PASS", "SCOPED-PASS"}


def read_verdict(path: Path) -> tuple[str | None, str]:
    """Return (verdict, error). Never treats a missing marker as success."""
    try:
        text = path.read_text(encoding="utf-8")
    except OSError as exc:
        return None, f"B report not readable: {path}: {exc}"
    lines = text.splitlines()
    in_fence = False
    verdicts: list[tuple[int, str]] = []
    for i, line in enumerate(lines):
        stripped = line.strip()
        if stripped.startswith(("```", "~~~")):
            in_fence = not in_fence
            continue
        if in_fence:
            continue
        match = VERDICT_RE.match(stripped)
        if match:
            verdicts.append((i, match.group(1)))
    if not verdicts:
        return None, f"B report has no final B_VERDICT line: {path}"
    verdict_line, verdict = verdicts[-1]
    if any(line.strip() for line in lines[verdict_line + 1:]):
        return None, f"B_VERDICT must be the last non-empty unfenced line: {path}"
    return verdict, ""


def main(argv: list[str]) -> int:
    if len(argv) != 2:
        print(f"usage: {argv[0]} <path-to-B-report.md>", file=sys.stderr)
        return 2
    verdict, error = read_verdict(Path(argv[1]))
    if verdict is None:
        print(error, file=sys.stderr)
        return 2
    print(f"B verdict: {verdict}")
    if verdict not in ALLOWED:
        print(f"B did not pass ({verdict}); stop the workflow.", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
