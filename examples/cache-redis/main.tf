# Redis Cache Example
# This example creates a Redis cache instance

terraform {
  required_providers {
    danubedata = {
      source  = "registry.terraform.io/AdrianSilaghi/danubedata"
      version = "~> 0.4"
    }
  }
}

provider "danubedata" {}

# Create a Redis cache instance
resource "danubedata_cache" "main" {
  name             = "app-cache"
  cache_provider   = "redis"
  resource_profile = "small"
  datacenter       = "fsn1"
  version          = "7.4"

  timeouts {
    create = "10m"
    delete = "10m"
  }
}

output "cache_endpoint" {
  description = "Redis connection endpoint"
  value       = danubedata_cache.main.endpoint
}

output "cache_port" {
  description = "Redis connection port"
  value       = danubedata_cache.main.port
}

output "redis_url" {
  description = "Full Redis connection URL"
  value       = "redis://${danubedata_cache.main.endpoint}:${danubedata_cache.main.port}"
}
