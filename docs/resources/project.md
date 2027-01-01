# danubedata_project

Creates a project owned by the authenticated account. Use an account-wide token for creation and grant the project read, create, write and delete abilities needed for the lifecycle. The account must have a verified email address.

```hcl
resource "danubedata_project" "service" {
  name = "Service"
}
```

`name` is required (1–255 characters). Changing it renames the project in place. The computed integer `id` identifies the project and the computed `registry_namespace` gives its registry path when assigned.

Destroying a project revokes its project-scoped tokens and starts background cleanup. The API refuses removal of personal projects or projects with remaining resources, billing organizations or unsettled charges. Review the plan before destroying the project.

Import a project you manage with `tofu import danubedata_project.service 17` or the equivalent `terraform import` command.
