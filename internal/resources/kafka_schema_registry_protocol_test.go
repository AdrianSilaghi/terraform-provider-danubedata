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

func TestUnitKafkaSchemaRegistryLifecycle(t *testing.T) {
	const parent = "11111111-1111-4111-8111-111111111111"
	const addr = "danubedata_kafka_schema_registry.test"
	enabled, creates := false, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/queue/"+parent+"/schema-registry" {
			t.Errorf("wrong path %s", r.URL.Path)
			w.WriteHeader(404)
			return
		}
		switch r.Method {
		case "POST":
			enabled = true
			creates++
		case "GET":
		case "DELETE":
			enabled = false
		default:
			t.Errorf("wrong method %s", r.Method)
			w.WriteHeader(405)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		data := map[string]any{"enabled": enabled, "status": "disabled"}
		if enabled {
			data["status"] = "ready"
			data["url"] = "https://example.test"
			data["password"] = "fixture-password"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	}))
	defer server.Close()
	config := fmt.Sprintf("provider \"danubedata\" {\n base_url = %q\n api_token = \"offline\"\n}\nresource \"danubedata_kafka_schema_registry\" \"test\" {queue_id = %q}", server.URL, parent)
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: config, Check: resource.TestCheckResourceAttr(addr, "status", "ready")},
		{ResourceName: addr, ImportState: true, ImportStateId: parent, ImportStateVerify: true},
		{Config: config, Check: func(*terraform.State) error { enabled = false; return nil }, ExpectNonEmptyPlan: true},
		{Config: config, Check: resource.TestCheckResourceAttr(addr, "url", "https://example.test")},
	}})
	if enabled || creates != 2 {
		t.Fatalf("enabled=%v creates=%d", enabled, creates)
	}
}
