package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"reflect"
	"regexp"
	"time"
)

type QueueResource struct{ client *client.Client }
type queueModel struct {
	ID            types.String   `tfsdk:"id"`
	Name          types.String   `tfsdk:"name"`
	Broker        types.String   `tfsdk:"broker"`
	Version       types.String   `tfsdk:"version"`
	Brokers       types.Int64    `tfsdk:"broker_count"`
	Profile       types.String   `tfsdk:"resource_profile"`
	Datacenter    types.String   `tfsdk:"datacenter"`
	Status        types.String   `tfsdk:"status"`
	Configuration types.String   `tfsdk:"configuration_json"`
	Snapshots     types.Bool     `tfsdk:"automated_snapshots_enabled"`
	Timeouts      timeouts.Value `tfsdk:"timeouts"`
}

func NewQueueResource() resource.Resource { return &QueueResource{} }
func (r *QueueResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_queue"
}
func (r *QueueResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	var ok bool
	r.client, ok = req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected queue client", fmt.Sprintf("Got %T", req.ProviderData))
	}
}
func (r *QueueResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	resp.Schema = schema.Schema{Description: "Manage a Kafka cluster or RabbitMQ broker.", Attributes: map[string]schema.Attribute{
		"id":                          schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"name":                        schema.StringAttribute{Required: true, PlanModifiers: replace, Validators: []validator.String{stringvalidator.LengthBetween(2, 40), stringvalidator.RegexMatches(regexp.MustCompile("^[a-z0-9][-a-z0-9]*[a-z0-9]$"), "Use lowercase letters, digits and interior hyphens.")}},
		"broker":                      schema.StringAttribute{Required: true, Validators: []validator.String{stringvalidator.OneOf("kafka", "rabbitmq")}, PlanModifiers: replace},
		"resource_profile":            schema.StringAttribute{Required: true},
		"version":                     schema.StringAttribute{Optional: true, Computed: true, Description: "Version to create the instance with. Update it in the console; Terraform does not change it.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"datacenter":                  schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplaceIfConfigured()}},
		"status":                      schema.StringAttribute{Computed: true},
		"broker_count":                schema.Int64Attribute{Optional: true, Computed: true, Description: "Kafka brokers: 1 (default) or 3. Changing it replaces the cluster. Three brokers are in early access.", Validators: []validator.Int64{int64validator.OneOf(1, 3)}, PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown(), int64planmodifier.RequiresReplaceIfConfigured()}},
		"configuration_json":          schema.StringAttribute{Optional: true, Description: "RabbitMQ settings encoded as a JSON object. Removing configured settings resets overrides."},
		"automated_snapshots_enabled": schema.BoolAttribute{Optional: true, Computed: true, Description: "Automated daily snapshots. A three-broker Kafka cluster has none."},
	}, Blocks: timeoutBlocks(ctx, timeouts.Opts{Create: true, Update: true, Delete: true})}
}
func (r *QueueResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var m queueModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if m.Broker.ValueString() == "kafka" && len(m.Name.ValueString()) > 24 {
		resp.Diagnostics.AddAttributeError(path.Root("name"), "Name too long", "A Kafka cluster's name has at most 24 characters.")
	}
	if m.Broker.ValueString() == "kafka" && !m.Configuration.IsNull() {
		resp.Diagnostics.AddError("Unsupported Kafka settings", "Broker configuration may only be set for RabbitMQ.")
	}
	if m.Broker.ValueString() == "rabbitmq" && m.Brokers.ValueInt64() > 1 {
		resp.Diagnostics.AddAttributeError(path.Root("broker_count"), "Unsupported RabbitMQ settings", "Only a Kafka cluster has more than one broker.")
	}
	if !m.Configuration.IsNull() && !m.Configuration.IsUnknown() {
		var obj map[string]json.RawMessage
		if e := json.Unmarshal([]byte(m.Configuration.ValueString()), &obj); e != nil || obj == nil {
			resp.Diagnostics.AddAttributeError(path.Root("configuration_json"), "Invalid configuration", "Provide a JSON object.")
		}
	}
}
func (m *queueModel) refresh(q *client.Queue) {
	m.ID = types.StringValue(q.ID)
	m.Name = types.StringValue(q.Name)
	m.Broker = types.StringValue(q.Broker)
	// The version the instance was created with: updates happen outside Terraform.
	if m.Version.IsNull() || m.Version.IsUnknown() {
		m.Version = types.StringValue(q.Version)
	}
	m.Brokers = types.Int64Null()
	if q.Brokers > 0 {
		m.Brokers = types.Int64Value(q.Brokers)
	}
	m.Profile = types.StringValue(q.Profile)
	m.Datacenter = types.StringValue(q.Datacenter)
	m.Status = types.StringValue(q.Status)
	m.Snapshots = types.BoolValue(q.Snapshots)
	if !m.Configuration.IsNull() {
		raw := q.Configuration
		if len(raw) == 0 || string(raw) == "null" || string(raw) == "[]" {
			raw = json.RawMessage("{}")
		}
		var have, want any
		_ = json.Unmarshal(raw, &have)
		_ = json.Unmarshal([]byte(m.Configuration.ValueString()), &want)
		if !reflect.DeepEqual(have, want) {
			m.Configuration = types.StringValue(string(raw))
		}
	}
}
func (r *QueueResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	versionSetAtCreate(ctx, req, resp, func(ctx context.Context, id string) (string, error) {
		q, err := r.client.GetQueue(ctx, id)
		if err != nil {
			return "", err
		}
		return q.Version, nil
	})
}
func (r *QueueResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m queueModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := withTimeout(ctx, m.Timeouts.Create, 30*time.Minute, &resp.Diagnostics)
	defer cancel()
	settings, snap := m.Configuration, m.Snapshots
	q, e := r.client.CreateQueue(ctx, client.QueueCreate{Name: m.Name.ValueString(), Broker: m.Broker.ValueString(), Profile: m.Profile.ValueString(), Version: m.Version.ValueString(), Datacenter: m.Datacenter.ValueString(), Brokers: m.Brokers.ValueInt64()})
	if e != nil {
		resp.Diagnostics.AddError("Create queue", e.Error())
		return
	}
	m.refresh(q)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
	q, e = r.client.WaitQueue(ctx, q.ID, "running")
	if e != nil {
		resp.Diagnostics.AddError("Provision queue", e.Error())
		return
	}
	if !settings.IsNull() || (!snap.IsNull() && !snap.IsUnknown() && snap.ValueBool() != q.Snapshots) {
		patch := client.QueueUpdate{}
		if !settings.IsNull() {
			patch.Configuration = json.RawMessage(settings.ValueString())
		}
		if !snap.IsNull() && !snap.IsUnknown() {
			patch.Snapshots = snap.ValueBoolPointer()
		}
		q, e = r.client.UpdateQueue(ctx, m.ID.ValueString(), patch)
		if e != nil {
			resp.Diagnostics.AddError("Configure new queue", e.Error())
			return
		}
	}
	m.Configuration = settings
	m.refresh(q)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *QueueResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m queueModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	q, e := r.client.GetQueue(ctx, m.ID.ValueString())
	if client.IsNotFound(e) {
		resp.State.RemoveResource(ctx)
		return
	}
	if e != nil {
		resp.Diagnostics.AddError("Read queue", e.Error())
		return
	}
	m.refresh(q)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *QueueResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var old, m queueModel
	resp.Diagnostics.Append(req.State.Get(ctx, &old)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	patch := client.QueueUpdate{}
	if !m.Profile.Equal(old.Profile) {
		patch.Profile = m.Profile.ValueString()
	}
	if !m.Configuration.Equal(old.Configuration) {
		patch.Configuration = json.RawMessage(m.Configuration.ValueString())
		if m.Configuration.IsNull() {
			patch.Configuration = json.RawMessage("{}")
		}
	}
	if !m.Snapshots.IsUnknown() && !m.Snapshots.IsNull() && !m.Snapshots.Equal(old.Snapshots) {
		patch.Snapshots = m.Snapshots.ValueBoolPointer()
	}
	ctx, cancel := withTimeout(ctx, m.Timeouts.Update, 30*time.Minute, &resp.Diagnostics)
	defer cancel()
	var q *client.Queue
	var e error
	if patch.Profile == "" && patch.Configuration == nil && patch.Snapshots == nil {
		q, e = r.client.GetQueue(ctx, old.ID.ValueString())
	} else {
		q, e = r.client.UpdateQueue(ctx, old.ID.ValueString(), patch)
	}
	if e != nil {
		resp.Diagnostics.AddError("Update queue", e.Error())
		return
	}
	// A Kafka plan change rolls the broker; report its outcome, not only that it was accepted.
	if patch.Profile != "" && m.Broker.ValueString() == "kafka" {
		if q, e = r.client.WaitQueue(ctx, old.ID.ValueString(), "running"); e != nil {
			resp.Diagnostics.AddError("Change Kafka plan", e.Error())
			return
		}
	}
	m.refresh(q)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *QueueResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m queueModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := withTimeout(ctx, m.Timeouts.Delete, 30*time.Minute, &resp.Diagnostics)
	defer cancel()
	if e := r.client.DeleteQueue(ctx, m.ID.ValueString()); e != nil {
		resp.Diagnostics.AddError("Delete queue", e.Error())
	}
}
func (r *QueueResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
