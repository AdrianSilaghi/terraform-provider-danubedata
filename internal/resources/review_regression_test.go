package resources_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const probeID = "4581ecef-f34f-4979-8bd2-c68aa334768b"
const probeChild = "10000000-0000-0000-0000-000000000002"

func probeProvider(url string) string {
	return fmt.Sprintf("provider \"danubedata\" {\nbase_url=%q\napi_token=\"offline-test\"\n}\n", url)
}

// An instance upgraded in the console keeps its data: no plan may replace it over the version.
func TestUnitVersionChangedOutsideTerraform(t *testing.T) {
	for _, kind := range []struct{ typ, base, body string }{
		{"managed_app", "/apps", `app_type="ghost"
subdomain="blog-x"
resource_profile="small"
datacenter="fsn1"`},
		{"queue", "/queue", `broker="rabbitmq"
resource_profile="small"`},
	} {
		t.Run(kind.typ, func(t *testing.T) {
			var row map[string]any
			writes := []string{}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					writes = append(writes, r.Method+" "+r.URL.Path)
				}
				switch {
				case r.Method == http.MethodPost:
					_ = json.NewDecoder(r.Body).Decode(&row)
					row["id"], row["status"], row["url"], row["datacenter"] = probeID, "running", "https://x.invalid", "fsn1"
				case r.Method == http.MethodDelete:
					row = nil
					w.WriteHeader(http.StatusNoContent)
					return
				case row == nil:
					w.WriteHeader(http.StatusNotFound)
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"instance": row, "status_details": map[string]any{"operation": map[string]any{"terminal": true, "state": "succeeded"}}, "data": nil})
			}))
			defer server.Close()
			if kind.typ == "managed_app" {
				inner := server.Config.Handler
				server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if row != nil {
						row["status_details"] = map[string]any{"operation": map[string]any{"terminal": true, "state": "succeeded"}}
					}
					inner.ServeHTTP(w, r)
				})
			}
			config := func(version, extra string) string {
				return probeProvider(server.URL) + fmt.Sprintf("resource \"danubedata_%s\" \"a\" {\nname=\"blog\"\nversion=%q\n%s\n%s\n}", kind.typ, version, kind.body, extra)
			}
			created := 0
			noWrites := func() {
				if len(writes) != created {
					t.Errorf("wrote after create: %v", writes[created:])
				}
			}
			resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: []resource.TestStep{
				{Config: config("5.1.0", "")},
				{PreConfig: func() { created = len(writes); row["version"] = "5.2.0" }, Config: config("5.1.0", "")},
				// A change the server has not made is refused.
				{PreConfig: noWrites, Config: config("6.0.0", ""), ExpectError: regexp.MustCompile(`version\s+cannot\s+be\s+changed`)},
				// The version it now runs is accepted without a write, as is a timeouts block.
				{PreConfig: noWrites, Config: config("5.2.0", "timeouts {\ncreate=\"5m\"\n}")},
				{PreConfig: noWrites, Config: config("5.2.0", "")},
			}})
		})
	}
}

const volumeResource = "\nresource \"danubedata_vps_volume\" \"d\" {\nvps_id=danubedata_vps.demo.id\nname=\"data\"\nsize_gb=10\n}"

// vpsWithVolume is protectedAPI's VPS with one volume on it.
func vpsWithVolume(t *testing.T) (*httptest.Server, map[string]any, *[]string) {
	server, row, writes := protectedAPI(t, "/vps", "instance", "running", true)
	inner := server.Config.Handler
	var mu sync.Mutex
	volume := false
	server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/volumes") {
			inner.ServeHTTP(w, r)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if r.Method != http.MethodGet {
			*writes = append(*writes, r.Method+" "+r.URL.Path)
		}
		switch {
		case r.Method == http.MethodPost:
			volume = true
		case r.Method == http.MethodDelete:
			volume = false
			w.WriteHeader(http.StatusNoContent)
			return
		case !volume:
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"volume": map[string]any{"id": probeChild, "vps_instance_id": probeID, "name": "data", "size_gb": 10, "status": "attached"}})
	})
	return server, row, writes
}

// Terraform removes dependents first, so the protected VPS must fail the plan, not the delete.
func TestUnitProtectedVpsKeepsItsVolume(t *testing.T) {
	server, _, writes := vpsWithVolume(t)
	config := func(protection, body string) string {
		return protectedConfig(server.URL, "vps", body, protection) + volumeResource
	}
	body, replacing := protectedKinds[0].body, protectedKinds[0].replacing
	before := 0
	untouched := func() {
		if len(*writes) != before {
			t.Errorf("a refused plan wrote: %v", (*writes)[before:])
		}
	}
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: config("delete_protection=true", body)},
		{PreConfig: func() { before = len(*writes) }, Config: config("delete_protection=true", body), Destroy: true, ExpectError: regexp.MustCompile(`Delete\s+protection\s+is\s+on`)},
		{PreConfig: untouched, Config: config("delete_protection=true", replacing), ExpectError: regexp.MustCompile(`Delete\s+protection\s+is\s+on`)},
		{PreConfig: untouched, Config: config("delete_protection=false", body)},
	}})
}

// backup_enabled is accepted by the API and ignored, so the resource does not offer it.
func TestUnitVpsHasNoBackupEnabled(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: protectedConfig("http://127.0.0.1:1", "vps", protectedKinds[0].body, "backup_enabled=false"), PlanOnly: true, ExpectError: regexp.MustCompile(`backup_enabled`)},
	}})
}

