package datasources

import (
	"context"
	"fmt"

	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// listSource is a data source with one computed list of flat objects.
type listSource[T, M any] struct {
	client                       *client.Client
	typeName, attribute, summary string
	strings, numbers             []string
	list                         func(*client.Client, context.Context) ([]T, error)
	item                         func(T) M
}

func (d *listSource[T, M]) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + d.typeName
}

func (d *listSource[T, M]) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	var ok bool
	if d.client, ok = req.ProviderData.(*client.Client); !ok {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", fmt.Sprintf("Expected *client.Client, got: %T", req.ProviderData))
	}
}

func (d *listSource[T, M]) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attributes := map[string]schema.Attribute{}
	for _, name := range d.strings {
		attributes[name] = schema.StringAttribute{Computed: true}
	}
	for _, name := range d.numbers {
		attributes[name] = schema.Int64Attribute{Computed: true}
	}
	resp.Schema = schema.Schema{Description: d.summary, Attributes: map[string]schema.Attribute{
		d.attribute: schema.ListNestedAttribute{Computed: true, NestedObject: schema.NestedAttributeObject{Attributes: attributes}},
	}}
}

func (d *listSource[T, M]) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	if d.client == nil {
		resp.Diagnostics.AddError("Unconfigured Client", "Expected configured client. Please report this issue to the provider developers.")
		return
	}
	rows, err := d.list(d.client, ctx)
	if err != nil {
		resp.Diagnostics.AddError("Failed to list "+d.attribute, err.Error())
		return
	}
	items := make([]M, len(rows))
	for i, row := range rows {
		items[i] = d.item(row)
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(d.attribute), items)...)
}

type kubernetesClusterItem struct {
	ID       types.String `tfsdk:"id"`
	Name     types.String `tfsdk:"name"`
	Status   types.String `tfsdk:"status"`
	Version  types.String `tfsdk:"k8s_version"`
	Family   types.String `tfsdk:"ip_family"`
	Endpoint types.String `tfsdk:"endpoint"`
	Nodes    types.Int64  `tfsdk:"node_count"`
}

// NewKubernetesClustersDataSource lists Kubernetes clusters.
func NewKubernetesClustersDataSource() datasource.DataSource {
	return &listSource[client.KubernetesCluster, kubernetesClusterItem]{
		typeName: "kubernetes_clusters", attribute: "clusters", summary: "Lists the Kubernetes clusters of the project.",
		strings: []string{"id", "name", "status", "k8s_version", "ip_family", "endpoint"}, numbers: []string{"node_count"},
		list: func(c *client.Client, ctx context.Context) ([]client.KubernetesCluster, error) {
			return c.ListKubernetes(ctx)
		},
		item: func(c client.KubernetesCluster) kubernetesClusterItem {
			return kubernetesClusterItem{types.StringValue(c.ID), types.StringValue(c.Name), types.StringValue(c.Status), types.StringValue(c.Version), types.StringValue(c.Family), types.StringValue(c.Endpoint), types.Int64Value(c.Nodes)}
		},
	}
}

type managedAppItem struct {
	ID         types.String `tfsdk:"id"`
	Name       types.String `tfsdk:"name"`
	Kind       types.String `tfsdk:"app_type"`
	Status     types.String `tfsdk:"status"`
	Version    types.String `tfsdk:"version"`
	Profile    types.String `tfsdk:"resource_profile"`
	Datacenter types.String `tfsdk:"datacenter"`
	URL        types.String `tfsdk:"url"`
}

// NewManagedAppsDataSource lists managed apps.
func NewManagedAppsDataSource() datasource.DataSource {
	return &listSource[client.ManagedApp, managedAppItem]{
		typeName: "managed_apps", attribute: "apps", summary: "Lists the managed apps of the project.",
		strings: []string{"id", "name", "app_type", "status", "version", "resource_profile", "datacenter", "url"},
		list: func(c *client.Client, ctx context.Context) ([]client.ManagedApp, error) {
			return c.ListManagedApps(ctx)
		},
		item: func(a client.ManagedApp) managedAppItem {
			return managedAppItem{types.StringValue(a.ID), types.StringValue(a.Name), types.StringValue(a.Kind), types.StringValue(a.Status), types.StringValue(a.Version), types.StringValue(a.Profile), types.StringValue(a.DC), types.StringValue(a.URL)}
		},
	}
}

type vpsVolumeItem struct {
	ID     types.String `tfsdk:"id"`
	Name   types.String `tfsdk:"name"`
	VpsID  types.String `tfsdk:"vps_id"`
	Status types.String `tfsdk:"status"`
	Size   types.Int64  `tfsdk:"size_gb"`
}

// NewVpsVolumesDataSource lists VPS volumes.
func NewVpsVolumesDataSource() datasource.DataSource {
	return &listSource[client.VpsVolume, vpsVolumeItem]{
		typeName: "vps_volumes", attribute: "volumes", summary: "Lists the VPS volumes of the project.",
		strings: []string{"id", "name", "vps_id", "status"}, numbers: []string{"size_gb"},
		list: func(c *client.Client, ctx context.Context) ([]client.VpsVolume, error) { return c.ListVpsVolumes(ctx) },
		item: func(v client.VpsVolume) vpsVolumeItem {
			return vpsVolumeItem{types.StringValue(v.ID), types.StringValue(v.Name), types.StringValue(v.VpsID), types.StringValue(v.Status), types.Int64Value(v.Size)}
		},
	}
}
