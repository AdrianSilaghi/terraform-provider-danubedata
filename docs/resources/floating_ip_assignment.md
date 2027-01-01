# danubedata_floating_ip_assignment

Route a secondary floating IP to a VPS. The provider checks the assignment generation and waits for routing confirmation. Configure the address inside the guest OS separately.

```hcl
resource "danubedata_floating_ip_assignment" "web" {
  floating_ip_id = danubedata_floating_ip.web.id
  vps_id         = danubedata_vps.web.id
}
```

Use one assignment per floating IP. Import a pre-existing secondary assignment with `tofu import danubedata_floating_ip_assignment.web FLOATING_IP_UUID/VPS_UUID` or the equivalent Terraform command. Destroying an assignment removes its route. The address stays reserved and billable until released.

## Timeouts

A `timeouts` block sets how long assigning and unassigning may take (default `15m`):

```hcl
timeouts {
  create = "15m"
  delete = "15m"
}
```
