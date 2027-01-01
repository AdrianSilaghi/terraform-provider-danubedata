package resources_test

import (
	"encoding/json"
	"fmt"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUnitKafkaQueueAndManagedAppLifecycle(t *testing.T) {
	const id = "4581ecef-f34f-4979-8bd2-c68aa334768b"
	for _, tc := range []struct{ typ, route, input, change string }{{"queue", "queue", "broker=\"kafka\"\nresource_profile=\"kafka-small\"", ""}, {"managed_app", "apps", "app_type=\"ghost\"\nsubdomain=\"demo-app\"\nresource_profile=\"small\"\ndatacenter=\"fsn1\"", "medium"}} {
		t.Run(tc.typ, func(t *testing.T) {
			var row map[string]any
			op := map[string]any{"operation": map[string]any{"terminal": true, "state": "succeeded"}}
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				p := "/" + tc.route
				if (r.Method == "POST" && r.URL.Path != p) || (r.Method != "POST" && r.URL.Path != p+"/"+id) {
					t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
					http.NotFound(w, r)
					return
				}
				switch r.Method {
				case "POST":
					json.NewDecoder(r.Body).Decode(&row)
					row["id"] = id
					row["version"] = "1"
					row["datacenter"] = "fsn1"
					row["status"] = "running"
					row["status_details"] = op
					row["admin_user"] = "admin"
					row["url"] = "https://example.invalid"
				case "PUT":
					var up map[string]any
					json.NewDecoder(r.Body).Decode(&up)
					row["resource_profile"] = up["resource_profile"]
				case "DELETE":
					row = nil
					w.WriteHeader(204)
					return
				case "GET":
					if row == nil {
						http.NotFound(w, r)
						return
					}
				}
				json.NewEncoder(w).Encode(map[string]any{"instance": row, "status_details": op})
			}))
			defer srv.Close()
			address := "danubedata_" + tc.typ + ".demo"
			config := fmt.Sprintf("provider \"danubedata\" {\nbase_url=%q\napi_token=\"offline-test\"\n}\nresource \"danubedata_%s\" \"demo\" {\nname=\"demo-app\"\n%s\n}", srv.URL, tc.typ, tc.input)
			steps := []resource.TestStep{{Config: config, Check: resource.TestCheckResourceAttr(address, "id", id)}, {ResourceName: address, ImportState: true, ImportStateVerify: true}}
			if tc.change != "" {
				steps = append(steps, resource.TestStep{Config: strings.Replace(config, `resource_profile="small"`, `resource_profile="medium"`, 1), Check: resource.TestCheckResourceAttr(address, "resource_profile", tc.change)})
			}
			resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: steps})
		})
	}
}

func TestUnitKubernetesClusterAndPoolLifecycle(t *testing.T) {
	const id = "4581ecef-f34f-4979-8bd2-c68aa334768b"
	const route = "/kubernetes/" + id
	var cluster map[string]any
	pools := map[string]map[string]any{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /kubernetes":
			fmt.Fprint(w, `{"data":[],"pool_details_available":true}`)
			return
		case "POST /kubernetes":
			json.NewDecoder(r.Body).Decode(&cluster)
			for _, v := range cluster["pools"].([]any) {
				p := v.(map[string]any)
				p["status"] = "running"
				pools[p["name"].(string)] = p
			}
			cluster["id"] = id
			cluster["status"] = "running"
			cluster["ip_family"] = "ipv4"
			cluster["endpoint"] = "https://example.invalid"
		case "POST " + route + "/pools":
			var p map[string]any
			json.NewDecoder(r.Body).Decode(&p)
			p["status"] = "running"
			pools[p["name"].(string)] = p
		case "POST " + route + "/scale":
			var up map[string]any
			json.NewDecoder(r.Body).Decode(&up)
			pools[up["pool"].(string)]["count"] = up["count"]
		case "DELETE " + route + "/pools/extra":
			delete(pools, "extra")
			w.WriteHeader(204)
			return
		case "DELETE " + route:
			if len(pools) != 1 {
				t.Errorf("deleted cluster before pool")
			}
			cluster = nil
			w.WriteHeader(204)
			return
		case "GET " + route:
			if cluster == nil {
				http.NotFound(w, r)
				return
			}
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}
		rows := []any{}
		for _, p := range pools {
			rows = append(rows, p)
		}
		cluster["pools"] = rows
		json.NewEncoder(w).Encode(map[string]any{"data": cluster})
	}))
	defer srv.Close()
	config := fmt.Sprintf(`provider "danubedata" {
 base_url=%q
 api_token="offline-test"
}
resource "danubedata_kubernetes_cluster" "main" {
 name="main"
 k8s_version="1.35"
 initial_pool_name="default"
 initial_pool_plan="basic"
 initial_pool_count=1
}
resource "danubedata_kubernetes_pool" "extra" {
 cluster_id=danubedata_kubernetes_cluster.main.id
 name="extra"
 plan="large"
 node_count=1
}
`, srv.URL)
	pool := "danubedata_kubernetes_pool.extra"
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: config, Check: resource.TestCheckResourceAttr(pool, "plan", "large")},
		{ResourceName: "danubedata_kubernetes_cluster.main", ImportState: true, ImportStateId: id + "/default", ImportStateVerify: true},
		{ResourceName: pool, ImportState: true, ImportStateId: id + "/extra", ImportStateVerify: true, ImportStateVerifyIdentifierAttribute: "cluster_id"},
		{Config: strings.Replace(config, "node_count=1", "node_count=2", 1), Check: resource.TestCheckResourceAttr(pool, "node_count", "2")},
	}})
}
