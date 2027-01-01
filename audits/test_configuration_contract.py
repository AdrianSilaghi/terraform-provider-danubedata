import hashlib
import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import configuration_contract as contract
from configuration_contract import project


class ContractTest(unittest.TestCase):
    def test_nested_references_constraints_and_stable_order(self):
        spec = {"components": {"schemas": {"Child": {"type": "string", "enum": ["b", "a"]}}}, "paths": {
            "/widget": {"post": {"requestBody": {"required": True, "content": {"application/json": {"schema": {
                "properties": {"list": {"type": "array", "items": {"$ref": "#/components/schemas/Child"}}}
            }}}}}}, "/admin/test": {"post": {}}, "/read": {"get": {}}}}
        before = project(spec)
        child = spec["components"]["schemas"]["Child"]
        child.update(description="changed", enum=["a", "b"])
        self.assertEqual(before, project(spec))
        child.update(maxLength=255)
        self.assertNotEqual(before, project(spec))
        self.assertIn("maxLength", project(spec))
        self.assertNotIn("/admin", before)
        self.assertNotIn("/read", before)

    def test_schema_property_called_description_is_preserved(self):
        spec = {"paths": {"/widget": {"put": {"requestBody": {"content": {"application/json": {
            "schema": {"properties": {"description": {"type": "string"}}}
        }}}}}}}
        self.assertIn("/description", project(spec))


    def test_unknown_action_requires_a_disposition(self):
        with tempfile.TemporaryDirectory() as tmp:
            ledger = Path(tmp) / "ledger.tsv"
            ledger.write_text("operation\tdisposition\tdetails\n")
            with patch.object(contract, "LEDGER", ledger), self.assertRaisesRegex(ValueError, "POST /new/test"):
                contract.check_ledger({"paths": {"/new/test": {"post": {}}}})

    def test_modified_nested_contract_prints_a_diff(self):
        spec = {"openapi": "3.1.0", "paths": {"/widget": {"post": {"requestBody": {"content": {
            "application/json": {"schema": {"properties": {"options": {"type": "array", "items": {"enum": ["a"]}}}}}
        }}}}}}
        with tempfile.TemporaryDirectory() as tmp:
            files = Path(tmp)
            for name in ("configuration_contract.py", "api_coverage.py"):
                (files / name).write_bytes((contract.BASE / name).read_bytes())
            (files / "configuration-dispositions.tsv").write_text("operation\tdisposition\tdetails\nPOST /widget\tmapped\twidget resource\n")
            (files / "spec.json").write_text(json.dumps(spec))
            command = [sys.executable, str(files / "configuration_contract.py"), "--spec", str(files / "spec.json")]
            subprocess.run(command + ["--write"], check=True, capture_output=True)
            subprocess.run(command + ["--check"], check=True, capture_output=True)
            baseline = (files / "configuration-contract.tsv").read_bytes()
            self.assertIn(hashlib.sha256(baseline).hexdigest(), (files / "configuration-contract.sha256").read_text())
            path = spec["paths"]["/widget"]["post"]["requestBody"]["content"]["application/json"]["schema"]
            path["properties"]["options"]["items"]["enum"].append("b")
            (files / "spec.json").write_text(json.dumps(spec))
            changed = subprocess.run(command + ["--check"], capture_output=True, text=True)
            self.assertEqual(1, changed.returncode)
            self.assertIn('/properties/options/items/enum\t["a","b"]', changed.stderr)
