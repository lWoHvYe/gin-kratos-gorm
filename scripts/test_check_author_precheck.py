#!/usr/bin/env python3
"""Tests for scripts/check_author_precheck.py (no network)."""
import importlib.util
import pathlib
import unittest

HERE = pathlib.Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location("check_author_precheck", HERE / "check_author_precheck.py")
ac = importlib.util.module_from_spec(spec)
spec.loader.exec_module(ac)

VALID = """# Author Pre-Contract Check

## 1. Scope matrix
 - fill
## 2. Idempotency / durability authority
 - fill
## 3. Validation / error matrix
 - fill
## 4. Compatibility / rollback
 - fill
## 5. Baseline impact
 - fill
## 6. Stop conditions
 - fill
## 7. AC → check (planned)
 - fill
## 8. Red seam / test authenticity
 - fill
"""


class AuthorPrecheckTest(unittest.TestCase):
    def test_complete_template_passes(self):
        self.assertEqual(ac.missing_sections(VALID), [])

    def test_missing_red_seam_fails(self):
        text = VALID.replace("## 8. Red seam / test authenticity\n - fill\n", "")
        self.assertIn("red / seam", ac.missing_sections(text))

    def test_missing_scope_matrix_fails(self):
        text = VALID.replace("## 1. Scope matrix\n - fill\n", "")
        self.assertIn("scope / matrix", ac.missing_sections(text))

    def test_fenced_heading_is_ignored(self):
        text = VALID.replace("## 6. Stop conditions\n - fill\n", "")
        text += "\n```markdown\n## 6. Stop conditions\n```\n"
        self.assertIn("stop / condition", ac.missing_sections(text))


if __name__ == "__main__":
    unittest.main()
