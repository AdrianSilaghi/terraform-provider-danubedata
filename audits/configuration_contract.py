"""Check the published customer configuration contract against a human-reviewable baseline."""
import argparse
import csv
import difflib
import hashlib
import json
import sys
import urllib.request
from pathlib import Path

from api_coverage import HTTP, role

BASE = Path(__file__).resolve().parent
SPEC_URL = "https://danubedata.ro/docs/api.json"
BASELINE = BASE / "configuration-contract.tsv"
CHECKSUM = BASE / "configuration-contract.sha256"
LEDGER = BASE / "configuration-dispositions.tsv"
ANNOTATIONS = {"description", "title", "examples", "example", "externalDocs", "$comment"}
NAMED_CHILDREN = {"properties", "patternProperties", "$defs", "dependentSchemas"}
UNORDERED = {"required", "enum", "type", "allOf", "oneOf", "anyOf"}


def encode(value):
    return json.dumps(value, sort_keys=True, separators=(",", ":"), ensure_ascii=False)


def pointer(key):
    return key.replace("~", "~0").replace("/", "~1")


def resolve(spec, ref):
    if not ref.startswith("#/"):
        raise ValueError("Unexpected external schema reference: " + ref)
    target = spec
    for key in ref[2:].split("/"):
        target = target[key.replace("~1", "/").replace("~0", "~")]
    return target


def normalize(value, spec, ancestors=(), *, named=False):
    if isinstance(value, list):
        return [normalize(item, spec, ancestors) for item in value]
    if not isinstance(value, dict):
        return value
    result = {}
    for key, item in value.items():
        if not named and key in ANNOTATIONS:
            continue
        if not named and key == "$ref":
            target = item if item in ancestors else normalize(
                resolve(spec, item), spec, ancestors + (item,))
            if isinstance(target, dict) and len(value) == 1:
                return target
            result[key] = target
            continue
        child = normalize(item, spec, ancestors, named=not named and key in NAMED_CHILDREN)
        result[key] = sorted(child, key=encode) if not named and key in UNORDERED and isinstance(child, list) else child
    return result


def operations(spec):
    for path, item in sorted(spec["paths"].items()):
        for method, op in sorted(item.items()):
            if method in HTTP and role(method.upper(), path).startswith("configuration"):
                yield method.upper() + " " + path, op, item.get("parameters", [])


def flatten(value, path):
    if isinstance(value, dict) and value:
        for key, item in sorted(value.items()):
            yield from flatten(item, path + "/" + pointer(key))
    elif isinstance(value, list) and any(isinstance(v, (dict, list)) for v in value):
        for i, item in enumerate(value):
            yield from flatten(item, path + "/" + str(i))
    else:
        yield path, encode(value)


def project(spec):
    lines = ["operation\tpointer\tvalue\n"]
    for name, op, inherited in operations(spec):
        body = normalize(op.get("requestBody", {}), spec)
        params = {}
        for raw in [*inherited, *op.get("parameters", [])]:
            param = normalize(raw, spec)
            params[param["in"] + ":" + param["name"]] = param
        for path, value in flatten({"requestBody": body, "parameters": params}, ""):
            lines.append(f"{name}\t{path}\t{value}\n")
    return "".join(lines)


def check_ledger(spec):
    with LEDGER.open() as f:
        rows = list(csv.DictReader(f, delimiter="\t"))
    keys = {r["operation"] for r in rows}
    expected = {method.upper() + " " + path for path, item in spec["paths"].items()
                for method in item if method in {"post", "put", "patch", "delete"}}
    if keys != expected or len(keys) != len(rows) or any(
            not r["disposition"].strip() or not r["details"].strip() for r in rows):
        raise ValueError("Review dispositions for changed operations: " + repr(sorted(keys ^ expected)))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--spec", type=Path, help="Use a local OpenAPI JSON file")
    flags = parser.add_mutually_exclusive_group(required=True)
    flags.add_argument("--check", action="store_true")
    flags.add_argument("--write", action="store_true")
    args = parser.parse_args()
    if args.spec:
        raw = args.spec.read_bytes()
    else:
        with urllib.request.urlopen(SPEC_URL, timeout=30) as response:
            raw = response.read()
    spec = json.loads(raw)
    if not spec.get("paths") or not spec.get("openapi", "").startswith("3."):
        raise ValueError("Expected DanubeData OpenAPI 3 contract")
    new = project(spec)
    checksum = hashlib.sha256(new.encode()).hexdigest() + "  " + BASELINE.name + "\n"
    if args.write:
        BASELINE.write_text(new)
        CHECKSUM.write_text(checksum)
    else:
        previous = BASELINE.read_text()
        if new != previous or CHECKSUM.read_text() != checksum:
            sys.stderr.writelines(difflib.unified_diff(previous.splitlines(True), new.splitlines(True),
                                                       fromfile=BASELINE.name, tofile="published configuration"))
            sys.exit("Configuration contract changed. Review the diff and update provider support and dispositions.")
    check_ledger(spec)
    print("Verified", len(list(operations(spec))), "configuration operations,", checksum.strip())


if __name__ == "__main__":
    main()
