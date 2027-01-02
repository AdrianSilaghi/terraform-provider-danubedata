# danubedata_vps

Manages a VPS (Virtual Private Server) instance.

## Example Usage

### Basic VPS with SSH Key

```hcl
resource "danubedata_ssh_key" "main" {
  name       = "my-key"
  public_key = file("~/.ssh/id_ed25519.pub")
}

resource "danubedata_vps" "web" {
  name             = "web-server"
  image            = "ubuntu-24.04"
  datacenter       = "fsn1"
  resource_profile = "nano_shared"
  cpu_platform     = "amd"
  auth_method      = "ssh_key"
  ssh_key_id       = danubedata_ssh_key.main.id
}

output "web_ip" {
  value = danubedata_vps.web.public_ip
}
```

### VPS on a Dedicated-CPU Profile

vCPU, memory and disk all come from `resource_profile` and cannot be set
individually.

```hcl
resource "danubedata_vps" "app" {
  name                = "app-server"
  image               = "debian-12"
  datacenter          = "fsn1"
  resource_profile    = "small"
  cpu_allocation_type = "dedicated"
  cpu_platform       = "intel"
  auth_method         = "ssh_key"
  ssh_key_id          = danubedata_ssh_key.main.id
}
```

### VPS with Password Authentication

```hcl
resource "danubedata_vps" "dev" {
  name        = "dev-server"
  image       = "ubuntu-24.04"
  datacenter  = "fsn1"
  auth_method = "password"
  cpu_platform = "amd"
  password    = var.server_password # at least 12 characters
}
```

### IPv6-only VPS

```hcl
resource "danubedata_vps" "edge" {
  name          = "edge-node"
  image         = "ubuntu-24.04"
  datacenter    = "fsn1"
  network_stack = "ipv6_only"
  cpu_platform = "amd"
  auth_method   = "ssh_key"
  ssh_key_id    = danubedata_ssh_key.main.id
}
```

## Resource Profiles

`resource_profile` selects the plan, and it is the only place vCPU, memory and
disk are set. Use the **slug** — the dashboard and pricing page show a display
name (e.g. "DD Litcov"), which is not a valid value here.

| Shared vCPU     | Dedicated vCPU |
| --------------- | -------------- |
| `pico_shared`   | `nano`         |
| `nano_shared`   | `micro`        |
| `micro_shared`  | `small`        |
| `small_shared`  | `medium`       |
| `medium_shared` | `large`        |
| `large_shared`  | `xlarge`       |

Defaults to `nano_shared`. For current specs and pricing see
<https://danubedata.ro/pricing>. Not every profile is available to every
account — profiles above your account's limit, and plans restricted to
particular teams, are rejected at apply time.

## Argument Reference

### Required

* `name` - Name of the VPS instance. Lowercase alphanumeric and hyphens only,
  starting and ending with an alphanumeric character, 2-39 characters.
  Changing this forces a new resource.
* `image` - Operating system image, e.g. `ubuntu-24.04` or `debian-12`. Use the
  `danubedata_vps_images` data source for the current list. Changing this
  forces a new resource.
* `datacenter` - Datacenter location. Only `fsn1` is accepted. Changing this
  forces a new resource.
* `cpu_platform` - Processor platform, `amd` or `intel`; the API has no default. Intel supports dedicated plans only. Changing this replaces the VPS.
* `auth_method` - Authentication method. One of `ssh_key`, `password`. Changing
  this forces a new resource.

### Optional

