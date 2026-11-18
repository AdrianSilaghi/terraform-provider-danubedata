package resources

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type serverlessVolumeResource struct{ serverlessChild }
type serverlessVolumeModel struct {
	ID          types.String `tfsdk:"id"`
	ContainerID types.String `tfsdk:"container_id"`
	SizeGB      types.Int64  `tfsdk:"size_gb"`
	MountPath   types.String `tfsdk:"mount_path"`
	Status      types.String `tfsdk:"status"`
}

func NewServerlessVolumeResource() resource.Resource { return &serverlessVolumeResource{} }

func (r *serverlessVolumeResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_serverless_volume"
}

func (r *serverlessVolumeResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Description: "A billable persistent volume attached to one serverless container.", Attributes: map[string]schema.Attribute{
		"id": schema.StringAttribute{Computed: true}, "container_id": serverlessParentAttribute(), "status": schema.StringAttribute{Computed: true},
		"size_gb":    schema.Int64Attribute{Required: true, Validators: []validator.Int64{int64validator.AtLeast(1)}},
		"mount_path": schema.StringAttribute{Required: true, Validators: []validator.String{stringvalidator.RegexMatches(regexp.MustCompile(`^(/[a-zA-Z0-9_.-]+)+$`), "an absolute directory path")}},
	}}
}

func (m *serverlessVolumeModel) observe(v *client.ServerlessVolume) {
	m.ID = types.StringValue(v.ID)
	m.SizeGB = types.Int64Value(v.SizeGB)
	m.MountPath = types.StringValue(v.MountPath)
	m.Status = types.StringValue(v.Status)
}

func waitServerlessStorage[T any](ctx context.Context, first *T, read func(context.Context) (*T, error), status func(*T) string, target string) (*T, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	current := first
	for {
		if current != nil {
			switch s := status(current); {
			case target != "" && s == target:
				return current, nil
			case s == "failed":
				return current, fmt.Errorf("serverless storage operation failed")
			case s == "deleting" && target != "":
				return current, fmt.Errorf("serverless storage was deleted during the operation")
			}
		}
		var err error
		if current != nil {
			select {
			case <-time.After(3 * time.Second):
			case <-ctx.Done():
				return current, ctx.Err()
			}
		}
		current, err = read(ctx)
		if err != nil {
			if target == "" && client.IsNotFound(err) {
				return nil, nil
			}
			return current, err
		}
	}
}

func (r *serverlessVolumeResource) wait(ctx context.Context, m *serverlessVolumeModel, v *client.ServerlessVolume, target string) (*client.ServerlessVolume, error) {
	return waitServerlessStorage(ctx, v, func(ctx context.Context) (*client.ServerlessVolume, error) {
		return r.client.GetServerlessVolume(ctx, m.ContainerID.ValueString(), m.ID.ValueString())
	}, func(v *client.ServerlessVolume) string { return v.Status }, target)
}

func (r *serverlessVolumeResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m serverlessVolumeModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	v, err := r.client.CreateServerlessVolume(ctx, m.ContainerID.ValueString(), m.SizeGB.ValueInt64(), m.MountPath.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to create volume", err.Error())
		return
	}
	m.observe(v)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
	v, err = r.wait(ctx, &m, v, "active")
	if err != nil {
		resp.Diagnostics.AddError("Volume did not become active", err.Error())
		return
	}
	m.observe(v)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *serverlessVolumeResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m serverlessVolumeModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	v, err := r.client.GetServerlessVolume(ctx, m.ContainerID.ValueString(), m.ID.ValueString())
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Failed to read volume", err.Error())
		return
	}
	m.observe(v)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *serverlessVolumeResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state serverlessVolumeModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if plan.SizeGB.ValueInt64() < state.SizeGB.ValueInt64() {
		resp.Diagnostics.AddError("Volume cannot shrink", "The API only allows increasing size_gb.")
		return
	}
	parent, id := state.ContainerID.ValueString(), state.ID.ValueString()
	// The API accepts one change per request. Persist successful growth before starting a remount.
	finish := func(v *client.ServerlessVolume, err error) bool {
		if err == nil {
			state.observe(v)
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			v, err = r.wait(ctx, &state, v, "active")
		}
		if err != nil {
			resp.Diagnostics.AddError("Failed to update volume", err.Error())
			return false
		}
		state.observe(v)
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
		return true
	}
	if !plan.SizeGB.Equal(state.SizeGB) && !finish(r.client.GrowServerlessVolume(ctx, parent, id, plan.SizeGB.ValueInt64())) {
		return
	}
	if !plan.MountPath.Equal(state.MountPath) && !finish(r.client.MoveServerlessVolume(ctx, parent, id, plan.MountPath.ValueString())) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *serverlessVolumeResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m serverlessVolumeModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.DeleteServerlessVolume(ctx, m.ContainerID.ValueString(), m.ID.ValueString())
	if client.IsNotFound(err) {
		return
	}
	if err == nil {
		_, err = r.wait(ctx, &m, nil, "")
	}
	if err != nil {
		resp.Diagnostics.AddError("Failed to remove volume", err.Error())
	}
}
