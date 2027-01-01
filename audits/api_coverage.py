"""Print an operation inventory from an OpenAPI file and a provider Git revision."""
import argparse
import csv
import json
import re
import subprocess
import sys
from collections import defaultdict
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
HTTP = {"get", "post", "put", "patch", "delete", "head", "options", "trace"}


def git(*args):
    return subprocess.check_output(["git", "-C", ROOT, *args], text=True)


def normalize(path):
    return re.sub(r"\{[^}]+\}|%[ds]", "{}", path.split("?")[0])


def provider_index(ref):
    if ref == "WORKTREE":
        files = {str(p.relative_to(ROOT)): p.read_text() for p in (ROOT / "internal").rglob("*.go")
                 if not p.name.endswith("_test.go")}
    else:
        paths = git("ls-tree", "-r", "--name-only", ref, "internal").splitlines()
        files = {p: git("show", ref + ":" + p) for p in paths
                 if p.endswith(".go") and not p.endswith("_test.go")}
    methods, routes, params, method_files, embedded = {}, {}, {}, {}, {}
    registration = files["internal/provider/provider.go"]
    for path, source in files.items():
        if not path.startswith("internal/client/"):
            continue
        for name, body in re.findall(r"type (\w+) struct \{(.*?)\n}", source, re.S):
            embedded[name] = set(re.findall(r"^\s*\*?(\w+)\s*$", body, re.M))
            params[name] = set(re.findall(r'`json:"([^",]+)', body))
        for name, signature, body in re.findall(
                r"func \(c \*Client\) (\w+)\(([^\n]*)\)[^\n{]*\{(.*?)\n}", source, re.S):
            method_files[name] = path
            methods[name] = set(re.findall(r"\bc\.(\w+)\(", body))
            request = re.search(r"\b(?:req|in) (\w+)", signature)
            if re.search(r"c\.doRequest\(ctx, [a-z]", body):
                print("Dynamic method in " + path + ":" + name + "; review dynamic-routes.tsv", file=sys.stderr)
            for verb, argument in re.findall(r'c\.doRequest\(ctx, "([A-Z]+)", ([^\n]+)', body):
                literal = re.match(r'(?:fmt\.Sprintf\()?"(/[^"]*)"', argument)
                if not literal:
                    literal = re.search(r'path := "(/[^"]*)"', body)
                if not literal:
                    print("Unresolved dynamic path in " + path + ":" + name, file=sys.stderr)
                    continue
                route = literal[1]
                if argument[literal.end():].lstrip().startswith("+"):
                    expression = argument.split(",", 1)[0]
                    pieces = re.split(r"\s*\+\s*", expression)
                    route = "".join(x.strip('"') if x.startswith('"') else "{}" for x in pieces)
                key = (verb, normalize(route))
                if key in routes:
                    print("Multiple implementations of " + str(key), file=sys.stderr)
                routes[key] = path, name, request[1] if request else None
    # JSON tags in anonymous embedded structs are promoted unless explicitly shadowed.
    for name, children in embedded.items():
        pending = list(children)
        visited = set()
        while pending:
            child = pending.pop()
            if child in visited:
                continue
            visited.add(child)
            params[name].update(params.get(child, set()))
            pending.extend(embedded.get(child, set()) - visited)
    with (ROOT / "audits" / "dynamic-routes.tsv").open() as f:
        for row in csv.DictReader(f, delimiter="\t"):
            name = row["client_method"]
            if name in method_files:
                routes[(row["method"], row["path"])] = method_files[name], name, row["request_struct"]
    surfaces = defaultdict(set)
    for path, source in files.items():
        if not path.startswith(("internal/resources/", "internal/datasources/")):
            continue
        if not any("."+n+"," in registration for n in re.findall(r"func (New\w+)\(", source)):
            continue
        calls = set(re.findall(r"\.(\w+)\(", source))
        # Includes bound methods passed to shared lifecycle helpers.
        calls.update(re.findall(r"\bclient\.(\w+)\b", source))
        pending = list(calls & methods.keys())
        seen = set()
        while pending:
            name = pending.pop()
            if name in seen:
                continue
            seen.add(name)
            surfaces[name].add(path)
            pending.extend((methods[name] & methods.keys()) - seen)
    return routes, surfaces, params


def schema_fields(schema, spec):
    props = set(schema.get("properties", {}))
    if "$ref" in schema:
        target = spec
        for key in schema["$ref"].removeprefix("#/").split("/"):
            target = target[key]
        props |= schema_fields(target, spec)
    for kind in ("oneOf", "anyOf", "allOf"):
        for child in schema.get(kind, []):
            props |= schema_fields(child, spec)
    return props


def role(verb, path):
    if path.startswith("/admin/"):
        return "admin"
    if path.startswith(("/support-tickets", "/notifications", "/approvals", "/account-limits")):
        return "account-workflow"
    if path.endswith(("/password", "/credentials", "/ca-certificate", "/client-properties", "/connection-info")):
        return "sensitive-read"
    if verb == "GET":
        return "read"
    if path.endswith(("/assign", "/unassign", "/scale", "/high-availability", "/enabled",
                      "/dns", "/attach", "/detach", "/toggle", "/folder-grants")):
        return "configuration-operation"
    if path.endswith(("/start", "/stop", "/reboot", "/restart", "/force-stop", "/reinstall",
                      "/deploy", "/deploy-files", "/redeploy", "/activate", "/rollback", "/stage",
                      "/restore", "/clone", "/cancel", "/verify", "/rotate", "/rotate-password",
                      "/regenerate-secret", "/reset", "/test", "/runs", "/updates", "/invitations")):
        return "operation"
    return "configuration"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("spec", type=Path)
    parser.add_argument("--ref", default="v0.4.0")
    args = parser.parse_args()
    spec = json.loads(args.spec.read_bytes())
    routes, surfaces, params = provider_index(args.ref)
    out = csv.writer(sys.stdout, delimiter="\t", lineterminator="\n")
    out.writerow(["operation", "method", "path", "kind", "coverage_evidence", "client_method",
                  "resource_or_data_source", "published_body_fields", "fields_absent_from_request_struct"])
    for path, item in sorted(spec["paths"].items()):
        for verb, op in sorted(item.items()):
            if verb not in HTTP:
                continue
            method = verb.upper()
            body = set()
            for media in op.get("requestBody", {}).get("content", {}).values():
                body |= schema_fields(media.get("schema", {}), spec)
            endpoint = routes.get((method, normalize(path)))
            name = callers = missing = ""
            coverage = "no-client-route-found"
            if endpoint:
                _, name, req = endpoint
                callers = ",".join(sorted(surfaces[name]))
                coverage = "resource-or-data-source-call" if callers else "client-only"
                if req in params:
                    missing = ",".join(sorted(body - params[req]))
                    if missing and callers:
                        coverage = "partial-request"
                elif body:
                    missing = "manual-review"
            elif body:
                missing = ",".join(sorted(body))
            out.writerow([op.get("operationId") or "-", method, path, role(method, path), coverage,
                          name or "-", callers or "-", ",".join(sorted(body)) or "-", missing or "-"])


if __name__ == "__main__":
    main()
