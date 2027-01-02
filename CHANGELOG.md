# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed

- Destroying or replacing a `danubedata_database` or `danubedata_vps` sends `permanent=true`, so it erases at once where DanubeData's delete recovery window is on, and the name is free for a replacement. Earlier versions are already treated this way by the platform, and nothing changes where the window is off.
- Refreshing a `danubedata_database` or `danubedata_vps` that was deleted elsewhere and is waiting to be erased warns with the erase date, and keeps the password and connection info in state instead of clearing them.

## [0.5.0] - 2027-01-02

- Manage Kafka queues, SCRAM users and ACLs, and schema registry settings. Queue resources also support RabbitMQ. Kafka clusters support `broker_count`, in-place plan changes and automated snapshots.
- Refuse during planning what the API refuses: more than 50 firewall rules, more than 100 `source_ips` in a rule, and a serverless `slug` that does not start with a letter.
- Manage Kubernetes clusters and pools, managed apps, floating IPs, VPS volumes, firewall attachments, MySQL high availability, serverless schedules and volumes, bucket policies, project settings, registry credentials, uptime checks and alert rules.
- Use the published provider with OpenTofu or Terraform through the explicit Terraform Registry address.
- `delete_protection` on `danubedata_vps`, `danubedata_database` and `danubedata_storage_bucket`, and on their data sources. While it is on, DanubeData refuses to delete the resource (and to reinstall or restore over a VPS or database), so `terraform destroy` and replacements fail at `plan` until it is turned off in an earlier apply.
- The new long-running resources take a `timeouts` block.
- `version` on `danubedata_managed_app` and `danubedata_queue` is used only at creation, so an upgrade made in the console never replaces the instance.
- Reads are retried on 429 (honouring `Retry-After`), 5xx and network errors, so one bad status check no longer fails a wait. Creates send an `Idempotency-Key` and are retried with the same key when the answer is lost.
- A validation error on a serverless container shows the field messages again, without environment variables.
- Add the `danubedata_kubernetes_clusters`, `danubedata_managed_apps` and `danubedata_vps_volumes` data sources.
- Refuse during planning queue names over 40 characters (24 for Kafka), app names over 42 and more than 50 `source_instance_ids` in a firewall rule.
- Fix: a change to one argument no longer sends unrelated settings. Values that were only unknown in the plan were read as changes: a VPS update could request a resize, and a database update could turn storage autoscaling off.

## [0.4.1] - 2026-12-25

### Changed

- `danubedata_cache` names have at most 42 characters and `danubedata_database` names at most 46: longer names cannot exist in Kubernetes or DNS, and a configuration with one now fails at `plan`. New resources have tighter limits that the API applies at `apply`: 40 for a cache, 30 for MariaDB and 22 for MySQL.
- Document project selection: set `team_id` / `DANUBEDATA_TEAM_ID` so a provider block acts on one project, and use provider `alias` blocks for several. Without it an account-wide token follows the console's current project, and a resource of another project answers 404, which Terraform reads as deleted outside Terraform.
- Correct the `danubedata_static_sites` page, which said the other project data sources use the token owner's current team; they use the project the provider is set to.

## [0.4.0] - 2026-10-21

### Breaking changes

- VPS configurations must set `cpu_platform`; serverless configurations must set `slug`.
- Static-site domain `dns_instructions` is now a string. Existing domain state is migrated automatically.
- Private Git credentials are rejected during planning because the API does not persist them. Existing private deployments can be imported without configuring credentials.
- Building from source requires Go 1.26.10. See the [API compatibility guide](docs/guides/api-compatibility.md) before upgrading.

### Fixed

- Align the existing resources with the current API and CLI contracts, including required VPS CPU platform and serverless slug, numeric parameter-group IDs, typed firewall sources and single ports, static-site domain DNS instructions, snapshot decimal sizes, and storage tags.
- Preserve resource IDs when asynchronous creation succeeds but waiting or refresh fails, so Terraform can recover the created resource.
- Accept timeout-only snapshot updates without overwriting computed values or discarding the new timeout.
- Reject HTTP redirects instead of treating a redirected API mutation as successful.
- Enforce readiness and deletion timeouts during HTTP requests and polling.
- Report VPS resize as asynchronous because the API does not expose completion.
- Queue firewall deployment after rule updates and reject unresolved ports or source identities before changing rules.
- Preserve explicit empty bucket settings and reject mismatched or duplicate access-key permission responses.
- Preserve imported serverless Git authentication and reject new private Git credentials that the API silently discards.
- Accept replica timeout changes, replace immutable parameter-group families, and validate database names against API rules.
- Preserve write-only settings and accept the API's empty-array encoding for associative fields.
- Update every standalone example and the matching resource documentation. `make docs` now describes the hand-maintained documentation workflow instead of overwriting it with generated pages.

