# danubedata_database_high_availability

Manage the desired topology of a running MySQL operator database. Enabling HA adds two billed standby servers on separate hosts. Disabling HA removes both standbys and retains existing read replicas. Set the provider project explicitly for an account-wide token. Readback uses the database read permission and changes require `database:write`.

```hcl
resource "danubedata_database_high_availability" "orders" {
  database_id = danubedata_database.orders.id
  enabled     = true
}
```

The API persists the requested topology before the operator finishes reconciling the database. Check database status and cluster health for member readiness. The API must expose `ha_enabled` on database reads. The provider checks this before making changes.

Removing the Terraform resource releases management and preserves the current topology and billing. To remove the standbys, apply `enabled = false` before removing the resource.

```sh
terraform import danubedata_database_high_availability.orders DATABASE_UUID
```
