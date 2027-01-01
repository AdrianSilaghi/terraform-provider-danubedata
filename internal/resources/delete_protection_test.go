package resources_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// protectedAPI is a VPS, database or bucket whose API refuses DELETE while delete protection is on.
func protectedAPI(t *testing.T, base, envelope, status string, exposesProtection bool) (*httptest.Server, map[string]any, *[]string) {
	const id = "4581ecef-f34f-4979-8bd2-c68aa334768b"
	row := map[string]any{}
	writes := []string{}
	deleted := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodGet {
			writes = append(writes, r.Method+" "+r.URL.Path)
		}
		var body map[string]any
		if r.Body != nil {
			_ = json.NewDecoder(r.Body).Decode(&body)
		}
		switch r.Method + " " + r.URL.Path {
		case "POST " + base:
			if exposesProtection {
				row["delete_protection"] = body["delete_protection"] == true
			}
			row["id"], row["name"], row["status"] = id, "demo", status
			row["resource_profile"], row["image"], row["datacenter"] = "nano_shared", "ubuntu-24.04", "fsn1"
			row["cpu_allocation_type"], row["network_tier"] = "shared", "standard"
			row["region"], row["encryption_enabled"], row["encryption_type"] = "fsn1", true, "sse-s3"
			row["engine"], row["provider"] = map[string]any{"name": "mysql"}, map[string]any{"type": "mysql"}
		case "PUT " + base + "/" + id + "/delete-protection":
			row["delete_protection"] = body["enabled"]
			_ = json.NewEncoder(w).Encode(map[string]any{"delete_protection": body["enabled"]})
			return
		case "DELETE " + base + "/" + id:
			if row["delete_protection"] == true {
				w.WriteHeader(http.StatusUnprocessableEntity)
				_ = json.NewEncoder(w).Encode(map[string]string{"error": "Delete protection is on, so this cannot be deleted."})
				return
			}
			deleted = true
			w.WriteHeader(http.StatusNoContent)
			return
		case "GET " + base + "/" + id:
			if deleted {
				w.WriteHeader(http.StatusNotFound)
				return
			}
		case "GET " + base + "/" + id + "/status":
			_ = json.NewEncoder(w).Encode(map[string]string{"status": status})
			return
		case "GET " + base + "/" + id + "/password", "GET " + base + "/" + id + "/credentials":
			_ = json.NewEncoder(w).Encode(map[string]string{"password": "server-password", "username": "admin"})
			return
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{envelope: row})
	}))
	t.Cleanup(server.Close)
	return server, row, &writes
}

// replacing is body with one change that forces a new resource.
var protectedKinds = []struct{ typ, base, envelope, status, body, replacing string }{
	{"vps", "/vps", "instance", "running", `image="ubuntu-24.04"
datacenter="fsn1"
cpu_platform="amd"
auth_method="password"
password="a-long-password"`, `image="ubuntu-24.04"
datacenter="fsn1"
cpu_platform="intel"
auth_method="password"
password="a-long-password"`},
	{"database", "/database", "instance", "running", `engine="mysql"
datacenter="fsn1"
resource_profile="nano_shared"`, `engine="postgresql"
datacenter="fsn1"
resource_profile="nano_shared"`},
	{"storage_bucket", "/storage/buckets", "bucket", "active", `region="fsn1"`, `region="fsn1"
object_lock_enabled=true`},
}

func protectedConfig(url, typ, body, protection string) string {
	return fmt.Sprintf("provider \"danubedata\" {\nbase_url=%q\napi_token=\"offline-test\"\n}\nresource \"danubedata_%s\" \"demo\" {\nname=\"demo\"\n%s\n%s\n}", url, typ, body, protection)
}

func TestUnitDeleteProtectionLifecycle(t *testing.T) {
	for _, kind := range protectedKinds {
		t.Run(kind.typ, func(t *testing.T) {
			server, row, writes := protectedAPI(t, kind.base, kind.envelope, kind.status, true)
			address := "danubedata_" + kind.typ + ".demo"
			config := func(protection string) string { return protectedConfig(server.URL, kind.typ, kind.body, protection) }
			toggle := "PUT " + kind.base + "/4581ecef-f34f-4979-8bd2-c68aa334768b/delete-protection"
			count := func() int {
				return len(slices.DeleteFunc(slices.Clone(*writes), func(s string) bool { return s != toggle }))
			}
			resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: []resource.TestStep{
				{Config: config("delete_protection=true"), Check: resource.TestCheckResourceAttr(address, "delete_protection", "true")},
				// A protected resource is not destroyed, and a running VPS is not stopped on the way.
				{Config: config("delete_protection=true"), Destroy: true, ExpectError: regexp.MustCompile(`Delete\s+protection\s+is\s+on`)},
				// A change that would replace it is refused the same way.
				{Config: protectedConfig(server.URL, kind.typ, kind.replacing, "delete_protection=true"), ExpectError: regexp.MustCompile(`Delete\s+protection\s+is\s+on`)},
				// Leaving the argument out keeps what the server has.
				{PreConfig: func() {
					if slices.ContainsFunc(*writes, func(s string) bool { return strings.HasPrefix(s, "DELETE ") }) {
						t.Errorf("a refused plan still sent a delete: %v", *writes)
					}
				}, Config: config(""), Check: resource.TestCheckResourceAttr(address, "delete_protection", "true")},
				{Config: config("delete_protection=false"), Check: resource.TestCheckResourceAttr(address, "delete_protection", "false")},
				// Turned on in the console: an unmanaged value follows it without a write.
				{PreConfig: func() {
					if count() != 1 {
						t.Errorf("toggle writes = %d, want 1: %v", count(), *writes)
					}
					row["delete_protection"] = true
				}, Config: config(""), Check: resource.TestCheckResourceAttr(address, "delete_protection", "true")},
				{ResourceName: address, ImportState: true, ImportStateVerify: true, ImportStateVerifyIgnore: []string{"password", "timeouts", "auth_method", "cpu_platform", "network_stack", "dns_enabled"}},
				{Config: config("delete_protection=false")},
			}})
			if slices.ContainsFunc(*writes, func(s string) bool { return strings.HasSuffix(s, "/stop") }) {
				t.Errorf("a protected VPS was stopped: %v", *writes)
			}
		})
	}
}

// An API without the field ignores it on create; saying nothing would leave the user unprotected.
func TestUnitDeleteProtectionUnsupportedByAPI(t *testing.T) {
	for _, kind := range protectedKinds {
		t.Run(kind.typ, func(t *testing.T) {
			server, _, _ := protectedAPI(t, kind.base, kind.envelope, kind.status, false)
			resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: []resource.TestStep{
				{Config: protectedConfig(server.URL, kind.typ, kind.body, "delete_protection=true"), ExpectError: regexp.MustCompile(`(?s)Delete\s+protection\s+is\s+not\s+on.*terraform\s+untaint`)},
			}})
		})
	}
}
