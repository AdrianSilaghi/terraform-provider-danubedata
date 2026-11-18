package resources

import (
	"context"
	"fmt"

	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type monitoringResource struct {
	c      *client.Client
	name   string
	kind   client.MonitoringKind
	fields map[string]monitorField
}

func NewUptimeCheckResource() resource.Resource {
	return &monitoringResource{name: "uptime_check", kind: client.UptimeCheck, fields: uptimeFields()}
}

func NewResourceAlertRuleResource() resource.Resource {
	return &monitoringResource{name: "resource_alert_rule", kind: client.ResourceAlertRule, fields: ruleFields()}
}

func (r *monitoringResource) Metadata(_ context.Context, q resource.MetadataRequest, s *resource.MetadataResponse) {
	s.TypeName = q.ProviderTypeName + "_" + r.name
}

func (r *monitoringResource) Schema(_ context.Context, _ resource.SchemaRequest, s *resource.SchemaResponse) {
	a := map[string]schema.Attribute{}
	for k, f := range r.fields {
		a[k] = f.attribute(k)
	}
	s.Schema = schema.Schema{Attributes: a, Description: map[client.MonitoringKind]string{client.ResourceAlertRule: "Manages a resource alert rule for the selected signal, resource and optional item selector.", client.UptimeCheck: "Manages an HTTP uptime check for the configured project."}[r.kind]}
}

func (r *monitoringResource) Configure(_ context.Context, q resource.ConfigureRequest, s *resource.ConfigureResponse) {
	if q.ProviderData != nil {
		var ok bool
		r.c, ok = q.ProviderData.(*client.Client)
		if !ok {
			s.Diagnostics.AddError("Unexpected provider client", "Expected a DanubeData API client.")
		}
	}
}

func (r *monitoringResource) ValidateConfig(ctx context.Context, q resource.ValidateConfigRequest, s *resource.ValidateConfigResponse) {
	if r.kind != client.UptimeCheck {
		return
	}
	var method, keyword types.String
	s.Diagnostics.Append(q.Config.GetAttribute(ctx, path.Root("method"), &method)...)
	s.Diagnostics.Append(q.Config.GetAttribute(ctx, path.Root("body_keyword"), &keyword)...)
	if !s.Diagnostics.HasError() && method.ValueString() == "HEAD" && keyword.ValueString() != "" {
		s.Diagnostics.AddAttributeError(path.Root("method"), "Body matching requires GET", "Use GET or remove the body keyword.")
	}
}

func (r *monitoringResource) ImportState(ctx context.Context, q resource.ImportStateRequest, s *resource.ImportStateResponse) {
	if !client.ValidUUID(q.ID) {
		s.Diagnostics.AddError("Invalid monitoring resource ID", "Supply the resource UUID.")
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), q, s)
}

// Send only changed fields. Editing a rule's condition can close an active incident.
func (r *monitoringResource) body(plan types.Object, prior map[string]attr.Value) (map[string]any, error) {
	out := map[string]any{}
	for k, v := range plan.Attributes() {
		f := r.fields[k]
		if k == "id" || k == "enabled" || v.IsUnknown() {
			continue
		}
		if prior != nil && (f.immutable || v.Equal(prior[k])) {
			continue
		}
		if v.IsNull() && (prior == nil || !f.nullable) {
			continue
		}
		x, err := monitoringValue(v)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", k, err)
		}
		out[k] = x
	}
	if prior != nil && len(out) > 0 && r.kind == client.UptimeCheck {
		// UpdateUptimeCheckRequest inherits the required URL and name from the create request.
		for _, k := range []string{"name", "url"} {
			out[k] = plan.Attributes()[k].(types.String).ValueString()
		}
	}
	return out, nil
}

