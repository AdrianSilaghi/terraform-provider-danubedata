package resources

import (
	"context"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"strconv"
	"strings"
)

type notificationPreference struct{ c *client.Client }
type preferenceModel struct {
	Project  types.Int64  `tfsdk:"project_id"`
	User     types.Int64  `tfsdk:"user_id"`
	Category types.String `tfsdk:"category"`
	Channel  types.String `tfsdk:"channel"`
	Enabled  types.Bool   `tfsdk:"enabled"`
	Digest   types.String `tfsdk:"digest_frequency"`
}

func NewNotificationPreferenceResource() resource.Resource { return &notificationPreference{} }
func (r *notificationPreference) Metadata(_ context.Context, q resource.MetadataRequest, s *resource.MetadataResponse) {
	s.TypeName = q.ProviderTypeName + "_notification_preference"
}
func (r *notificationPreference) Schema(_ context.Context, _ resource.SchemaRequest, s *resource.SchemaResponse) {
	num := schema.Int64Attribute{Required: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}}
	str := schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}}
	s.Schema = schema.Schema{Description: "Configures one channel and notification category for the authenticated user in the selected project. Removing it relinquishes management.", Attributes: map[string]schema.Attribute{"project_id": num, "user_id": num, "category": str, "channel": str, "enabled": schema.BoolAttribute{Required: true}, "digest_frequency": schema.StringAttribute{Required: true}}}
}
func (r *notificationPreference) Configure(_ context.Context, q resource.ConfigureRequest, s *resource.ConfigureResponse) {
	if q.ProviderData != nil {
		var ok bool
		r.c, ok = q.ProviderData.(*client.Client)
		if !ok {
			s.Diagnostics.AddError("Invalid provider client", "Expected a DanubeData API client.")
		}
	}
}
func (r *notificationPreference) read(ctx context.Context, m *preferenceModel, d *diag.Diagnostics) {
	v, e := r.c.GetPreference(ctx, m.Project.ValueInt64(), m.User.ValueInt64(), m.Category.ValueString(), m.Channel.ValueString())
	if e != nil {
		d.AddError("Read notification preference", e.Error())
		return
	}
	m.Enabled = types.BoolValue(v.Enabled)
	m.Digest = types.StringValue(v.Digest)
}
func (r *notificationPreference) write(ctx context.Context, m *preferenceModel, d *diag.Diagnostics) {
	if e := r.c.SetPreference(ctx, m.Project.ValueInt64(), m.User.ValueInt64(), client.Preference{Category: m.Category.ValueString(), Channel: m.Channel.ValueString(), Enabled: m.Enabled.ValueBool(), Digest: m.Digest.ValueString()}); e != nil {
		d.AddError("Update notification preference", e.Error())
		return
	}
	r.read(ctx, m, d)
}
func (r *notificationPreference) Create(ctx context.Context, q resource.CreateRequest, s *resource.CreateResponse) {
	var m preferenceModel
	s.Diagnostics.Append(q.Plan.Get(ctx, &m)...)
	if !s.Diagnostics.HasError() {
		r.write(ctx, &m, &s.Diagnostics)
	}
	if !s.Diagnostics.HasError() {
		s.Diagnostics.Append(s.State.Set(ctx, &m)...)
	}
}
func (r *notificationPreference) Update(ctx context.Context, q resource.UpdateRequest, s *resource.UpdateResponse) {
	var m preferenceModel
	s.Diagnostics.Append(q.Plan.Get(ctx, &m)...)
	if !s.Diagnostics.HasError() {
		r.write(ctx, &m, &s.Diagnostics)
	}
	if !s.Diagnostics.HasError() {
		s.Diagnostics.Append(s.State.Set(ctx, &m)...)
	}
}
func (r *notificationPreference) Read(ctx context.Context, q resource.ReadRequest, s *resource.ReadResponse) {
	var m preferenceModel
	s.Diagnostics.Append(q.State.Get(ctx, &m)...)
	if !s.Diagnostics.HasError() {
		r.read(ctx, &m, &s.Diagnostics)
	}
	if !s.Diagnostics.HasError() {
		s.Diagnostics.Append(s.State.Set(ctx, &m)...)
	}
}
func (r *notificationPreference) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {
} // The API can reset all preferences together only.
func (r *notificationPreference) ImportState(ctx context.Context, q resource.ImportStateRequest, s *resource.ImportStateResponse) {
	p := strings.Split(q.ID, "/")
	if len(p) != 4 {
		s.Diagnostics.AddError("Invalid import ID", "Use project_id/user_id/category/channel.")
		return
	}
	team, err1 := strconv.ParseInt(p[0], 10, 64)
	user, err2 := strconv.ParseInt(p[1], 10, 64)
	if err1 != nil || err2 != nil || team <= 0 || user <= 0 || p[2] == "" || p[3] == "" {
		s.Diagnostics.AddError("Invalid import ID", "Use positive IDs and nonempty category and channel.")
		return
	}
	s.Diagnostics.Append(s.State.Set(ctx, preferenceModel{Project: types.Int64Value(team), User: types.Int64Value(user), Category: types.StringValue(p[2]), Channel: types.StringValue(p[3])})...)
}
