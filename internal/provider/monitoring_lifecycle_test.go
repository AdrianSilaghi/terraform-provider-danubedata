package provider_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestOfflineMonitoringLifecycle(t *testing.T) {
	const id = "11000111-1222-1333-1444-155555555555"
	for _, rule := range []bool{true, false} {
		name, route, env := "uptime_check", "/uptime-checks", "check"
		config := `url = "https://example.test/status"
  body_keyword = "ready"`
		object := map[string]any{"interval_seconds": 60, "timeout_seconds": 10, "method": "GET", "expected_status": "2xx", "ssl_expiry_threshold_days": 10, "failure_threshold": 2, "follow_redirects": true, "verify_tls": true, "check_ssl_expiry": true, "notify_on_recovery": true, "notification_channels": []string{"mail"}, "enabled": true}
		if rule {
			name, route, env = "resource_alert_rule", "/resource-alerts/rules", "data"
			config = fmt.Sprintf(`resource_type = "vps"
  resource_id = %q
  signal_key = "network_receive_rate"
  selector = {interface="eth0"}
  description = "watch interface"
  comparison_operator = "gt"
  threshold_value = 12.5`, id)
			object = map[string]any{"name": nil, "description": nil, "severity": "warning", "duration_minutes": 5, "enabled": true, "notification_channels": []string{"mail"}}
		}
		t.Run(name, func(t *testing.T) {
			var writes, toggles int
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.URL.Path != route && r.URL.Path != route+"/"+id && r.URL.Path != route+"/"+id+"/enabled" && r.URL.Path != route+"/"+id+"/toggle" {
					http.NotFound(w, r)
					return
				}
				if r.Header.Get("X-Team-Id") != "17" {
					http.Error(w, "team", 403)
					return
				}
				switch r.Method {
				case "POST", "PUT":
					var m map[string]any
					if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
						t.Error(err)
						return
					}
					if r.Method == "POST" && rule && m["threshold_value"] != "12.5" {
						t.Errorf("threshold should preserve decimal text on the wire, got %v", m["threshold_value"])
					}
					if r.Method == "PUT" {
						clearedKey := "body_keyword"
						if rule {
							clearedKey = "description"
						}
						if writes == 1 && (m["name"] != "new name" || (rule && len(m) != 1) || (!rule && (len(m) != 2 || m["url"] != "https://example.test/status"))) {
							t.Errorf("unexpected rename %#v", m)
						}
						if writes == 2 {
							v, exists := m[clearedKey]
							if !exists || v != nil {
								t.Errorf("missing explicit null for %s: %#v", clearedKey, m)
							}
						}
					}
					for k, v := range m {
						object[k] = v
					}
					object["id"] = id
					object["notification_channels"] = []string{"database", "mail"}
					writes++
					if rule {
						object["threshold_value"] = "12.500000"
					}
				case "PATCH":
					toggles++
					if rule {
						var b map[string]bool
						_ = json.NewDecoder(r.Body).Decode(&b)
						object["enabled"] = b["enabled"]
					} else {
						object["enabled"] = !object["enabled"].(bool)
					}
				case "GET":
					if object["id"] == nil {
						http.NotFound(w, r)
						return
					}
				case "DELETE":
					delete(object, "id")
					w.WriteHeader(204)
					return
				default:
					t.Fatalf("unexpected method %s", r.Method)
				}
				_ = json.NewEncoder(w).Encode(map[string]any{env: object})
			}))
			defer server.Close()
			hcl := fmt.Sprintf(`provider "danubedata" {
 base_url=%q
 api_token="offline-token"
 team_id=17
}
resource "danubedata_%s" "test" {
 name="initial name"
 enabled=false
 notification_channels=["mail","database"]
 %s
}
`, server.URL, name, config)
			renamed := strings.Replace(hcl, "initial name", "new name", 1)
			cleared := strings.Replace(renamed, `description = "watch interface"`, "", 1)
			if !rule {
				cleared = strings.Replace(renamed, `body_keyword = "ready"`, "", 1)
			}
			addr := "danubedata_" + name + ".test"
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){"danubedata": providerserver.NewProtocol6WithError(provider.New("test")())},
				Steps:                    []resource.TestStep{{Config: hcl, Check: resource.TestCheckResourceAttr(addr, "enabled", "false")}, {Config: renamed}, {Config: cleared}, {ResourceName: addr, ImportState: true, ImportStateVerify: true}},
			})
			if writes != 3 || toggles != 1 || object["id"] != nil {
				t.Fatalf("writes=%d toggles=%d remaining=%v", writes, toggles, object["id"])
			}
		})
	}
}
