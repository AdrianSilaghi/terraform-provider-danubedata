package resources

import (
	"context"
	"fmt"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"strings"
	"time"
)

type kafkaUser struct{ client *client.Client }

type kafkaUserState struct {
	QueueID       types.String   `tfsdk:"queue_id"`
	ID            types.String   `tfsdk:"id"`
	Name          types.String   `tfsdk:"name"`
	Username      types.String   `tfsdk:"username"`
	Password      types.String   `tfsdk:"password"`
	Status        types.String   `tfsdk:"status"`
	CreatedAt     types.String   `tfsdk:"created_at"`
	UpdatedAt     types.String   `tfsdk:"updated_at"`
	StatusMessage types.String   `tfsdk:"status_message"`
	ACLs          []kafkaUserACL `tfsdk:"acls"`
}

type kafkaUserACL struct {
	ResourceType types.String `tfsdk:"resource_type"`
	Name         types.String `tfsdk:"name"`
	Pattern      types.String `tfsdk:"pattern"`
	Operations   types.Set    `tfsdk:"operations"`
}

func NewKafkaUserResource() resource.Resource { return &kafkaUser{} }

func (r *kafkaUser) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kafka_user"
}

func (r *kafkaUser) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	immutable := schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}}
	stable := schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}
	resp.Schema = schema.Schema{Description: "Manages a SCRAM user and its complete allow list on a running Kafka queue.", Attributes: map[string]schema.Attribute{
		"id":             stable,
		"queue_id":       immutable,
		"name":           immutable,
		"username":       stable,
		"status":         schema.StringAttribute{Computed: true},
		"status_message": schema.StringAttribute{Computed: true},
		"created_at":     schema.StringAttribute{Computed: true}, "updated_at": schema.StringAttribute{Computed: true},
		"password": schema.StringAttribute{Sensitive: true, Computed: true, Description: "Initial password. Available only at creation; external rotations cannot be observed.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"acls": schema.ListNestedAttribute{Required: true, NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"resource_type": schema.StringAttribute{Required: true},
			"name":          schema.StringAttribute{Optional: true},
			"pattern":       schema.StringAttribute{Optional: true},
			"operations":    schema.SetAttribute{Required: true, ElementType: types.StringType},
		}}},
	}}
}

func (r *kafkaUser) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	var ok bool
	r.client, ok = req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Invalid provider configuration", "Expected DanubeData client.")
	}
}

func (d *kafkaUserState) rules(ctx context.Context, diags *diag.Diagnostics) []client.KafkaACL {
	rules := make([]client.KafkaACL, len(d.ACLs))
	for i, v := range d.ACLs {
		var ops []string
		diags.Append(v.Operations.ElementsAs(ctx, &ops, false)...)
		rules[i] = client.KafkaACL{ResourceType: v.ResourceType.ValueString(), Name: v.Name.ValueString(), Pattern: v.Pattern.ValueString(), Operations: ops}
	}
	return rules
}

func (d *kafkaUserState) mapUser(ctx context.Context, u *client.KafkaUser, diags *diag.Diagnostics) {
	d.ID = types.StringValue(u.ID)
	d.Username = types.StringValue(u.Username)
	d.Name = types.StringValue(u.Name)
	d.Status = types.StringValue(u.Status)
	d.CreatedAt = types.StringPointerValue(u.CreatedAt)
	d.UpdatedAt = types.StringPointerValue(u.UpdatedAt)
	d.StatusMessage = types.StringPointerValue(u.StatusMessage)
	if u.Password != nil {
		d.Password = types.StringPointerValue(u.Password)
	} else if d.Password.IsUnknown() {
		d.Password = types.StringNull()
	}
	d.ACLs = make([]kafkaUserACL, len(u.ACLs))
	for i, a := range u.ACLs {
		ops, ds := types.SetValueFrom(ctx, types.StringType, a.Operations)
		diags.Append(ds...)
		v := kafkaUserACL{ResourceType: types.StringValue(a.ResourceType), Operations: ops}
		if a.Name != "" {
			v.Name = types.StringValue(a.Name)
		}
		if a.Pattern != "" {
			v.Pattern = types.StringValue(a.Pattern)
		}
		d.ACLs[i] = v
	}
}

