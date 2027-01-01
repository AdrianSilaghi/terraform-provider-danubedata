# danubedata_kafka_schema_registry

Enables the billed Schema Registry add-on for a running Kafka queue. The account must have the add-on available. The token needs `queue:read` and `queue:write`. Enablement finishes in the background. Check `status` for readiness before connecting to `url`.

```hcl
resource "danubedata_kafka_schema_registry" "registry" {
  queue_id = var.kafka_queue_id
}
```

`queue_id` is the parent queue UUID and is also the resource ID. Changing it replaces the add-on. Destroying the resource disables the registry and stops its charge. Schemas persist in the cluster's `_schemas` topic. The provider omits the registry password from state.

Import an existing enabled registry using its queue UUID:

```sh
tofu import danubedata_kafka_schema_registry.registry 49d0a812-97d6-4bf1-ad7c-e7b66f0750d2
```

Terraform accepts the same arguments with `terraform import`.

## Timeouts

A `timeouts` block sets how long enablement may take (default `15m`):

```hcl
timeouts {
  create = "15m"
}
```
