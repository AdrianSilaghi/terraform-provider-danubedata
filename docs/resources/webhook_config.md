# danubedata_webhook_config

Manages a project's outgoing webhook URL and delivery setting. Set the provider's `team_id` to the same numeric ID as `project_id`. The project token needs webhook read and write access.

```hcl
resource "danubedata_webhook_config" "delivery" {
  project_id = var.project_id
  url        = var.webhook_url
  enabled    = true
}
```

Import an existing configuration by numeric project ID. The computed sensitive `signing_secret` is available only when the API generates it on creation. An imported webhook cannot recover it, and refresh cannot detect external secret rotation. Protect the state and any saved plans. Removing this resource relinquishes management. Set `enabled = false` and apply first if delivery should stop.
