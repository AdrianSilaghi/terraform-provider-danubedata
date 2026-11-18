package resources

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type serverlessChild struct{ client *client.Client }

func (r *serverlessChild) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Invalid provider client", fmt.Sprintf("Expected an API client, got %T", req.ProviderData))
		return
	}
	r.client = c
}

var serverlessChildUUID = regexp.MustCompile(`^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}$`)

func serverlessParentAttribute() schema.StringAttribute {
	return schema.StringAttribute{Required: true, Description: "Parent serverless container UUID.", Validators: []validator.String{stringvalidator.RegexMatches(serverlessChildUUID, "must be a container UUID")}, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}}
}

func (r *serverlessChild) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parent, id, ok := strings.Cut(req.ID, "/")
	if !ok || !serverlessChildUUID.MatchString(parent) || !serverlessChildUUID.MatchString(id) {
		resp.Diagnostics.AddError("Invalid import identifier", "Use container_uuid/resource_uuid.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("container_id"), parent)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}

type serverlessScheduleResource struct{ serverlessChild }
type serverlessScheduleModel struct {
	ID             types.String `tfsdk:"id"`
	ContainerID    types.String `tfsdk:"container_id"`
	Name           types.String `tfsdk:"name"`
	CronExpression types.String `tfsdk:"cron_expression"`
	Timezone       types.String `tfsdk:"timezone"`
	Command        types.List   `tfsdk:"command"`
	ImageTag       types.String `tfsdk:"image_tag"`
	TimeoutSeconds types.Int64  `tfsdk:"timeout_seconds"`
	Enabled        types.Bool   `tfsdk:"enabled"`
}

func NewServerlessScheduleResource() resource.Resource { return &serverlessScheduleResource{} }

func (r *serverlessScheduleResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_serverless_schedule"
}

func (r *serverlessScheduleResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Description: "A recurring serverless job schedule.", Attributes: map[string]schema.Attribute{
		"id": schema.StringAttribute{Computed: true}, "container_id": serverlessParentAttribute(),
		"name":            schema.StringAttribute{Required: true, Validators: []validator.String{stringvalidator.LengthBetween(2, 64), stringvalidator.RegexMatches(regexp.MustCompile(`^[a-z0-9][a-z0-9-]*[a-z0-9]$`), "use lowercase letters, digits and internal hyphens")}},
		"cron_expression": schema.StringAttribute{Required: true, Validators: []validator.String{stringvalidator.LengthBetween(1, 255)}},
		"timezone":        schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("UTC")},
		"command":         schema.ListAttribute{Optional: true, ElementType: types.StringType, Validators: []validator.List{listvalidator.SizeBetween(1, 32), listvalidator.ValueStringsAre(stringvalidator.LengthBetween(1, 4096))}},
		"image_tag":       schema.StringAttribute{Optional: true, Validators: []validator.String{stringvalidator.LengthBetween(1, 255)}},
		"timeout_seconds": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(900), Validators: []validator.Int64{int64validator.Between(60, 3600)}},
		"enabled":         schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
	}}
}

func (m *serverlessScheduleModel) settings(ctx context.Context, diags *diag.Diagnostics) client.ServerlessScheduleSettings {
	var command []string
	if !m.Command.IsNull() {
		diags.Append(m.Command.ElementsAs(ctx, &command, false)...)
	}
	return client.ServerlessScheduleSettings{Name: m.Name.ValueString(), CronExpression: m.CronExpression.ValueString(), Timezone: m.Timezone.ValueString(), ImageTag: m.ImageTag.ValueStringPointer(), Command: command, Enabled: m.Enabled.ValueBool(), TimeoutSeconds: m.TimeoutSeconds.ValueInt64()}
}

func (m *serverlessScheduleModel) observe(ctx context.Context, s *client.ServerlessSchedule, d *diag.Diagnostics) {
	m.ID = types.StringValue(s.ID)
	m.Name = types.StringValue(s.Name)
	m.CronExpression = types.StringValue(s.CronExpression)
	m.Timezone = types.StringValue(s.Timezone)
	m.ImageTag = types.StringPointerValue(s.ImageTag)
	m.TimeoutSeconds = types.Int64Value(s.TimeoutSeconds)
	m.Enabled = types.BoolValue(s.Enabled)
	v, diags := types.ListValueFrom(ctx, types.StringType, s.Command)
	d.Append(diags...)
	m.Command = v
}

func (r *serverlessScheduleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m serverlessScheduleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	settings := m.settings(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	s, err := r.client.CreateServerlessSchedule(ctx, m.ContainerID.ValueString(), settings)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create schedule", err.Error())
		return
	}
	m.observe(ctx, s, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *serverlessScheduleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m serverlessScheduleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	s, err := r.client.GetServerlessSchedule(ctx, m.ContainerID.ValueString(), m.ID.ValueString())
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Failed to read schedule", err.Error())
		return
	}
	m.observe(ctx, s, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *serverlessScheduleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m, old serverlessScheduleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &old)...)
	if resp.Diagnostics.HasError() {
		return
	}
	settings := m.settings(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	s, err := r.client.UpdateServerlessSchedule(ctx, m.ContainerID.ValueString(), old.ID.ValueString(), settings)
	if err != nil {
		resp.Diagnostics.AddError("Failed to update schedule", err.Error())
		return
	}
	m.observe(ctx, s, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *serverlessScheduleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m serverlessScheduleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteServerlessSchedule(ctx, m.ContainerID.ValueString(), m.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Failed to delete schedule", err.Error())
	}
}
