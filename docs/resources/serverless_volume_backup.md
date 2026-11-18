# danubedata_serverless_volume_backup

Creates a durable backup of a container's persistent volume. The API selects the active volume for the given container. If the same configuration creates the source volume, establish a dependency on it.

```hcl
resource "danubedata_serverless_volume_backup" "baseline" {
  container_id = danubedata_serverless_volume.files.container_id
  name         = "baseline"
}
```

The provider waits for the backup to become ready. Import using `container_uuid/backup_uuid`. Changing the name replaces the backup. Destroying a backup permanently deletes its stored copy and requires `serverless:delete`.
