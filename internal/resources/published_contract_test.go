package resources_test

import (
	"encoding/json"
	"fmt"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestUnitPublishedLimitsRefusedAtPlan(t *testing.T) {
	rule := `{action="allow",direction="inbound",protocol="tcp",port=80}`
	sources := `"10.0.0.1"` + strings.Repeat(`,"10.0.0.1"`, 100)
	for name, tc := range map[string]struct{ typ, body, want string }{
		"rules":            {"firewall", `rules=[` + rule + strings.Repeat(","+rule, 50) + `]`, `at most 50`},
		"sources":          {"firewall", `rules=[{action="allow",direction="inbound",protocol="tcp",source_ips=[` + sources + `]}]`, `at most 100`},
		"source resources": {"firewall", `rules=[{action="allow",direction="inbound",protocol="tcp",port=80,source_instance_ids=[` + strings.Repeat(`{id="a",type="vps"},`, 51) + `]}]`, `at most 50`},
		"queue name":       {"queue", `broker="rabbitmq"` + "\n" + `resource_profile="micro"`, `between 2 and 40`},
		"kafka name":       {"queue", `broker="kafka"` + "\n" + `resource_profile="kafka-small"`, `at most 24`},
		"app name":         {"managed_app", `app_type="wordpress"` + "\n" + `subdomain="blog"` + "\n" + `resource_profile="small"` + "\n" + `datacenter="fsn1"`, `between 2 and 42`},
		"slug":             {"serverless", `slug="1app"` + "\n" + `deployment_type="docker_image"` + "\n" + `image="nginx"`, `starting with a letter`},
		"brokers":          {"queue", `broker="rabbitmq"` + "\n" + `resource_profile="micro"` + "\n" + `broker_count=3`, `Only a Kafka cluster`},
	} {
		t.Run(name, func(t *testing.T) {
			resourceName := "demo-app"
			if long, ok := map[string]int{"queue name": 41, "kafka name": 25, "app name": 43}[name]; ok {
				resourceName = strings.Repeat("a", long)
			}
			config := fmt.Sprintf("provider \"danubedata\" {\nbase_url=\"http://127.0.0.1:1\"\napi_token=\"offline-test\"\n}\nresource \"danubedata_%s\" \"demo\" {\nname=%q\n%s\n}", tc.typ, resourceName, tc.body)
			// Terraform wraps diagnostics, so any run of spaces or newlines may separate words.
			want := regexp.MustCompile(strings.ReplaceAll(tc.want, " ", `\s+`))
			resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: []resource.TestStep{{Config: config, PlanOnly: true, ExpectError: want}}})
		})
	}
}

// A running cluster changes plan and switches automated snapshots in place; broker_count is sent on create only.
func TestUnitKafkaPlanSnapshotsAndBrokerCount(t *testing.T) {
	const id = "4581ecef-f34f-4979-8bd2-c68aa334768b"
	row := map[string]any{}
	resizing := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		state := "succeeded"
		switch r.Method {
		case "POST":
			json.NewDecoder(r.Body).Decode(&row)
			if row["broker_count"] != float64(3) {
				t.Errorf("broker_count = %v", row["broker_count"])
			}
			row["id"], row["version"], row["datacenter"], row["status"], row["automated_snapshots_enabled"] = id, "4.3", "fsn1", "running", true
		case "PUT":
			var up map[string]any
			json.NewDecoder(r.Body).Decode(&up)
			if _, sent := up["broker_count"]; sent {
				t.Errorf("broker_count sent on update")
			}
			for k, v := range up {
				row[k] = v
			}
			if _, resize := up["resource_profile"]; resize {
				resizing, row["status"] = true, "updating"
			}
		case "DELETE":
			row = nil
			w.WriteHeader(204)
			return
		case "GET":
			if row == nil {
				http.NotFound(w, r)
				return
			}
			if resizing {
				// The first read after the change is still in progress; the next one has finished.
				resizing, state = false, "running"
				defer func() { row["status"] = "running" }()
			}
		}
		json.NewEncoder(w).Encode(map[string]any{"instance": row, "status_details": map[string]any{"operation": map[string]any{"terminal": state != "running", "state": state}}})
	}))
	defer srv.Close()
	config := func(plan string, snapshots bool) string {
		return fmt.Sprintf("provider \"danubedata\" {\nbase_url=%q\napi_token=\"offline-test\"\n}\nresource \"danubedata_queue\" \"demo\" {\nname=\"demo\"\nbroker=\"kafka\"\nbroker_count=3\nresource_profile=%q\nautomated_snapshots_enabled=%t\n}", srv.URL, plan, snapshots)
	}
	const address = "danubedata_queue.demo"
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: []resource.TestStep{
		// Created with snapshots on by the server; the configured "off" is applied after provisioning.
		{Config: config("kafka-small", false), Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(address, "broker_count", "3"),
			resource.TestCheckResourceAttr(address, "automated_snapshots_enabled", "false"),
		)},
		{Config: config("kafka-medium", false), Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(address, "resource_profile", "kafka-medium"),
			resource.TestCheckResourceAttr(address, "status", "running"),
		)},
		{ResourceName: address, ImportState: true, ImportStateVerify: true},
	}})
}
