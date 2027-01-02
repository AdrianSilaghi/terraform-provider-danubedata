# danubedata_database

Manages a managed database instance (MySQL, PostgreSQL, or MariaDB).

## Example Usage

### PostgreSQL Database

```hcl
resource "danubedata_database" "postgres" {
  name             = "analytics-db"
  database_name    = "analytics"
  engine           = "postgresql"
  version          = "18"
  resource_profile = "small"
  datacenter       = "fsn1"
}

output "postgres_endpoint" {
  value = danubedata_database.postgres.endpoint
}
```

### MySQL Database

```hcl
resource "danubedata_database" "mysql" {
  name             = "app-db"
  database_name    = "app_production"
  engine           = "mysql"
  version          = "8.4"
  resource_profile = "medium"
  datacenter       = "fsn1"
}
```

### MariaDB with Additional Storage

`storage_size_gb` defaults to the profile's included storage. Set it higher to
provision extra storage; it can be grown later but never shrunk.

```hcl
resource "danubedata_database" "mariadb" {
  name             = "legacy-db"
  database_name    = "legacy_app"
  engine           = "mariadb"
  resource_profile = "small"
  storage_size_gb  = 100
  datacenter       = "fsn1"
}
```

## Resource Profiles

`resource_profile` selects the plan, and it is the only place CPU, memory and
included storage are set. Use the **slug** in the left column — the dashboard and
pricing page show the display name, which is not a valid value here.

| Slug     | Display name | vCPU | RAM  | Included storage |
| -------- | ------------ | ---- | ---- | ---------------- |
| `micro`  | DD Puiu      | 1    | 1 GB | 10 GB            |
| `small`  | DD Uzlina    | 1    | 2 GB | 20 GB            |
| `medium` | DD Matita    | 2    | 4 GB | 50 GB            |
| `large`  | DD Sinoe     | 4    | 8 GB | 100 GB           |

For current pricing see <https://danubedata.ro/pricing>. Profiles above your
account's limit are rejected at apply time; request an increase from Account
Limits in the dashboard.

## Argument Reference

### Required

* `name` - Name of the database instance. Lowercase alphanumeric and hyphens
  only (DNS compatible), 2-46 characters (30 for MariaDB, 22 for MySQL). Changing this forces a new resource.
* `engine` - Database engine. One of `mysql`, `postgresql`, `mariadb`.
  Changing this forces a new resource.
* `resource_profile` - Plan slug; see [Resource Profiles](#resource-profiles).
* `datacenter` - Datacenter location. One of `fsn1`, `nbg1`, `hel1`.
  Changing this forces a new resource.

### Optional

* `database_name` - Name of the initial database to create. Must start with a
  letter and contain only letters, numbers and underscores, max 64 characters.
  **Hyphens are not permitted**, even though the instance `name` allows them.
  Changing this forces a new resource.
* `version` - Engine version, e.g. `18` for PostgreSQL or `8.4` for MySQL.
  Defaults to the current default version for the engine. Available versions
  are validated by the API. Changing the version replaces the instance.
* `storage_size_gb` - Storage in GB. Defaults to the profile's included
  storage. May only be increased — the API rejects shrinking.
* `parameter_group_id` - ID of a parameter group for custom engine
  configuration. Must be a positive numeric ID matching the instance's engine
  and version. Removing it sends `null` to the API.
* `configuration` - Map of engine settings (string values) that override
  unlocked settings from the parameter group. The API replaces the complete override map on update. Include any write-only overrides you need to keep, particularly when importing an existing database. An empty map clears overrides.
* `network_tier` - `standard` (default) or `10g`. The 10 Gb tier requires
  account enrollment and location availability. Changing it replaces the
  instance.
* `automated_snapshots_enabled` - Enable automated backups. Because creation
  does not accept this field, the provider sets it immediately after the
  database reaches `running`.
* `storage_autoscaling_enabled` - Automatically grow storage when it fills.
  Supported only by database types whose storage can grow.
* `storage_autoscale_threshold_percent` - Usage threshold from 1 to 100%.
  Defaults to the API policy value when omitted.
* `storage_autoscale_increment_gib` - Growth step in GiB, at least 1. Defaults
  to the API policy value when omitted.
* `dns_enabled` - Whether to expose the instance publicly via DNS and a TCP
  load balancer. Defaults to `false`. Note that the API does not return live
  DNS state, so out-of-band changes are not detected until the next apply that
  explicitly re-sets this field.

### Timeouts

* `create` - (Default `30m`) Time to wait for database creation.
* `update` - (Default `30m`) Time to wait for database updates.
* `delete` - (Default `15m`) Time to wait for database deletion.

### Delete protection

* `delete_protection` - (Optional) While `true`, DanubeData refuses to delete the database or restore a backup over it. Leaving the argument out keeps the current setting, including one made in the console. Terraform cannot destroy or replace a protected database: set `delete_protection = false`, apply, then make the destructive change. A change that replaces the resource fails if both are in the same apply. The plan itself fails, so resources that depend on a protected one are left alone. A tainted or `-replace` replacement is refused by the snapshots and replicas that would go with it; high availability is still removed before the API refuses. If an apply reports that delete protection is not on, run `terraform untaint` on the resource before applying again.

## Attribute Reference

In addition to the arguments above, the following are exported:

* `id` - The database instance ID.
* `status` - Current status (`pending`, `provisioning`, `running`, `stopped`,
  `error`).
* `cpu_cores` - vCPU count, derived from `resource_profile`.
* `memory_size_mb` - Memory in MB, derived from `resource_profile`.
* `endpoint` - Connection endpoint hostname.
* `port` - Connection port.
* `username` - Admin username.
* `password` - Admin password. Sensitive.
* `connection_info` - Full connection URI. Sensitive.
* `monthly_cost` - Estimated monthly cost in euros.
* `monthly_cost_cents` - Estimated monthly cost in cents.
* `created_at` / `updated_at` / `deployed_at` - Timestamps.

~> **Note** `cpu_cores` and `memory_size_mb` are read-only. They are derived
from `resource_profile` and cannot be set in configuration; doing so fails at
plan time. Resize by changing `resource_profile`.

## Import

Database instances can be imported using their ID:

```bash
terraform import danubedata_database.example 9f8c2d14-3b7a-4e51-9c6d-2a1f8e0b7c33
```

## Notes

- `password` and `connection_info` are stored in state. Protect your state file
  accordingly.
- Storage can only be grown, never shrunk.
- Changing `resource_profile` resizes in place; changing `engine`, `name`,
  `database_name`, `version`, `network_tier` or `datacenter` replaces the instance.
- Refresh and import report the assigned parameter group, the effective automated backup switch and public per-instance overrides. The API lists observable setting names in `readable_configuration_keys`. Values outside that list stay in state only when explicitly managed. Older API versions retain previously configured values on refresh.
- Pin the project with provider `team_id` or `DANUBEDATA_TEAM_ID`. Otherwise,
  a project-locked token uses its project and an account-wide token uses the
  account's current project. Confirm the selected project before applying.

## Deletion

A running database can be deleted directly. Destroy requires `database:delete` and project permission to delete the instance. If a kept backup is in progress, wait for it to finish and retry. The delete is permanent: the provider sends `permanent=true`, so it does not wait in the platform's delete recovery window and cannot be restored. The same applies when a change replaces the resource: the old one and its data are erased. Set `delete_protection = true` to have such a plan fail.

A resource deleted elsewhere (the console, the API or the CLI) can still be waiting to be erased. Refreshing it then shows a warning with the erase date; restore it before that date to keep it.
