# danubedata_vps_volumes

Lists the VPS volumes of the project the provider acts on. Each entry in `volumes` has `id`, `name`, `vps_id`, `status` and `size_gb`.

```hcl
data "danubedata_vps_volumes" "all" {}

output "volume_names" {
  value = [for item in data.danubedata_vps_volumes.all.volumes : item.name]
}
```
