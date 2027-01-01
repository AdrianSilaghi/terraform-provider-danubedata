package resources

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ resource.Resource                = &VpsSnapshotResource{}
	_ resource.ResourceWithConfigure   = &VpsSnapshotResource{}
	_ resource.ResourceWithImportState = &VpsSnapshotResource{}
)

type VpsSnapshotResource struct {
	client *client.Client
}

type VpsSnapshotResourceModel struct {
	ID            types.String   `tfsdk:"id"`
	Name          types.String   `tfsdk:"name"`
	Description   types.String   `tfsdk:"description"`
	VpsInstanceID types.String   `tfsdk:"vps_instance_id"`
	Status        types.String   `tfsdk:"status"`
	SizeGB        types.Float64  `tfsdk:"size_gb"`
	SizeBytes     types.Int64    `tfsdk:"size_bytes"`
	SizeBasis     types.String   `tfsdk:"size_basis"`
	ExpiresAt     types.String   `tfsdk:"expires_at"`
	CreatedAt     types.String   `tfsdk:"created_at"`
	UpdatedAt     types.String   `tfsdk:"updated_at"`
	Timeouts      timeouts.Value `tfsdk:"timeouts"`
}

func NewVpsSnapshotResource() resource.Resource {
	return &VpsSnapshotResource{}
}

func (r *VpsSnapshotResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vps_snapshot"
}

func (r *VpsSnapshotResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a DanubeData VPS snapshot for backup and recovery.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Unique identifier for the snapshot.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Name of the snapshot.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{stringvalidator.LengthBetween(1, 255)},
			},
			"description": schema.StringAttribute{
				Description: "Description of the snapshot.",
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{stringvalidator.LengthAtMost(500)},
			},
			"vps_instance_id": schema.StringAttribute{
				Description: "ID of the VPS instance to snapshot.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"status": schema.StringAttribute{
				Description: "Status of the snapshot (creating, ready, failed).",
				Computed:    true,
			},
			"size_gb": schema.Float64Attribute{
				Description: "Size of the snapshot in GB.",
				Computed:    true,
			},
			"size_bytes": schema.Int64Attribute{Description: "Snapshot size in bytes when measured.", Computed: true},
			"size_basis": schema.StringAttribute{Description: "How the snapshot size was measured (stored, uploaded, or captured).", Computed: true},
			"expires_at": schema.StringAttribute{Description: "Automatic deletion time, when applicable.", Computed: true},
			"created_at": schema.StringAttribute{
				Description: "Timestamp when the snapshot was created.",
				Computed:    true,
			},
			"updated_at": schema.StringAttribute{
				Description: "Timestamp when the snapshot was last updated.",
				Computed:    true,
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Delete: true,
			}),
		},
	}
}

func (r *VpsSnapshotResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T", req.ProviderData),
		)
		return
	}

	r.client = c
}

func (r *VpsSnapshotResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data VpsSnapshotResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createTimeout, diags := data.Timeouts.Create(ctx, 30*time.Minute)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, createTimeout)
	defer cancel()

	tflog.Debug(ctx, "Creating VPS snapshot", map[string]interface{}{
		"name":            data.Name.ValueString(),
		"vps_instance_id": data.VpsInstanceID.ValueString(),
	})

	createReq := client.CreateVpsSnapshotRequest{
		VpsInstanceID: data.VpsInstanceID.ValueString(),
		Name:          data.Name.ValueString(),
		Description:   data.Description.ValueString(),
	}

	snapshot, err := r.client.CreateVpsSnapshot(ctx, createReq)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create VPS snapshot", err.Error())
		return
	}

	data.ID = types.StringValue(strconv.FormatInt(snapshot.ID, 10))
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), data.ID)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "VPS snapshot created, waiting for completion", map[string]interface{}{
		"id":   snapshot.ID,
		"name": snapshot.Name,
	})

	// Wait for snapshot to complete
	err = r.client.WaitForVpsSnapshotStatus(ctx, snapshot.ID, "ready", createTimeout)
	if err != nil {
		resp.Diagnostics.AddError(
			"VPS snapshot failed to complete",
			fmt.Sprintf("Snapshot %d did not complete: %s", snapshot.ID, err),
		)
		return
	}

	// Refresh state
	snapshot, err = r.client.GetVpsSnapshot(ctx, snapshot.ID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read VPS snapshot after creation", err.Error())
		return
	}

	r.mapSnapshotToState(snapshot, &data)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VpsSnapshotResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data VpsSnapshotResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.ParseInt(data.ID.ValueString(), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid VPS snapshot ID", err.Error())
		return
	}

	snapshot, err := r.client.GetVpsSnapshot(ctx, id)
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read VPS snapshot", err.Error())
		return
	}

	r.mapSnapshotToState(snapshot, &data)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VpsSnapshotResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Preserve computed snapshot values while accepting local timeout changes.
	var data VpsSnapshotResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("timeouts"), &data.Timeouts)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VpsSnapshotResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data VpsSnapshotResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	deleteTimeout, diags := data.Timeouts.Delete(ctx, 10*time.Minute)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, deleteTimeout)
	defer cancel()

	tflog.Debug(ctx, "Deleting VPS snapshot", map[string]interface{}{
		"id": data.ID.ValueString(),
	})

	id, err := strconv.ParseInt(data.ID.ValueString(), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid VPS snapshot ID", err.Error())
		return
	}

	err = r.client.DeleteVpsSnapshot(ctx, id)
	if err != nil {
		if client.IsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError("Failed to delete VPS snapshot", err.Error())
		return
	}
}

func (r *VpsSnapshotResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	refuseOrphaningProtected(ctx, req, resp, "vps_instance_id", vpsProtected(r.client))
}

func (r *VpsSnapshotResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *VpsSnapshotResource) mapSnapshotToState(snapshot *client.VpsSnapshot, data *VpsSnapshotResourceModel) {
	data.ID = types.StringValue(strconv.FormatInt(snapshot.ID, 10))
	data.Name = types.StringValue(snapshot.Name)
	if snapshot.Description == "" && data.Description.IsNull() {
		data.Description = types.StringNull()
	} else {
		data.Description = types.StringValue(snapshot.Description)
	}
	data.VpsInstanceID = types.StringValue(snapshot.VpsInstanceID)
	data.Status = types.StringValue(snapshot.Status)
	if snapshot.SizeKnown {
		data.SizeGB = types.Float64Value(snapshot.SizeGB)
	} else {
		data.SizeGB = types.Float64Null()
	}
	if snapshot.SizeBytes != nil {
		data.SizeBytes = types.Int64Value(*snapshot.SizeBytes)
	} else {
		data.SizeBytes = types.Int64Null()
	}
	if snapshot.SizeBasis != nil {
		data.SizeBasis = types.StringValue(*snapshot.SizeBasis)
	} else {
		data.SizeBasis = types.StringNull()
	}
	if snapshot.ExpiresAt != nil {
		data.ExpiresAt = types.StringValue(*snapshot.ExpiresAt)
	} else {
		data.ExpiresAt = types.StringNull()
	}
	data.CreatedAt = types.StringValue(snapshot.CreatedAt)
	data.UpdatedAt = types.StringValue(snapshot.UpdatedAt)
}
