# danubedata_firewall_attachment

Attach a customer firewall to a VPS, cache, database, queue or serverless container in the same project. The API must expose `firewall.attached_instances` on the firewall detail endpoint. The provider verifies that the association exists. Applying the rules to the network proceeds asynchronously.

```hcl
resource "danubedata_firewall_attachment" "web" {
  firewall_id   = danubedata_firewall.web.id
  instance_type = "vps"
  instance_id   = danubedata_vps.web.id
}
```

System firewalls are managed by the platform. Import an existing association with `tofu import danubedata_firewall_attachment.web FIREWALL_UUID/INSTANCE_TYPE/INSTANCE_UUID` or the equivalent Terraform command.
