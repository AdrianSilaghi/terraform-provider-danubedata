# danubedata_managed_apps

Lists the managed apps of the project the provider acts on. Each entry in `apps` has `id`, `name`, `app_type`, `status`, `version`, `resource_profile`, `datacenter` and `url`.

```hcl
data "danubedata_managed_apps" "all" {}

output "app_names" {
  value = [for item in data.danubedata_managed_apps.all.apps : item.name]
}
```