// fakeCluster answers the Kubernetes routes with one cluster; fail says which read gets a 502.
func fakeCluster(t *testing.T, poolStatus string, fail *bool) (*httptest.Server, func() map[string]any, *[]string) {
	var cluster map[string]any
	writes := []string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writes = append(writes, r.Method)
		}
		switch {
		case r.URL.Path == "/kubernetes" && r.Method == http.MethodGet:
			fmt.Fprint(w, `{"data":[],"pool_details_available":true}`)
			return
		case r.Method == http.MethodPost:
			_ = json.NewDecoder(r.Body).Decode(&cluster)
			cluster["pools"].([]any)[0].(map[string]any)["status"] = poolStatus
			cluster["id"], cluster["status"], cluster["ip_family"], cluster["endpoint"] = probeID, poolStatus, "ipv4", "https://x.invalid"
		case r.Method == http.MethodDelete:
			cluster = nil
			w.WriteHeader(http.StatusNoContent)
			return
		case fail != nil && *fail:
			*fail = false
			w.WriteHeader(http.StatusBadGateway)
			return
		case cluster == nil:
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": cluster})
	}))
	t.Cleanup(server.Close)
	return server, func() map[string]any { return cluster }, &writes
}

func clusterConfig(url, extra string) string {
	return probeProvider(url) + "resource \"danubedata_kubernetes_cluster\" \"c\" {\nname=\"main\"\nk8s_version=\"1.35\"\ninitial_pool_name=\"default\"\ninitial_pool_plan=\"basic\"\ninitial_pool_count=1\n" + extra + "\n}"
}

// An outage longer than one read's attempts must not taint it either.
func TestUnitPollOutlastsAnOutage(t *testing.T) {
	server, _, writes := fakeCluster(t, "running", nil)
	inner := server.Config.Handler
	down := 8
	server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/kubernetes/") && down > 0 {
			down--
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		inner.ServeHTTP(w, r)
	})
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: clusterConfig(server.URL, "")},
	}})
	if down != 0 || !slices.Equal(*writes, []string{"POST", "DELETE"}) {
		t.Errorf("outage left %d, writes: %v", down, *writes)
	}
}

// One bad poll must not taint a healthy cluster into a replacement.
func TestUnitPollSurvivesABadGateway(t *testing.T) {
	fail := true
	server, _, writes := fakeCluster(t, "running", &fail)
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: clusterConfig(server.URL, "")},
		{PreConfig: func() {
			if fail || !slices.Equal(*writes, []string{"POST"}) {
				t.Errorf("502 not hit (%v) or extra writes: %v", fail, *writes)
			}
		}, Config: clusterConfig(server.URL, "")},
		// A timeouts block alone changes nothing on the server.
		{Config: clusterConfig(server.URL, "timeouts {\nupdate=\"5m\"\n}")},
		{PreConfig: func() {
			if !slices.Equal(*writes, []string{"POST"}) {
				t.Errorf("extra writes: %v", *writes)
			}
		}, Config: clusterConfig(server.URL, "")},
	}})
}

func TestUnitTimeoutsBoundTheWait(t *testing.T) {
	server, _, _ := fakeCluster(t, "pending", nil)
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: clusterConfig(server.URL, "timeouts {\ncreate=\"1s\"\n}"), ExpectError: regexp.MustCompile(`context\s+deadline\s+exceeded`)},
	}})
}

// The initial pool may be removed once another exists; the cluster must stay manageable.
func TestUnitClusterWithoutItsInitialPoolCanBeDestroyed(t *testing.T) {
	server, cluster, writes := fakeCluster(t, "running", nil)
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: clusterConfig(server.URL, "")},
		{PreConfig: func() {
			cluster()["pools"] = []any{map[string]any{"id": probeChild, "name": "big", "plan": "large", "count": 3, "status": "running"}}
		}, Config: clusterConfig(server.URL, ""), Destroy: true},
	}})
	if !slices.Equal(*writes, []string{"POST", "DELETE"}) {
		t.Errorf("writes: %v", *writes)
	}
}

// A create whose answer is lost is repeated with the same key, so one address is billed.
func TestUnitFloatingIPLostAnswerReservesOnce(t *testing.T) {
	rows := map[string]map[string]any{}
	keys := []string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var row map[string]any
		if r.Method == http.MethodPost {
			key := r.Header.Get("Idempotency-Key")
			keys = append(keys, key)
			if row = rows[probeID]; row == nil || key == "" {
				row = map[string]any{"id": probeID, "name": "web", "ip_version": 4, "datacenter": "fsn1", "ip_address": "192.0.2.1", "status": "reserved", "generation": 1, "applied_generation": 1, "can_release": true}
				rows[probeID] = row
				conn, _, _ := w.(http.Hijacker).Hijack()
				conn.Close()
				return
			}
		} else {
			row = rows[probeID]
			if r.Method == http.MethodDelete {
				delete(rows, probeID)
				row = map[string]any{"id": probeID, "status": "releasing", "generation": 1, "applied_generation": 1}
			}
			if row == nil {
				w.WriteHeader(http.StatusNotFound)
				return
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": row})
	}))
	defer server.Close()
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: probeProvider(server.URL) + "resource \"danubedata_floating_ip\" \"f\" {\nname=\"web\"\ndatacenter=\"fsn1\"\nip_version=4\n}"},
	}})
	if len(keys) != 2 || keys[0] == "" || keys[0] != keys[1] {
		t.Errorf("keys: %q", keys)
	}
}

func TestUnitVpsVolumeMinimumSize(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: probeProvider("http://127.0.0.1:1") + fmt.Sprintf("resource \"danubedata_vps_volume\" \"d\" {\nvps_id=%q\nname=\"data\"\nsize_gb=9\n}", probeID), PlanOnly: true, ExpectError: regexp.MustCompile(`at\s+least\s+10`)},
	}})
}
