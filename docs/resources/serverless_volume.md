# danubedata_serverless_volume

Adds a persistent, billable volume to a serverless container. Increasing size grows the volume in place. Changing the mount path rolls out the container. If both change, the provider grows the volume before moving the mount.

```hcl
resource "danubedata_serverless_volume" "files" {
  container_id = danubedata_serverless.worker.id
  size_gb      = 10
  mount_path   = "/data"
}
```

Import using `container_uuid/volume_uuid`. The API refuses shrink operations. Destroying the volume permanently removes its files. Deletion needs `serverless:delete`.
