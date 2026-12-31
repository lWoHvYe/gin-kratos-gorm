#!/usr/bin/env python3
"""Fixtures for scripts/governance_check.py (no network, no git writes)."""
import importlib.util
import pathlib
import tempfile
import unittest

HERE = pathlib.Path(__file__).resolve().parent
SPEC = importlib.util.spec_from_file_location("governance_check", HERE / "governance_check.py")
gc = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(gc)


class GovernanceCheckTest(unittest.TestCase):
    def test_table_cells(self):
        self.assertEqual(gc.table_cells("| AC-1 | 行为必须可判定 |"), ["AC-1", "行为必须可判定"])

    def test_md_lines_skips_fenced_code(self):
        lines = list(gc.md_lines("```\n[bad](nope.md)\n```\n[ok](README.md)\n"))
        self.assertEqual(lines[1][1], "")
        self.assertIn("[ok](README.md)", lines[3][1])

    def test_broken_link_fails_without_allowlist(self):
        old_fails, old_warns = gc.FAILS, gc.WARNS
        gc.FAILS, gc.WARNS = [], []
        try:
            with tempfile.TemporaryDirectory(dir=HERE) as td:
                f = pathlib.Path(td) / "x.md"
                f.write_text("[x](missing2.md)\n", encoding="utf-8")
                gc.check_links(f, f.read_text(encoding="utf-8"))
            self.assertEqual(len(gc.FAILS), 1)
            self.assertEqual(gc.WARNS, [])
        finally:
            gc.FAILS, gc.WARNS = old_fails, old_warns

    def test_checklists_are_committable_not_forbidden(self):
        self.assertIsNone(gc.FORBIDDEN.search("specs/x/checklists/requirements.md"))
        self.assertIsNotNone(gc.FORBIDDEN.search("specs/x/evidence/notes.md"))


class TemplateContractTest(unittest.TestCase):
    def test_spec_preset_uses_behavior_only_ac_table(self):
        text = (HERE.parent / ".specify/presets/gin-kratos-spec/spec-template.append.md").read_text(encoding="utf-8")
        self.assertIn("| AC | 验收标准 |", text)
        self.assertNotIn("| AC | 状态 | 检查类型 | 检查引用 | 审查者/日期 |", text)


class SpecAuthorityStructureTest(unittest.TestCase):
    def setUp(self):
        self.old_fails, self.old_warns = gc.FAILS, gc.WARNS
        gc.FAILS, gc.WARNS = [], []

    def tearDown(self):
        gc.FAILS, gc.WARNS = self.old_fails, self.old_warns

    def _write(self, root, rel, text):
        p = root / rel
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_text(text, encoding="utf-8")

    def test_supersedes_requires_old_ac_historical_and_history_row(self):
        with tempfile.TemporaryDirectory() as td:
            root = pathlib.Path(td)
            self._write(root, "specs/0004-x/spec.md", """---\nid: SPEC-0004\nsupersedes: []\n---\n
| AC | 状态 | 检查类型 | 检查引用 | 审查者/日期 |
|---|---|---|---|---|
| AC-1 | historical | test | x | r |
| SECK-AC-1 | 已验证 | test | x | r |

### AC supersession history

| 被替代 AC | 状态 | superseded_by | release | 审查者/日期 |
|---|---|---|---|---|
| AC-1 | historical | SECK-AC-1 | R1 | r |
""")
            self._write(root, "specs/0025-x/spec.md", """---\nid: SPEC-0025\nsupersedes: ["SPEC-0004 AC-1"]\n---\n\n## Change delta\n\n| op | ref | change | result |\n|---|---|---|---|\n""")
            gc.check_spec_supersession(root)
            self.assertEqual(gc.FAILS, [])

            # remove the AC history table -> the structural relationship is incomplete
            target = root / "specs/0004-x/spec.md"
            target.write_text(target.read_text().replace("| AC-1 | historical | SECK-AC-1 | R1 | r |\n", ""), encoding="utf-8")
            gc.FAILS, gc.WARNS = [], []
            gc.check_spec_supersession(root)
            self.assertTrue(any("AC supersession history" in x for x in gc.FAILS))

    def test_new_style_supersedes_uses_history_mapping_without_status(self):
        with tempfile.TemporaryDirectory() as td:
            root = pathlib.Path(td)
            self._write(root, "specs/0004-x/spec.md", """---\nid: SPEC-0004\nsupersedes: []\n---\n
| AC | 验收标准 |
|---|---|
| AC-1 | 旧行为 |
| AC-2 | 新行为 |

### AC supersession history

| 被替代 AC | superseded_by | release |
|---|---|---|
| AC-1 | AC-2 | R1 |
""")
            self._write(root, "specs/0025-x/spec.md", """---\nid: SPEC-0025\nsupersedes: ["SPEC-0004 AC-1"]\n---\n\n## Change delta\n\n| op | ref | change | result |\n|---|---|---|---|\n""")
            gc.check_spec_supersession(root)
            self.assertEqual(gc.FAILS, [])

            target = root / "specs/0004-x/spec.md"
            target.write_text(target.read_text().replace("| AC-1 | AC-2 | R1 |\n", ""), encoding="utf-8")
            gc.FAILS, gc.WARNS = [], []
            gc.check_spec_supersession(root)
            self.assertTrue(any("AC supersession history" in x for x in gc.FAILS))

            target.write_text(
                target.read_text().replace(
                    "| 被替代 AC | superseded_by | release |\n|---|---|---|",
                    "| 被替代 AC | superseded_by | release |\n|---|---|---|\n| AC-1 |  | R1 |",
                ),
                encoding="utf-8",
            )
            gc.FAILS, gc.WARNS = [], []
            gc.check_spec_supersession(root)
            self.assertTrue(any("superseded_by" in x for x in gc.FAILS))

    def test_new_ac_table_with_legacy_history_mapping(self):
        with tempfile.TemporaryDirectory() as td:
            root = pathlib.Path(td)
            self._write(root, "specs/0004-x/spec.md", """---\nid: SPEC-0004\nsupersedes: []\n---\n
| AC | 验收标准 |
|---|---|
| AC-1 | 旧行为 |
| AC-2 | 新行为 |

### AC supersession history

| 被替代 AC | 状态 | superseded_by | release | 审查者/日期 |
|---|---|---|---|---|
| AC-1 | historical | AC-2 | R1 | r |
""")
            self._write(root, "specs/0025-x/spec.md", """---\nid: SPEC-0025\nsupersedes: ["SPEC-0004 AC-1"]\n---\n\n## Change delta\n\n| op | ref | change | result |\n|---|---|---|---|\n""")
            gc.check_spec_supersession(root)
            self.assertEqual(gc.FAILS, [])

    def test_legacy_ac_table_with_new_history_mapping(self):
        with tempfile.TemporaryDirectory() as td:
            root = pathlib.Path(td)
            self._write(root, "specs/0004-x/spec.md", """---\nid: SPEC-0004\nsupersedes: []\n---\n
| AC | 状态 | 检查类型 | 检查引用 | 审查者/日期 |
|---|---|---|---|---|
| AC-1 | historical | test | x | r |
| AC-2 | 已验证 | test | x | r |

### AC supersession history

| 被替代 AC | superseded_by | release |
|---|---|---|
| AC-1 | AC-2 | R1 |
""")
            self._write(root, "specs/0025-x/spec.md", """---\nid: SPEC-0025\nsupersedes: ["SPEC-0004 AC-1"]\n---\n\n## Change delta\n\n| op | ref | change | result |\n|---|---|---|---|\n""")
            gc.check_spec_supersession(root)
            self.assertEqual(gc.FAILS, [])

    def test_inventory_pending_requires_owner_and_expiry(self):
        with tempfile.TemporaryDirectory() as td:
            root = pathlib.Path(td)
            (root / "specs").mkdir()
            (root / "specs" / "0004-x").mkdir()
            (root / "specs" / "0004-x" / "spec.md").write_text("x")
            (root / "specs" / "README.md").write_text("""## Canonical inventory

| Capability | Canonical spec | 状态 | 备注 |
|---|---|---|---|
| x | [SPEC-0004](0004-x/spec.md) | canonical | - |

### Change packets

| Spec | Canonical 目标 | Merge 状态 | 备注 |
|---|---|---|---|
| y | x | pending | no assignment |
""", encoding="utf-8")
            gc.check_canonical_inventory(root)
            self.assertTrue(any("owner/expiry" in x for x in gc.FAILS))


