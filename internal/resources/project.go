package resources

import (
	"context"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"strconv"
)

type projectResource struct{ c *client.Client }
type projectModel struct {
	ID        types.Int64  `tfsdk:"id"`
	Name      types.String `tfsdk:"name"`
	Namespace types.String `tfsdk:"registry_namespace"`
}

func NewProjectResource() resource.Resource { return &projectResource{} }
func (r *projectResource) Metadata(_ context.Context, q resource.MetadataRequest, s *resource.MetadataResponse) {
	s.TypeName = q.ProviderTypeName + "_project"
}
func (r *projectResource) Schema(_ context.Context, _ resource.SchemaRequest, s *resource.SchemaResponse) {
	s.Schema = schema.Schema{Description: "Manages a project owned by the authenticated account.", Attributes: map[string]schema.Attribute{
		"id":                 schema.Int64Attribute{Computed: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}},
		"name":               schema.StringAttribute{Required: true, Validators: []validator.String{stringvalidator.LengthBetween(1, 255)}},
		"registry_namespace": schema.StringAttribute{Computed: true},
	}}
}
func (r *projectResource) Configure(_ context.Context, q resource.ConfigureRequest, s *resource.ConfigureResponse) {
	if q.ProviderData != nil {
		var ok bool
		r.c, ok = q.ProviderData.(*client.Client)
		if !ok {
			s.Diagnostics.AddError("Unexpected project client", "Expected a DanubeData API client.")
		}
	}
}
func (m *projectModel) from(p *client.Project) {
	m.ID = types.Int64Value(p.ID)
	m.Name = types.StringValue(p.Name)
	m.Namespace = types.StringPointerValue(p.Namespace)
}
func (r *projectResource) Create(ctx context.Context, q resource.CreateRequest, s *resource.CreateResponse) {
	var m projectModel
	s.Diagnostics.Append(q.Plan.Get(ctx, &m)...)
	if s.Diagnostics.HasError() {
		return
	}
	p, e := r.c.CreateProject(ctx, m.Name.ValueString())
	if e != nil {
		s.Diagnostics.AddError("Create project", e.Error())
		return
	}
	m.from(p)
	s.Diagnostics.Append(s.State.Set(ctx, &m)...)
}
func (r *projectResource) Read(ctx context.Context, q resource.ReadRequest, s *resource.ReadResponse) {
	var m projectModel
	s.Diagnostics.Append(q.State.Get(ctx, &m)...)
	if s.Diagnostics.HasError() {
		return
	}
	p, e := r.c.GetProject(ctx, m.ID.ValueInt64())
	if client.IsNotFound(e) {
		s.State.RemoveResource(ctx)
		return
	}
	if e != nil {
		s.Diagnostics.AddError("Read project", e.Error())
		return
	}
	m.from(p)
	s.Diagnostics.Append(s.State.Set(ctx, &m)...)
}
func (r *projectResource) Update(ctx context.Context, q resource.UpdateRequest, s *resource.UpdateResponse) {
	var m, old projectModel
	s.Diagnostics.Append(q.Plan.Get(ctx, &m)...)
	s.Diagnostics.Append(q.State.Get(ctx, &old)...)
	if s.Diagnostics.HasError() {
		return
	}
	p, e := r.c.RenameProject(ctx, old.ID.ValueInt64(), m.Name.ValueString())
	if e != nil {
		s.Diagnostics.AddError("Rename project", e.Error())
		return
	}
	m.from(p)
	s.Diagnostics.Append(s.State.Set(ctx, &m)...)
}
func (r *projectResource) Delete(ctx context.Context, q resource.DeleteRequest, s *resource.DeleteResponse) {
	var m projectModel
	s.Diagnostics.Append(q.State.Get(ctx, &m)...)
	if s.Diagnostics.HasError() {
		return
	}
	if e := r.c.DeleteProject(ctx, m.ID.ValueInt64()); e != nil && !client.IsNotFound(e) {
		s.Diagnostics.AddError("Delete project", e.Error())
	}
}
func (r *projectResource) ImportState(ctx context.Context, q resource.ImportStateRequest, s *resource.ImportStateResponse) {
	id, e := strconv.ParseInt(q.ID, 10, 64)
	if e != nil || id <= 0 {
		s.Diagnostics.AddError("Invalid project ID", "Supply a positive integer.")
		return
	}
	s.Diagnostics.Append(s.State.SetAttribute(ctx, path.Root("id"), id)...)
}
