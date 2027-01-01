package resources

import (
	"context"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"time"
)

type kubernetesPoolResource struct{ kubeClient }

func NewKubernetesPoolResource() resource.Resource { return &kubernetesPoolResource{} }

type kubePoolModel struct {
	Cluster  types.String   `tfsdk:"cluster_id"`
	Name     types.String   `tfsdk:"name"`
	Plan     types.String   `tfsdk:"plan"`
	Count    types.Int64    `tfsdk:"node_count"`
	Status   types.String   `tfsdk:"status"`
	Timeouts timeouts.Value `tfsdk:"timeouts"`
}

func (r *kubernetesPoolResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kubernetes_pool"
}
func (r *kubernetesPoolResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{"cluster_id": immutableKubeString(), "name": immutableKubeString(), "plan": immutableKubeString(), "node_count": kubeCount(), "status": schema.StringAttribute{Computed: true}}, Blocks: timeoutBlocks(ctx, timeouts.Opts{Create: true, Update: true, Delete: true})}
}
func (m *kubePoolModel) refresh(p *client.KubernetesPool) {
	m.Plan = types.StringValue(p.Plan)
	m.Count = types.Int64Value(p.Count)
	m.Status = types.StringValue(p.Status)
}
func (m kubePoolModel) payload() client.KubernetesPool {
	return client.KubernetesPool{Name: m.Name.ValueString(), Plan: m.Plan.ValueString(), Count: m.Count.ValueInt64()}
}
func (r *kubernetesPoolResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m kubePoolModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := withTimeout(ctx, m.Timeouts.Create, 45*time.Minute, &resp.Diagnostics)
	defer cancel()
	if e := r.client.ChangeKubernetesPool(ctx, m.Cluster.ValueString(), "create", m.payload()); e != nil {
		resp.Diagnostics.AddError("Add pool", e.Error())
		return
	}
	m.Status = types.StringValue("pending")
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
	q, e := r.client.WaitKubernetes(ctx, m.Cluster.ValueString(), m.Name.ValueString(), m.Count.ValueInt64())
	if e != nil {
		resp.Diagnostics.AddError("Wait for pool", e.Error())
		return
	}
	m.refresh(q.Pool(m.Name.ValueString()))
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *kubernetesPoolResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m kubePoolModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	q, e := r.client.GetKubernetes(ctx, m.Cluster.ValueString())
	if client.IsNotFound(e) {
		resp.State.RemoveResource(ctx)
		return
	}
	if e != nil {
		resp.Diagnostics.AddError("Read pool", e.Error())
		return
	}
	p := q.Pool(m.Name.ValueString())
	if p == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	m.refresh(p)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *kubernetesPoolResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var old, m kubePoolModel
	resp.Diagnostics.Append(req.State.Get(ctx, &old)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if m.Count.Equal(old.Count) {
		m.Status = old.Status
		resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
		return
	}
	ctx, cancel := withTimeout(ctx, m.Timeouts.Update, 45*time.Minute, &resp.Diagnostics)
	defer cancel()
	if e := r.client.ChangeKubernetesPool(ctx, m.Cluster.ValueString(), "scale", m.payload()); e != nil {
		resp.Diagnostics.AddError("Scale pool", e.Error())
		return
	}
	q, e := r.client.WaitKubernetes(ctx, m.Cluster.ValueString(), m.Name.ValueString(), m.Count.ValueInt64())
	if e != nil {
		resp.Diagnostics.AddError("Wait for pool", e.Error())
		return
	}
	m.refresh(q.Pool(m.Name.ValueString()))
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *kubernetesPoolResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m kubePoolModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := withTimeout(ctx, m.Timeouts.Delete, 45*time.Minute, &resp.Diagnostics)
	defer cancel()
	q, e := r.client.GetKubernetes(ctx, m.Cluster.ValueString())
	if client.IsNotFound(e) {
		return
	}
	if e == nil {
		p := q.Pool(m.Name.ValueString())
		if p == nil {
			return
		}
		if p.Status != "destroying" {
			e = r.client.ChangeKubernetesPool(ctx, q.ID, "delete", m.payload())
		}
	}
	if client.IsNotFound(e) {
		return
	}
	if e == nil {
		_, e = r.client.WaitKubernetes(ctx, q.ID, m.Name.ValueString(), 0)
	}
	if e != nil {
		resp.Diagnostics.AddError("Delete pool", e.Error())
	}
}
func (r *kubernetesPoolResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, name, ok := kubeImportParts(req.ID)
	if !ok {
		resp.Diagnostics.AddError("Invalid pool import", "Use cluster-uuid/pool-name.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("cluster_id"), id)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), name)...)
}
