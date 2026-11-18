package resources

import (
	"context"
	"fmt"

	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type kafkaSchemaRegistryResource struct{ client *client.Client }
type kafkaSchemaRegistryModel struct {
	ID      types.String `tfsdk:"id"`
	QueueID types.String `tfsdk:"queue_id"`
	Status  types.String `tfsdk:"status"`
	URL     types.String `tfsdk:"url"`
}

func NewKafkaSchemaRegistryResource() resource.Resource { return &kafkaSchemaRegistryResource{} }
func (r *kafkaSchemaRegistryResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kafka_schema_registry"
}
func (r *kafkaSchemaRegistryResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Description: "Enables the billed Schema Registry add-on for a Kafka cluster.", Attributes: map[string]schema.Attribute{
		"queue_id": schema.StringAttribute{Required: true, Description: "UUID of the Kafka queue instance.", PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		"id":       schema.StringAttribute{Computed: true, Description: "UUID of the parent Kafka queue instance."},
		"status":   schema.StringAttribute{Computed: true, Description: "Last observed provisioning, ready, or error status."},
		"url":      schema.StringAttribute{Computed: true, Description: "Registry HTTPS endpoint."},
	}}
}
func (r *kafkaSchemaRegistryResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected client", fmt.Sprintf("Got %T", req.ProviderData))
		return
	}
	r.client = c
}
func (m *kafkaSchemaRegistryModel) set(d *client.KafkaSchemaRegistry) {
	m.ID = m.QueueID
	m.Status = types.StringValue(d.Status)
	m.URL = types.StringPointerValue(d.URL)
}
func (r *kafkaSchemaRegistryResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m kafkaSchemaRegistryModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	d, err := r.client.EnableKafkaSchemaRegistry(ctx, m.QueueID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to enable Kafka Schema Registry", err.Error())
		return
	}
	m.set(d)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
	if d.Status != "ready" {
		d, err = r.client.WaitKafkaSchemaRegistry(ctx, m.QueueID.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("Wait for Kafka Schema Registry", err.Error())
			return
		}
		m.set(d)
		resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
	}
}
func (r *kafkaSchemaRegistryResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m kafkaSchemaRegistryModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	d, err := r.client.GetKafkaSchemaRegistry(ctx, m.QueueID.ValueString())
	if client.IsNotFound(err) || (err == nil && d == nil) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Failed to read Kafka Schema Registry", err.Error())
		return
	}
	m.set(d)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *kafkaSchemaRegistryResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("Unexpected Schema Registry update", "Changing queue_id requires replacement.")
}
func (r *kafkaSchemaRegistryResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m kafkaSchemaRegistryModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DisableKafkaSchemaRegistry(ctx, m.QueueID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Failed to disable Kafka Schema Registry", err.Error())
	}
}
func (r *kafkaSchemaRegistryResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("queue_id"), req, resp)
}
