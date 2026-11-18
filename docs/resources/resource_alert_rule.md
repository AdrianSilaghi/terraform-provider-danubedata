# danubedata_resource_alert_rule

Manages a metric alert for one project resource. Both the metric alerts API and the resource alert rules API manage the same rules. Import the UUID once under this resource. The legacy API's `metric_type` corresponds to `signal_key`.

```hcl
resource "danubedata_resource_alert_rule" "network" {
  name                = "Heavy traffic on eth0"
  resource_type       = "vps"
  resource_id         = var.vps_id
  signal_key          = "network_receive_rate"
  selector            = { interface = "eth0" }
  comparison_operator = "gt"
  threshold_value     = 100000000
  duration_minutes    = 5
  severity            = "warning"
  enabled             = true
}
```

Use the project's resource-alert catalog to select the supported signal, unit, operator and selector for the target resource. Omit `selector` for a catalog-supported whole-resource measurement. Changing the resource, signal or selector replaces the rule. The five required fields are `resource_type`, `resource_id`, `signal_key`, `comparison_operator` and `threshold_value`. Optional fields also include `description` and `notification_channels` (an unordered set of channel names).

Configure a nonempty channel set to override the defaults. Omitting channels retains the current server selection. Removing a name or description clears it. Disabling a rule closes its open incident. Editing its condition can re-arm evaluation. Scope the provider to the project that owns the target and grant the corresponding alert read, write and delete permissions for the operations you intend to perform.

```sh
terraform import danubedata_resource_alert_rule.network "$RULE_UUID"
```