* `resource_profile` - Plan slug; see [Resource Profiles](#resource-profiles).
  Defaults to `nano_shared`. Changing this resizes the instance in place.
* `cpu_allocation_type` - CPU allocation type. One of `shared`, `dedicated`.
  Defaults to the selected plan's type. When set, it must match the plan type. Changing this is applied in place.
* `ssh_key_id` - ID of the SSH key to install. Required when `auth_method` is
  `ssh_key`. Changing this forces a new resource.
* `password` - Root password. Required when `auth_method` is `password`, and
  must be at least 12 characters. When `auth_method` is `ssh_key`, leave it
  unset — the API generates a password after provisioning and the provider
  reads it back into state. Changing a value you configured forces a new
  resource. Sensitive.
* `network_tier` - `standard` (default) or `10g`. The API validates 10 Gb eligibility. Changing this replaces the VPS.
* `primary_ipv4_floating_ip_id` / `primary_ipv6_floating_ip_id` - Existing reserved Floating IP IDs to use as primary addresses. Changing either replaces the VPS.
* `network_stack` - Network stack. One of `ipv4_only`, `ipv6_only`,
  `dual_stack`. Defaults to `dual_stack`. Changing a value you configured
  forces a new resource.
* `delete_protection` - While `true`, DanubeData refuses to delete the VPS, reinstall it or restore a snapshot over it. Leaving the argument out keeps the current setting, including one made in the console. Terraform cannot destroy or replace a protected VPS: set `delete_protection = false`, apply, then make the destructive change. A change that replaces the resource fails if both are in the same apply. The plan itself fails, so resources that depend on a protected one are left alone. A tainted or `-replace` replacement is refused by the volumes and snapshots that would go with it; firewall attachments and floating IP assignments are still removed before the API refuses. If an apply reports that delete protection is not on, run `terraform untaint` on the resource before applying again. Changing it does not require a stopped VPS.
* `auto_start` - Restart automatically after a VPS configuration change.
* `monitoring_enabled` - Enable the VPS monitoring setting.
* `automated_snapshots_enabled` - Enable the automated VPS snapshot schedule.

The VPS API requires the instance to be stopped before changing these four settings. Snapshot selection at creation and settings readback require the API release that exposes `instance.configuration` and `instance.automated_snapshots_enabled`.

* `marketplace_app_id` - Positive numeric ID of an enabled Marketplace app compatible with the chosen image and plan. The app installs at first boot. Changing or removing the ID replaces the VPS. The API omits this ID on read, so imports cannot recover it and external changes cannot be detected. Adding it to an imported VPS plans replacement.
* `custom_cloud_init` - Custom cloud-init configuration script, max 10000
  characters. Changing this forces a new resource.

### Timeouts

* `create` - (Default `30m`) Time to wait for VPS creation.
* `update` - (Default `30m`) Time to wait for VPS updates.
* `delete` - (Default `15m`) Time to wait for VPS deletion.

## Attribute Reference

In addition to the arguments above, the following are exported:

* `id` - The VPS instance ID.
* `status_label` - Human-readable status label.
* `vnc_access_url` - VNC access URL when available.
* `team_id` / `user_id` - Owning project and user IDs.
* `can_be_started` / `can_be_stopped` / `can_be_rebooted` / `can_be_destroyed` - Current allowed actions.
* `status` - Current status (`pending`, `provisioning`, `running`, `stopped`,
  `error`).
* `cpu_cores` - vCPU count, derived from `resource_profile`.
* `memory_size_gb` - Memory in GB, derived from `resource_profile`.
* `storage_size_gb` - Disk size in GB, derived from `resource_profile`.
* `public_ip` - Public IPv4 address.
* `private_ip` - Private IP address.
* `ipv6_address` - IPv6 address.
* `monthly_cost` - Estimated monthly cost in the API billing currency.
* `monthly_cost_cents` - Estimated monthly cost in cents.
* `created_at` / `updated_at` / `deployed_at` - Timestamps.

~> **Note** `cpu_cores`, `memory_size_gb` and `storage_size_gb` are read-only.
They are derived from `resource_profile` and cannot be set in configuration;
doing so fails at plan time. Resize by changing `resource_profile`.

## Import

VPS instances can be imported using their ID, which is a UUID:

```bash
terraform import danubedata_vps.example 9f8c2d14-3b7a-4e51-9c6d-2a1f8e0b7c33
```

## Notes

- `password` is stored in state, whether you set it or the API generated it.
  Protect your state file accordingly.
- Only `resource_profile` and `cpu_allocation_type` are updated in place. Every
  other argument replaces the instance when changed, which destroys the disk.
- In-place resize is asynchronous. Apply confirms the API accepted the requested
  settings; the API does not expose an applied revision to confirm that the VM
  has finished resizing. Check the console for completion before depending on
  the new capacity.
- Deleting a VPS also deletes its snapshots. See `danubedata_vps_snapshot`.
- Pin the project with provider `team_id` or `DANUBEDATA_TEAM_ID`. Otherwise,
  a project-locked token uses its project and an account-wide token uses the
  account's current project. Confirm the selected project before applying.

## Deletion

Destroy requires `vps:delete` and project permission to delete the instance. If the API requires a running instance to be stopped, the provider stops it using `vps:write`, waits for it to stop, then retries deletion. If the stop is denied, an authorized operator can stop the instance and retry destroy. Delete attached volumes before destroying the VPS. The delete is permanent: the provider sends `permanent=true`, so it does not wait in the platform's delete recovery window and cannot be restored. The same applies when a change replaces the resource: the old one and its data are erased. Set `delete_protection = true` to have such a plan fail.

A resource deleted elsewhere (the console, the API or the CLI) can still be waiting to be erased. Refreshing it then shows a warning with the erase date; restore it before that date to keep it.
