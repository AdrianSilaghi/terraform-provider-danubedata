package resources

import (
	"context"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestServerlessChildrenPropagateServiceFailures(t *testing.T) {
	ctx := context.Background()
	const parent = "11111111-1111-4111-8111-111111111111"
	const child = "22222222-2222-4222-8222-222222222222"
	id, p := types.StringValue(child), types.StringValue(parent)
	for _, tt := range []struct {
		name  string
		r     resource.Resource
		model any
	}{
		{"volume", NewServerlessVolumeResource(), &serverlessVolumeModel{ID: id, ContainerID: p, SizeGB: types.Int64Value(2), MountPath: types.StringValue("/data")}},
		{"backup", NewServerlessVolumeBackupResource(), &serverlessVolumeBackupModel{ID: id, ContainerID: p}},
		{"schedule", NewServerlessScheduleResource(), &serverlessScheduleModel{ID: id, ContainerID: p, Command: types.ListNull(types.StringType)}},
		{"registry", NewKafkaSchemaRegistryResource(), &kafkaSchemaRegistryModel{ID: p, QueueID: p, Timeouts: timeouts.Value{Object: types.ObjectNull(map[string]attr.Type{"create": types.StringType})}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			code := 403
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(code) }))
			defer server.Close()
			var schemaResp resource.SchemaResponse
			tt.r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
			c := tt.r.(resource.ResourceWithConfigure)
			var wrong resource.ConfigureResponse
			c.Configure(ctx, resource.ConfigureRequest{ProviderData: false}, &wrong)
			if !wrong.Diagnostics.HasError() {
				t.Fatal("wrong client must fail")
			}
			c.Configure(ctx, resource.ConfigureRequest{ProviderData: client.New(client.Config{BaseURL: server.URL})}, &resource.ConfigureResponse{})
			state := tfsdk.State{Schema: schemaResp.Schema}
			if d := state.Set(ctx, tt.model); d.HasError() {
				t.Fatal(d)
			}
			plan := tfsdk.Plan{Schema: schemaResp.Schema, Raw: state.Raw}
			create := resource.CreateResponse{State: state}
			tt.r.Create(ctx, resource.CreateRequest{Plan: plan}, &create)
			if !create.Diagnostics.HasError() {
				t.Fatal("failed create lacked diagnostic")
			}
			read := resource.ReadResponse{State: state}
			tt.r.Read(ctx, resource.ReadRequest{State: state}, &read)
			if !read.Diagnostics.HasError() || read.State.Raw.IsNull() {
				t.Fatal("failed refresh lost identity")
			}
			del := resource.DeleteResponse{State: state}
			tt.r.Delete(ctx, resource.DeleteRequest{State: state}, &del)
			if !del.Diagnostics.HasError() {
				t.Fatal("failed delete lacked diagnostic")
			}
			if tt.name == "volume" {
				old := tt.model.(*serverlessVolumeModel)
				larger := *old
				larger.SizeGB = types.Int64Value(3)
				if d := plan.Set(ctx, &larger); d.HasError() {
					t.Fatal(d)
				}
			}
			update := resource.UpdateResponse{State: state}
			tt.r.Update(ctx, resource.UpdateRequest{State: state, Plan: plan}, &update)
			if !update.Diagnostics.HasError() {
				t.Fatal("failed update lacked diagnostic")
			}
			code = 404
			read = resource.ReadResponse{State: state}
			tt.r.Read(ctx, resource.ReadRequest{State: state}, &read)
			if read.Diagnostics.HasError() || !read.State.Raw.IsNull() {
				t.Fatal("missing object must leave state")
			}
		})
	}
}

func TestServerlessStorageWaitTerminalStates(t *testing.T) {
	for _, s := range []string{"failed", "deleting", "queued"} {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		read := func(context.Context) (*string, error) { t.Fatal("unexpected poll"); return nil, nil }
		if _, err := waitServerlessStorage(ctx, &s, read, func(s *string) string { return *s }, "active"); err == nil {
			t.Fatal("failed operation must report error")
		}
	}
}
