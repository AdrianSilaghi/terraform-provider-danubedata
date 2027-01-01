# Serverless Container Example
# This example creates a serverless container from a Docker image

terraform {
  required_providers {
    danubedata = {
      source  = "registry.terraform.io/AdrianSilaghi/danubedata"
      version = "~> 0.4"
    }
  }
}

provider "danubedata" {}

# Simple nginx container
resource "danubedata_serverless" "web" {
  slug            = "my-web-app"
  name            = "my-web-app"
  deployment_type = "docker_image"
  image           = "nginx"
  image_tag       = "latest"
  port            = 80
  min_scale       = 0 # Scale to zero when idle
  max_scale       = 10

  environment_variables = {
    NGINX_HOST = "localhost"
    NGINX_PORT = "80"
  }

  timeouts {
    create = "10m"
    delete = "5m"
  }
}

output "app_url" {
  description = "Public URL of the serverless container"
  value       = danubedata_serverless.web.url
}

output "app_status" {
  description = "Current status of the container"
  value       = danubedata_serverless.web.status
}
