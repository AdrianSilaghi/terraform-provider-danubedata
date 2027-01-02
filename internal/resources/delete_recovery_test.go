package resources_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/resources"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const futureErasure = "2099-01-04T18:20:00+00:00"

var heldCases = map[string]struct {
	newResource func() resource.Resource
	route       string
	kept        map[string]any
}{
	"database": {resources.NewDatabaseResource, "/database/abc", map[string]any{"username": "kept-user", "password": "kept", "connection_info": "kept-url"}},
	"vps":      {resources.NewVpsResource, "/vps/abc", map[string]any{"password": "kept"}},
}

// heldResource is the resource of a case against an API that holds its delete, with its prior state.
func heldResource(t *testing.T, ctx context.Context, name, deleteAfter string) (resource.Resource, tfsdk.State) {
	t.Helper()
	tc := heldCases[name]
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// The API refuses the credentials of a held resource.
		if r.URL.Path != tc.route {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"message":"It is deleted. Restore it first."}`))
			return
		}
		_, _ = w.Write([]byte(`{"instance":{"id":"abc","name":"one","status":"stopped","delete_after":"` + deleteAfter + `"}}`))
	}))
	t.Cleanup(server.Close)

	target := tc.newResource()
	var schema resource.SchemaResponse
	target.Schema(ctx, resource.SchemaRequest{}, &schema)
	var configured resource.ConfigureResponse
	target.(resource.ResourceWithConfigure).Configure(ctx, resource.ConfigureRequest{ProviderData: client.New(client.Config{BaseURL: server.URL, APIToken: "offline-token"})}, &configured)

	initial := map[string]any{"id": "abc"}
	for key, value := range tc.kept {
		initial[key] = value
	}

	return target, newAPIFailureState(t, ctx, schema.Schema, initial)
}

func assertWarnedAndKept(t *testing.T, ctx context.Context, diags diag.Diagnostics, state tfsdk.State, kept map[string]any, inDetail string) {
	t.Helper()
	if diags.HasError() || diags.WarningsCount() != 1 {
		t.Fatalf("diagnostics = %v, want one warning", diags)
	}
	if detail := diags.Warnings()[0].Detail(); !strings.Contains(detail, inDetail) {
		t.Errorf("warning detail = %q, want %q in it", detail, inDetail)
	}
	for field, want := range kept {
		var got types.String
		if diags := state.GetAttribute(ctx, path.Root(field), &got); diags.HasError() {
			t.Fatal(diags)
		}
		if got.ValueString() != want {
			t.Errorf("%s = %q, want %q", field, got.ValueString(), want)
		}
	}
}

func TestReadOfAResourceWaitingToBeErasedWarnsAndKeepsCredentials(t *testing.T) {
	for name, tc := range heldCases {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			target, state := heldResource(t, ctx, name, futureErasure)
			resp := &resource.ReadResponse{State: state}
			target.Read(ctx, resource.ReadRequest{State: state}, resp)

			assertWarnedAndKept(t, ctx, resp.Diagnostics, resp.State, tc.kept, "restore abc")
		})
	}
}

func TestReadPastTheEraseDateDoesNotOfferARestore(t *testing.T) {
	ctx := context.Background()
	target, state := heldResource(t, ctx, "database", "2000-01-01T00:00:00+00:00")
	resp := &resource.ReadResponse{State: state}
	target.Read(ctx, resource.ReadRequest{State: state}, resp)

	assertWarnedAndKept(t, ctx, resp.Diagnostics, resp.State, heldCases["database"].kept, "can no longer be restored")
}

// A change to `timeouts` alone sends nothing, and refreshes a held resource from a plan of unknowns.
func TestUpdateWithoutChangesKeepsTheCredentialsOfAHeldResource(t *testing.T) {
	for name, tc := range heldCases {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			target, state := heldResource(t, ctx, name, futureErasure)
			plan := tfsdk.Plan{Schema: state.Schema, Raw: state.Raw}
			for field := range tc.kept {
				if diags := plan.SetAttribute(ctx, path.Root(field), types.StringUnknown()); diags.HasError() {
					t.Fatal(diags)
				}
			}
			resp := &resource.UpdateResponse{State: state}
			target.Update(ctx, resource.UpdateRequest{State: state, Plan: plan}, resp)

			assertWarnedAndKept(t, ctx, resp.Diagnostics, resp.State, tc.kept, "restore abc")
		})
	}
}
