# danubedata_queue

Manage a RabbitMQ broker or an early-access Kafka cluster. Set the provider's project explicitly. The token needs queue read, write and delete abilities.

```hcl
resource "danubedata_queue" "events" {
  name             = "events"
  broker           = "kafka"
  resource_profile = "kafka-small"
}
```

Names have at most 40 characters for RabbitMQ and 24 for Kafka; the API allows fewer in a project with a long namespace. Set `broker` to `kafka` or `rabbitmq`. The API chooses the version and datacenter when omitted. Changing the name, broker, or an explicitly configured datacenter or `broker_count` replaces the instance. `version` is used only when the instance is created, and state keeps that value: version updates happen in the console, and Terraform neither reverses them nor replaces the instance over them. A changed `version` fails the plan unless the instance already runs it. `broker_count` is Kafka only: `1` (the default) or `3` (early access). A replacement without it creates a single-broker cluster, so set `broker_count = 3` on a highly available one. Both brokers accept a new `resource_profile` and `automated_snapshots_enabled`; RabbitMQ also accepts a JSON object in `configuration_json`. A running Kafka cluster can move to a plan with at least as much storage; its broker restarts, and the resource waits for the change to finish. A three-broker cluster cannot change plan and has no automated snapshots. RabbitMQ configuration updates are accepted asynchronously by the API. The resource waits for successful initial provisioning, and destruction waits for removal. Deletion permanently removes the stored data. To destroy or replace a running RabbitMQ broker, schedule downtime, stop it through the console or API, wait until its status is `stopped`, then run a fresh plan and apply. The API also permits deletion of a RabbitMQ broker in `error`. A 403 requires a token with `queue:delete` and a project role authorized to delete the broker.

Import an existing queue by its UUID. The resource does not fetch credentials.

```sh
terraform import danubedata_queue.events 4581ecef-f34f-4979-8bd2-c68aa334768b
```

For a Kafka cluster, manage the principal ACLs and the billed Schema Registry add-on separately. This example requires a provider release with Kafka support.

```hcl
resource "danubedata_kafka_user" "reader" {
  queue_id = danubedata_queue.events.id
  name     = "reader"
  acls = [{
    resource_type = "cluster"
    operations    = ["describe"]
  }]
}

resource "danubedata_kafka_schema_registry" "events" {
  queue_id = danubedata_queue.events.id
}
```

## Timeouts

A `timeouts` block sets how long create, update and delete may take (default `30m`):

```hcl
timeouts {
  create = "30m"
  update = "30m"
  delete = "30m"
}
```
