# Provider coverage of the DanubeData REST API

The v0.4.0 baseline covers all 307 operations in the public specification fetched on November 18, 2026 (SHA-256 `50dc97203a2244bec46e4c8ff01815379f584178555757f1b33e94074709d08b`). The operation kind indicates which endpoints configure persistent objects or settings, which serve reads, and which run operations or serve administrative workflows.

```sh
curl --fail --silent --show-error https://danubedata.ro/docs/api.json -o /tmp/danubedata-openapi.json
python3 audits/api_coverage.py /tmp/danubedata-openapi.json --ref v0.4.0 > /tmp/baseline.tsv
diff -u audits/api-coverage-v0.4.0.tsv /tmp/baseline.tsv
# Run against the matching candidate provider commit and application export:
python3 audits/api_coverage.py /path/to/application/api.json --ref HEAD > /tmp/candidate.tsv
diff -u audits/api-coverage-current.tsv /tmp/candidate.tsv
```

The v0.4.0 TSV identifies 75 operations with a resource or data source call path, including nine whose Go request struct omits at least one published field. Eleven additional routes appear only in the Go client. The other 221 published operations have no route match in v0.4.0. This measures static evidence. It does not certify behavior, expose every API operation as a desired-state resource, or establish field-level parity.

The companion `api-coverage-current.tsv` applies the inventory to this provider revision and the corresponding candidate application OpenAPI export. Reproduce it with `--ref HEAD` after checkout or `--ref WORKTREE` while editing. Consult `configuration-dispositions.tsv` for the customer-facing interpretation of route aliases, fields handled by a different call, actions and API prerequisites.

A dash marks an empty column. Each row includes top-level published JSON or multipart field names (including composed schemas), exact Terraform resource/data-source source files that call the client directly or indirectly, and missing request struct field names where comparable. Some fields are alternate inputs or deliberately rejected by the server. For example, cache and database provider ID are alternatives to provider selection by name. Firewall deployment is an operation. Review the server's current validation rules, readback, nested collection semantics, omitted vs. null updates and import behavior separately. Query parameters, response fields, permissions, nested schema types and the full semantics of data source filters require separate verification. Client methods that construct routes dynamically need manual mapping; the script reports unresolved cases. Coverage labels give no credit for route or field names alone beyond recording static call evidence.

Highest-priority v0.4.0 gaps include managed queues and Kafka identities, Kubernetes clusters and pools, managed applications, floating IPs, serverless schedules and volumes, monitoring and alert configuration, bucket policies, registry keys and project settings. Existing resources also omit serverless build, scaling, timeout, private registry and secret environment settings, VPS configuration/snapshot settings and bucket size limit at creation. Treat credentials, actions, administrative calls, and operations that lack safe readback as separate design decisions.

## Published configuration contract

`python3 audits/configuration_contract.py --check` fetches the published specification over HTTPS. For offline checks, pass `--spec /path/to/api.json`. CI compares the canonical configuration projection and its SHA-256 with the committed baseline, prints a unified diff on drift and requires an explicit disposition for every published write, including newly added actions. The disposition ledger records equivalent routes, relationships to other resources, API prerequisites and unsupported fields.

Each row in `configuration-contract.tsv` names a method, path, request JSON pointer and schema value. The projection includes inherited and per-operation parameters, every body media type, nested objects and arrays, composition and constraints such as required fields, enums and ranges. It resolves local references, excludes documentation prose and sorts unordered values.

The candidate baseline includes the boolean `automated_snapshots_enabled` on `POST /vps`. The November 18 published schema lacked this property. CI checks the published API against the candidate and will report that difference until the API deployment. The expected projection also reflects every other published configuration request. Run `--check --spec /path/to/application/api.json` against the candidate export before deployment. Resources with response-only release dependencies are identified in the dispositions. Application runtime validation and response-only changes require separate behavior tests. Update the ledger and provider for a reviewed specification change, then run `python3 audits/configuration_contract.py --write --spec /path/to/api.json` and inspect the resulting diff. Run unit tests with `python3 -m unittest discover -s audits -p 'test_*.py'`.
