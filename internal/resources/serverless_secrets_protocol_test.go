package resources_test

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestUnitServerlessSecretsRotation(t *testing.T) {
	const volumeID = "22222222-2222-4222-8222-222222222222"
	secret := rand.Text()
	t.Setenv("UNIT_SERVERLESS_SECRET", secret)
	exists := false
	generation := 0
	secrets := map[string]string{"EXTERNAL": "outside"}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case "POST", "PUT":
			var req struct {
				Volume  map[string]any     `json:"volume"`
				Secrets map[string]*string `json:"secret_environment_variables"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Error(err)
			}
			if r.Method == "POST" && (req.Volume["size_gb"] != float64(8) || req.Volume["mount_path"] != "/data") {
				t.Error("missing initial volume")
			}
			if r.Method == "PUT" && req.Volume != nil {
				t.Error("updated initial volume after creation")
			}
			if len(req.Secrets) != 1 {
				t.Error("expected exactly one secret patch")
			}
			for key, v := range req.Secrets {
				if key != "DB_PASSWORD" {
					t.Fatal("touched unmanaged secret key")
				}
				if v == nil {
					delete(secrets, key)
				} else {
					if *v != secret {
						t.Fatal("unexpected secret")
					}
					secrets[key] = *v
				}
			}
			exists = true
			generation++
		case "GET":
			if !exists {
				w.WriteHeader(404)
				return
			}
		case "DELETE":
			exists = false
			return
		default:
			t.Errorf("unexpected %s", r.Method)
			w.WriteHeader(405)
			return
		}
		keys := []string{}
		for k := range secrets {
			keys = append(keys, k)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"container": map[string]any{
			"volume": map[string]any{"id": volumeID, "mount_path": "/data", "size_gb": 8, "status": "active"},
			"id":     "unit", "name": "app", "slug": "app", "status": "running", "resource_profile": "micro", "deployment_type": "docker_image", "image": "nginx", "image_tag": "latest", "port": 8080, "min_scale": 0, "max_scale": 10, "repository_branch": "main", "git_auth_type": "none", "secret_environment_keys": keys, "spec_generation": generation, "observed_generation": generation, "status_details": map[string]any{"summary": "ready", "operation": map[string]any{"terminal": true}},
		}})
	}))
	defer server.Close()
	config := func(revision int, mapping string) string {
		return fmt.Sprintf(`provider "danubedata" {
  base_url = %q
  api_token = "offline"
}
resource "danubedata_serverless" "test" {
  name = "app"
  slug = "app"
  deployment_type = "docker_image"
  resource_profile = "micro"
  image = "nginx"
  port = 8080
  min_scale = 0
  max_scale = 10
  initial_volume_size_gb = 8
  initial_volume_mount_path = "/data"
  secret_environment_revision = %d
  secret_environment_sources = %s
}`, server.URL, revision, mapping)
	}
	check := func(expected bool) resource.TestCheckFunc {
		return func(state *terraform.State) error {
			if strings.Contains(state.String(), secret) {
				return fmt.Errorf("secret appeared in state")
			}
			if _, ok := secrets["DB_PASSWORD"]; ok != expected {
				return fmt.Errorf("remote secret presence = %t", ok)
			}
			return nil
		}
	}
	mapping := `{ DB_PASSWORD = "UNIT_SERVERLESS_SECRET" }`
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: config(1, mapping), Check: resource.ComposeAggregateTestCheckFunc(check(true), resource.TestCheckResourceAttr("danubedata_serverless.test", "mounted_volume_id", volumeID))},
		{Config: config(2, mapping), Check: check(true)},
		{Config: config(2, "{}"), Check: check(false)},
		{Config: strings.Replace(config(2, "{}"), "initial_volume_size_gb = 8", "initial_volume_size_gb = 16", 1), Check: check(false)},
	}})
	if generation != 3 || secrets["EXTERNAL"] != "outside" {
		t.Fatalf("expected 3 scoped changes, got %d", generation)
	}
}
