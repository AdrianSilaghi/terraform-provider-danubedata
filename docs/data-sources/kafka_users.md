# danubedata_kafka_users

Lists the additional SCRAM users of one Kafka queue with their ACLs, reconciliation status and status messages. The API also returns the queue's maximum user count, rule count per user and permitted name length. Passwords and the built-in admin user are excluded.

```hcl
data "danubedata_kafka_users" "service_accounts" {
  queue_id = var.queue_id
}
```

Read the `users`, `max_users`, `max_acl_rules` and `max_name_length` attributes.
