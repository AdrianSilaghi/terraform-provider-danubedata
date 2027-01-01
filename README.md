# Terraform Provider for DanubeData

The DanubeData Terraform provider allows you to manage [DanubeData](https://danubedata.ro) infrastructure resources using Terraform or OpenTofu.

## Requirements

- [Terraform](https://www.terraform.io/downloads.html) >= 1.0 or [OpenTofu](https://opentofu.org/docs/intro/install/) (tested with 1.13.9)
- [Go](https://go.dev/doc/install) >= 1.26.10 (for building from source)
- A DanubeData account and API token

## Installation

### From Terraform Registry (Recommended)

```hcl
terraform {
  required_providers {
    danubedata = {
      source  = "registry.terraform.io/AdrianSilaghi/danubedata"
      version = "~> 0.4"
    }
  }
}
```

For a new configuration, both tools use this full address to install the signed provider from the Terraform Registry. If your configuration already manages resources, check the provider address in your state and dependency lockfile before changing it.

### Building from Source

```bash
git clone https://github.com/AdrianSilaghi/terraform-provider-danubedata.git
cd terraform-provider-danubedata
make install VERSION=0.4.0-dev
```

For local testing, set `version = "= 0.4.0-dev"` in `required_providers` to match
the installed build. This does not publish a provider release.

## Authentication

The provider requires an API token for authentication. You can provide it in several ways:

### Environment Variable (Recommended)

```bash
export DANUBEDATA_API_TOKEN="your-api-token"
```

For an account-wide token, pin the project with `DANUBEDATA_TEAM_ID` or a
`team_id` provider argument. The provider sends `X-Team-Id` on every request.
Without it, requests use the token's project or the account's current project.
A project-locked token cannot select another project.

```hcl
provider "danubedata" {
  team_id = 123
}
```

One provider block acts on one project. To manage several projects, declare an
aliased provider block for each; see
[Selecting a project](docs/index.md#selecting-a-project).

### Provider Configuration

```hcl
provider "danubedata" {
  api_token = "your-api-token"  # Not recommended for production
}
```

## Quick Start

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

# Create an SSH key
resource "danubedata_ssh_key" "example" {
  name       = "my-ssh-key"
  public_key = file("~/.ssh/id_ed25519.pub")
}

# Create a VPS instance
resource "danubedata_vps" "example" {
  cpu_platform = "amd"
  name        = "my-server"
  image       = "ubuntu-22.04"
  datacenter  = "fsn1"
  auth_method = "ssh_key"
  ssh_key_id  = danubedata_ssh_key.example.id

  # Optional: pick a plan. CPU, memory and storage follow from it and are
  # read-only; setting them directly fails at plan time.
  resource_profile = "micro_shared"
}

output "server_ip" {
  value = danubedata_vps.example.public_ip
}
```

Save the configuration as `main.tf`. Run `tofu init` and `tofu validate` with OpenTofu, or `terraform init` and `terraform validate` with Terraform.

## Resources

The resource list below describes this source revision. Kafka and the other additions listed in the unreleased changelog require a build from this revision until the next provider release.

| Resource | Description |
|----------|-------------|
| [danubedata_vps](docs/resources/vps.md) | Manage VPS instances |
| [danubedata_ssh_key](docs/resources/ssh_key.md) | Manage SSH keys |
| [danubedata_firewall](docs/resources/firewall.md) | Manage firewalls with rules |
| [danubedata_cache](docs/resources/cache.md) | Manage Redis/Valkey/Dragonfly cache instances |
| [danubedata_database](docs/resources/database.md) | Manage MySQL/PostgreSQL/MariaDB databases |
| [danubedata_database_replica](docs/resources/database_replica.md) | Manage database read replicas |
| [danubedata_parameter_group](docs/resources/parameter_group.md) | Manage engine parameter groups |
| [danubedata_storage_bucket](docs/resources/storage_bucket.md) | Manage S3-compatible storage buckets |
| [danubedata_storage_access_key](docs/resources/storage_access_key.md) | Manage storage access keys |
| [danubedata_serverless](docs/resources/serverless.md) | Manage serverless containers |
| [danubedata_static_site](docs/resources/static_site.md) | Manage static sites |
| [danubedata_static_site_domain](docs/resources/static_site_domain.md) | Manage static site custom domains |
| [danubedata_vps_snapshot](docs/resources/vps_snapshot.md) | Manage VPS snapshots |
| [danubedata_database_snapshot](docs/resources/database_snapshot.md) | Manage database snapshots |
| [danubedata_cache_snapshot](docs/resources/cache_snapshot.md) | Manage cache snapshots |
| [danubedata_queue](docs/resources/queue.md) | Apache Kafka clusters and RabbitMQ brokers |
| [danubedata_kafka_user](docs/resources/kafka_user.md) | Kafka SCRAM users and ACLs |
| [danubedata_kafka_schema_registry](docs/resources/kafka_schema_registry.md) | Kafka schema registry |
| [danubedata_vps_volume](docs/resources/vps_volume.md) | VPS block volumes |
| [danubedata_serverless_schedule](docs/resources/serverless_schedule.md) | Scheduled serverless runs |
| [danubedata_serverless_volume](docs/resources/serverless_volume.md) | Persistent container volumes |
| [danubedata_serverless_volume_backup](docs/resources/serverless_volume_backup.md) | Container volume backups |
| [danubedata_kubernetes_cluster](docs/resources/kubernetes_cluster.md) | Managed Kubernetes clusters |
| [danubedata_kubernetes_pool](docs/resources/kubernetes_pool.md) | Kubernetes node pools |
| [danubedata_managed_app](docs/resources/managed_app.md) | Managed application instances |
| [danubedata_database_high_availability](docs/resources/database_high_availability.md) | MySQL high availability |
| [danubedata_floating_ip](docs/resources/floating_ip.md) | Reserved floating IP addresses |
| [danubedata_floating_ip_assignment](docs/resources/floating_ip_assignment.md) | Floating IP placement |
| [danubedata_firewall_attachment](docs/resources/firewall_attachment.md) | Firewall associations |
| [danubedata_registry_access_key](docs/resources/registry_access_key.md) | Container registry credentials |
| [danubedata_storage_bucket_policy](docs/resources/storage_bucket_policy.md) | Bucket policies and folder grants |
| [danubedata_project](docs/resources/project.md) | Project lifecycle |
| [danubedata_resource_alert_rule](docs/resources/resource_alert_rule.md) | Resource alert rules |
| [danubedata_uptime_check](docs/resources/uptime_check.md) | Uptime checks |
| [danubedata_webhook_config](docs/resources/webhook_config.md) | Outgoing project webhooks |
| [danubedata_notification_preference](docs/resources/notification_preference.md) | User notification preferences |

## Data Sources

| Data Source | Description |
|-------------|-------------|
| [danubedata_ssh_keys](docs/data-sources/ssh_keys.md) | List SSH keys |
| [danubedata_vps_images](docs/data-sources/vps_images.md) | List available VPS images |
| [danubedata_cache_providers](docs/data-sources/cache_providers.md) | List cache providers |
| [danubedata_database_providers](docs/data-sources/database_providers.md) | List database providers |
| [danubedata_parameter_groups](docs/data-sources/parameter_groups.md) | List parameter groups |
| [danubedata_vpss](docs/data-sources/vpss.md) | List VPS instances |
| [danubedata_databases](docs/data-sources/databases.md) | List database instances |
| [danubedata_caches](docs/data-sources/caches.md) | List cache instances |
| [danubedata_firewalls](docs/data-sources/firewalls.md) | List firewalls |
| [danubedata_serverless_containers](docs/data-sources/serverless_containers.md) | List serverless containers |
| [danubedata_static_sites](docs/data-sources/static_sites.md) | List static sites |
| [danubedata_storage_buckets](docs/data-sources/storage_buckets.md) | List storage buckets |
| [danubedata_storage_access_keys](docs/data-sources/storage_access_keys.md) | List storage access keys |
| [danubedata_vps_snapshots](docs/data-sources/vps_snapshots.md) | List VPS snapshots |
| [danubedata_cache_snapshots](docs/data-sources/cache_snapshots.md) | List cache snapshots |
| [danubedata_database_snapshots](docs/data-sources/database_snapshots.md) | List database snapshots |
| [danubedata_queues](docs/data-sources/queues.md) | List Kafka and RabbitMQ queues |
| [danubedata_kubernetes_clusters](docs/data-sources/kubernetes_clusters.md) | List Kubernetes clusters |
| [danubedata_managed_apps](docs/data-sources/managed_apps.md) | List managed apps |
| [danubedata_vps_volumes](docs/data-sources/vps_volumes.md) | List VPS volumes |
| [danubedata_kafka_users](docs/data-sources/kafka_users.md) | List Kafka users |

## Examples

See the [examples](examples/) directory for complete configuration examples:

- [VPS with SSH Key](examples/vps-basic/)
- [VPS with Firewall](examples/vps-firewall/)
- [Redis Cache](examples/cache-redis/)
- [MySQL Database](examples/database-mysql/)
- [S3 Storage Bucket](examples/storage-bucket/)
- [Serverless Container](examples/serverless/)
- [Complete Infrastructure](examples/complete/)

## Development

### Prerequisites

- Go 1.26.10+
- Terraform 1.0+
- Make

### Building

```bash
# Build the provider
make build

# Install to local Terraform plugins directory
make install VERSION=0.4.0-dev

# Run tests
make test

# Run tests with coverage
make test-coverage

# Run acceptance tests (requires API token)
make testacc
```

### Running Acceptance Tests

Acceptance tests create real resources and may incur charges. Use a test account.

```bash
export DANUBEDATA_API_TOKEN="your-test-token"
make testacc
```

### Documentation

The pages under `docs/` are maintained by hand — there are no `tfplugindocs`
templates and no `//go:generate` directives behind them. Edit the relevant
Markdown file directly and keep it in step with the provider schema; running a
generator over `docs/` would discard the hand-written content.

See [API compatibility](docs/guides/api-compatibility.md) for migration notes,
contract sources, and the limits of offline verification.

To check a schema claim against the current build:

```bash
go build -o /tmp/terraform-provider-danubedata .
terraform providers schema -json | jq .
```

## Contributing

Contributions are welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

This provider is licensed under the Mozilla Public License 2.0. See [LICENSE](LICENSE) for details.
