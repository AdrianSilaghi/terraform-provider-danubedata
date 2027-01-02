package resources_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/resources"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestReadOfAResourceWaitingToBeErasedWarnsAndKeepsCredentials(t *testing.T) {
	tests := map[string]struct {
		newResource func() resource.Resource
		route       string
		kept        map[string]any
	}{
		"database": {resources.NewDatabaseResource, "/database/abc", map[string]any{"password": "kept", "connection_info": "kept-url"}},
		"vps":      {resources.NewVpsResource, "/vps/abc", map[string]any{"password": "kept"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				// The API refuses the credentials of a held resource.
				if r.URL.Path != tc.route {
					w.WriteHeader(http.StatusForbidden)
					_, _ = w.Write([]byte(`{"message":"It is deleted. Restore it first."}`))
					return
				}
				_, _ = w.Write([]byte(`{"instance":{"id":"abc","name":"one","status":"stopped","delete_after":"2027-01-04T18:20:00+00:00"}}`))
			}))
			defer server.Close()

			ctx := context.Background()
			target := tc.newResource()
			var schema resource.SchemaResponse
			target.Schema(ctx, resource.SchemaRequest{}, &schema)
			var configured resource.ConfigureResponse
			target.(resource.ResourceWithConfigure).Configure(ctx, resource.ConfigureRequest{ProviderData: client.New(client.Config{BaseURL: server.URL, APIToken: "offline-token"})}, &configured)

			initial := map[string]any{"id": "abc"}
			for key, value := range tc.kept {
				initial[key] = value
			}
			state := newAPIFailureState(t, ctx, schema.Schema, initial)
			resp := &resource.ReadResponse{State: state}
			target.Read(ctx, resource.ReadRequest{State: tfsdk.State{Schema: schema.Schema, Raw: state.Raw}}, resp)

			if resp.Diagnostics.HasError() || resp.Diagnostics.WarningsCount() != 1 {
				t.Fatalf("diagnostics = %v, want one warning", resp.Diagnostics)
			}
			if detail := resp.Diagnostics.Warnings()[0].Detail(); !strings.Contains(detail, "2027-01-04T18:20:00+00:00") || !strings.Contains(detail, "restore abc") {
				t.Errorf("warning detail = %q", detail)
			}
			for field, want := range tc.kept {
				var got types.String
				if diags := resp.State.GetAttribute(ctx, path.Root(field), &got); diags.HasError() {
					t.Fatal(diags)
				}
				if got.ValueString() != want {
					t.Errorf("%s = %q, want %q", field, got.ValueString(), want)
				}
			}
		})
	}
}
