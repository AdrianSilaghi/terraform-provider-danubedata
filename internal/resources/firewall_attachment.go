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
	"slices"
	"strings"
)

var attachTypes = []string{"vps", "cache", "database", "queue", "serverless"}

type firewallAttachmentResource struct{ client *client.Client }
type firewallAttachmentModel struct {
	FW   types.String `tfsdk:"firewall_id"`
	Type types.String `tfsdk:"instance_type"`
	ID   types.String `tfsdk:"instance_id"`
}

func NewFirewallAttachmentResource() resource.Resource { return &firewallAttachmentResource{} }
func (r *firewallAttachmentResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_firewall_attachment"
}
func (r *firewallAttachmentResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		var ok bool
		r.client, ok = req.ProviderData.(*client.Client)
		if !ok {
			resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("Got %T", req.ProviderData))
		}
	}
}
func (r *firewallAttachmentResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	attr := schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}}
	typ := attr
	typ.Validators = []validator.String{stringvalidator.OneOf(attachTypes...)}
	resp.Schema = schema.Schema{Description: "Attaches a customer firewall to one project resource. Network policy deployment is asynchronous.", Attributes: map[string]schema.Attribute{"firewall_id": attr, "instance_type": typ, "instance_id": attr}}
}
func (r *firewallAttachmentResource) attached(ctx context.Context, m firewallAttachmentModel) (bool, error) {
	if !client.ValidUUID(m.FW.ValueString()) || !client.ValidUUID(m.ID.ValueString()) || !slices.Contains(attachTypes, m.Type.ValueString()) {
		return false, fmt.Errorf("invalid firewall or target identity")
	}
	f, err := r.client.GetFirewall(ctx, m.FW.ValueString())
	if err != nil {
		return false, err
	}
	if f.ID != m.FW.ValueString() || f.AttachedInstances == nil {
		return false, fmt.Errorf("the API did not return the firewall attachment list; attachment readback is required")
	}
	if f.IsSystem {
		return false, fmt.Errorf("system firewall attachments are managed by DanubeData")
	}
	for _, a := range *f.AttachedInstances {
		if a.ID == m.ID.ValueString() && a.Type != nil && *a.Type == m.Type.ValueString() {
			return true, nil
		}
	}
	return false, nil
}
func (m firewallAttachmentModel) payload() client.AttachFirewallRequest {
	return client.AttachFirewallRequest{InstanceID: m.ID.ValueString(), InstanceType: m.Type.ValueString()}
}
func (r *firewallAttachmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m firewallAttachmentModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	present, err := r.attached(ctx, m)
	if err == nil && present {
		resp.Diagnostics.AddError("Firewall already attached", "Import the existing attachment before managing it.")
		return
	}
	if err == nil {
		err = r.client.AttachFirewall(ctx, m.FW.ValueString(), m.payload())
	}
	if err == nil {
		resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
		present, err = r.attached(ctx, m)
		if err == nil && !present {
			err = fmt.Errorf("attachment missing after successful request")
		}
	}
	if err != nil {
		resp.Diagnostics.AddError("Attach firewall", err.Error())
	}
}
func (r *firewallAttachmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m firewallAttachmentModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	present, err := r.attached(ctx, m)
	if client.IsNotFound(err) || err == nil && !present {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Read firewall attachment", err.Error())
	}
}
func (r *firewallAttachmentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("Unexpected firewall attachment update", "Changes to attachment identity require replacement.")
}
func (r *firewallAttachmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m firewallAttachmentModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	present, err := r.attached(ctx, m)
	if client.IsNotFound(err) {
		return
	}
	if err == nil && present {
		err = r.client.DetachFirewall(ctx, m.FW.ValueString(), m.payload())
		if err == nil || client.IsNotFound(err) {
			present, err = r.attached(ctx, m)
			if err == nil && present {
				err = fmt.Errorf("attachment still exists after detach")
			}
		}
	}
	if err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Detach firewall", err.Error())
	}
}
func (r *firewallAttachmentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 3 || !client.ValidUUID(parts[0]) || !slices.Contains(attachTypes, parts[1]) || !client.ValidUUID(parts[2]) {
		resp.Diagnostics.AddError("Invalid attachment ID", "Use FIREWALL_UUID/INSTANCE_TYPE/INSTANCE_UUID.")
		return
	}
	for i, attr := range []string{"firewall_id", "instance_type", "instance_id"} {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(attr), parts[i])...)
	}
}
