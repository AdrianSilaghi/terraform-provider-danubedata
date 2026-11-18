# danubedata_kafka_user

Creates a SCRAM-SHA-512 user on a running Apache Kafka queue. Set the project explicitly when your token can access several projects. Creation needs queue write and credentials permissions.

```hcl
resource "danubedata_kafka_user" "reader" {
  queue_id = var.queue_id
  name     = "reader"
  acls = [
    { resource_type = "topic", name = "events", pattern = "literal", operations = ["read", "describe"] }
  ]
}
```

Create and update wait up to ten minutes for the cluster to apply the ACLs. Check `status` and `status_message` for the result. Updating `acls` replaces every rule. An empty list denies all access. Topic, group and transactional_id rules require a name and a literal or prefix pattern. Cluster rules omit both. Changing the queue or short name replaces the user.

The computed `username` is the full sign-in name. The API returns `password` once during creation. Terraform marks it sensitive and stores it in state. Protect state and its backups. After import the password is unavailable. An out-of-band password rotation invalidates the original value preserved in state.

Import an existing user with its queue UUID and user UUID.

```sh
terraform import danubedata_kafka_user.reader QUEUE_UUID/USER_UUID
```

Deletion waits up to ten minutes for the user to leave the cluster's user list. Active connections may continue until their next re-authentication.
