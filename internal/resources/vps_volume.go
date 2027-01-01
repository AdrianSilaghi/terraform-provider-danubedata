package resources

import (
	"context"
	"fmt"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"regexp"
	"strings"
)

type vpsVolumeResource struct{ client *client.Client }
type vpsVolumeModel struct {
	ID       types.String   `tfsdk:"id"`
	Parent   types.String   `tfsdk:"vps_id"`
	Name     types.String   `tfsdk:"name"`
	Size     types.Int64    `tfsdk:"size_gb"`
	Timeouts timeouts.Value `tfsdk:"timeouts"`
}

func NewVpsVolumeResource() resource.Resource { return &vpsVolumeResource{} }
func (r *vpsVolumeResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vps_volume"
}
func (r *vpsVolumeResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		var ok bool
		r.client, ok = req.ProviderData.(*client.Client)
		if !ok {
			resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("Got %T", req.ProviderData))
		}
	}
}
func (r *vpsVolumeResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Description: "Manages an attached VPS block volume. Deleting the volume permanently removes its contents.", Attributes: map[string]schema.Attribute{
		"id":      schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"vps_id":  schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		"name":    schema.StringAttribute{Required: true, Validators: []validator.String{stringvalidator.LengthBetween(2, 30), stringvalidator.RegexMatches(regexp.MustCompile("^[a-z0-9][-a-z0-9]*[a-z0-9]$"), "use lowercase letters, numbers and internal hyphens")}, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		"size_gb": schema.Int64Attribute{Required: true, Description: "Volume size in GB. Existing volumes can only grow.", Validators: []validator.Int64{int64validator.AtLeast(10)}},
	}, Blocks: timeoutBlocks(ctx, timeouts.Opts{Create: true, Update: true, Delete: true})}
}
func (m *vpsVolumeModel) read(v *client.VpsVolume) {
	m.ID = types.StringValue(v.ID)
	m.Parent = types.StringValue(v.VpsID)
	m.Name = types.StringValue(v.Name)
	m.Size = types.Int64Value(v.Size)
}
func (r *vpsVolumeResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m vpsVolumeModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := withTimeout(ctx, m.Timeouts.Create, 30*time.Minute, &resp.Diagnostics)
	defer cancel()
	target := m.Size.ValueInt64()
	v, err := r.client.CreateVpsVolume(ctx, m.Parent.ValueString(), m.Name.ValueString(), target)
	if err != nil {
		resp.Diagnostics.AddError("Create VPS volume", err.Error())
		return
	}
	m.read(v)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
	ready, err := r.client.WaitVpsVolume(ctx, v.VpsID, v.ID, target)
	if err != nil {
		resp.Diagnostics.AddError("Wait for VPS volume", err.Error())
		return
	}
	m.read(ready)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *vpsVolumeResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m vpsVolumeModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	v, err := r.client.ReadVpsVolume(ctx, m.Parent.ValueString(), m.ID.ValueString())
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Read VPS volume", err.Error())
		return
	}
	m.read(v)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *vpsVolumeResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, old vpsVolumeModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &old)...)
	if resp.Diagnostics.HasError() {
		return
	}
	size := plan.Size.ValueInt64()
	if size < old.Size.ValueInt64() {
		resp.Diagnostics.AddAttributeError(path.Root("size_gb"), "Cannot shrink VPS volume", "Choose a size at least as large as the existing volume.")
		return
	}
	ctx, cancel := withTimeout(ctx, plan.Timeouts.Update, 30*time.Minute, &resp.Diagnostics)
	defer cancel()
	v, err := r.client.ReadVpsVolume(ctx, old.Parent.ValueString(), old.ID.ValueString())
	if err == nil && v.Status == "attached" && v.Size < size {
		v, err = r.client.ResizeVpsVolume(ctx, v.VpsID, v.ID, size)
	}
	if err == nil && v.Size > size {
		resp.Diagnostics.AddError("Cannot shrink VPS volume", "Remote size exceeds the requested size.")
		return
	}
	if err == nil {
		v, err = r.client.WaitVpsVolume(ctx, v.VpsID, v.ID, size)
	}
	if err != nil {
		resp.Diagnostics.AddError("Resize VPS volume", err.Error())
		return
	}
	plan.read(v)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *vpsVolumeResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m vpsVolumeModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := withTimeout(ctx, m.Timeouts.Delete, 30*time.Minute, &resp.Diagnostics)
	defer cancel()
	parent, id := m.Parent.ValueString(), m.ID.ValueString()
	v, err := r.client.ReadVpsVolume(ctx, parent, id)
	if err == nil && v.Status != "detaching" {
		err = r.client.DeleteVpsVolume(ctx, parent, id)
	}
	if client.IsNotFound(err) {
		return
	}
	if err == nil {
		_, err = r.client.WaitVpsVolume(ctx, parent, id, 0)
	}
	if err != nil {
		resp.Diagnostics.AddError("Delete VPS volume", err.Error())
	}
}
func (r *vpsVolumeResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	refuseOrphaningProtected(ctx, req, resp, "vps_id", vpsProtected(r.client))
}

func (r *vpsVolumeResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parent, id, ok := strings.Cut(req.ID, "/")
	if !ok || !client.ValidUUID(parent) || !client.ValidUUID(id) {
		resp.Diagnostics.AddError("Invalid volume import ID", "Use VPS_UUID/VOLUME_UUID.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("vps_id"), parent)...)
}
