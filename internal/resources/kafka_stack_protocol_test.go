package resources_test

import (
	"encoding/json"
	"fmt"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestUnitKafkaStack(t *testing.T) {
	const id = "4581ecef-f34f-4979-8bd2-c68aa334768b"
	const q = "/queue/" + id
	const users = q + "/kafka-users"
	const reg = q + "/schema-registry"
	var mu sync.Mutex
	queue := false
	registry := false
	var user map[string]any
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		var out any
		row := map[string]any{"id": id, "name": "events", "provider": "kafka", "version": "4.3", "resource_profile": "kafka-small", "datacenter": "fsn1", "status": "running"}
		switch r.Method + " " + r.URL.Path {
		case "POST /queue":
			queue = true
			row["status"] = "pending"
			out = map[string]any{"instance": row}
		case "GET /queue":
			out = map[string]any{"data": []any{row}, "pagination": map[string]int{"current_page": 1, "last_page": 1}}
		case "GET " + q:
			if !queue {
				http.NotFound(w, r)
				return
			}
			out = map[string]any{"instance": row, "status_details": map[string]any{"operation": map[string]any{"state": "succeeded", "terminal": true}}}
		case "DELETE " + q:
			if registry || user != nil {
				t.Error("children outlived cluster")
			}
			queue = false
			w.WriteHeader(202)
			return
		case "POST " + users, "PUT " + users + "/u":
			var p map[string]any
			json.NewDecoder(r.Body).Decode(&p)
			user = map[string]any{"id": "u", "name": "reader", "username": "events.reader", "status": "active", "acls": p["acls"]}
			out = map[string]any{"data": user}
			if r.Method == "POST" {
				user["password"] = "fake-created-secret"
				user["status"] = "pending"
				defer func() { delete(user, "password"); user["status"] = "active" }()
			}
		case "GET " + users:
			var xs = []any{}
			if user != nil {
				xs = append(xs, user)
			}
			out = map[string]any{"data": xs}
		case "DELETE " + users + "/u":
			user = nil
			w.WriteHeader(202)
			return
		case "POST " + reg, "GET " + reg, "DELETE " + reg:
			status := "ready"
			if r.Method == "POST" {
				registry = true
				status = "provisioning"
			}
			if r.Method == "DELETE" {
				registry = false
			}
			if !registry {
				status = "disabled"
			}
			out = map[string]any{"data": map[string]any{"enabled": registry, "status": status, "url": "https://registry.invalid", "password": "registry-secret-not-stored"}}
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}
		json.NewEncoder(w).Encode(out)
	}))
	defer s.Close()
	config := fmt.Sprintf(`provider "danubedata" {
 base_url=%q
 api_token="offline-test"
}
resource "danubedata_queue" "events" {
 name="events"
 broker="kafka"
 resource_profile="kafka-small"
}
resource "danubedata_kafka_user" "reader" {
 queue_id=danubedata_queue.events.id
 name="reader"
 acls=[{resource_type="cluster",operations=["describe"]}]
}
resource "danubedata_kafka_schema_registry" "registry" {
 queue_id=danubedata_queue.events.id
}
data "danubedata_queues" "clusters" {
 broker="kafka"
 depends_on=[danubedata_queue.events]
}
`, s.URL)
	userAddr := "danubedata_kafka_user.reader"
	regAddr := "danubedata_kafka_schema_registry.registry"
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: config, Check: resource.ComposeAggregateTestCheckFunc(resource.TestCheckResourceAttr(userAddr, "status", "active"), resource.TestCheckResourceAttr(userAddr, "password", "fake-created-secret"), resource.TestCheckResourceAttr(regAddr, "status", "ready"), resource.TestCheckNoResourceAttr(regAddr, "password"), resource.TestCheckResourceAttr("data.danubedata_queues.clusters", "queues.0.id", id))},
		{Config: strings.Replace(config, `acls=[{resource_type="cluster",operations=["describe"]}]`, "acls=[]", 1), Check: resource.TestCheckResourceAttr(userAddr, "acls.#", "0")},
		{ResourceName: regAddr, ImportState: true, ImportStateVerify: true, ImportStateId: id},
	}})
}
