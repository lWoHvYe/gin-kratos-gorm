#!/usr/bin/env python3
"""Report referenced context by class (C task docs, S skill catalog).

This is a measurement report, not a hard gate: C files are task-triggered and
often read by section; S descriptions are always visible while skill bodies are
loaded on demand.
"""
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent

C_FILES = [
    "docs/guides/spec-guide.md",
    "docs/guides/author-verification.md",
    "docs/guides/ai-coding-handoff.md",
    "docs/guides/greenfield.md",
    "docs/guides/spec-backfill.md",
    "docs/guides/spec-kit-upgrade.md",
    "docs/guides/README.md",
    "docs/development.md",
    "docs/ops.md",
    "docs/contracts.md",
    "docs/runbooks/uat-environment.md",
    "docs/dtm.md",
    "deploy/k8s/install/debian-k3s.md",
    ".specify/templates/spec-template.md",
]


def nonempty_lines(path: Path) -> int:
    return sum(1 for line in path.read_text(encoding="utf-8").splitlines() if line.strip())


def catalog_descriptions() -> tuple[int, int]:
    total = 0
    present = 0
    for skill in sorted((ROOT / ".dsh/skills").glob("*/SKILL.md")):
        text = skill.read_text(encoding="utf-8").splitlines()
        if not text or text[0].strip() != "---":
            total += 1
            continue
        found = False
        for line in text[1:]:
            if line.strip() == "---":
                break
            if line.startswith("description:"):
                value = line.split(":", 1)[1].strip()
                total += 1 if value else 1
                present += 1 if value else 0
                found = True
                break
        if not found:
            total += 1
    return total, present


def main() -> None:
    print("context C (full-file scale; task-triggered, not a hard cap):")
    c_total = 0
    for rel in C_FILES:
        path = ROOT / rel
        if not path.exists():
            print(f"  MISSING {rel}")
            continue
        n = nonempty_lines(path)
        c_total += n
        print(f"  {n:5d}  {rel}")
    print(f"  total={c_total}")
    skills = sorted((ROOT / ".dsh/skills").glob("*/SKILL.md"))
    s_total = sum(nonempty_lines(path) for path in skills)
    descriptions, present = catalog_descriptions()
    print(f"context S (skill catalog): {len(skills)} skills, body={s_total}, descriptions={descriptions} (present={present})")


if __name__ == "__main__":
    main()
