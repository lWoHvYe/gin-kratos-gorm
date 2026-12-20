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
        self.assertEqual(gc.table_cells("| AC-1 | 已验证 | test | `x_test.go` |"), ["AC-1", "已验证", "test", "`x_test.go`"])

    def test_extract_paths_strips_test_name_and_line(self):
        cell = "`internal/services/payment/ac_s3s4_test.go:TestX`；`scripts/check-alerts.sh`"
        self.assertEqual(
            gc.extract_paths(cell),
            ["internal/services/payment/ac_s3s4_test.go", "scripts/check-alerts.sh"],
        )

    def test_extract_paths_ignores_evidence_and_prose(self):
        self.assertEqual(gc.extract_paths("`REV-PAY-SETTLE-01-T3.2.md`"), [])
        self.assertEqual(gc.extract_paths("git diff 6a66ea5 -- docs/specs/0001"), [])

    def test_md_lines_skips_fenced_code(self):
        lines = list(gc.md_lines("```\n[bad](nope.md)\n```\n[ok](README.md)\n"))
        self.assertEqual(lines[1][1], "")
        self.assertIn("[ok](README.md)", lines[3][1])

    def test_resolve_package_relative(self):
        self.assertTrue(gc.resolve_ref("payment/ac_s3s4_test.go"))
        self.assertFalse(gc.resolve_ref("refund_ops_lock_test.go"))

    def test_check_refs_status_policy(self):
        old_fails, old_warns = gc.FAILS, gc.WARNS
        gc.FAILS, gc.WARNS = [], []
        try:
            with tempfile.TemporaryDirectory(dir=HERE) as td:
                f = pathlib.Path(td) / "spec.md"
                f.write_text(
                    "| AC | 状态 (未验证/有引用/已验证/historical) | 检查类型 (测试/契约检查/可观测指标/oracle) | 检查引用（test/...） | 审查者/日期 |\n"
                    "|---|---|---|---|---|\n"
                    "| AC-1 | 已验证 | 测试 | `missing/foo_test.go` | r |\n"
                    "| AC-2 | 有引用 | 测试 | `missing/bar_test.go` | r |\n"
                    "| AC-3 | 未验证 | 测试 | `missing/baz_test.go` | r |\n"
                    "| AC-4 | 已验证 | 契约检查 | `missing/contract.md` | r |\n",
                    encoding="utf-8",
                )
                gc.check_refs(f, f.read_text(encoding="utf-8"))
            self.assertEqual(len(gc.FAILS), 1)
            self.assertEqual(len(gc.WARNS), 1)
        finally:
            gc.FAILS, gc.WARNS = old_fails, old_warns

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
