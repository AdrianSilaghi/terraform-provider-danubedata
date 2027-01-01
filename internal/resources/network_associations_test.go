package resources_test

import (
	"encoding/json"
	"fmt"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
)

func TestUnitFloatingIPRoutingLifecycle(t *testing.T) {
	const ip = "10000000-0000-0000-0000-000000000001"
	const vps = "10000000-0000-0000-0000-000000000002"
	const path = "/floating-ips/" + ip
	var exists bool
	var target *string
	var generation int
	name := ""
	var labels map[string]string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var req struct {
			Name       string
			Labels     map[string]string
			VPS        string `json:"vps_instance_id"`
			Generation *int   `json:"expected_generation"`
			Version    int    `json:"ip_version"`
			DC         string `json:"datacenter"`
		}
		if r.Method != "GET" {
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Error(err)
			}
		}
		switch r.Method + " " + r.URL.Path {
		case "POST /floating-ips":
			if exists || req.Version != 4 || req.DC != "fsn1" {
				t.Error("unexpected reservation")
			}
			exists = true
			name = req.Name
			labels = req.Labels
		case "PUT " + path:
			name = req.Name
			labels = req.Labels
		case "GET " + path:
			if !exists {
				w.WriteHeader(404)
				return
			}
		case "POST " + path + "/assign", "POST " + path + "/unassign", "DELETE " + path:
			if req.Generation == nil || *req.Generation != generation {
				t.Errorf("missing or stale expected generation")
				w.WriteHeader(409)
				return
			}
			if r.Method == "DELETE" {
				if target != nil {
					t.Error("releasing attached IP")
				}
				exists = false
			} else if req.VPS != "" {
				if req.VPS != vps {
					t.Error("wrong VPS")
				}
				target = &req.VPS
				generation++
			} else {
				target = nil
				generation++
			}
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			w.WriteHeader(400)
			return
		}
		status := "reserved"
		if target != nil {
			status = "attached"
		}
		if !exists {
			status = "releasing"
		}
		json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": ip, "name": name, "labels": labels, "ip_version": 4, "ip_address": "192.0.2.1", "datacenter": "fsn1", "generation": generation, "applied_generation": generation, "desired_vps_instance_id": target, "applied_vps_instance_id": target, "status": status, "can_release": target == nil}})
	}))
	defer s.Close()
	config := func(name string) string {
		return fmt.Sprintf(`provider "danubedata" {
base_url=%q
api_token="test-token"
}
resource "danubedata_floating_ip" "web" {
name=%q
datacenter="fsn1"
ip_version=4
labels={environment="ci"}
}
resource "danubedata_floating_ip_assignment" "web" {
floating_ip_id=danubedata_floating_ip.web.id
vps_id=%q
}`, s.URL, name, vps)
	}
	resource.Test(t, resource.TestCase{IsUnitTest: true, ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: []resource.TestStep{{Config: config("first"), Check: resource.TestCheckResourceAttr("danubedata_floating_ip.web", "ip_address", "192.0.2.1")}, {Config: config("renamed"), Check: resource.TestCheckResourceAttr("danubedata_floating_ip.web", "name", "renamed")}, {ResourceName: "danubedata_floating_ip.web", ImportState: true, ImportStateVerify: true}, {ResourceName: "danubedata_floating_ip_assignment.web", ImportState: true, ImportStateId: ip + "/" + vps, ImportStateVerify: true, ImportStateVerifyIdentifierAttribute: "floating_ip_id"}}})
	if exists || target != nil {
		t.Fatal("IP or assignment still exists")
	}
}
func TestUnitFirewallAttachmentLifecycle(t *testing.T) {
	const id = "10000000-0000-0000-0000-000000000001"
	const vps = "10000000-0000-0000-0000-000000000002"
	const path = "/firewalls/" + id
	present, oldAPI := false, true
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "GET " + path:
			fw := map[string]any{"id": id}
			if !oldAPI {
				pairs := []map[string]string{}
				if present {
					pairs = append(pairs, map[string]string{"id": vps, "type": "vps"})
				}
				fw["attached_instances"] = pairs
			}
			json.NewEncoder(w).Encode(map[string]any{"firewall": fw})
		case "POST " + path + "/attach", "POST " + path + "/detach":
			if oldAPI {
				t.Error("modified attachment without readback support")
				w.WriteHeader(400)
				return
			}
			var req map[string]string
			json.NewDecoder(r.Body).Decode(&req)
			if req["instance_type"] != "vps" || req["instance_id"] != vps {
				t.Error(req)
			}
			present = r.URL.Path == path+"/attach"
			fmt.Fprint(w, "{}")
		default:
			t.Error(r.URL.Path)
			w.WriteHeader(400)
		}
	}))
	defer s.Close()
	config := fmt.Sprintf("provider \"danubedata\" {\nbase_url=%q\napi_token=\"test-token\"\n}\nresource \"danubedata_firewall_attachment\" \"web\" {\nfirewall_id=%q\ninstance_type=\"vps\"\ninstance_id=%q\n}", s.URL, id, vps)
	resource.Test(t, resource.TestCase{IsUnitTest: true, ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: []resource.TestStep{{Config: config, ExpectError: regexp.MustCompile("attachment readback")}, {PreConfig: func() { oldAPI = false }, Config: config}, {ResourceName: "danubedata_firewall_attachment.web", ImportState: true, ImportStateId: id + "/vps/" + vps, ImportStateVerify: true, ImportStateVerifyIdentifierAttribute: "instance_id"}}})
	if present {
		t.Fatal("firewall still attached")
	}
}
