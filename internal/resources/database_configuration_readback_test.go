package resources_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestUnitDatabasePublicConfigurationReadback(t *testing.T) {
	const id = "db-public"
	const address = "danubedata_database.test"
	exists, snapshots := false, false
	group := 0
	setting, status := "", "running"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "POST /database", "PUT /database/" + id:
			var patch struct {
				Configuration map[string]string `json:"configuration"`
				Group         *int              `json:"parameter_group_id"`
				Snapshots     *bool             `json:"automated_snapshots_enabled"`
			}
			if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
				t.Error(err)
			}
			if patch.Configuration != nil {
				setting = patch.Configuration["wait_timeout"]
			}
			if patch.Group != nil {
				group = *patch.Group
			}
			if patch.Snapshots != nil {
				snapshots = *patch.Snapshots
			}
			exists = true
		case "GET /database/" + id:
			if !exists {
				w.WriteHeader(404)
				return
			}
		case "GET /database/" + id + "/credentials":
			w.WriteHeader(403)
			return
		case "POST /database/" + id + "/stop":
			status = "stopped"
			return
		case "DELETE /database/" + id:
			exists = false
			return
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			w.WriteHeader(404)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"instance": map[string]any{"id": id, "name": "unit-test", "provider": map[string]any{"type": "mysql"}, "status": status, "datacenter": "fsn1", "resource_profile": "small", "network_tier": "standard", "version": "8.0", "storage_size_gb": 20, "parameter_group_id": group, "automated_snapshots_enabled": snapshots, "configuration": map[string]string{"wait_timeout": setting}, "readable_configuration_keys": []string{"wait_timeout"}}})
	}))
	defer server.Close()
	config := fmt.Sprintf(`provider "danubedata" {
base_url = %q
api_token = "offline-token"
}
resource "danubedata_database" "test" {
 name = "unit-test"
 engine = "mysql"
 datacenter = "fsn1"
 resource_profile = "small"
 configuration = {wait_timeout = "12"}
 parameter_group_id = "42"
 automated_snapshots_enabled = true
}`, server.URL)
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: config, Check: resource.TestCheckResourceAttr(address, "automated_snapshots_enabled", "true")},
		{ResourceName: address, ImportState: true, ImportStateVerify: true, ImportStateVerifyIgnore: []string{"dns_enabled"}},
		{Config: config, Check: func(*terraform.State) error { setting = "24"; group = 99; snapshots = false; return nil }, ExpectNonEmptyPlan: true},
		{Config: config, Check: resource.ComposeAggregateTestCheckFunc(resource.TestCheckResourceAttr(address, "configuration.wait_timeout", "12"), resource.TestCheckResourceAttr(address, "parameter_group_id", "42"), resource.TestCheckResourceAttr(address, "automated_snapshots_enabled", "true"))},
	}})
}
