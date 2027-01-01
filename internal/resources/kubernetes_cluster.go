package resources

import (
	"context"
	"fmt"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"strings"
	"time"
)

type kubeClient struct{ client *client.Client }

func (k *kubeClient) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		var ok bool
		k.client, ok = req.ProviderData.(*client.Client)
		if !ok {
			resp.Diagnostics.AddError("Unexpected Kubernetes client", fmt.Sprintf("Got %T", req.ProviderData))
		}
	}
}

type kubernetesClusterResource struct{ kubeClient }

func NewKubernetesClusterResource() resource.Resource { return &kubernetesClusterResource{} }

type kubeClusterModel struct {
	ID       types.String   `tfsdk:"id"`
	Name     types.String   `tfsdk:"name"`
	Version  types.String   `tfsdk:"k8s_version"`
	Family   types.String   `tfsdk:"ip_family"`
	Pool     types.String   `tfsdk:"initial_pool_name"`
	Plan     types.String   `tfsdk:"initial_pool_plan"`
	Count    types.Int64    `tfsdk:"initial_pool_count"`
	Endpoint types.String   `tfsdk:"endpoint"`
	Status   types.String   `tfsdk:"status"`
	Timeouts timeouts.Value `tfsdk:"timeouts"`
}

func (r *kubernetesClusterResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kubernetes_cluster"
}
func immutableKubeString() schema.StringAttribute {
	return schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}}
}
func kubeCount() schema.Int64Attribute {
	return schema.Int64Attribute{Required: true, Validators: []validator.Int64{int64validator.Between(1, 10)}}
}
func (r *kubernetesClusterResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{
		"id":   schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"name": immutableKubeString(), "k8s_version": immutableKubeString(), "ip_family": schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplaceIfConfigured()}},
		"initial_pool_name": immutableKubeString(), "initial_pool_plan": immutableKubeString(), "initial_pool_count": kubeCount(), "endpoint": schema.StringAttribute{Computed: true}, "status": schema.StringAttribute{Computed: true}}, Blocks: timeoutBlocks(ctx, timeouts.Opts{Create: true, Update: true, Delete: true})}
}
func (m *kubeClusterModel) refresh(q *client.KubernetesCluster) error {
	m.ID = types.StringValue(q.ID)
	m.Name = types.StringValue(q.Name)
	m.Version = types.StringValue(q.Version)
	m.Family = types.StringValue(q.Family)
	m.Status = types.StringValue(q.Status)
	m.Endpoint = types.StringValue(q.Endpoint)
	p := q.Pool(m.Pool.ValueString())
	if p == nil {
		return fmt.Errorf("initial pool %q is missing in cluster %s; reconcile cluster ownership", m.Pool.ValueString(), q.ID)
	}
	m.Plan = types.StringValue(p.Plan)
	m.Count = types.Int64Value(p.Count)
	return nil
}
func (r *kubernetesClusterResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m kubeClusterModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	p := client.KubernetesPool{Name: m.Pool.ValueString(), Plan: m.Plan.ValueString(), Count: m.Count.ValueInt64()}
	ctx, cancel := withTimeout(ctx, m.Timeouts.Create, 45*time.Minute, &resp.Diagnostics)
	defer cancel()
	q, e := r.client.CreateKubernetes(ctx, client.KubernetesCreate{Name: m.Name.ValueString(), Version: m.Version.ValueString(), Family: m.Family.ValueString(), Pools: []client.KubernetesPool{p}})
	if e != nil {
		resp.Diagnostics.AddError("Create cluster", e.Error())
		return
	}
	m.ID = types.StringValue(q.ID)
	m.Status = types.StringValue(q.Status)
	m.Endpoint = types.StringValue(q.Endpoint)
	m.Family = types.StringValue(q.Family)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
	q, e = r.client.WaitKubernetes(ctx, q.ID, p.Name, p.Count)
	if e == nil {
		e = m.refresh(q)
	}
	if e != nil {
		resp.Diagnostics.AddError("Provision cluster", e.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *kubernetesClusterResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m kubeClusterModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	q, e := r.client.GetKubernetes(ctx, m.ID.ValueString())
	if client.IsNotFound(e) {
		resp.State.RemoveResource(ctx)
		return
	}
	if e == nil {
		// The initial pool may be removed once another exists. Keep what state has, so the cluster
		// can still be planned and destroyed; an import with a wrong pool name has nothing to keep.
		if e = m.refresh(q); e != nil && !m.Plan.IsNull() {
			resp.Diagnostics.AddWarning("Initial pool is gone", e.Error())
			e = nil
		}
	}
	if e != nil {
		resp.Diagnostics.AddError("Read cluster", e.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *kubernetesClusterResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var old, m kubeClusterModel
	resp.Diagnostics.Append(req.State.Get(ctx, &old)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Only the pool's size can change here; a change to the timeouts block writes nothing.
	if m.Count.Equal(old.Count) {
		m.Status, m.Endpoint, m.Family = old.Status, old.Endpoint, old.Family
		resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
		return
	}
	ctx, cancel := withTimeout(ctx, m.Timeouts.Update, 45*time.Minute, &resp.Diagnostics)
	defer cancel()
	p := client.KubernetesPool{Name: m.Pool.ValueString(), Count: m.Count.ValueInt64()}
	if e := r.client.ChangeKubernetesPool(ctx, m.ID.ValueString(), "scale", p); e != nil {
		resp.Diagnostics.AddError("Scale initial pool", e.Error())
		return
	}
	q, e := r.client.WaitKubernetes(ctx, m.ID.ValueString(), p.Name, p.Count)
	if e == nil {
		e = m.refresh(q)
	}
	if e != nil {
		resp.Diagnostics.AddError("Wait for initial pool", e.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *kubernetesClusterResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m kubeClusterModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := withTimeout(ctx, m.Timeouts.Delete, 45*time.Minute, &resp.Diagnostics)
	defer cancel()
	id := m.ID
	q, e := r.client.GetKubernetes(ctx, id.ValueString())
	if client.IsNotFound(e) {
		return
	}
	if e == nil && q.Status != "destroying" {
		e = r.client.DeleteKubernetes(ctx, id.ValueString())
	}
	if client.IsNotFound(e) {
		return
	}
	if e == nil {
		_, e = r.client.WaitKubernetes(ctx, id.ValueString(), "", 0)
	}
	if e != nil {
		resp.Diagnostics.AddError("Delete cluster", e.Error())
	}
}
func kubeImportParts(s string) (string, string, bool) {
	id, name, found := strings.Cut(s, "/")
	return id, name, found && id != "" && name != "" && !strings.Contains(name, "/")
}
func (r *kubernetesClusterResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, name, ok := kubeImportParts(req.ID)
	if !ok {
		resp.Diagnostics.AddError("Invalid cluster import", "Use cluster-uuid/initial-pool-name.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("initial_pool_name"), name)...)
}
