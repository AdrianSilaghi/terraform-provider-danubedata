package resources

import (
	"context"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"strconv"
)

type webhookConfig struct{ c *client.Client }
type webhookModel struct {
	Project types.Int64  `tfsdk:"project_id"`
	URL     types.String `tfsdk:"url"`
	Enabled types.Bool   `tfsdk:"enabled"`
	Secret  types.String `tfsdk:"signing_secret"`
}

func NewWebhookConfigResource() resource.Resource { return &webhookConfig{} }
func (r *webhookConfig) Metadata(_ context.Context, q resource.MetadataRequest, s *resource.MetadataResponse) {
	s.TypeName = q.ProviderTypeName + "_webhook_config"
}
func (r *webhookConfig) Schema(_ context.Context, _ resource.SchemaRequest, s *resource.SchemaResponse) {
	s.Schema = schema.Schema{Description: "Manages the project webhook. Removing the resource relinquishes management and preserves delivery settings.", Attributes: map[string]schema.Attribute{
		"project_id":     schema.Int64Attribute{Required: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}},
		"url":            schema.StringAttribute{Required: true, Sensitive: true},
		"enabled":        schema.BoolAttribute{Required: true},
		"signing_secret": schema.StringAttribute{Computed: true, Sensitive: true, Description: "Signing secret generated on initial configuration. Unavailable on import; external rotation cannot be detected."},
	}}
}
func (r *webhookConfig) Configure(_ context.Context, q resource.ConfigureRequest, s *resource.ConfigureResponse) {
	if q.ProviderData != nil {
		var ok bool
		r.c, ok = q.ProviderData.(*client.Client)
		if !ok {
			s.Diagnostics.AddError("Invalid provider client", "Expected a DanubeData API client.")
		}
	}
}
func (r *webhookConfig) write(ctx context.Context, m *webhookModel, d *diag.Diagnostics) {
	v, err := r.c.SetWebhook(ctx, m.Project.ValueInt64(), m.URL.ValueString(), m.Enabled.ValueBool())
	if err != nil {
		d.AddError("Update project webhook", err.Error())
		return
	}
	if v.Secret != nil {
		m.Secret = types.StringValue(*v.Secret)
	}
}
func (r *webhookConfig) Create(ctx context.Context, q resource.CreateRequest, s *resource.CreateResponse) {
	var m webhookModel
	s.Diagnostics.Append(q.Plan.Get(ctx, &m)...)
	if s.Diagnostics.HasError() {
		return
	}
	v, err := r.c.GetWebhook(ctx, m.Project.ValueInt64())
	if err != nil {
		s.Diagnostics.AddError("Read project webhook", err.Error())
		return
	}
	if v.URL != nil && *v.URL != "" {
		s.Diagnostics.AddError("Project webhook already exists", "Import the project ID to manage the existing configuration.")
		return
	}
	m.Secret = types.StringNull()
	r.write(ctx, &m, &s.Diagnostics)
	if !s.Diagnostics.HasError() {
		s.Diagnostics.Append(s.State.Set(ctx, &m)...)
	}
}
func (r *webhookConfig) Update(ctx context.Context, q resource.UpdateRequest, s *resource.UpdateResponse) {
	var m, old webhookModel
	s.Diagnostics.Append(q.Plan.Get(ctx, &m)...)
	s.Diagnostics.Append(q.State.Get(ctx, &old)...)
	if s.Diagnostics.HasError() {
		return
	}
	m.Secret = old.Secret
	r.write(ctx, &m, &s.Diagnostics)
	if !s.Diagnostics.HasError() {
		s.Diagnostics.Append(s.State.Set(ctx, &m)...)
	}
}
func (r *webhookConfig) Read(ctx context.Context, q resource.ReadRequest, s *resource.ReadResponse) {
	var m webhookModel
	s.Diagnostics.Append(q.State.Get(ctx, &m)...)
	if s.Diagnostics.HasError() {
		return
	}
	v, e := r.c.GetWebhook(ctx, m.Project.ValueInt64())
	if e != nil {
		s.Diagnostics.AddError("Read project webhook", e.Error())
		return
	}
	if v.URL == nil || *v.URL == "" {
		s.State.RemoveResource(ctx)
		return
	}
	m.URL = types.StringValue(*v.URL)
	m.Enabled = types.BoolValue(*v.Enabled)
	s.Diagnostics.Append(s.State.Set(ctx, &m)...)
}
func (r *webhookConfig) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {} // Project settings persist after management ends.
func (r *webhookConfig) ImportState(ctx context.Context, q resource.ImportStateRequest, s *resource.ImportStateResponse) {
	n, e := strconv.ParseInt(q.ID, 10, 64)
	if e != nil || n <= 0 {
		s.Diagnostics.AddError("Invalid project ID", "Expected a positive numeric project ID.")
		return
	}
	s.Diagnostics.Append(s.State.SetAttribute(ctx, path.Root("project_id"), n)...)
}