### Added

- Optional provider `team_id` and `DANUBEDATA_TEAM_ID` project selection through `X-Team-Id`.
- Configuration and response fields for the supported resource families, including network tier, storage autoscaling, serverless rollout generation, scoped storage keys, and bucket settings.
- Offline Terraform lifecycle tests and response fixtures grounded in the current API, alongside focused client and state regression tests.

### Changed

- Building from source now requires Go 1.26.10. Updated vulnerable transitive dependencies and the release build's Go version.
- Use the same Makefile targets through both entry points; coverage measures cross-package calls, and local installation uses the selected version.

## [0.3.4] - 2026-07-19

### Fixed

- **The Terraform Registry stopped ingesting new versions at 0.3.2.** 0.3.2 and 0.3.3 published to GitHub correctly but never appeared in the registry, leaving `terraform init` pinned to 0.3.1 and unable to fetch either fix. Everything verifiable from outside was correct — the release webhook was delivered and accepted (HTTP 200), `SHA256SUMS` was well-formed, its signature verified against the registry's registered GPG key, and the release was neither draft nor prerelease. The one variable introduced in 0.3.2 was publishing `terraform-registry-manifest.json` as a release asset, so this release drops it to isolate the cause. If the registry ingests 0.3.4, the manifest was responsible and will be reinstated only once the real incompatibility is understood; if not, the fault is registry-side and the manifest is exonerated.

Contains no provider code changes. Identical to 0.3.3 apart from release packaging.

## [0.3.3] - 2026-07-19

### Fixed

- **An update that changed nothing in the `hasChanges` field set failed with "Provider returned invalid result object after apply."** In `danubedata_database` and `danubedata_cache`, the post-update state refresh lived inside the `hasChanges` branch, which only trips on fields like `resource_profile`. Toggling `dns_enabled` alone bypassed it entirely, so every other computed attribute (`status`, `username` on database, `endpoint`, `updated_at`, etc.) kept the plan's unknown value and Terraform rejected the apply. Auditing every resource's `Update` method found the same shape in `danubedata_storage_bucket` and `danubedata_vps` — there triggerable by a `timeouts`-only change, since both already covered every other mutable field in `hasChanges`. All four resources now re-read the instance from the API whenever `hasChanges` is false, before writing state. Found by a live end-to-end test against production.
- **`danubedata_vps_snapshot` wrote the plan straight to state on every update.** Unlike its sibling immutable resources (`cache_snapshot`, `database_snapshot`, `static_site`, `static_site_domain`), its `Update` read from `req.Plan` instead of `req.State`, so any update invocation — a `timeouts`-only change is enough — persisted the plan's unknown computed values (`status`, `size_gb`, `updated_at`) directly, hitting the same failure via a different path. Fixed to read and re-persist prior state, matching its siblings.

## [0.3.2] - 2026-07-19

Documentation and packaging release; no functional provider changes. 0.3.1 fixed the database resource after a customer report; this completes the same sweep across every other resource, data source and guide.

### Fixed

- **Three more examples were not applyable.** `cache` and `cache-redis` set the read-only `cpu_cores`/`memory_size_mb` (and `cache-redis` omitted the now-required `resource_profile`); `vps-firewall` still used `rules { }` blocks after `rules` became a list attribute, plus the read-only VPS `cpu_cores`/`memory_size_gb`/`storage_size_gb`. All 11 examples now pass `terraform validate`; previously 3 failed with 12 errors between them.
- **`cache-redis` pinned Redis 7.2, which is not an offered version** (8.4, 8.0 and 7.4 are). This class of error is invisible to `terraform validate` because it is enforced server-side. Every version, image id, profile slug and datacenter literal across all examples was audited against the platform config; the rest were correct.
- **`docs/index.md` — the provider's Terraform Registry landing page — showed pre-0.3.0 HCL throughout**, including read-only VPS/cache/database attributes and `rules { }` firewall blocks. Same for `README.md` and the guides.
- Every resource and data source page realigned with the schema: read-only attributes no longer presented as settable, required arguments no longer marked optional, removed attributes deleted, timeout defaults corrected against the code, and import examples corrected to the right ID type (UUID vs integer).
- Registry protocol metadata: `terraform-registry-manifest.json` is now published as a release asset. Without it the registry advertises protocol 5.0 for every published version, while `providerserver.Serve` (terraform-plugin-framework v1.17) actually speaks 6.0.

