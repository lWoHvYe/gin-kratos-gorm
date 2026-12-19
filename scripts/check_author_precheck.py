#!/usr/bin/env python3
"""Require an R3-high-risk author pre-contract check before contract B.

The file is author-owned .tmp/review/<change_id>/AUTHOR-PRECHECK.md, copied from
docs/guides/author-precheck-template.md.  This gate checks heading presence only;
it is not a B verdict and cannot prove correctness.

Exit 0: all required sections present.
Exit 1: one or more required sections missing.
Exit 2: missing/unreadable file.
"""

from __future__ import annotations

import re
import sys
from pathlib import Path

# Each entry is a set of words that must all occur in one level-2 heading.
REQUIRED: tuple[tuple[str, ...], ...] = (
    ("scope", "matrix"),
    ("idempotency",),
    ("validation",),
    ("rollback",),
    ("baseline",),
    ("stop", "condition"),
    ("ac", "check"),
    ("red", "seam"),
)


def headings(text: str) -> list[str]:
    out: list[str] = []
    in_fence = False
    for line in text.splitlines():
        stripped = line.strip()
        if stripped.startswith(("```", "~~~")):
            in_fence = not in_fence
            continue
        if in_fence or not stripped.startswith("## "):
            continue
        out.append(stripped[3:].strip().lower())
    return out


def missing_sections(text: str) -> list[str]:
    found = headings(text)
    missing: list[str] = []
    for words in REQUIRED:
        def matches(word: str, heading: str) -> bool:
            if word == "ac":
                return re.search(r"\bac\b", heading) is not None
            return word in heading

        if not any(all(matches(word, heading) for word in words) for heading in found):
            missing.append(" / ".join(words))
    return missing


def main(argv: list[str]) -> int:
    if len(argv) != 2:
        print(f"usage: {argv[0]} <AUTHOR-PRECHECK.md>", file=sys.stderr)
        return 2
    path = Path(argv[1])
    try:
        text = path.read_text(encoding="utf-8")
    except OSError as exc:
        print(f"missing author precheck: {path}: {exc}", file=sys.stderr)
        return 2
    missing = missing_sections(text)
    if missing:
        print("author precheck missing sections: " + "; ".join(missing), file=sys.stderr)
        return 1
    print("author precheck: required sections present")
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
