package resources

import (
	"context"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"strconv"
	"strings"
	"time"
)

type registryKeyResource struct{ c *client.Client }
type registryKeyModel struct {
	ID       types.String `tfsdk:"id"`
	Project  types.Int64  `tfsdk:"project_id"`
	Name     types.String `tfsdk:"name"`
	Scope    types.String `tfsdk:"scope"`
	Token    types.String `tfsdk:"token"`
	Username types.String `tfsdk:"username"`
	Expiry   types.String `tfsdk:"expires_at"`
	Revoked  types.Bool   `tfsdk:"revoked"`
}

func NewRegistryAccessKeyResource() resource.Resource { return &registryKeyResource{} }
func (r *registryKeyResource) Metadata(_ context.Context, q resource.MetadataRequest, s *resource.MetadataResponse) {
	s.TypeName = q.ProviderTypeName + "_registry_access_key"
}
func (r *registryKeyResource) Schema(_ context.Context, _ resource.SchemaRequest, s *resource.SchemaResponse) {
	s.Schema = schema.Schema{Description: "Manages a private container registry credential. Deletion revokes the key, and its name remains reserved.", Attributes: map[string]schema.Attribute{
		"id": schema.StringAttribute{Computed: true}, "project_id": schema.Int64Attribute{Required: true, Validators: []validator.Int64{int64validator.AtLeast(1)}},
		"name":       schema.StringAttribute{Required: true, Validators: []validator.String{stringvalidator.LengthBetween(1, 120)}, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		"scope":      schema.StringAttribute{Required: true, Validators: []validator.String{stringvalidator.OneOf("pull", "push_pull")}},
		"expires_at": schema.StringAttribute{Optional: true, Description: "Optional RFC3339 expiration. Set at creation."},
		"username":   schema.StringAttribute{Computed: true}, "token": schema.StringAttribute{Computed: true, Sensitive: true, Description: "Returned once at creation and saved in state. Unavailable after import."},
		"revoked": schema.BoolAttribute{Computed: true, Description: "True when the key has been revoked."},
	}}
}
func (r *registryKeyResource) Configure(_ context.Context, q resource.ConfigureRequest, s *resource.ConfigureResponse) {
	if q.ProviderData != nil {
		var ok bool
		r.c, ok = q.ProviderData.(*client.Client)
		if !ok {
			s.Diagnostics.AddError("Unexpected registry client", "Expected a DanubeData API client.")
		}
	}
}
func (r *registryKeyResource) ValidateConfig(ctx context.Context, q resource.ValidateConfigRequest, s *resource.ValidateConfigResponse) {
	var m registryKeyModel
	s.Diagnostics.Append(q.Config.Get(ctx, &m)...)
	if !m.Expiry.IsNull() && !m.Expiry.IsUnknown() {
		if _, e := time.Parse(time.RFC3339, m.Expiry.ValueString()); e != nil {
			s.Diagnostics.AddAttributeError(path.Root("expires_at"), "Invalid expiration", "Supply an RFC3339 timestamp.")
		}
	}
}
func (r *registryKeyResource) ModifyPlan(ctx context.Context, q resource.ModifyPlanRequest, s *resource.ModifyPlanResponse) {
	if q.State.Raw.IsNull() || q.Plan.Raw.IsNull() {
		return
	}
	var m, old registryKeyModel
	s.Diagnostics.Append(q.Plan.Get(ctx, &m)...)
	s.Diagnostics.Append(q.State.Get(ctx, &old)...)
	if s.Diagnostics.HasError() {
		return
	}
	if !m.Project.IsUnknown() && !m.Project.Equal(old.Project) {
		s.Diagnostics.AddAttributeError(path.Root("project_id"), "Project cannot change", "Declare a new key in the destination project.")
	}
	if !m.Name.IsUnknown() && m.Name.Equal(old.Name) && (!m.Scope.IsUnknown() && !m.Scope.Equal(old.Scope) || !m.Expiry.IsUnknown() && !m.Expiry.Equal(old.Expiry)) {
		s.Diagnostics.AddError("Use a new registry key name", "Scope and expiration are fixed at creation. Choose a new name to rotate the key.")
	}
}
func (m *registryKeyModel) from(k *client.RegistryKey) {
	m.ID = types.StringValue(k.ID)
	m.Name = types.StringValue(k.Name)
	m.Scope = types.StringValue(k.Scope)
	m.Username = types.StringValue(k.Username)
	m.Revoked = types.BoolValue(k.RevokedAt != nil)
	if k.ExpiresAt != nil && !m.Expiry.IsNull() && !m.Expiry.IsUnknown() {
		a, e := time.Parse(time.RFC3339, m.Expiry.ValueString())
		b, f := time.Parse(time.RFC3339, *k.ExpiresAt)
		if e == nil && f == nil && a.Equal(b) {
			return
		}
	}
	m.Expiry = types.StringPointerValue(k.ExpiresAt)
}
func (r *registryKeyResource) Create(ctx context.Context, q resource.CreateRequest, s *resource.CreateResponse) {
	var m registryKeyModel
	s.Diagnostics.Append(q.Plan.Get(ctx, &m)...)
	if s.Diagnostics.HasError() {
		return
	}
	k, t, e := r.c.CreateRegistryKey(ctx, m.Project.ValueInt64(), m.Name.ValueString(), m.Scope.ValueString(), m.Expiry.ValueStringPointer())
	if e != nil {
		s.Diagnostics.AddError("Create registry key", e.Error())
		return
	}
	m.from(k)
	m.Token = types.StringValue(t)
	s.Diagnostics.Append(s.State.Set(ctx, &m)...)
}
func (r *registryKeyResource) Read(ctx context.Context, q resource.ReadRequest, s *resource.ReadResponse) {
	var m registryKeyModel
	s.Diagnostics.Append(q.State.Get(ctx, &m)...)
	if s.Diagnostics.HasError() {
		return
	}
	k, e := r.c.FindRegistryKey(ctx, m.Project.ValueInt64(), m.ID.ValueString())
	if client.IsNotFound(e) {
		s.State.RemoveResource(ctx)
		return
	}
	if e != nil {
		s.Diagnostics.AddError("Read registry key", e.Error())
		return
	}
	m.from(k)
	s.Diagnostics.Append(s.State.Set(ctx, &m)...)
}
func (r *registryKeyResource) Update(_ context.Context, _ resource.UpdateRequest, s *resource.UpdateResponse) {
	s.Diagnostics.AddError("Registry keys are immutable", "Choose a new key name to rotate credentials.")
}
func (r *registryKeyResource) Delete(ctx context.Context, q resource.DeleteRequest, s *resource.DeleteResponse) {
	var m registryKeyModel
	s.Diagnostics.Append(q.State.Get(ctx, &m)...)
	if s.Diagnostics.HasError() {
		return
	}
	if e := r.c.RevokeRegistryKey(ctx, m.Project.ValueInt64(), m.ID.ValueString()); e != nil {
		s.Diagnostics.AddError("Revoke registry key", e.Error())
	}
}
func (r *registryKeyResource) ImportState(ctx context.Context, q resource.ImportStateRequest, s *resource.ImportStateResponse) {
	team, id, found := strings.Cut(q.ID, "/")
	n, e := strconv.ParseInt(team, 10, 64)
	if !found || e != nil || n <= 0 || id == "" {
		s.Diagnostics.AddError("Invalid registry credential ID", "Use project_id/key_uuid.")
		return
	}
	s.Diagnostics.Append(s.State.SetAttribute(ctx, path.Root("id"), id)...)
	s.Diagnostics.Append(s.State.SetAttribute(ctx, path.Root("project_id"), n)...)
}
