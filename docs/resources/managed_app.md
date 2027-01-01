# danubedata_managed_app

Manage a catalog app in the provider project. Choose an app type, version and resource profile from the app catalog. The token needs app read, write and delete abilities.

```hcl
resource "danubedata_managed_app" "blog" {
  app_type         = "ghost"
  name             = "company-blog"
  subdomain        = var.unique_subdomain
  datacenter       = "fsn1"
  resource_profile = var.ghost_plan
}
```

`name` has 2 to 42 characters. The API selects the version and admin username when omitted. Only resource_profile changes are applied in place, and the API accepts growth only. The resize response confirms the requested profile was recorded and the reconciliation job was queued. Other configured changes replace the app, including its storage. The resource reads the admin username, status and URL. Retrieve passwords separately through the credentials API. Import by app UUID.
