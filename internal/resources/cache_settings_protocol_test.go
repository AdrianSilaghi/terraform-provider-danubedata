package resources_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestUnitCachePublicSettingsReadback(t *testing.T) {
	var mu sync.Mutex
	id := "cache-1"
	instance := map[string]any{"id": id, "name": "unit-cache", "provider": map[string]string{"type": "redis"}, "datacenter": "fsn1", "network_tier": "standard", "version": "8.0", "resource_profile": "small", "status": "running", "readable_configuration_keys": []string{"timeout"}, "automated_snapshots_enabled": false}
	exists := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "POST /cache", "PUT /cache/" + id:
			var payload map[string]any
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Error(err)
				return
			}
			if r.Method == "POST" {
				exists = true
			}
			for _, key := range []string{"parameter_group_id", "configuration", "automated_snapshots_enabled"} {
				if value, ok := payload[key]; ok {
					instance[key] = value
				}
			}
		case "GET /cache/" + id:
			if !exists {
				w.WriteHeader(http.StatusNotFound)
				return
			}
		case "GET /cache/" + id + "/connection-info":
			_ = json.NewEncoder(w).Encode(map[string]string{"connection_info": "redis://test", "password": "test"})
			return
		case "POST /cache/" + id + "/stop":
			instance["status"] = "stopped"
		case "DELETE /cache/" + id:
			exists = false
			w.WriteHeader(http.StatusNoContent)
			return
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"instance": instance})
	}))
	defer server.Close()
	cfg := fmt.Sprintf(`provider "danubedata" {
 api_token = "test"
 base_url = %q
}
resource "danubedata_cache" "test" {
 name = "unit-cache"
 cache_provider = "redis"
 resource_profile = "small"
 datacenter = "fsn1"
 parameter_group_id = "42"
 configuration = { timeout = "12" }
 automated_snapshots_enabled = true
}`, server.URL)
	const address = "danubedata_cache.test"
	check := resource.ComposeAggregateTestCheckFunc(resource.TestCheckResourceAttr(address, "configuration.timeout", "12"), resource.TestCheckResourceAttr(address, "parameter_group_id", "42"), resource.TestCheckResourceAttr(address, "automated_snapshots_enabled", "true"))
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: cfg, Check: check},
		{ResourceName: address, ImportState: true, ImportStateVerify: true, ImportStateVerifyIgnore: []string{"dns_enabled"}},
		{PreConfig: func() {
			mu.Lock()
			defer mu.Unlock()
			instance["configuration"] = map[string]string{}
			instance["parameter_group_id"] = nil
			instance["automated_snapshots_enabled"] = false
		}, Config: cfg, PlanOnly: true, ExpectNonEmptyPlan: true},
		{Config: cfg, Check: check},
	}})
}