### Added

- Documentation for the six previously undocumented resources: `parameter_group`, `database_replica`, `cache_snapshot`, `database_snapshot`, `static_site`, `static_site_domain`.
- Documentation for the four previously undocumented data sources: `parameter_groups`, `cache_snapshots`, `database_snapshots`, `static_sites`.
- Cache and database pages now carry a plan-slug table mapping each slug to its dashboard display name (`micro`=DD Puiu, `small`=DD Uzlina, `medium`=DD Matita, `large`=DD Sinoe). Confusing the slug with the display name is what prompted the original report.

### Known upstream issues

- Firewall rule `order` and `name` are still not honoured by the API, and this is now documented on the firewall page and in the example. `FirewallManagementController::store()` reads `$ruleData['priority']` while the request validates neither `order` nor `priority`, so rules are always auto-numbered in submission sequence; `FirewallResource` serializes a non-existent `priority` column and never returns `order`, and reads rule `name` from a column that does not exist. Setting either attribute surfaces "inconsistent result after apply". A platform-side fix is tracked separately.

### Verification

All 113 HCL blocks across the documentation were extracted and validated against the provider schema (111 complete configurations valid; 2 are intentional `# ... existing config ...` fragments). Every documented attribute was cross-checked against `terraform providers schema -json` — no page documents an attribute the provider does not have.

## [0.3.1] - 2026-07-19

### Fixed

- **`danubedata_database` examples were not applyable.** The 0.3.0 schema realignment made `cpu_cores`/`memory_size_mb` read-only and `resource_profile` required, but only `examples/complete` was updated to match. `examples/database` failed with "Invalid Configuration for Read-Only Attribute" and `examples/database-mysql` additionally failed with "Missing required argument". Both now validate.
- **`docs/resources/database.md` documented a schema that no longer exists.** It listed `cpu_cores`/`memory_size_mb` as settable arguments, marked `resource_profile` optional when it is required, showed a `db-medium` profile value that has never been valid, and gave 20m create/update timeout defaults where the code uses 30m. The import example used an integer ID; database instance IDs are UUIDs.

### Changed

- `resource_profile` schema description now enumerates the valid slugs (`micro`, `small`, `medium`, `large`) with their dashboard display names (DD Puiu, DD Uzlina, DD Matita, DD Sinoe). It previously listed only "small, medium, large", omitting `micro` entirely — the slug-vs-display-name gap was a reported source of user confusion, including customers selecting a profile roughly 4x their intended spend.
- `monthly_cost` schema description corrected from "dollars" to "euros".
- `docs/resources/database.md` now documents the `database_name` charset restriction (letters, numbers, underscores; no hyphens, unlike the instance `name`), a common first-apply failure.
- `examples/database-mysql` version constraint bumped from `~> 0.1` to `~> 0.3`.

## [0.3.0] - 2026-07-15

### Fixed — API contract drift (2026-07 audit against the live API)

Unit-test fixtures were rewritten to encode the current API contract, so this class of drift now fails CI instead of passing against stale mocks.

#### Breaking decode bugs (resources were non-functional against production)
- Snapshot IDs (VPS, cache, database) are integers in API responses; the client decoded them as strings and failed on every create/list/get. All snapshot waiters also polled for status `completed` — the API's terminal status is `ready` — and now fail fast on the real failure statuses (`failed`, `create_failed`/`restore_failed`) instead of hanging until timeout.
- `danubedata_vps.ssh_key_id` is numeric in responses; decoding it as a string broke every read of an SSH-key-authenticated VPS.
- Static site and static site domain IDs are UUIDs; the client decoded them as integers, breaking all reads. Domain response fields realigned: `verification_status`/`tls_status`/`deployment_status`/`is_primary`/`dns_instructions` (nested object) replace the removed `status`/`type`/`verification_record`.
- Storage bucket `tags` is a string array, not a map; buckets with tags were unreadable.

