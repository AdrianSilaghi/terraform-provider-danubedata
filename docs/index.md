# DanubeData Provider

The DanubeData provider enables you to manage infrastructure resources on [DanubeData](https://danubedata.ro) using Terraform or OpenTofu. DanubeData offers managed cloud services including VPS instances, databases, caching, object storage, and serverless containers - all hosted in European datacenters.

## Example Usage

```hcl
terraform {
  required_providers {
    danubedata = {
      source  = "registry.terraform.io/AdrianSilaghi/danubedata"
      version = "~> 0.4"
    }
  }
}

# Configure the provider
provider "danubedata" {
  # API token can be set via DANUBEDATA_API_TOKEN environment variable
}

# Create an SSH key for VPS access
resource "danubedata_ssh_key" "main" {
  name       = "terraform-key"
  public_key = file("~/.ssh/id_ed25519.pub")
}

# Create a VPS instance
resource "danubedata_vps" "web" {
  cpu_platform = "amd"
  name        = "web-server"
  image       = "ubuntu-24.04"
  datacenter  = "fsn1"
  auth_method = "ssh_key"
  ssh_key_id  = danubedata_ssh_key.main.id

  # CPU, memory and storage come from the plan; see resources/vps.md
  resource_profile = "small_shared"
}

# Output the server IP
output "server_ip" {
  value = danubedata_vps.web.public_ip
}
```

## Authentication

The DanubeData provider requires an API token for authentication. You can obtain an API token from your [DanubeData account settings](https://danubedata.ro/user/api-tokens).

### Environment Variable (Recommended)

```bash
export DANUBEDATA_API_TOKEN="your-api-token"
```

Then configure the provider without credentials:

```hcl
provider "danubedata" {}
```

With an account-wide token, also pin the project with `team_id` or
`DANUBEDATA_TEAM_ID`. See [Selecting a project](#selecting-a-project).

### Provider Configuration

You can also configure the token directly in the provider block (not recommended for production):

```hcl
provider "danubedata" {
  api_token = var.danubedata_api_token
}
```

## Selecting a project

Every resource belongs to one project, and one provider block acts on one
project. Set `team_id` to the project's numeric ID, or export
`DANUBEDATA_TEAM_ID`, to say which one:

```hcl
provider "danubedata" {
  team_id = 123
}
```

The provider sends the ID in the `X-Team-Id` header of every request. If you
leave it out, the API chooses: a token locked to one project acts on that
project, and an account-wide token acts on the account's current project, the
one last selected in the console. A locked token cannot act on any other
project, so a different `team_id` is refused with `403 Forbidden`.

**Why set it.** Without `team_id`, an account-wide token follows the console:
new resources are created in whichever project was selected last, and the
listing data sources show that project's resources. A request acts on one
project only, and a resource that belongs to any other project answers
`404 Not Found`. Terraform reads that as a resource deleted outside Terraform:
it drops the resource from state and plans to create it again. Applying that
plan makes a second copy, while the original keeps running, and keeps being
billed, in the other project.

**Several projects.** One provider block cannot switch projects. Declare one
block per project with `alias`, and name it with `provider` on every resource
and data source of that project. Each block needs a token that can reach its
project. One token made with **All your projects** covers every block; it is
read from `DANUBEDATA_API_TOKEN` unless you set `api_token`. Or set `api_token`
in each block to a token made with **This project only** for that project.

```hcl
provider "danubedata" {
  alias   = "production"
  team_id = 123
}

provider "danubedata" {
  alias   = "staging"
  team_id = 456
}

resource "danubedata_database" "production" {
  provider         = danubedata.production
  name             = "app-database"
  engine           = "postgresql"
  version          = "16"
  resource_profile = "small"
  datacenter       = "fsn1"
}

resource "danubedata_database" "staging" {
  provider         = danubedata.staging
  name             = "app-database"
  engine           = "postgresql"
  version          = "16"
  resource_profile = "small"
  datacenter       = "fsn1"
}
```

**Finding a project ID.** `GET /api/v1/user/teams` lists your projects with
their IDs. Without an `X-Team-Id` header, its `current_team_id` is the project
an unpinned provider would act on:

```bash
curl -H "Authorization: Bearer $DANUBEDATA_API_TOKEN" https://danubedata.ro/api/v1/user/teams
```

SSH keys belong to the user, not to a project, so every project shares them.
The header is described in
[Selecting a project with an account-wide token](https://docs.danubedata.ro/api-authentication#selecting-a-project-with-an-account-wide-token).

## Schema

### Optional

- `api_token` (String, Sensitive) - API token for DanubeData authentication. Can also be set via `DANUBEDATA_API_TOKEN` environment variable.
- `base_url` (String) - Base URL for the DanubeData API. Defaults to `https://danubedata.ro/api/v1`. Can also be set via `DANUBEDATA_BASE_URL` environment variable.
- `team_id` (Number) - Positive integer project ID, sent as `X-Team-Id` on every request. Can also be set via `DANUBEDATA_TEAM_ID`. Explicit configuration takes precedence over the environment variable. If unset, the API uses the token's project, or the account's current project. See [Selecting a project](#selecting-a-project).

## Resources

The resource list below describes this source revision. Kafka and the other additions listed in the unreleased changelog require a build from this revision until the next provider release.

The provider supports the following resources:

### Compute
- [danubedata_vps_volume](resources/vps_volume.md) - VPS block volumes
- [danubedata_serverless_schedule](resources/serverless_schedule.md) - Scheduled serverless runs
- [danubedata_serverless_volume](resources/serverless_volume.md) - Persistent container volumes
- [danubedata_serverless_volume_backup](resources/serverless_volume_backup.md) - Container volume backups
- [danubedata_kubernetes_cluster](resources/kubernetes_cluster.md) - Managed Kubernetes clusters
- [danubedata_kubernetes_pool](resources/kubernetes_pool.md) - Kubernetes node pools
- [danubedata_managed_app](resources/managed_app.md) - Managed application instances
- [danubedata_vps](resources/vps.md) - Virtual Private Server instances
- [danubedata_serverless](resources/serverless.md) - Serverless containers with scale-to-zero

### Web Hosting
- [danubedata_static_site](resources/static_site.md) - Managed static site hosting
- [danubedata_static_site_domain](resources/static_site_domain.md) - Custom domains for static sites

### Data Services
- [danubedata_database_high_availability](resources/database_high_availability.md) - MySQL high availability
- [danubedata_database](resources/database.md) - Managed databases (MySQL, PostgreSQL, MariaDB)
- [danubedata_database_replica](resources/database_replica.md) - Read replicas for a database instance
- [danubedata_cache](resources/cache.md) - Managed caching (Redis, Valkey, Dragonfly)
- [danubedata_parameter_group](resources/parameter_group.md) - Custom engine configuration for databases and caches

### Storage
- [danubedata_storage_bucket_policy](resources/storage_bucket_policy.md) - Bucket policies and folder grants
- [danubedata_storage_bucket](resources/storage_bucket.md) - S3-compatible object storage buckets
- [danubedata_storage_access_key](resources/storage_access_key.md) - Storage access credentials

### Security
- [danubedata_floating_ip](resources/floating_ip.md) - Reserved floating IP addresses
- [danubedata_floating_ip_assignment](resources/floating_ip_assignment.md) - Floating IP placement
- [danubedata_firewall_attachment](resources/firewall_attachment.md) - Firewall associations
- [danubedata_registry_access_key](resources/registry_access_key.md) - Container registry credentials
- [danubedata_ssh_key](resources/ssh_key.md) - SSH keys for VPS authentication
- [danubedata_firewall](resources/firewall.md) - Network firewall rules

### Backup
- [danubedata_vps_snapshot](resources/vps_snapshot.md) - VPS snapshots for backup and recovery
- [danubedata_database_snapshot](resources/database_snapshot.md) - Database instance snapshots
- [danubedata_cache_snapshot](resources/cache_snapshot.md) - Cache instance snapshots

### Messaging
- [danubedata_queue](resources/queue.md) - Apache Kafka clusters and RabbitMQ brokers
- [danubedata_kafka_user](resources/kafka_user.md) - Kafka SCRAM users and ACLs
- [danubedata_kafka_schema_registry](resources/kafka_schema_registry.md) - Kafka schema registry

### Projects and monitoring
- [danubedata_project](resources/project.md) - Project lifecycle
- [danubedata_resource_alert_rule](resources/resource_alert_rule.md) - Resource alert rules
- [danubedata_uptime_check](resources/uptime_check.md) - Uptime checks
- [danubedata_webhook_config](resources/webhook_config.md) - Outgoing project webhooks
- [danubedata_notification_preference](resources/notification_preference.md) - User notification preferences

## Data Sources

### Provider Information
- [danubedata_vps_images](data-sources/vps_images.md) - List available VPS operating system images
- [danubedata_ssh_keys](data-sources/ssh_keys.md) - List SSH keys in your account
- [danubedata_cache_providers](data-sources/cache_providers.md) - List available cache providers
- [danubedata_database_providers](data-sources/database_providers.md) - List available database providers

### Resource Listing
- [danubedata_queues](data-sources/queues.md) - List Kafka and RabbitMQ queues
- [danubedata_kafka_users](data-sources/kafka_users.md) - List Kafka users
- [danubedata_vpss](data-sources/vpss.md) - List all VPS instances
- [danubedata_databases](data-sources/databases.md) - List all database instances
- [danubedata_caches](data-sources/caches.md) - List all cache instances
- [danubedata_firewalls](data-sources/firewalls.md) - List all firewalls
- [danubedata_serverless_containers](data-sources/serverless_containers.md) - List all serverless containers
- [danubedata_static_sites](data-sources/static_sites.md) - List all static sites
- [danubedata_storage_buckets](data-sources/storage_buckets.md) - List all storage buckets
- [danubedata_storage_access_keys](data-sources/storage_access_keys.md) - List all storage access keys
- [danubedata_parameter_groups](data-sources/parameter_groups.md) - List parameter groups for cache and database engines
- [danubedata_vps_snapshots](data-sources/vps_snapshots.md) - List all VPS snapshots
- [danubedata_cache_snapshots](data-sources/cache_snapshots.md) - List all cache snapshots
- [danubedata_database_snapshots](data-sources/database_snapshots.md) - List all database snapshots

## Getting Started

### Prerequisites

1. A DanubeData account - [Sign up](https://danubedata.ro/register)
2. An API token from your [account settings](https://danubedata.ro/user/api-tokens)
3. Terraform 1.0 or later, or OpenTofu (tested with 1.13.9)

### Quick Start

1. **Set your API token:**

```bash
export DANUBEDATA_API_TOKEN="your-api-token"
```

2. **Create a Terraform configuration:**

```hcl
terraform {
  required_providers {
    danubedata = {
      source  = "registry.terraform.io/AdrianSilaghi/danubedata"
      version = "~> 0.4"
    }
  }
}

provider "danubedata" {}

resource "danubedata_ssh_key" "main" {
  name       = "my-key"
  public_key = file("~/.ssh/id_ed25519.pub")
}

resource "danubedata_vps" "example" {
  cpu_platform = "amd"
  name        = "my-first-vps"
  image       = "ubuntu-24.04"
  datacenter  = "fsn1"
  auth_method = "ssh_key"
  ssh_key_id  = danubedata_ssh_key.main.id
}
```

3. **Initialize and validate**

For OpenTofu, run `tofu init` and `tofu validate`. The explicit registry hostname installs the published DanubeData provider. For existing configurations, check the provider address in state and the dependency lockfile before changing it.

For Terraform, run these commands:

```bash
terraform init
terraform validate
```

## Common Patterns

### Web Application Stack

```hcl
# SSH Key
resource "danubedata_ssh_key" "deploy" {
  name       = "deploy-key"
  public_key = file("~/.ssh/id_ed25519.pub")
}

# Web Server VPS
resource "danubedata_vps" "web" {
  cpu_platform = "amd"
  name        = "web-server"
  image       = "ubuntu-24.04"
  datacenter  = "fsn1"
  auth_method = "ssh_key"
  ssh_key_id  = danubedata_ssh_key.deploy.id

  resource_profile = "small_shared"
}

# Database
resource "danubedata_database" "db" {
  name             = "app-database"
  engine           = "postgresql"
  version          = "16"
  resource_profile = "small"
  storage_size_gb  = 20 # optional: grows storage beyond the plan's included amount
  datacenter       = "fsn1"
}

# Cache
resource "danubedata_cache" "cache" {
  name             = "app-cache"
  cache_provider   = "redis"
  version          = "8.0"
  resource_profile = "micro"
  datacenter       = "fsn1"
}

# Object Storage for assets
resource "danubedata_storage_bucket" "assets" {
  name               = "app-assets"
  region             = "fsn1"
  versioning_enabled = true
}
```

### Firewall Configuration

```hcl
resource "danubedata_firewall" "web" {
  name        = "web-firewall"
  description = "Allow SSH, HTTP and HTTPS"

  # `rules` is a list attribute, not a repeated block.
  rules = [
    # SSH
    {
      action           = "allow"
      direction        = "inbound"
      protocol         = "tcp"
      port_range_start = 22
      port_range_end   = 22
      source_ips       = ["0.0.0.0/0"]
    },
    # HTTP
    {
      action           = "allow"
      direction        = "inbound"
      protocol         = "tcp"
      port_range_start = 80
      port_range_end   = 80
      source_ips       = ["0.0.0.0/0"]
    },
    # HTTPS
    {
      action           = "allow"
      direction        = "inbound"
      protocol         = "tcp"
      port_range_start = 443
      port_range_end   = 443
      source_ips       = ["0.0.0.0/0"]
    },
  ]
}
```

## Importing Existing Resources

All resources support importing existing infrastructure into Terraform state:

```bash
# Import a VPS
terraform import danubedata_vps.example vps-abc123

# Import a database
terraform import danubedata_database.example db-abc123

# Import a cache
terraform import danubedata_cache.example cache-abc123

# Import a storage bucket
terraform import danubedata_storage_bucket.example bucket-abc123
```

## Best Practices

### State Management

Use remote state storage for team collaboration:

```hcl
terraform {
  backend "s3" {
    bucket = "terraform-state"
    key    = "danubedata/terraform.tfstate"
    region = "us-east-1" # ignored by DanubeData, but the backend requires it

    endpoints = {
      s3 = "https://s3.danubedata.ro"
    }

    skip_credentials_validation = true
    skip_metadata_api_check     = true
    skip_requesting_account_id  = true
    use_path_style              = true
    use_lockfile                = true # S3-native state locking
  }
}
```

Create the bucket and an access key with `danubedata_storage_bucket` and
`danubedata_storage_access_key` first, then supply the key as
`AWS_ACCESS_KEY_ID` / `AWS_SECRET_ACCESS_KEY`.

### Sensitive Values

Use environment variables or Terraform variables for sensitive values:

```hcl
variable "db_password" {
  type      = string
  sensitive = true
}
```

### Resource Profiles

`resource_profile` selects the plan, and it is the only place CPU, memory and
storage are set. The matching `cpu_cores`, `memory_size_gb` / `memory_size_mb`
and `storage_size_gb` attributes are read-only — setting them fails at plan
time. Resize by changing the profile.

```hcl
resource "danubedata_vps" "web" {
  cpu_platform = "amd"
  name             = "web-server"
  image            = "ubuntu-24.04"
  datacenter       = "fsn1"
  resource_profile = "small_shared"
  auth_method      = "ssh_key"
  ssh_key_id       = danubedata_ssh_key.main.id
}
```

VPS and the data services use different slugs: VPS profiles are
`pico_shared`, `nano_shared`, `micro_shared`, `nano`, `small_shared`, `micro`,
`medium_shared`, `small`, `large_shared`, `medium`, `large` and `xlarge`, while
cache and database profiles are `micro`, `small`, `medium` and `large`. The
dashboard shows display names rather than slugs; the slug is what goes in
configuration. See the individual resource pages for the full tables, and
<https://danubedata.ro/pricing> for current pricing.

## Support

- [Documentation](https://danubedata.ro/docs)
- [API Reference](https://danubedata.ro/docs?page=api-overview)
- [Contact Support](https://danubedata.ro/contact)
- [GitHub Issues](https://github.com/AdrianSilaghi/terraform-provider-danubedata/issues)
