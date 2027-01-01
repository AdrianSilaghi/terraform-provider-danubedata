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

func TestUnitKafkaUserACLAndImport(t *testing.T) {
	const collection = "/queue/q/kafka-users"
	user := map[string]any{"id": "u", "name": "reader", "username": "kafka-q.reader", "status": "active"}
	var exists bool
	var mu sync.Mutex
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "GET " + collection:
			items := []any{}
			if exists {
				items = append(items, user)
			}
			json.NewEncoder(w).Encode(map[string]any{"data": items, "meta": map[string]int{"max_users": 20, "max_name_length": 31, "max_acl_rules": 50}})
		case "POST " + collection, "PUT " + collection + "/u":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			if _, ok := body["acls"].([]any); !ok {
				t.Error("missing rules")
			}
			user["acls"] = body["acls"]
			exists = true
			if r.Method == "POST" {
				user["status"] = "pending"
				defer func() { user["status"] = "active" }()
				user["password"] = "test-generated-value"
				defer delete(user, "password")
			}
			json.NewEncoder(w).Encode(map[string]any{"data": user})
		case "DELETE " + collection + "/u":
			exists = false
			w.WriteHeader(202)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	config := func(rules string) string {
		return fmt.Sprintf(`provider "danubedata" {
 base_url = %q
 api_token = "test-token"
}
resource "danubedata_kafka_user" "reader" {
 name="reader"
 queue_id="q"
 acls=%s
}
data "danubedata_kafka_users" "all" {
 queue_id=danubedata_kafka_user.reader.queue_id
 depends_on=[danubedata_kafka_user.reader]
}
`, server.URL, rules)
	}
	const addr = "danubedata_kafka_user.reader"
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: config(`[{resource_type="cluster",operations=["describe"]}]`), Check: resource.ComposeAggregateTestCheckFunc(resource.TestCheckResourceAttr(addr, "password", "test-generated-value"), resource.TestCheckResourceAttr("data.danubedata_kafka_users.all", "users.0.username", "kafka-q.reader"))},
		{Config: config(`[]`), Check: resource.ComposeAggregateTestCheckFunc(resource.TestCheckResourceAttr(addr, "acls.#", "0"), resource.TestCheckResourceAttr(addr, "password", "test-generated-value"))},
		{ResourceName: addr, ImportState: true, ImportStateId: "q/u", ImportStateVerify: true, ImportStateVerifyIgnore: []string{"password"}},
	}})
}
