# danubedata_uptime_check

Manages a project's HTTP uptime check. The API checks the destination and applies project limits. The provider needs uptime read, write and delete permissions for full lifecycle management.

```hcl
resource "danubedata_uptime_check" "status" {
  name                   = "Public status"
  url                    = "https://example.org/status"
  method                 = "GET"
  expected_status        = "2xx"
  interval_seconds       = 300
  timeout_seconds        = 10
  verify_tls             = true
  notification_channels  = ["mail"]
}
```

Set `name` and `url`. All other fields are optional. Configure `body_keyword`, `follow_redirects`, `check_ssl_expiry`, `ssl_expiry_threshold_days`, `failure_threshold`, `notify_on_recovery` and `enabled` as needed. A body keyword requires a GET request. The URL and keyword are sensitive in CLI output and stored in state. Removing a configured body keyword clears it. Optional settings with server defaults keep their current values when omitted. Pausing a check closes its open incident. Avoid simultaneous pause/resume changes in the console and Terraform because the uptime API toggles the current value.

```sh
terraform import danubedata_uptime_check.status "$CHECK_UUID"
```
