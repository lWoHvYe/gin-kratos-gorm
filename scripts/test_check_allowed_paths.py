#!/usr/bin/env python3
"""Tests for scripts/check_allowed_paths.py (no network)."""
import importlib.util
import pathlib
import tempfile
import unittest

import yaml

HERE = pathlib.Path(__file__).resolve().parent
ROOT = HERE.parent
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

    def test_actual_preset_plan_template_heading_is_accepted(self):
        template = ROOT / ".specify/presets/gin-kratos-spec/plan-template.append.md"
        allowed, forbidden, error = ap.load_scope(template)
        self.assertEqual(error, "")
        self.assertEqual(allowed, [])
        self.assertEqual(forbidden, [])

    def test_rename_source_path_is_also_checked(self):
        paths = ap.parse_name_status("R100\toutside/a.txt\tallowed/a.txt\nA\tallowed/new.txt\n")
        self.assertIn("outside/a.txt", paths)
        self.assertIn("allowed/a.txt", paths)
        self.assertIn("allowed/new.txt", paths)

    def test_workflow_captures_base_before_implement_and_requires_changes(self):
        workflow = yaml.safe_load((ROOT / ".specify/workflows/gov-speckit/workflow.yml").read_text(encoding="utf-8"))
        steps = workflow["steps"]
        ids = [step["id"] for step in steps]
        self.assertLess(ids.index("capture-implementation-base"), ids.index("implement"))
        self.assertLess(ids.index("implement"), ids.index("allowed-paths-check"))
        capture = next(step for step in steps if step["id"] == "capture-implementation-base")
        self.assertIn("IMPLEMENTATION-BASE", capture["run"])
        allowed = next(step for step in steps if step["id"] == "allowed-paths-check")
        self.assertIn("IMPLEMENTATION-BASE", allowed["run"])
        self.assertIn("--require-changes", allowed["run"])
        self.assertNotIn("inputs.base", allowed["run"])
        self.assertNotIn("inputs.head", allowed["run"])
        self.assertNotIn("inputs.base", allowed["env"])
        self.assertNotIn("inputs.head", allowed["env"])

    def test_author_precheck_gate_requires_contract_b(self):
        workflow = yaml.safe_load((ROOT / ".specify/workflows/gov-speckit/workflow.yml").read_text(encoding="utf-8"))
        precheck = next(step for step in workflow["steps"] if step["id"] == "author-precheck-if-high-risk")
        self.assertEqual(precheck["condition"], "{{ inputs.high_risk and inputs.contract_b_required }}")


if __name__ == "__main__":
    unittest.main()
