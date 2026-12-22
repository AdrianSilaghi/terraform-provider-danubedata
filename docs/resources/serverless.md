# danubedata_serverless

Manages a serverless container with automatic scaling and scale-to-zero support.

## Example Usage

### Docker Image Deployment

`image` is the repository reference **without** a tag; the tag goes in
`image_tag`.

```hcl
resource "danubedata_serverless" "nginx" {
  name            = "my-nginx"
  slug            = "my-nginx"
  deployment_type = "docker_image"
  image           = "nginx"
  image_tag       = "1.27"
  port            = 80
  min_scale       = 0
  max_scale       = 10
}

output "app_url" {
  value = danubedata_serverless.nginx.url
}
```

### Git Repository Deployment

```hcl
resource "danubedata_serverless" "app" {
  name              = "my-app"
  slug              = "my-app"
  deployment_type   = "git_repository"
  repository_url    = "https://github.com/user/my-app"
  repository_branch = "main"
  source_type       = "buildpack"
  port              = 8080
  min_scale         = 1
  max_scale         = 5

  environment_variables = {
    NODE_ENV  = "production"
    LOG_LEVEL = "info"
  }
}
```

### Private Git Repository

The API currently discards Git credentials on creation. The provider rejects
`git_auth_type = "ssh_key"` or `"access_token"`, and any configured `git_credentials`,
before sending a create request. It cannot create a private Git deployment
until the API is fixed. Public Git deployments can be created; existing private
Git deployments can be imported for management.

### With Resource Profile

```hcl
resource "danubedata_serverless" "api" {
  name             = "api-server"
  slug             = "api-server"
  resource_profile = "medium"
  deployment_type  = "docker_image"
  image            = "myregistry/api"
  image_tag        = "v1.0"
  port             = 3000
  min_scale        = 2
  max_scale        = 20

  environment_variables = {
    DATABASE_URL = "postgres://..."
    REDIS_URL    = "redis://..."
  }
}
```

### Scale to Zero Configuration

```hcl
resource "danubedata_serverless" "webhook" {
  name            = "webhook-handler"
  slug            = "webhook-handler"
  deployment_type = "docker_image"
  image           = "myregistry/webhook"
  port            = 8080
  min_scale       = 0 # Scale to zero when idle
  max_scale       = 100
}
```

## Argument Reference

### Required

* `name` - Name of the serverless container. Can be changed in place.
* `slug` - DNS label, unique within the project, starting with a letter.
  Changing this replaces the container.
* `deployment_type` - Deployment type. One of:
  - `docker_image` - deploy a pre-built image
  - `git_repository` - build from a Git repository

  Changing this forces a new resource. Upload ZIP archives with the `danube`
  CLI; this resource has no archive upload transport.

### Optional

* `resource_profile` - Resource profile: `free`, `micro`, `small`, `medium`, or `large`.
  Defaults to `small`. For current pricing see <https://danubedata.ro/pricing>.
* `image` - Container image reference without a tag, e.g. `nginx`. Required for
  `docker_image` deployments. Ignored for `git_repository` —
  the platform builds the image and sets this itself.
* `image_tag` - Image tag to deploy. Defaults to `latest`.
* `repository_url` - Git repository URL. Required for `git_repository`
  deployments. Can be changed after creation without replacing the container.
* `repository_branch` - Git branch to build and deploy. Defaults to `main`.
  Only applies to `git_repository` deployments.
* `source_type` - How to build the container from source: `dockerfile` or
  `buildpack`. Required for `git_repository` deployments.
* `git_auth_type` - Git authentication method for `git_repository` deployments.
  Only `none` is accepted in new configurations until the API persists private
  Git credentials. New public Git deployments use `none`. Leave this unset when importing a
  private deployment to preserve its existing authentication type.
* `git_credentials` - SSH private key or access token for private repository
  access. Sensitive and never returned by the API. Leave this unset: configured values
  are rejected during planning while the API discards them. The update API
  also ignores credential changes.
* `port` - Port the container listens on. Between 1 and 65535. Defaults to
  `8080`.
* `min_scale` - Minimum number of instances, between 0 and 100. Defaults to
  `0` (scale to zero).
* `max_scale` - Maximum number of instances, between 1 and 100. Defaults to
  `10`.
* `environment_variables` - Map of environment variables. Sensitive in
  Terraform output, though the values remain in Terraform state.

### Timeouts

* `create` - (Default `15m`) Time to wait for container creation.
* `update` - (Default `15m`) Time to wait for container updates.
* `delete` - (Default `10m`) Time to wait for container deletion.

## Attribute Reference

In addition to the arguments above, the following are exported:

* `id` - The container ID.
* `status` - Current status.
* `url` - Public URL of the deployed service.
* `monthly_cost` - Current month's accrued cost so far, in the account's
  billing currency. Serverless is pay-per-use, so this accumulates from actual
  usage rather than estimating a full month.
