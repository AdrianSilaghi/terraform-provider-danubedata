# Getting Started with DanubeData Terraform Provider

This guide walks you through setting up and using the DanubeData Terraform provider to manage your cloud infrastructure.

## Prerequisites

Before you begin, ensure you have:

1. [Terraform](https://www.terraform.io/downloads) 1.0 or later, or [OpenTofu](https://opentofu.org/docs/intro/install/) (tested with 1.13.9)
2. **A DanubeData account** ([Sign up](https://danubedata.ro/register))
3. **An API token** from your [account settings](https://danubedata.ro/user/api-tokens)

## Step 1: Set Up Authentication

The recommended way to authenticate is using an environment variable:

```bash
export DANUBEDATA_API_TOKEN="your-api-token-here"
```

Add this to your shell profile (`~/.bashrc`, `~/.zshrc`, etc.) for persistence.

## Step 2: Create Your First Configuration

Create a new directory for your Terraform project:

```bash
mkdir my-danubedata-project
cd my-danubedata-project
```

Create a file named `main.tf`:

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

# Create an SSH key for server access
resource "danubedata_ssh_key" "main" {
  name       = "my-terraform-key"
  public_key = file("~/.ssh/id_ed25519.pub")
}

# Create a VPS instance
resource "danubedata_vps" "web" {
  cpu_platform = "amd"
  name        = "my-first-server"
  image       = "ubuntu-24.04"
  datacenter  = "fsn1"
  auth_method = "ssh_key"
  ssh_key_id  = danubedata_ssh_key.main.id

  # The plan sets CPU, memory and storage
  resource_profile = "small_shared"
}

# Output useful information
output "server_ip" {
  value       = danubedata_vps.web.public_ip
  description = "Public IP address of the server"
}

output "ssh_command" {
  value       = "ssh root@${danubedata_vps.web.public_ip}"
  description = "SSH command to connect to the server"
}
```

`resource_profile` is where you choose the size — CPU, memory and storage all
follow from the plan and are read-only attributes. `small_shared` is a modest
shared-CPU plan; see the [danubedata_vps](../resources/vps.md) page for the full
list of profiles and <https://danubedata.ro/pricing> for what each one costs.

## Step 3: Initialize the working directory

With OpenTofu, run `tofu init` and `tofu validate`. Use `tofu` for the remaining commands. With Terraform, run:

```bash
terraform init
terraform validate
```

This downloads the DanubeData provider and prepares your project.

## Step 4: Plan Your Infrastructure

Preview the changes Terraform will make:

```bash
terraform plan
```

Review the output to ensure it matches your expectations.

## Step 5: Apply the Configuration

Create your infrastructure:

```bash
terraform apply
```

Type `yes` when prompted to confirm.

## Step 6: Connect to Your Server

After the apply completes, use the output SSH command to connect:

```bash
ssh root@<server_ip>
```

## Step 7: Clean Up (Optional)

When you're done, destroy the resources:

```bash
terraform destroy
```

Type `yes` to confirm deletion.

## Next Steps

Now that you've created your first resource, explore more capabilities:

- **[Web Application Stack](web-application-stack.md)** - Deploy a complete web app with database and cache
- **[CI/CD Integration](ci-cd-integration.md)** - Automate deployments with GitHub Actions

## Troubleshooting

### "Missing API Token" Error

Ensure your API token is set:

```bash
test -n "${DANUBEDATA_API_TOKEN:-}" && echo "Token is set"
```

If empty, set it:

```bash
export DANUBEDATA_API_TOKEN="your-token"
```

### "Resource Not Found" on Import

When importing existing resources, use the resource ID from the DanubeData dashboard:

```bash
terraform import danubedata_vps.web vps-abc123
```

### Timeout Errors

For large resources or slow operations, increase timeouts:

```hcl
resource "danubedata_vps" "large" {
  cpu_platform = "amd"
  name             = "large-server"
  image            = "ubuntu-24.04"
  datacenter       = "fsn1"
  auth_method      = "ssh_key"
  ssh_key_id       = var.ssh_key_id
  resource_profile = "large_shared"

  timeouts {
    create = "30m"
    update = "30m"
    delete = "20m"
  }
}
```