#### Serverless — field vocabulary realigned with the current API
- `deployment_type` values are now `docker_image`/`git_repository`/`zip_upload`.
- Renamed attributes: `image_url`→`image` (+ new `image_tag`, default `latest`), `git_repository`→`repository_url`, `git_branch`→`repository_branch`, `min_instances`→`min_scale`, `max_instances`→`max_scale`. Added `source_type`, `git_auth_type`, `git_credentials` (sensitive) for git deployments.
- `repository_url` no longer forces replacement (the API supports in-place edits).

#### Firewalls — realigned with the 2025-10 firewall model
- Rule `action` is `allow`/`deny` (was `accept`/`drop`); rule ordering attribute is `order` (was `priority`); protocols `gre`/`esp` added.
- Removed `default_action` and `is_default` (no longer exist in the API; they caused "inconsistent result after apply" on every create).
- Rule changes are now sent on update (previously silently dropped).

#### Silent no-ops and perpetual diffs
- `danubedata_vps`: `cpu_cores`/`memory_size_gb`/`storage_size_gb` are Computed (derived from `resource_profile`; the API never accepted them), password changes no longer pretend to update in place, and `auth_method`/`ssh_key_id`/`custom_cloud_init`/`network_stack`/`password` now correctly force replacement. `private_ip` is read from `connection_info`. Datacenter validator matches the API (`fsn1` only).
- `danubedata_cache`: `memory_size_mb`/`cpu_cores` are Computed; name validator matches the API (2–63 chars, lowercase DNS-safe); hardcoded `resource_profile` list removed (plans are dynamic).
- `danubedata_database`: name length matches the API (2–63); hardcoded `resource_profile` list removed; datacenter `ash` removed (not offered for databases).
- `parameter_group_id` (cache and database) is preserved in state instead of being nulled on every read (the API does not echo it).
- `danubedata_static_site`: removed `team_id`/`output_directory`/`current_deployment_id` (not part of the API contract; `team_id` forced replacement on every refresh). Added `plan` (defaults to `free`).
- Cache/database engine mapping now prefers the API's `provider.type` over the display name; the caches data source no longer reports a `datacenter` the API never returns.

### Added
- `danubedata_database.storage_size_gb` is now configurable (Optional+Computed): grow-only storage resize via update, with create-then-resize when the configured value exceeds the plan minimum at create time. Shrinking is rejected by the API.

### Known upstream issues
- Firewall rule `order` and rule `name` are accepted but not persisted/echoed by the API, and rule updates are not yet applied server-side; setting them surfaces "inconsistent result after apply" until the platform fix ships.

## [0.2.0] - 2026-04-20

### Added

#### Resources
- `danubedata_parameter_group` - Manage cache, database, and queue parameter groups with custom parameters and locked keys.
- `danubedata_database_replica` - Manage read replicas for database instances (use `count`/`for_each` + `depends_on` to serialize creation).
- `danubedata_cache_snapshot` - Manage snapshots of cache instances.
- `danubedata_database_snapshot` - Manage snapshots of database instances.
- `danubedata_static_site` - Manage static sites (Pages). Build/deploy triggers remain a CLI/CI concern.
- `danubedata_static_site_domain` - Attach custom domains to static sites with automatic verification trigger.

#### Data Sources
- `danubedata_parameter_groups` - List parameter groups, filterable by type and provider.
- `danubedata_cache_snapshots` - List cache snapshots.
- `danubedata_database_snapshots` - List database snapshots.
- `danubedata_static_sites` - List static sites for a team.

#### Attributes
- `danubedata_cache.password` - Sensitive computed attribute exposing the cache password (from `GET /cache/{id}/connection-info`).
- `danubedata_cache.connection_info` - Sensitive computed attribute exposing the cache connection URI.
- `danubedata_cache.dns_enabled` - Optional bool for toggling public DNS via declarative state. Out-of-band DNS changes are not detected until re-applied (API limitation).
- `danubedata_database.password` - Sensitive computed attribute exposing the root password.
- `danubedata_database.connection_info` - Sensitive computed attribute exposing the database connection URI.
- `danubedata_database.dns_enabled` - Optional bool for toggling public DNS (same limitation as cache).
- `danubedata_vps.password` - Now `Optional + Computed`: always populated after provisioning from `GET /vps/{id}/password`.