func (r *monitoringResource) writeState(ctx context.Context, obj client.MonitoringObject, state *tfsdk.State, d *diag.Diagnostics) {
	values := map[string]attr.Value{}
	kinds := map[string]attr.Type{}
	for k, f := range r.fields {
		v, err := f.decode(obj[k])
		if err != nil || (v.IsNull() && (f.required || k == "id" || k == "enabled")) {
			d.AddError("Invalid monitoring response", fmt.Sprintf("Could not read field %s", k))
			return
		}
		values[k] = v
		kinds[k] = v.Type(ctx)
	}
	mapped, diags := types.ObjectValue(kinds, values)
	d.Append(diags...)
	if !d.HasError() {
		d.Append(state.Set(ctx, mapped)...)
	}
}

func (r *monitoringResource) finish(ctx context.Context, id string, plan types.Object, state *tfsdk.State, d *diag.Diagnostics) {
	enabled := plan.Attributes()["enabled"].(types.Bool)
	if !enabled.IsUnknown() && !enabled.IsNull() {
		if err := r.c.SetMonitoringEnabled(ctx, r.kind, id, enabled.ValueBool()); err != nil {
			d.AddError("Update monitoring enabled state", err.Error())
			return
		}
	}
	obj, err := r.c.GetMonitoring(ctx, r.kind, id)
	if err != nil {
		d.AddError("Refresh monitoring resource", err.Error())
		return
	}
	r.writeState(ctx, obj, state, d)
}

func (r *monitoringResource) Create(ctx context.Context, q resource.CreateRequest, s *resource.CreateResponse) {
	var p types.Object
	s.Diagnostics.Append(q.Plan.Get(ctx, &p)...)
	if s.Diagnostics.HasError() {
		return
	}
	body, err := r.body(p, nil)
	if err != nil {
		s.Diagnostics.AddError("Invalid monitoring configuration", err.Error())
		return
	}
	obj, err := r.c.CreateMonitoring(ctx, r.kind, body)
	if err != nil {
		s.Diagnostics.AddError("Create monitoring resource", err.Error())
		return
	}
	// Preserve identity if enabling or reading server defaults fails after creation.
	s.Diagnostics.Append(s.State.SetAttribute(ctx, path.Root("id"), obj.ID())...)
	if !s.Diagnostics.HasError() {
		r.finish(ctx, obj.ID(), p, &s.State, &s.Diagnostics)
	}
}

func (r *monitoringResource) Read(ctx context.Context, q resource.ReadRequest, s *resource.ReadResponse) {
	var id types.String
	s.Diagnostics.Append(q.State.GetAttribute(ctx, path.Root("id"), &id)...)
	if s.Diagnostics.HasError() {
		return
	}
	obj, err := r.c.GetMonitoring(ctx, r.kind, id.ValueString())
	if client.IsNotFound(err) {
		s.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		s.Diagnostics.AddError("Read monitoring resource", err.Error())
		return
	}
	r.writeState(ctx, obj, &s.State, &s.Diagnostics)
}

func (r *monitoringResource) Update(ctx context.Context, q resource.UpdateRequest, s *resource.UpdateResponse) {
	var p, old types.Object
	s.Diagnostics.Append(q.Plan.Get(ctx, &p)...)
	s.Diagnostics.Append(q.State.Get(ctx, &old)...)
	if s.Diagnostics.HasError() {
		return
	}
	id := old.Attributes()["id"].(types.String).ValueString()
	body, err := r.body(p, old.Attributes())
	if err != nil {
		s.Diagnostics.AddError("Invalid monitoring configuration", err.Error())
		return
	}
	if len(body) > 0 {
		if _, err := r.c.UpdateMonitoring(ctx, r.kind, id, body); err != nil {
			s.Diagnostics.AddError("Update monitoring resource", err.Error())
			return
		}
	}
	r.finish(ctx, id, p, &s.State, &s.Diagnostics)
}

func (r *monitoringResource) Delete(ctx context.Context, q resource.DeleteRequest, s *resource.DeleteResponse) {
	var id types.String
	s.Diagnostics.Append(q.State.GetAttribute(ctx, path.Root("id"), &id)...)
	if s.Diagnostics.HasError() {
		return
	}
	if err := r.c.DeleteMonitoring(ctx, r.kind, id.ValueString()); err != nil && !client.IsNotFound(err) {
		s.Diagnostics.AddError("Delete monitoring resource", err.Error())
	}
}
