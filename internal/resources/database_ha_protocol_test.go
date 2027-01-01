package resources_test

import (
	"encoding/json"
	"fmt"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestUnitDatabaseHAToggleAndImport(t *testing.T) {
	const id = "00000000-0000-4000-8000-000000000001"
	const addr = "danubedata_database_high_availability.mysql"
	var enabled bool
	var writes []bool
	var lock sync.Mutex
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lock.Lock()
		defer lock.Unlock()
		switch r.Method + " " + r.URL.Path {
		case "GET /database/" + id:
			fmt.Fprintf(w, `{"instance":{"id":%q,"status":"running","engine":{"name":"mysql"},"ha_enabled":%t}}`, id, enabled)
		case "POST /database/" + id + "/high-availability":
			var req struct {
				Enabled *bool `json:"enabled"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Enabled == nil {
				t.Error("missing enabled value")
				w.WriteHeader(422)
				return
			}
			enabled = *req.Enabled
			writes = append(writes, enabled)
			fmt.Fprintf(w, `{"ha_enabled":%t}`, enabled)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer s.Close()
	cfg := func(e bool) string {
		return fmt.Sprintf(`provider "danubedata" {
 base_url=%q
 api_token="offline-test-token"
}
resource "danubedata_database_high_availability" "mysql" {
 database_id=%q
 enabled=%t
}`, s.URL, id, e)
	}
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: cfg(true), Check: resource.TestCheckResourceAttr(addr, "enabled", "true")},
		{ResourceName: addr, ImportState: true, ImportStateVerify: true, ImportStateId: id},
		{Config: cfg(false), Check: resource.TestCheckResourceAttr(addr, "enabled", "false")},
		{Config: cfg(true)},
	}})
	lock.Lock()
	defer lock.Unlock()
	if fmt.Sprint(writes) != "[true false true]" || !enabled {
		t.Fatalf("unexpected HA writes: %v", writes)
	}
}
