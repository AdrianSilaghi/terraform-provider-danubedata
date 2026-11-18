# danubedata_vps_volume

Creates a block volume attached to a VPS. Creating, expanding, and deleting wait for the volume operation to finish. Deletion permanently destroys the volume's data. Changing the name or parent VPS replaces the volume.

```hcl
resource "danubedata_vps_volume" "data" {
  vps_id  = danubedata_vps.web.id
  name    = "app-data"
  size_gb = 20
}
```

Increase `size_gb` to expand a volume. The API supports expansion only. Import an existing volume with `tofu import danubedata_vps_volume.data VPS_UUID/VOLUME_UUID` or the equivalent Terraform command.
