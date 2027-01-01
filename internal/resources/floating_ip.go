package resources

import (
	"context"
	"fmt"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"strings"
	"time"
)

type floatingIPResource struct{ client *client.Client }
type floatingIPModel struct {
	ID       types.String   `tfsdk:"id"`
	Name     types.String   `tfsdk:"name"`
	DC       types.String   `tfsdk:"datacenter"`
	Version  types.Int64    `tfsdk:"ip_version"`
	Labels   types.Map      `tfsdk:"labels"`
	Address  types.String   `tfsdk:"ip_address"`
	Timeouts timeouts.Value `tfsdk:"timeouts"`
}

func NewFloatingIPResource() resource.Resource { return &floatingIPResource{} }
func (r *floatingIPResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_floating_ip"
}
func (r *floatingIPResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		var ok bool
		r.client, ok = req.ProviderData.(*client.Client)
		if !ok {
			resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("Got %T", req.ProviderData))
		}
	}
}
func (r *floatingIPResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Description: "Reserves a billable public floating IP address.", Attributes: map[string]schema.Attribute{
		"id":   schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"name": schema.StringAttribute{Required: true}, "datacenter": schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		"ip_version": schema.Int64Attribute{Required: true, Validators: []validator.Int64{int64validator.OneOf(4, 6)}, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}},
		"labels":     schema.MapAttribute{ElementType: types.StringType, Optional: true},
		"ip_address": schema.StringAttribute{Computed: true},
	}, Blocks: timeoutBlocks(ctx, timeouts.Opts{Delete: true})}
}
func (m *floatingIPModel) read(ctx context.Context, f *client.FloatingIP) {
	m.ID = types.StringValue(f.ID)
	m.Name = types.StringValue(f.Name)
	m.DC = types.StringValue(f.Datacenter)
	m.Address = types.StringValue(f.Address)
	m.Version = types.Int64Value(f.Version)
	if len(f.Labels) == 0 && m.Labels.IsNull() {
		m.Labels = types.MapNull(types.StringType)
	} else {
		m.Labels, _ = types.MapValueFrom(ctx, types.StringType, f.Labels)
	}
}
func (r *floatingIPResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m floatingIPModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	labels := map[string]string{}
	if !m.Labels.IsNull() {
		resp.Diagnostics.Append(m.Labels.ElementsAs(ctx, &labels, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	f, err := r.client.ReserveFloatingIP(ctx, m.Name.ValueString(), m.DC.ValueString(), m.Version.ValueInt64(), labels)
	if err != nil {
		resp.Diagnostics.AddError("Reserve floating IP", err.Error())
		return
	}
	m.read(ctx, f)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *floatingIPResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m floatingIPModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	labels := map[string]string{}
	if !m.Labels.IsNull() {
		resp.Diagnostics.Append(m.Labels.ElementsAs(ctx, &labels, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	f, err := r.client.UpdateFloatingIP(ctx, m.ID.ValueString(), m.Name.ValueString(), labels)
	if err != nil {
		resp.Diagnostics.AddError("Update floating IP", err.Error())
		return
	}
	m.read(ctx, f)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *floatingIPResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m floatingIPModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	f, err := r.client.GetFloatingIP(ctx, m.ID.ValueString())
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Read floating IP", err.Error())
		return
	}
	m.read(ctx, f)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *floatingIPResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m floatingIPModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := withTimeout(ctx, m.Timeouts.Delete, 15*time.Minute, &resp.Diagnostics)
	defer cancel()
	f, err := r.client.GetFloatingIP(ctx, m.ID.ValueString())
	if client.IsNotFound(err) {
		return
	}
	if err == nil && (f.Status != "releasing" || f.CanRelease) {
		if !f.CanRelease || f.Primary {
			resp.Diagnostics.AddError("Cannot release floating IP", "Detach this address and wait for routing cleanup before releasing it.")
			return
		}
		err = r.client.ReleaseFloatingIP(ctx, f)
	}
	if err == nil {
		err = r.client.WaitFloatingIP(ctx, f, "", true)
	}
	if err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Release floating IP", err.Error())
	}
}
func (r *floatingIPResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

type floatingIPAssignment struct{ floatingIPResource }
type assignmentModel struct {
	IP       types.String   `tfsdk:"floating_ip_id"`
	VPS      types.String   `tfsdk:"vps_id"`
	Timeouts timeouts.Value `tfsdk:"timeouts"`
}

func NewFloatingIPAssignmentResource() resource.Resource { return &floatingIPAssignment{} }
func (r *floatingIPAssignment) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_floating_ip_assignment"
}
func (r *floatingIPAssignment) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	attr := schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}}
	resp.Schema = schema.Schema{Description: "Routes one secondary floating IP to a VPS. Guest network configuration is managed separately.", Attributes: map[string]schema.Attribute{"floating_ip_id": attr, "vps_id": attr}, Blocks: timeoutBlocks(ctx, timeouts.Opts{Create: true, Delete: true})}
}
func (r *floatingIPAssignment) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m assignmentModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := withTimeout(ctx, m.Timeouts.Create, 15*time.Minute, &resp.Diagnostics)
	defer cancel()
	target := m.VPS.ValueString()
	f, err := r.client.GetFloatingIP(ctx, m.IP.ValueString())
	if err == nil {
		if f.Primary || f.Desired != nil || f.Applied != nil || f.Status != "reserved" {
			resp.Diagnostics.AddError("Address already assigned or busy", "Import an existing secondary assignment, or use a reserved address.")
			return
		}
		f, err = r.client.AssignFloatingIP(ctx, f, target)
	}
	if err == nil {
		resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
		err = r.client.WaitFloatingIP(ctx, f, target, false)
	}
	if err != nil {
		resp.Diagnostics.AddError("Assign floating IP", err.Error())
		return
	}
}
func (r *floatingIPAssignment) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m assignmentModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	f, err := r.client.GetFloatingIP(ctx, m.IP.ValueString())
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Read floating IP assignment", err.Error())
		return
	}
	if f.Primary || !f.AssignedTo(m.VPS.ValueString()) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err = r.client.WaitFloatingIP(ctx, f, m.VPS.ValueString(), false); err != nil {
		resp.Diagnostics.AddError("Verify floating IP assignment", err.Error())
		return
	}
}
func (r *floatingIPAssignment) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Either endpoint replaces the assignment, so only the timeouts block gets here.
	resp.State.Raw = req.Plan.Raw
}
func (r *floatingIPAssignment) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m assignmentModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := withTimeout(ctx, m.Timeouts.Delete, 15*time.Minute, &resp.Diagnostics)
	defer cancel()
	f, err := r.client.GetFloatingIP(ctx, m.IP.ValueString())
	if client.IsNotFound(err) {
		return
	}
	target := m.VPS.ValueString()
	if err == nil {
		if f.Primary {
			return
		}
		if f.AssignedTo(target) {
			f, err = r.client.AssignFloatingIP(ctx, f, "")
		} else if f.Desired != nil || !f.AppliedTo(target) {
			return
		}
	}
	if err == nil {
		err = r.client.WaitFloatingIP(ctx, f, "", false)
	}
	if err != nil {
		resp.Diagnostics.AddError("Unassign floating IP", err.Error())
	}
}
func (r *floatingIPAssignment) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	ip, vps, ok := strings.Cut(req.ID, "/")
	if !ok || !client.ValidUUID(ip) || !client.ValidUUID(vps) {
		resp.Diagnostics.AddError("Invalid assignment import ID", "Use FLOATING_IP_UUID/VPS_UUID.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("floating_ip_id"), ip)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("vps_id"), vps)...)
}
