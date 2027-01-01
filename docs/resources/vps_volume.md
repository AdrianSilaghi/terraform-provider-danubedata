# danubedata_vps_volume

Creates a block volume attached to a VPS. Creating, expanding, and deleting wait for the volume operation to finish. Deletion permanently destroys the volume's data. Changing the name or parent VPS replaces the volume.

```hcl
resource "danubedata_vps_volume" "data" {
  vps_id  = danubedata_vps.web.id
  name    = "app-data"
  size_gb = 20
}
```

`size_gb` is at least 10. Increase it to expand a volume; the API supports expansion only, and a failed resize fails the apply with the reason. Import an existing volume with `tofu import danubedata_vps_volume.data VPS_UUID/VOLUME_UUID` or the equivalent Terraform command.

## Timeouts

A `timeouts` block sets how long create, update and delete may take (default `30m`):

```hcl
timeouts {
  create = "30m"
  update = "30m"
  delete = "30m"
}
```
