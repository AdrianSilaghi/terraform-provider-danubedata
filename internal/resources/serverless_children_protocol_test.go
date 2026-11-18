package resources_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestUnitServerlessChildLifecycle(t *testing.T) {
	const parent = "11111111-1111-4111-8111-111111111111"
	const child = "22222222-2222-4222-8222-222222222222"
	for _, tc := range []struct {
		kind, collection, initial, updated, status string
	}{
		{"serverless_schedule", "schedules", "name = \"run-job\"\ncron_expression = \"0 * * * *\"", "name = \"run-job\"\ncron_expression = \"0 * * * *\"\nenabled = false", ""},
		{"serverless_volume", "volumes", "size_gb = 1\nmount_path = \"/data\"", "size_gb = 2\nmount_path = \"/mnt\"", "active"},
		{"serverless_volume_backup", "volume-backups", "name = \"daily\"", "", "ready"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			var row map[string]any
			updates := 0
			collection := "/serverless/" + parent + "/" + tc.collection
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.Method + " " + r.URL.Path {
				case "POST " + collection:
					if row != nil {
						t.Error("duplicate create")
					}
					if err := json.NewDecoder(r.Body).Decode(&row); err != nil {
						t.Error(err)
					}
					row["id"] = child
					if tc.status != "" {
						row["status"] = tc.status
					}
					if tc.collection == "volume-backups" {
						row["volume_id"] = child
					}
				case "GET " + collection + "/" + child:
					if row == nil {
						w.WriteHeader(404)
						return
					}
				case "PUT " + collection + "/" + child:
					var patch map[string]any
					if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
						t.Error(err)
					}
					if tc.collection == "volumes" && len(patch) != 1 {
						t.Error("volume changes require separate requests")
					}
					for k, v := range patch {
						row[k] = v
					}
					updates++
				case "DELETE " + collection + "/" + child:
					if row == nil {
						w.WriteHeader(404)
						return
					}
					row["status"] = "deleting"
					defer func() { row = nil }()
				default:
					t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
					w.WriteHeader(404)
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"data": row})
			}))
			defer server.Close()
			addr := "danubedata_" + tc.kind + ".test"
			cfg := func(fields string) string {
				return fmt.Sprintf("provider \"danubedata\" {\n base_url = %q\n api_token = \"offline\"\n}\nresource \"danubedata_%s\" \"test\" {\ncontainer_id = %q\n%s\n}", server.URL, tc.kind, parent, fields)
			}
			steps := []resource.TestStep{{Config: cfg(tc.initial), Check: resource.TestCheckResourceAttr(addr, "id", child)}, {ResourceName: addr, ImportState: true, ImportStateId: parent + "/" + child, ImportStateVerify: true}}
			if tc.updated != "" {
				steps = append(steps, resource.TestStep{Config: cfg(tc.updated)})
			}
			resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: steps})
			wantUpdates := map[string]int{"volumes": 2, "schedules": 1}[tc.collection]
			if row != nil || updates != wantUpdates {
				t.Fatalf("cleanup failed or updates = %d, want %d", updates, wantUpdates)
			}
		})
	}
}
