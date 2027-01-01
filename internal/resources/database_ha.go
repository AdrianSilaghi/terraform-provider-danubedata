package resources

import (
	"context"

	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type databaseHA struct{ client *client.Client }
type databaseHAState struct {
	ID         types.String `tfsdk:"id"`
	DatabaseID types.String `tfsdk:"database_id"`
	Enabled    types.Bool   `tfsdk:"enabled"`
}

func NewDatabaseHighAvailabilityResource() resource.Resource { return &databaseHA{} }

func (r *databaseHA) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_database_high_availability"
}

func (r *databaseHA) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Description: "Manages the requested MySQL Group Replication topology. Removing this resource relinquishes management and preserves the current topology.", Attributes: map[string]schema.Attribute{
		"id":          schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"database_id": schema.StringAttribute{Required: true, Description: "MySQL operator database UUID.", PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		"enabled":     schema.BoolAttribute{Required: true, Description: "True adds two billed standbys; false removes them and leaves read replicas unchanged."},
	}}
}
func (r *databaseHA) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	var ok bool
	r.client, ok = req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Invalid provider configuration", "Expected DanubeData client.")
	}
}
func (r *databaseHA) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var d databaseHAState
	resp.Diagnostics.Append(req.Plan.Get(ctx, &d)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if e := r.client.SetDatabaseHA(ctx, d.DatabaseID.ValueString(), d.Enabled.ValueBool()); e != nil {
		resp.Diagnostics.AddError("Configure database high availability", e.Error())
		return
	}
	d.ID = d.DatabaseID
	resp.Diagnostics.Append(resp.State.Set(ctx, &d)...)
}
func (r *databaseHA) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var d databaseHAState
	resp.Diagnostics.Append(req.State.Get(ctx, &d)...)
	if resp.Diagnostics.HasError() {
		return
	}
	db, e := r.client.DatabaseHA(ctx, d.DatabaseID.ValueString())
	if client.IsNotFound(e) {
		resp.State.RemoveResource(ctx)
		return
	}
	if e != nil {
		resp.Diagnostics.AddError("Read database high availability", e.Error())
		return
	}
	d.ID = d.DatabaseID
	d.Enabled = types.BoolValue(*db.HAEnabled)
	resp.Diagnostics.Append(resp.State.Set(ctx, &d)...)
}
func (r *databaseHA) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var d databaseHAState
	resp.Diagnostics.Append(req.Plan.Get(ctx, &d)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if e := r.client.SetDatabaseHA(ctx, d.DatabaseID.ValueString(), d.Enabled.ValueBool()); e != nil {
		resp.Diagnostics.AddError("Update database high availability", e.Error())
		return
	}
	d.ID = d.DatabaseID
	resp.Diagnostics.Append(resp.State.Set(ctx, &d)...)
}
func (r *databaseHA) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {
	// Relinquishing this singleton setting must not downscale a live database.
}
func (r *databaseHA) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if !client.ValidUUID(req.ID) {
		resp.Diagnostics.AddError("Invalid database import ID", "Expected a database UUID.")
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("database_id"), req, resp)
}
