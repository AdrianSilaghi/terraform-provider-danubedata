# danubedata_floating_ip

Reserve a billable public IPv4 or IPv6 address in a datacenter. Update its name and labels in place. Changing its IP version or datacenter replaces the reservation and assigns a new address.

```hcl
resource "danubedata_floating_ip" "web" {
  name       = "web"
  ip_version = 4
  datacenter = "fsn1"
  labels     = { environment = "production" }
}
```

The provider exports `id` and `ip_address`. Unassign the address and wait for network cleanup before releasing it. Primary addresses are subject to the VPS primary-address lifecycle. Import a reservation by its floating IP UUID.