### Design decisions
- **Not added to the provider** (left to CLI/CI by design):
  - Lifecycle actions: `vps start|stop|reboot|reinstall`, `cache start|stop`, `database start|stop`.
  - Snapshot restore/clone (one-shot recovery operations).
  - Serverless deploy triggers (CI/CD concern).
  - Metrics/status/usage endpoints (read-only telemetry).
  - Access key rotation (handled via `terraform taint`).

## [0.1.0] - 2025-01-19

### Added

- Initial release of the DanubeData Terraform Provider

#### Resources
- `danubedata_vps` - Manage VPS instances with support for:
  - Multiple OS images (Ubuntu, Debian, AlmaLinux, Rocky, Fedora, Alpine)
  - Custom CPU, memory, and storage allocation
  - SSH key and password authentication
  - IPv4/IPv6 dual-stack networking
  - Custom cloud-init configuration

- `danubedata_ssh_key` - Manage SSH keys for VPS authentication

- `danubedata_firewall` - Manage firewalls with:
  - Inbound and outbound rules
  - TCP, UDP, ICMP, and all protocol support
  - Port range specifications
  - Source IP filtering
  - Rule priorities

- `danubedata_cache` - Manage cache instances with support for:
  - Redis, Valkey, Dragonfly providers via `cache_provider` attribute
  - Resource profiles for simplified configuration
  - Custom memory and CPU allocation

- `danubedata_database` - Manage database instances with support for:
  - MySQL, PostgreSQL, MariaDB engines via `engine` attribute
  - Resource profiles for simplified configuration
  - Custom storage, memory, and CPU allocation

- `danubedata_storage_bucket` - Manage S3-compatible storage buckets with:
  - Versioning support
  - Public/private access control
  - Server-side encryption

- `danubedata_storage_access_key` - Manage S3 access keys

- `danubedata_serverless` - Manage serverless containers with:
  - Docker image deployment
  - Git repository deployment
  - Scale-to-zero support
  - Environment variables
  - Auto-scaling configuration

- `danubedata_vps_snapshot` - Manage VPS snapshots for backup and recovery

#### Data Sources
- `danubedata_ssh_keys` - List SSH keys
- `danubedata_vps_images` - List available VPS images
- `danubedata_cache_providers` - List cache providers
- `danubedata_database_providers` - List database providers

#### Features
- Full CRUD operations for all resources
- Import support for all resources
- Configurable timeouts for create, update, and delete operations
- Comprehensive error handling with detailed messages
- Wait for resource readiness on create/update

### Documentation
- Resource and data source documentation
- Example configurations for common use cases
- Complete infrastructure example

[Unreleased]: https://github.com/AdrianSilaghi/terraform-provider-danubedata/compare/v0.4.1...HEAD
[0.4.1]: https://github.com/AdrianSilaghi/terraform-provider-danubedata/compare/v0.4.0...v0.4.1
[0.5.0]: https://github.com/AdrianSilaghi/terraform-provider-danubedata/compare/v0.4.1...v0.5.0
[0.4.1]: https://github.com/AdrianSilaghi/terraform-provider-danubedata/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/AdrianSilaghi/terraform-provider-danubedata/compare/v0.3.4...v0.4.0
[0.3.4]: https://github.com/AdrianSilaghi/terraform-provider-danubedata/compare/v0.3.3...v0.3.4
[0.3.3]: https://github.com/AdrianSilaghi/terraform-provider-danubedata/compare/v0.3.2...v0.3.3
[0.3.2]: https://github.com/AdrianSilaghi/terraform-provider-danubedata/compare/v0.3.1...v0.3.2
[0.3.1]: https://github.com/AdrianSilaghi/terraform-provider-danubedata/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/AdrianSilaghi/terraform-provider-danubedata/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/AdrianSilaghi/terraform-provider-danubedata/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/AdrianSilaghi/terraform-provider-danubedata/releases/tag/v0.1.0
