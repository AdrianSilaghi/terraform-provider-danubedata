package resources

import (
	"context"

	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type serverlessVolumeBackupResource struct{ serverlessChild }
type serverlessVolumeBackupModel struct {
	ID          types.String `tfsdk:"id"`
	ContainerID types.String `tfsdk:"container_id"`
	Name        types.String `tfsdk:"name"`
	VolumeID    types.String `tfsdk:"volume_id"`
	Status      types.String `tfsdk:"status"`
}

func NewServerlessVolumeBackupResource() resource.Resource { return &serverlessVolumeBackupResource{} }

func (r *serverlessVolumeBackupResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_serverless_volume_backup"
}

func (r *serverlessVolumeBackupResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Description: "A durable backup of the container's current persistent volume.", Attributes: map[string]schema.Attribute{
		"id": schema.StringAttribute{Computed: true}, "container_id": serverlessParentAttribute(), "volume_id": schema.StringAttribute{Computed: true}, "status": schema.StringAttribute{Computed: true},
		"name": schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplaceIfConfigured()}},
	}}
}

func (m *serverlessVolumeBackupModel) observe(b *client.ServerlessVolumeBackup) {
	m.ID = types.StringValue(b.ID)
	m.Name = types.StringValue(b.Name)
	m.VolumeID = types.StringPointerValue(b.VolumeID)
	m.Status = types.StringValue(b.Status)
}

func (r *serverlessVolumeBackupResource) wait(ctx context.Context, m *serverlessVolumeBackupModel, b *client.ServerlessVolumeBackup, target string) (*client.ServerlessVolumeBackup, error) {
	return waitServerlessStorage(ctx, b, func(ctx context.Context) (*client.ServerlessVolumeBackup, error) {
		return r.client.GetServerlessVolumeBackup(ctx, m.ContainerID.ValueString(), m.ID.ValueString())
	}, func(v *client.ServerlessVolumeBackup) string { return v.Status }, target)
}

func (r *serverlessVolumeBackupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m serverlessVolumeBackupModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var name *string
	if !m.Name.IsUnknown() {
		name = m.Name.ValueStringPointer()
	}
	b, err := r.client.CreateServerlessVolumeBackup(ctx, m.ContainerID.ValueString(), name)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create backup", err.Error())
		return
	}
	m.observe(b)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
	b, err = r.wait(ctx, &m, b, "ready")
	if err != nil {
		resp.Diagnostics.AddError("Backup did not become ready", err.Error())
		return
	}
	m.observe(b)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *serverlessVolumeBackupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m serverlessVolumeBackupModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	b, err := r.client.GetServerlessVolumeBackup(ctx, m.ContainerID.ValueString(), m.ID.ValueString())
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Failed to read backup", err.Error())
		return
	}
	m.observe(b)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *serverlessVolumeBackupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("Unexpected backup update", "Changing backup configuration requires replacement.")
}

func (r *serverlessVolumeBackupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m serverlessVolumeBackupModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.DeleteServerlessVolumeBackup(ctx, m.ContainerID.ValueString(), m.ID.ValueString())
	if client.IsNotFound(err) {
		return
	}
	if err == nil {
		_, err = r.wait(ctx, &m, nil, "")
	}
	if err != nil {
		resp.Diagnostics.AddError("Failed to delete backup", err.Error())
	}
}
