package resources_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/acctest"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/resources"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Everything that replaces on its parent's ID refuses to go while that parent is protected.
func TestChildrenOfAProtectedParentAreNotReplaced(t *testing.T) {
	ctx := context.Background()
	for _, child := range []struct {
		name, parent string
		new          func() fwresource.Resource
	}{
		{"vps_volume", "vps_id", resources.NewVpsVolumeResource},
		{"vps_snapshot", "vps_instance_id", resources.NewVpsSnapshotResource},
		{"database_snapshot", "database_instance_id", resources.NewDatabaseSnapshotResource},
		{"database_replica", "database_instance_id", resources.NewDatabaseReplicaResource},
	} {
		for _, tc := range []struct {
			name    string
			answer  int
			body    string
			planned types.String
			wantErr bool
		}{
			{"protected parent replaced", 200, `{"instance":{"id":"` + probeID + `","delete_protection":true}}`, types.StringUnknown(), true},
			{"unprotected parent replaced", 200, `{"instance":{"id":"` + probeID + `","delete_protection":false}}`, types.StringUnknown(), false},
			{"parent already gone", 404, `{}`, types.StringUnknown(), false},
			{"protection unknown", 403, `{}`, types.StringUnknown(), true},
			{"parent kept", 200, `{"instance":{"id":"` + probeID + `","delete_protection":true}}`, types.StringValue(probeID), false},
		} {
			t.Run(child.name+"/"+tc.name, func(t *testing.T) {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					w.WriteHeader(tc.answer)
					fmt.Fprint(w, tc.body)
				}))
				defer server.Close()
				r := child.new()
				r.(fwresource.ResourceWithConfigure).Configure(ctx, fwresource.ConfigureRequest{ProviderData: client.New(client.Config{BaseURL: server.URL, APIToken: "x"})}, &fwresource.ConfigureResponse{})
				var schema fwresource.SchemaResponse
				r.Schema(ctx, fwresource.SchemaRequest{}, &schema)
				typ := schema.Schema.Type().TerraformType(ctx).(tftypes.Object)
				values := map[string]tftypes.Value{}
				for name, t := range typ.AttributeTypes {
					values[name] = tftypes.NewValue(t, nil)
				}
				state := tfsdk.State{Schema: schema.Schema, Raw: tftypes.NewValue(typ, values)}
				plan := tfsdk.Plan{Schema: schema.Schema, Raw: tftypes.NewValue(typ, values)}
				state.SetAttribute(ctx, path.Root(child.parent), probeID)
				plan.SetAttribute(ctx, path.Root(child.parent), tc.planned)
				resp := fwresource.ModifyPlanResponse{Plan: plan}
				r.(fwresource.ResourceWithModifyPlan).ModifyPlan(ctx, fwresource.ModifyPlanRequest{State: state, Plan: plan}, &resp)
				if resp.Diagnostics.HasError() != tc.wantErr {
					t.Fatalf("diagnostics: %v", resp.Diagnostics)
				}
			})
		}
	}
}

func TestUnitTaintedProtectedVpsKeepsItsVolume(t *testing.T) {
	server, row, writes := vpsWithVolume(t)
	config := func(protection string) string {
		return protectedConfig(server.URL, "vps", protectedKinds[0].body, protection) + volumeResource
	}
	before := 0
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: config("delete_protection=true")},
		{PreConfig: func() { before = len(*writes) }, Taint: []string{"danubedata_vps.demo"}, Config: config("delete_protection=true"), ExpectError: regexp.MustCompile(`Delete\s+protection\s+is\s+on`)},
		// A tainted resource cannot be updated first, so protection goes off in the console.
		{PreConfig: func() {
			if len(*writes) != before {
				t.Errorf("a refused plan wrote: %v", (*writes)[before:])
			}
			row["delete_protection"] = false
		}, Config: config("delete_protection=false"), PlanOnly: true, ExpectNonEmptyPlan: true},
		// The closing destroy does not refresh, so record that protection is off.
		{RefreshState: true, ExpectNonEmptyPlan: true},
	}})
}
