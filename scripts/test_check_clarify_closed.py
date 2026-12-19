#!/usr/bin/env python3
"""Tests for scripts/check_clarify_closed.py (no network, no repo writes)."""
import importlib.util
import pathlib
import tempfile
import unittest

HERE = pathlib.Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location("check_clarify_closed", HERE / "check_clarify_closed.py")
cc = importlib.util.module_from_spec(spec)
spec.loader.exec_module(cc)


class ClarifyClosedTest(unittest.TestCase):
    def run_text(self, text):
        with tempfile.TemporaryDirectory() as td:
            path = pathlib.Path(td) / "spec.md"
            path.write_text(text, encoding="utf-8")
            return cc.check(path)

    def test_closed_row_passes(self):
        errors, error = self.run_text(
            "## Clarifications\n\n"
            "| question | decision | owner | status(open/closed) | approved_by | date |\n"
            "|---|---|---|---|---|---|\n"
            "| Q1 | D1 | human | closed | Human A | 2026-12-19 |\n"
        )
        self.assertEqual((errors, error), ([], ""))

    def test_open_row_fails(self):
        errors, error = self.run_text(
            "## Clarifications\n\n"
            "| question | decision | owner | status(open/closed) | approved_by | date |\n"
            "|---|---|---|---|---|---|\n"
            "| Q1 | D1 | human | open |  |  |\n"
        )
        self.assertEqual(error, "")
        self.assertTrue(any("not closed" in e for e in errors))

    def test_template_placeholder_fails(self):
        errors, _ = self.run_text(
            "## Clarifications\n\n"
            "| question | decision | owner | status(open/closed) | approved_by | date |\n"
            "|---|---|---|---|---|---|\n"
            "| [Q-...] | [decision] | [owner] | open/closed | [human] | [date] |\n"
        )
        self.assertTrue(errors)

    def test_missing_section_is_error(self):
        errors, error = self.run_text("# Spec\n")
        self.assertEqual(errors, [])
        self.assertIn("no Clarifications section", error)


if __name__ == "__main__":
    unittest.main()
