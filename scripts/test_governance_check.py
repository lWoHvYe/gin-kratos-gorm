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

    def test_link_not_baseline_fails(self):
        old_base, old_fails, old_warns = gc.BASELINE, gc.FAILS, gc.WARNS
        gc.BASELINE, gc.FAILS, gc.WARNS = set(), [], []
        try:
            with tempfile.TemporaryDirectory(dir=HERE) as td:
                f = pathlib.Path(td) / "x.md"
                f.write_text("[x](missing2.md)\n", encoding="utf-8")
                gc.check_links(f, f.read_text(encoding="utf-8"))
            self.assertEqual(len(gc.FAILS), 1)
            self.assertEqual(gc.WARNS, [])
        finally:
            gc.BASELINE, gc.FAILS, gc.WARNS = old_base, old_fails, old_warns

    def test_checklists_are_committable_not_forbidden(self):
        self.assertIsNone(gc.FORBIDDEN.search("specs/x/checklists/requirements.md"))
        self.assertIsNotNone(gc.FORBIDDEN.search("specs/x/evidence/notes.md"))

    def test_context_budget_alert(self):
        old_root, old_ctx = gc.ROOT, gc.CONTEXT_BUDGET
        old_fails, old_warns = gc.FAILS, gc.WARNS
        try:
            with tempfile.TemporaryDirectory() as td:
                root = pathlib.Path(td)
                (root / "AGENTS.md").write_text("x\n" * 2, encoding="utf-8")
                gc.ROOT = root
                gc.CONTEXT_BUDGET = {"A": {"files": ["AGENTS.md"], "limit": 1}}
                gc.FAILS, gc.WARNS = [], []
                gc.check_context_budget()
                self.assertEqual(len(gc.FAILS), 0)
                self.assertEqual(len(gc.WARNS), 1)
        finally:
            gc.ROOT, gc.CONTEXT_BUDGET = old_root, old_ctx
            gc.FAILS, gc.WARNS = old_fails, old_warns

    def test_context_budget_missing_file(self):
        old_root, old_ctx = gc.ROOT, gc.CONTEXT_BUDGET
        old_fails, old_warns = gc.FAILS, gc.WARNS
        try:
            with tempfile.TemporaryDirectory() as td:
                gc.ROOT = pathlib.Path(td)
                gc.CONTEXT_BUDGET = {"A": {"files": ["missing.md"], "limit": 1}}
                gc.FAILS, gc.WARNS = [], []
                gc.check_context_budget()
                self.assertEqual(len(gc.FAILS), 1)
                self.assertIn("missing.md", gc.FAILS[0])
        finally:
            gc.ROOT, gc.CONTEXT_BUDGET = old_root, old_ctx
            gc.FAILS, gc.WARNS = old_fails, old_warns

    def test_check_budget_hard_limit(self):
        old_root, old_budget, old_target = gc.ROOT, gc.HARD_BUDGET, gc.TARGET_BUDGET
        old_fails, old_warns = gc.FAILS, gc.WARNS
        try:
            with tempfile.TemporaryDirectory() as td:
                root = pathlib.Path(td)
                (root / "AGENTS.md").write_text("x\n" * 71, encoding="utf-8")
                gc.ROOT, gc.HARD_BUDGET, gc.TARGET_BUDGET = root, {"AGENTS.md": 70}, {}
                gc.FAILS, gc.WARNS = [], []
                gc.check_budget()
                self.assertEqual(len(gc.FAILS), 1)
        finally:
            gc.ROOT, gc.HARD_BUDGET, gc.TARGET_BUDGET = old_root, old_budget, old_target
            gc.FAILS, gc.WARNS = old_fails, old_warns

    def test_link_baseline(self):
        old_base, old_fails, old_warns = gc.BASELINE, gc.FAILS, gc.WARNS
        gc.BASELINE, gc.FAILS, gc.WARNS = set(), [], []
        try:
            with tempfile.TemporaryDirectory(dir=HERE) as td:
                f = pathlib.Path(td) / "x.md"
                f.write_text("[x](missing.md)\n", encoding="utf-8")
                rel = str(f.relative_to(gc.ROOT))
                gc.BASELINE = {f"{rel} -> missing.md"}
                gc.check_links(f, f.read_text(encoding="utf-8"))
            self.assertEqual(gc.FAILS, [])
            self.assertEqual(len(gc.WARNS), 1)
        finally:
            gc.BASELINE, gc.FAILS, gc.WARNS = old_base, old_fails, old_warns


if __name__ == "__main__":
    unittest.main()
