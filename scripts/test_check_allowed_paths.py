#!/usr/bin/env python3
"""Tests for scripts/check_allowed_paths.py (no network)."""
import importlib.util
import pathlib
import tempfile
import unittest

HERE = pathlib.Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location("check_allowed_paths", HERE / "check_allowed_paths.py")
ap = importlib.util.module_from_spec(spec)
spec.loader.exec_module(ap)

PLAN = """# Plan
## 0. 交付合同

```yaml
change_id: TEST-01
scope:
  allowed_paths:
    - internal/services/order/
    - specs/test/
  forbidden_paths:
    - migrations/
```
"""


class AllowedPathsTest(unittest.TestCase):
    def test_load_and_match(self):
        with tempfile.TemporaryDirectory() as td:
            path = pathlib.Path(td) / "plan.md"
            path.write_text(PLAN, encoding="utf-8")
            allowed, forbidden, error = ap.load_scope(path)
            self.assertEqual(error, "")
            self.assertEqual(allowed, ["internal/services/order/", "specs/test/"])
            self.assertEqual(ap.check_changes(allowed, forbidden, ["specs/test/spec.md"]), [])
            self.assertTrue(any("outside" in e for e in ap.check_changes(allowed, forbidden, ["README.md"])))

    def test_forbidden_wins(self):
        with tempfile.TemporaryDirectory() as td:
            path = pathlib.Path(td) / "plan.md"
            path.write_text(PLAN.replace("internal/services/order/", "migrations/"), encoding="utf-8")
            allowed, forbidden, error = ap.load_scope(path)
            self.assertEqual(error, "")
            self.assertTrue(any("forbidden" in e for e in ap.check_changes(allowed, forbidden, ["migrations/order/001.sql"])))

    def test_glob_pattern(self):
        self.assertTrue(ap.matches("scripts/check_*.py", "scripts/check_a.py"))
        self.assertFalse(ap.matches("scripts/check_*.py", "scripts/other.py"))

    def test_missing_scope_is_error(self):
        with tempfile.TemporaryDirectory() as td:
            path = pathlib.Path(td) / "plan.md"
            path.write_text("# Plan\n", encoding="utf-8")
            _, _, error = ap.load_scope(path)
            self.assertIn("delivery contract section", error)


if __name__ == "__main__":
    unittest.main()
