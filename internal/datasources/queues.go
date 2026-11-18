package datasources

import (
	"context"
	"fmt"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type queuesSource struct{ client *client.Client }
type queueItem struct {
	ID         types.String `tfsdk:"id"`
	Name       types.String `tfsdk:"name"`
	Broker     types.String `tfsdk:"broker"`
	Version    types.String `tfsdk:"version"`
	Profile    types.String `tfsdk:"resource_profile"`
	Datacenter types.String `tfsdk:"datacenter"`
	Status     types.String `tfsdk:"status"`
}

func NewQueuesDataSource() datasource.DataSource { return &queuesSource{} }
func (d *queuesSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_queues"
}
func (d *queuesSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData != nil {
		var ok bool
		d.client, ok = req.ProviderData.(*client.Client)
		if !ok {
			resp.Diagnostics.AddError("Unexpected queue client", fmt.Sprintf("Got %T", req.ProviderData))
		}
	}
}
func (d *queuesSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attrs := map[string]schema.Attribute{}
	for _, key := range []string{"id", "name", "broker", "version", "resource_profile", "datacenter", "status"} {
		attrs[key] = schema.StringAttribute{Computed: true}
	}
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{"broker": schema.StringAttribute{Optional: true, Validators: []validator.String{stringvalidator.OneOf("kafka", "rabbitmq")}}, "queues": schema.ListNestedAttribute{Computed: true, NestedObject: schema.NestedAttributeObject{Attributes: attrs}}}}
}
func (d *queuesSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var m struct {
		Broker types.String `tfsdk:"broker"`
		Queues []queueItem  `tfsdk:"queues"`
	}
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	qs, e := d.client.ListQueues(ctx, m.Broker.ValueString())
	if e != nil {
		resp.Diagnostics.AddError("List queues", e.Error())
		return
	}
	m.Queues = make([]queueItem, 0, len(qs))
	for _, q := range qs {
		m.Queues = append(m.Queues, queueItem{types.StringValue(q.ID), types.StringValue(q.Name), types.StringValue(q.Broker), types.StringValue(q.Version), types.StringValue(q.Profile), types.StringValue(q.Datacenter), types.StringValue(q.Status)})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
