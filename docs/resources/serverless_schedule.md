# danubedata_serverless_schedule

Schedules a recurring run for a serverless container with Rapids Runs enabled. Supply the container UUID, a unique name, and a five-field cron expression. The timezone defaults to UTC and the timeout defaults to 900 seconds. Set `enabled = false` to pause the schedule. A command list and an image tag can override the container defaults for these runs.

```hcl
resource "danubedata_serverless_schedule" "nightly" {
  container_id    = danubedata_serverless.worker.id
  name            = "nightly-job"
  cron_expression = "0 2 * * *"
  command         = ["./run-job"]
}
```

Import using `container_uuid/schedule_uuid`. Removing a schedule preserves the history of runs it produced.