class SpecAuthorityNegativeTest(unittest.TestCase):
    def setUp(self):
        self.old_fails, self.old_warns = gc.FAILS, gc.WARNS
        gc.FAILS, gc.WARNS = [], []

    def tearDown(self):
        gc.FAILS, gc.WARNS = self.old_fails, self.old_warns

    def _fixture(self, root, old_status="historical", old_row_present=True, target_frontmatter=True):
        target = root / "specs" / "0016-x" / "spec.md"
        target.parent.mkdir(parents=True, exist_ok=True)
        head = "---\nid: SPEC-0016\nsupersedes: []\n---\n" if target_frontmatter else ""
        row = "| AC-1 | %s | test | x | r |\n" % old_status if old_row_present else ""
        target.write_text(head + "| AC | 状态 | 检查类型 | 检查引用 | 审查者/日期 |\n|---|---|---|---|---|\n" + row +
                          "\n### AC supersession history\n\n| 被替代 AC | 状态 | superseded_by | release | 审查者/日期 |\n|---|---|---|---|---|\n| AC-1 | historical | SECK-AC-1 | R1 | r |\n", encoding="utf-8")
        change = root / "specs" / "0025-x" / "spec.md"
        change.parent.mkdir(parents=True, exist_ok=True)
        change.write_text('---\nid: SPEC-0025\nsupersedes: ["SPEC-0016 AC-1"]\n---\n\n## Change delta\n\n| op | ref | change | result |\n|---|---|---|---|\n', encoding="utf-8")

    def test_nonhistorical_old_ac_fails(self):
        with tempfile.TemporaryDirectory() as td:
            root = pathlib.Path(td)
            self._fixture(root, old_status="未验证")
            gc.check_spec_supersession(root)
            self.assertTrue(any("未标 historical" in x for x in gc.FAILS), gc.FAILS)

    def test_missing_old_ac_row_fails_even_if_history_row_exists(self):
        with tempfile.TemporaryDirectory() as td:
            root = pathlib.Path(td)
            self._fixture(root, old_row_present=False)
            gc.check_spec_supersession(root)
            self.assertTrue(any("旧 AC" in x and "不存在" in x for x in gc.FAILS), gc.FAILS)

    def test_target_without_frontmatter_id_resolves_by_directory_prefix(self):
        with tempfile.TemporaryDirectory() as td:
            root = pathlib.Path(td)
            self._fixture(root, target_frontmatter=False)
            gc.check_spec_supersession(root)
            self.assertEqual(gc.FAILS, [])


if __name__ == "__main__":
    unittest.main()
