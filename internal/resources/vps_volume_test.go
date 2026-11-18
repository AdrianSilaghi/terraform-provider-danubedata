package resources_test

import (
	"encoding/json"
	"fmt"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUnitVpsVolumeLifecycle(t *testing.T) {
	const parent = "10000000-0000-0000-0000-000000000001"
	const id = "10000000-0000-0000-0000-000000000002"
	const root = "/vps/" + parent + "/volumes"
	var size int
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "POST " + root, "PUT " + root + "/" + id:
			var body struct {
				Name string
				Size int `json:"size_gb"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			if body.Size <= size || (r.Method == "POST" && body.Name != "data") {
				t.Errorf("bad mutation: %#v", body)
			}
			size = body.Size
		case "DELETE " + root + "/" + id:
			size = 0
			w.WriteHeader(204)
			return
		case "GET " + root + "/" + id:
			if size == 0 {
				w.WriteHeader(404)
				return
			}
		default:
			t.Errorf("unexpected route %s %s", r.Method, r.URL.Path)
			w.WriteHeader(400)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"volume": map[string]any{"id": id, "vps_instance_id": parent, "name": "data", "size_gb": size, "status": "attached"}})
	}))
	defer s.Close()
	config := func(n int) string {
		return fmt.Sprintf("provider \"danubedata\" {\nbase_url=%q\napi_token=\"test-token\"\n}\nresource \"danubedata_vps_volume\" \"disk\" {\nvps_id=%q\nname=\"data\"\nsize_gb=%d\n}", s.URL, parent, n)
	}
	const address = "danubedata_vps_volume.disk"
	resource.Test(t, resource.TestCase{IsUnitTest: true, ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: config(10), Check: resource.TestCheckResourceAttr(address, "id", id)},
		{Config: config(21), Check: resource.TestCheckResourceAttr(address, "size_gb", "21")},
		{ImportState: true, ResourceName: address, ImportStateId: parent + "/" + id, ImportStateVerify: true},
	}, CheckDestroy: func(st *terraform.State) error {
		if size != 0 {
			return fmt.Errorf("disk still present")
		}
		return nil
	}})
}
