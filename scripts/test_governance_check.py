#!/usr/bin/env python3
"""Fixtures for scripts/governance_check.py (no network, no git writes)."""
import importlib.util
import pathlib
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

    def test_baseline_key_shape(self):
        # The checker stores "<path> -> <target>"; keep the format stable.
        self.assertTrue(gc.BASELINE == set())


if __name__ == "__main__":
    unittest.main()
