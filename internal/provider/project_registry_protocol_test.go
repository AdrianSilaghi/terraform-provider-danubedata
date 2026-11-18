package provider_test

import (
	"encoding/json"
	"fmt"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"net/http"
	"net/http/httptest"
	"regexp"
	"sync"
	"testing"
)

func TestOfflineProjectAndRegistryKey(t *testing.T) {
	const uuid = "00000000-0000-4000-8000-000000000001"
	var project string
	key := map[string]any{"id": uuid, "name": "builders", "username": "user", "scope": "pull", "expires_at": "2030-01-01T00:00:00.000000Z", "revoked_at": nil}
	var mu sync.Mutex
	revoked := false
	patches := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		wr := func(v any) { _ = json.NewEncoder(w).Encode(v) }
		switch r.Method + " " + r.URL.Path {
		case "POST /projects", "PATCH /projects/17":
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			project = body["name"]
			if r.Method == "PATCH" {
				patches++
			}
			wr(map[string]any{"data": map[string]any{"id": 17, "name": project, "registry_namespace": "stable"}})
		case "GET /projects/17":
			wr(map[string]any{"data": map[string]any{"id": 17, "name": project, "registry_namespace": "stable"}})
		case "DELETE /projects/17":
			project = ""
			w.WriteHeader(204)
		case "POST /registry/access-keys":
			wr(map[string]any{"key": key, "token": "offline-credential"})
		case "GET /registry/access-keys":
			wr(map[string]any{"data": []any{key}, "pagination": map[string]any{"current_page": 1, "last_page": 1}})
		case "DELETE /registry/access-keys/" + uuid:
			revoked = true
			key["revoked_at"] = "2026-01-01"
			wr(map[string]any{"data": key})
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			w.WriteHeader(400)
		}
	}))
	defer server.Close()
	config := func(name, scope string) string {
		return fmt.Sprintf(`
 provider "danubedata" {
   base_url = %q
   api_token = "offline"
   team_id = 17
 }
 resource "danubedata_project" "p" { name = %q }
 resource "danubedata_registry_access_key" "k" {
   project_id = danubedata_project.p.id
   name = "builders"
   scope = %q
   expires_at = "2030-01-01T00:00:00Z"
 }
 `, server.URL, name, scope)
	}
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){"danubedata": providerserver.NewProtocol6WithError(provider.New("test")())}, Steps: []resource.TestStep{
		{Config: config("Original", "pull"), Check: resource.TestCheckResourceAttr("danubedata_registry_access_key.k", "token", "offline-credential")},
		{Config: config("Renamed", "pull"), Check: resource.TestCheckResourceAttr("danubedata_project.p", "registry_namespace", "stable")},
		{ResourceName: "danubedata_registry_access_key.k", ImportState: true, ImportStateId: "17/" + uuid, ImportStateVerify: true, ImportStateVerifyIgnore: []string{"token", "expires_at"}},
		{ResourceName: "danubedata_project.p", ImportState: true, ImportStateVerify: true},
		{Config: config("Renamed", "push_pull"), PlanOnly: true, ExpectError: regexp.MustCompile("Use a new registry key name")},
	}})
	mu.Lock()
	defer mu.Unlock()
	if !revoked || project != "" || patches != 1 {
		t.Errorf("final state revoked %v project %q patches %d", revoked, project, patches)
	}
}
