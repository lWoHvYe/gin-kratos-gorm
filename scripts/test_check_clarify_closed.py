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

    def test_numbered_clarify_decisions_heading_is_found(self):
        errors, error = self.run_text(
            "## 7. Clarify decisions（R1 修订后确认）\n\n"
            "| question | decision | owner | status(open/closed) | approved_by | date |\n"
            "|---|---|---|---|---|---|\n"
            "| Q1 | D1 | human | closed | human | 2026-12-19 |\n"
        )
        self.assertEqual((errors, error), ([], ""))

    def test_approval_digest_roundtrip(self):
        with tempfile.TemporaryDirectory() as td:
            path = pathlib.Path(td) / "spec.md"
            approval = pathlib.Path(td) / "CLARIFY-APPROVED.json"
            path.write_text(
                "## Clarifications\n\n"
                "| question | decision | owner | status(open/closed) | approved_by | date |\n"
                "|---|---|---|---|---|---|\n"
                "| Q1 | Use warehouse = group | human | closed | human | 2026-12-19 |\n",
                encoding="utf-8",
            )
            errors, error = cc.write_approval(path, approval, "GOV-TEST-01")
            self.assertEqual((errors, error), ([], ""))
            self.assertIn("GOV-TEST-01", approval.read_text(encoding="utf-8"))
            errors, error = cc.verify_approval(path, approval)
            self.assertEqual((errors, error), ([], ""))

    def test_changed_decision_after_confirmation_is_rejected(self):
        with tempfile.TemporaryDirectory() as td:
            path = pathlib.Path(td) / "spec.md"
            approval = pathlib.Path(td) / "CLARIFY-APPROVED.json"
            body = (
                "## Clarifications\n\n"
                "| question | decision | owner | status(open/closed) | approved_by | date |\n"
                "|---|---|---|---|---|---|\n"
                "| Q1 | {decision} | human | closed | human | 2026-12-19 |\n"
            )
            path.write_text(body.format(decision="D1"), encoding="utf-8")
            self.assertEqual(cc.write_approval(path, approval), ([], ""))
            path.write_text(body.format(decision="D1 changed"), encoding="utf-8")
            errors, error = cc.verify_approval(path, approval)
            self.assertEqual(error, "")
            self.assertTrue(any("changed since human confirmation" in e for e in errors))

    def test_missing_approval_record_is_error(self):
        with tempfile.TemporaryDirectory() as td:
            path = pathlib.Path(td) / "spec.md"
            path.write_text(
                "## Clarifications\n\n"
                "| question | decision | owner | status(open/closed) | approved_by | date |\n"
                "|---|---|---|---|---|---|\n"
                "| Q1 | D1 | human | closed | human | 2026-12-19 |\n",
                encoding="utf-8",
            )
            errors, error = cc.verify_approval(path, pathlib.Path(td) / "missing.json")
            self.assertEqual(errors, [])
            self.assertIn("approval record unreadable", error)

    def test_changed_clarification_prose_also_requires_reconfirmation(self):
        with tempfile.TemporaryDirectory() as td:
            path = pathlib.Path(td) / "spec.md"
            approval = pathlib.Path(td) / "CLARIFY-APPROVED.json"
            body = (
                "## Clarifications\n\n"
                "| question | decision | owner | status(open/closed) | approved_by | date |\n"
                "|---|---|---|---|---|---|\n"
                "| Q1 | D1 | human | closed | human | 2026-12-19 |\n\n"
                "{prose}"
            )
            path.write_text(body.format(prose="Reason: because A."), encoding="utf-8")
            self.assertEqual(cc.write_approval(path, approval), ([], ""))
            path.write_text(body.format(prose="Reason: because B."), encoding="utf-8")
            errors, error = cc.verify_approval(path, approval)
            self.assertEqual(error, "")
            self.assertTrue(any("changed since human confirmation" in e for e in errors))


if __name__ == "__main__":
    unittest.main()