func (r *kafkaUser) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var d kafkaUserState
	resp.Diagnostics.Append(req.Plan.Get(ctx, &d)...)
	if resp.Diagnostics.HasError() {
		return
	}
	rules := d.rules(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	u, e := r.client.CreateKafkaUser(ctx, d.QueueID.ValueString(), d.Name.ValueString(), rules)
	if e != nil {
		resp.Diagnostics.AddError("Create Kafka user", e.Error())
		return
	}
	d.mapUser(ctx, u, &resp.Diagnostics)
	r.awaitActive(ctx, &d, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &d)...)
}

// Keep the ID and the create-only password when a later reconciliation fails.
func (r *kafkaUser) awaitActive(ctx context.Context, d *kafkaUserState, diags *diag.Diagnostics) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	for d.Status.ValueString() == "pending" {
		u, err := r.client.GetKafkaUser(ctx, d.QueueID.ValueString(), d.ID.ValueString())
		if err != nil {
			diags.AddError("Wait for Kafka user activation", err.Error())
			return
		}
		d.mapUser(ctx, u, diags)
		if d.Status.ValueString() != "pending" {
			break
		}
		select {
		case <-ctx.Done():
			diags.AddError("Wait for Kafka user activation", ctx.Err().Error())
			return
		case <-time.After(5 * time.Second):
		}
	}
	if d.Status.ValueString() != "active" {
		diags.AddError("Kafka user reconciliation failed", fmt.Sprintf("User status is %q. Inspect its status message before retrying.", d.Status.ValueString()))
	}
}

func (r *kafkaUser) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var d kafkaUserState
	resp.Diagnostics.Append(req.State.Get(ctx, &d)...)
	if resp.Diagnostics.HasError() {
		return
	}
	u, e := r.client.GetKafkaUser(ctx, d.QueueID.ValueString(), d.ID.ValueString())
	if client.IsNotFound(e) {
		resp.State.RemoveResource(ctx)
		return
	}
	if e != nil {
		resp.Diagnostics.AddError("Read Kafka user", e.Error())
		return
	}
	d.mapUser(ctx, u, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &d)...)
}

func (r *kafkaUser) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var d kafkaUserState
	resp.Diagnostics.Append(req.Plan.Get(ctx, &d)...)
	if resp.Diagnostics.HasError() {
		return
	}
	rules := d.rules(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	u, e := r.client.UpdateKafkaUser(ctx, d.QueueID.ValueString(), d.ID.ValueString(), rules)
	if e != nil {
		resp.Diagnostics.AddError("Update Kafka user", e.Error())
		return
	}
	d.mapUser(ctx, u, &resp.Diagnostics)
	r.awaitActive(ctx, &d, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &d)...)
}

func (r *kafkaUser) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var d kafkaUserState
	resp.Diagnostics.Append(req.State.Get(ctx, &d)...)
	if resp.Diagnostics.HasError() {
		return
	}
	q, id := d.QueueID.ValueString(), d.ID.ValueString()
	e := r.client.DeleteKafkaUser(ctx, q, id)
	if client.IsNotFound(e) {
		return
	}
	if e != nil {
		resp.Diagnostics.AddError("Delete Kafka user", e.Error())
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	for {
		u, e := r.client.GetKafkaUser(ctx, q, id)
		if client.IsNotFound(e) {
			return
		}
		if e != nil {
			resp.Diagnostics.AddError("Confirm Kafka user removal", e.Error())
			return
		}
		if u.Status == "error" {
			resp.Diagnostics.AddError("Kafka user removal failed", "Check the user status on the cluster and retry.")
			return
		}
		select {
		case <-ctx.Done():
			resp.Diagnostics.AddError("Wait for Kafka user removal", ctx.Err().Error())
			return
		case <-time.After(5 * time.Second):
		}
	}
}

func (r *kafkaUser) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	q, id, ok := strings.Cut(req.ID, "/")
	if !ok || q == "" || id == "" || strings.Contains(id, "/") {
		resp.Diagnostics.AddError("Invalid Kafka user import ID", fmt.Sprintf("Expected queue_id/user_id, received %q.", req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("queue_id"), q)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}
