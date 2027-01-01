package resources

import (
	"context"
	"fmt"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type managedAppResource struct{ client *client.Client }

func NewManagedAppResource() resource.Resource { return &managedAppResource{} }

type appModel struct {
	ID        types.String `tfsdk:"id"`
	Name      types.String `tfsdk:"name"`
	Kind      types.String `tfsdk:"app_type"`
	Subdomain types.String `tfsdk:"subdomain"`
	Profile   types.String `tfsdk:"resource_profile"`
	DC        types.String `tfsdk:"datacenter"`
	Version   types.String `tfsdk:"version"`
	Admin     types.String `tfsdk:"admin_user"`
	Status    types.String `tfsdk:"status"`
	URL       types.String `tfsdk:"url"`
}

func (r *managedAppResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_managed_app"
}
func (r *managedAppResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		var ok bool
		r.client, ok = req.ProviderData.(*client.Client)
		if !ok {
			resp.Diagnostics.AddError("Unexpected app client", fmt.Sprintf("Got %T", req.ProviderData))
		}
	}
}
func (r *managedAppResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	fixed := schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}}
	opt := schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplaceIfConfigured()}}
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{"id": schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}, "name": schema.StringAttribute{Required: true, PlanModifiers: fixed.PlanModifiers, Validators: []validator.String{stringvalidator.LengthBetween(2, 42)}}, "app_type": fixed, "subdomain": fixed, "resource_profile": schema.StringAttribute{Required: true}, "datacenter": fixed, "version": opt, "admin_user": opt, "status": schema.StringAttribute{Computed: true}, "url": schema.StringAttribute{Computed: true}}}
}
func (m *appModel) refresh(q *client.ManagedApp) {
	m.ID = types.StringValue(q.ID)
	m.Name = types.StringValue(q.Name)
	m.Kind = types.StringValue(q.Kind)
	m.Subdomain = types.StringValue(q.Subdomain)
	m.Profile = types.StringValue(q.Profile)
	m.DC = types.StringValue(q.DC)
	m.Version = types.StringValue(q.Version)
	m.Admin = types.StringValue(q.Admin)
	m.Status = types.StringValue(q.Status)
	m.URL = types.StringValue(q.URL)
}
func (r *managedAppResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m appModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	q, e := r.client.CreateManagedApp(ctx, client.ManagedAppCreate{Name: m.Name.ValueString(), Kind: m.Kind.ValueString(), Subdomain: m.Subdomain.ValueString(), Profile: m.Profile.ValueString(), DC: m.DC.ValueString(), Version: m.Version.ValueString(), Admin: m.Admin.ValueString()})
	if e != nil {
		resp.Diagnostics.AddError("Create managed app", e.Error())
		return
	}
	m.refresh(q)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
	q, e = r.client.WaitManagedApp(ctx, q.ID, false)
	if e != nil {
		resp.Diagnostics.AddError("Provision managed app", e.Error())
		return
	}
	m.refresh(q)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *managedAppResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m appModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	q, e := r.client.GetManagedApp(ctx, m.ID.ValueString())
	if client.IsNotFound(e) {
		resp.State.RemoveResource(ctx)
		return
	}
	if e != nil {
		resp.Diagnostics.AddError("Read managed app", e.Error())
		return
	}
	m.refresh(q)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *managedAppResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m appModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	q, e := r.client.UpdateManagedApp(ctx, m.ID.ValueString(), m.Profile.ValueString())
	if e != nil {
		resp.Diagnostics.AddError("Resize managed app", e.Error())
		return
	}
	m.refresh(q)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *managedAppResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m appModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if e := r.client.DeleteManagedApp(ctx, m.ID.ValueString()); e != nil {
		resp.Diagnostics.AddError("Delete managed app", e.Error())
	}
}
func (r *managedAppResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