* `created_at` / `updated_at` - Timestamps.

## Import

Serverless containers can be imported using their ID:

```bash
terraform import danubedata_serverless.example 7b3f5a92-1c4e-4a08-9d76-3e5c8f1b2a60
```

`git_credentials` is never returned by the API, so it is not populated on
import. Leave it unset after import; configured credentials are refused during
planning until the API stores them.

## Notes

- Changing `slug`, `deployment_type` or `network_tier` replaces the container. The provider updates runtime configuration, images, public Git sources and scaling bounds in place. Initial volume settings take effect when creating a container.
- The provider validates `deployment_type` locally, but the per-type
  requirements (for example `image` on `docker_image`, or `repository_url` and
  `source_type` on `git_repository`) are enforced by the API and surface as
  apply-time errors.
- Existing ZIP containers remain readable through the
  `danubedata_serverless_containers` data source. Terraform does not create ZIP
  deployments; use the `danube` CLI to upload the archive.
- Pin the project with provider `team_id` or `DANUBEDATA_TEAM_ID`. Otherwise,
  a project-locked token uses its project and an account-wide token uses the
  account's current project. Confirm the selected project before applying.
- Create and update wait for the generation returned by the API to finish and
  report `ready`. A previously ready revision does not count as success for a
  new rollout.

## Runtime and build settings

These optional arguments use the service defaults when omitted. Registry, Git and build options apply to the selected deployment source.

* `network_tier` — Create-time network tier, `standard` or `10g`. Changing this argument replaces the container. The API omits it on read. Leave it unset after import to preserve the existing container.
* `description` — A description of the container.
* `registry_credential_id` — UUID of the credential for a private image registry.
* `concurrency_target` — Requests per instance before another instance starts.
* `scaling_metric` — Autoscaling metric, either rps or concurrency.
* `scaling_target` — Target value of the scaling metric per instance.
* `timeout_seconds` — Maximum duration of a request in seconds.
* `progress_deadline_seconds` — Maximum rollout duration in seconds.
* `initial_scale` — Number of instances to start for a new revision.
* `scale_down_delay_seconds` — Seconds to keep instances after traffic stops.
* `cpu_request` — CPU request as a Kubernetes quantity, such as 250m.
* `cpu_limit` — CPU limit as a Kubernetes quantity, such as 1.
* `memory_request` — Memory request as a Kubernetes quantity, such as 256Mi.
* `memory_limit` — Memory limit as a Kubernetes quantity, such as 1Gi.
* `health_check_path` — Absolute HTTP path to probe for readiness.
* `build_context_path` — Path to the build context in the repository.
* `dockerfile_path` — Path to the Dockerfile for a Dockerfile build.
* `buildpack_builder` — Builder used for a buildpack deployment.
* `auto_build_on_push` — Build a Git deployment after a push.
* `auto_deploy` — Deploy a new image after a registry push.
* `build_cache_enabled` — Use the build cache for Dockerfile builds.

Environment updates carry the `environment_snapshot` observed at refresh so the API can reject a concurrent change.

## Scaling Behavior

- **min_scale = 0**: Container scales to zero after idle period (cost-effective)
- **min_scale >= 1**: Always keeps instances running (no cold starts)
- Scales up automatically based on traffic
- Scales down when traffic decreases

## Build Process (Git Deployment)

When using the `git_repository` deployment type:
1. Repository is cloned
2. `source_type` selects Dockerfile or buildpack detection
3. Container image is built
4. Image is deployed to the serverless platform
5. Automatic rebuilds on git push (via webhook)

## Secret environment variables

Map each container variable to the name of an environment variable available to the process running `tofu apply` or `terraform apply`. Supply its value from your CI secret store or local shell. The plan and state contain the source names and revision. The API exposes only the destination key names.

```hcl
  secret_environment_sources = {
    DATABASE_PASSWORD = "DEPLOY_DATABASE_PASSWORD"
  }
  secret_environment_revision = 1
```

Change the revision to rotate the configured values. Removing a key removes that secret from the container. Import leaves existing secrets unmanaged until you configure their names. A refresh detects missing managed keys. Detecting remote changes to an existing secret value requires rotating it because the API does not return values.


## Mount a volume on the first rollout

Set both `initial_volume_size_gb` and `initial_volume_mount_path` on the container to provision billable storage before the first revision starts. These inputs apply each time the container is created. Changing them on an existing container updates the settings for its next creation. The current volume keeps its size and mount path.

```hcl
  initial_volume_size_gb    = 8
  initial_volume_mount_path = "/data"
```

To manage the existing volume, configure a `danubedata_serverless_volume` resource with its current settings and import it using the container ID and the computed `mounted_volume_id` as `container_uuid/volume_uuid`. You can then grow or remount the volume in place.
