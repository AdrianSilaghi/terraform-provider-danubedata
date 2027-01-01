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

func TestUnitBucketPolicyLifecycle(t *testing.T) {
	const id = "10000000-0000-0000-0000-000000000001"
	statements := []map[string]any{}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path != "/storage/buckets/"+id+"/policy" {
			t.Errorf("bad path %s", r.URL.Path)
			w.WriteHeader(404)
			return
		}
		switch r.Method {
		case "GET":
		case "PUT":
			var req struct {
				Statements []map[string]any `json:"custom_policy_statements"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Statements == nil {
				t.Error("invalid policy body")
			}
			statements = req.Statements
			w.WriteHeader(202)
		default:
			t.Error(r.Method)
		}
		json.NewEncoder(w).Encode(map[string]any{"custom_policy_statements": statements, "status": "updating", "effective_policy": map[string]any{"Statement": []any{"platform-owned"}}})
	}))
	defer s.Close()
	config := func(level string) string {
		return fmt.Sprintf("provider \"danubedata\" {\nbase_url=%q\napi_token=\"test-token\"\n}\nresource \"danubedata_storage_bucket_policy\" \"folder\" {\nbucket_id=%q\nstatements_json=jsonencode([{Effect=%q}])\n}", s.URL, id, level)
	}
	const address = "danubedata_storage_bucket_policy.folder"
	resource.Test(t, resource.TestCase{IsUnitTest: true, ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: config("Allow"), Check: resource.TestCheckResourceAttr(address, "statements_json", `[{"Effect":"Allow"}]`)},
		{Config: config("Deny"), Check: resource.TestCheckResourceAttr(address, "statements_json", `[{"Effect":"Deny"}]`)},
		{ResourceName: address, ImportState: true, ImportStateId: id, ImportStateVerify: true, ImportStateVerifyIdentifierAttribute: "bucket_id"},
	}, CheckDestroy: func(st *terraform.State) error {
		if len(statements) > 0 {
			return fmt.Errorf("policy still present")
		}
		return nil
	}})
}
