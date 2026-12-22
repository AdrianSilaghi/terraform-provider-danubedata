package resources_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/acctest"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/resources"
	frameworkResource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// A database's replica listing as the API sends it: live rows, then the terminated ones it keeps.
type replicaAPI struct {
	sync.Mutex
	master   string
	status   string // the database's; "" reads as running
	replicas []map[string]interface{}
	adds     int
	deletes  int
}

func replicaRow(nodeID string, index int, status string) map[string]interface{} {
	return map[string]interface{}{
		"name": nodeID, "node_id": nodeID, "replica_index": index,
		"status": status, "ready": status == "Running", "is_replication_healthy": true,
	}
}

func (a *replicaAPI) serve(t *testing.T) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.Lock()
		defer a.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "GET /database/db-1":
			status := a.status
			if status == "" {
				status = "running"
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"instance": map[string]interface{}{"id": "db-1", "status": status}})
		case "GET /database/db-1/replicas":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"replicas": a.replicas, "master": map[string]interface{}{"node_id": a.master},
			})
		case "POST /database/db-1/replicas":
			a.adds++
			a.replicas = append([]map[string]interface{}{replicaRow("node-new", 1, "Running")}, a.replicas...)
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"replicas":{"operation_id":"op-1","from_count":0,"to_count":1}}`))
		case "DELETE /database/db-1/replicas/1":
			a.deletes++
			a.replicas = nil
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

func (a *replicaAPI) set(master string, replicas ...map[string]interface{}) {
	a.Lock()
	defer a.Unlock()
	a.master, a.replicas = master, replicas
}

func replicaConfig(url string) string {
	return fmt.Sprintf(`provider "danubedata" {
  base_url = %q
  api_token = "offline-token"
}
resource "danubedata_database_replica" "test" {
  database_instance_id = "db-1"
}`, url)
}

func TestUnitDatabaseReplicaResource_FollowsItsNode(t *testing.T) {
	// The terminated row shares the index the new replica gets.
	api := &replicaAPI{master: "node-primary", replicas: []map[string]interface{}{replicaRow("node-dead", 1, "Terminated")}}
	server := api.serve(t)
	defer server.Close()
	const name = "danubedata_database_replica.test"

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: replicaConfig(server.URL), Check: resource.TestCheckResourceAttr(name, "node_id", "node-new")},
			// Another row now has its index: the resource stays with its node.
			{
				PreConfig: func() {
					api.set("node-primary", replicaRow("node-other", 1, "Running"), replicaRow("node-new", 2, "Running"))
				},
				Config: replicaConfig(server.URL),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "node_id", "node-new"),
					resource.TestCheckResourceAttr(name, "replica_index", "2"),
				),
			},
			// A failover promotes it: adding a replica here would be one more than asked for.
			{
				PreConfig: func() { api.set("node-new", replicaRow("node-primary", 0, "Running")) },
				Config:    replicaConfig(server.URL),
				PlanOnly:  true,
			},
			{
				PreConfig: func() { api.set("node-primary", replicaRow("node-new", 1, "Running")) },
				Config:    replicaConfig(server.URL),
				PlanOnly:  true,
			},
		},
	})
	if api.adds != 1 || api.deletes != 1 {
		t.Fatalf("adds = %d, deletes = %d, want one of each", api.adds, api.deletes)
	}
}

// Stopping a MariaDB database marks every node row terminated; the replicas come back with it.
func TestUnitDatabaseReplicaResource_StoppedDatabaseKeepsItsReplicas(t *testing.T) {
	api := &replicaAPI{master: "node-primary"}
	server := api.serve(t)
	defer server.Close()
	stopped := func(rows ...map[string]interface{}) func() {
		return func() {
			api.set("node-primary", rows...)
			api.Lock()
			api.status = "stopped"
			api.Unlock()
		}
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: replicaConfig(server.URL)},
			// Listed as terminated, as the API does today.
			{PreConfig: stopped(replicaRow("node-new", 1, "Terminated")), Config: replicaConfig(server.URL), PlanOnly: true},
			// Not listed at all, as it will once the listing shows live rows only.
			{PreConfig: stopped(), Config: replicaConfig(server.URL), PlanOnly: true},
			{
				PreConfig: func() {
					api.set("node-primary", replicaRow("node-new", 1, "Running"))
					api.Lock()
					api.status = "running"
					api.Unlock()
				},
				Config: replicaConfig(server.URL),
			},
		},
	})
	if api.adds != 1 {
		t.Fatalf("replica added %d times, want once", api.adds)
	}
}

func TestUnitDatabaseReplicaResource_TerminatedNodeIsGone(t *testing.T) {
	api := &replicaAPI{master: "node-primary"}
	server := api.serve(t)
	defer server.Close()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: replicaConfig(server.URL)},
			{
				PreConfig:          func() { api.set("node-primary", replicaRow("node-new", 1, "Terminated")) },
				Config:             replicaConfig(server.URL),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

// Without a refresh, state still names a node that is not listed. Its index may be another
// replica's by now, and removing from a stopped database would start it: nothing is sent.
func TestUnitDatabaseReplicaResource_DeleteOfAnUnlistedNodeSendsNothing(t *testing.T) {
	for status, wantError := range map[string]bool{"running": false, "stopped": true} {
		api := &replicaAPI{master: "node-primary", status: status, replicas: []map[string]interface{}{replicaRow("node-other", 1, "Running")}}
		server := api.serve(t)
		defer server.Close()

		ctx := context.Background()
		target := resources.NewDatabaseReplicaResource()
		var schema frameworkResource.SchemaResponse
		target.Schema(ctx, frameworkResource.SchemaRequest{}, &schema)
		target.(frameworkResource.ResourceWithConfigure).Configure(ctx, frameworkResource.ConfigureRequest{
			ProviderData: client.New(client.Config{BaseURL: server.URL, APIToken: "test-token"}),
		}, &frameworkResource.ConfigureResponse{})

		state := newAPIFailureState(t, ctx, schema.Schema, map[string]any{
			"database_instance_id": "db-1", "node_id": "node-gone", "replica_index": int64(1),
		})
		resp := &frameworkResource.DeleteResponse{State: state}
		target.Delete(ctx, frameworkResource.DeleteRequest{State: tfsdk.State{Schema: schema.Schema, Raw: state.Raw}}, resp)

		if resp.Diagnostics.HasError() != wantError || api.deletes != 0 {
			t.Fatalf("%s: deletes = %d, diagnostics = %v", status, api.deletes, resp.Diagnostics)
		}
	}
}
