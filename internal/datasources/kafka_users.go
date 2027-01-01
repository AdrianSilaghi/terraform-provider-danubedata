package datasources

import (
	"context"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type kafkaUsers struct{ client *client.Client }

type kafkaUsersState struct {
	QueueID       types.String     `tfsdk:"queue_id"`
	Users         []kafkaUserEntry `tfsdk:"users"`
	MaxUsers      types.Int64      `tfsdk:"max_users"`
	MaxACLRules   types.Int64      `tfsdk:"max_acl_rules"`
	MaxNameLength types.Int64      `tfsdk:"max_name_length"`
}

type kafkaUserEntry struct {
	ID            types.String    `tfsdk:"id"`
	Name          types.String    `tfsdk:"name"`
	Username      types.String    `tfsdk:"username"`
	Status        types.String    `tfsdk:"status"`
	CreatedAt     types.String    `tfsdk:"created_at"`
	UpdatedAt     types.String    `tfsdk:"updated_at"`
	StatusMessage types.String    `tfsdk:"status_message"`
	ACLs          []kafkaUserRule `tfsdk:"acls"`
}

type kafkaUserRule struct {
	ResourceType types.String   `tfsdk:"resource_type"`
	Name         types.String   `tfsdk:"name"`
	Pattern      types.String   `tfsdk:"pattern"`
	Operations   []types.String `tfsdk:"operations"`
}

func NewKafkaUsersDataSource() datasource.DataSource { return &kafkaUsers{} }

func (d *kafkaUsers) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kafka_users"
}

func (d *kafkaUsers) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	text := schema.StringAttribute{Computed: true}
	limit := schema.Int64Attribute{Computed: true}
	resp.Schema = schema.Schema{Description: "Lists a Kafka queue's non-admin users, ACL rules and limits.", Attributes: map[string]schema.Attribute{
		"queue_id":        schema.StringAttribute{Required: true},
		"max_users":       limit,
		"max_name_length": limit,
		"max_acl_rules":   limit,
		"users": schema.ListNestedAttribute{Computed: true, NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"id":             text,
			"name":           text,
			"username":       text,
			"status":         text,
			"status_message": text, "created_at": text, "updated_at": text,
			"acls": schema.ListNestedAttribute{Computed: true, NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
				"resource_type": text,
				"name":          text,
				"pattern":       text,
				"operations":    schema.ListAttribute{Computed: true, ElementType: types.StringType},
			}}},
		}}},
	}}
}

func (d *kafkaUsers) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	var ok bool
	d.client, ok = req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Invalid provider configuration", "Expected DanubeData client.")
	}
}

func (d *kafkaUsers) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state kafkaUsersState
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	page, e := d.client.ListKafkaUsers(ctx, state.QueueID.ValueString())
	if e != nil {
		resp.Diagnostics.AddError("List Kafka users", e.Error())
		return
	}
	state.MaxUsers = types.Int64Value(page.Meta.MaxUsers)
	state.MaxNameLength = types.Int64Value(page.Meta.MaxNameLength)
	state.MaxACLRules = types.Int64Value(page.Meta.MaxACLRules)
	state.Users = make([]kafkaUserEntry, len(page.Data))
	for i, u := range page.Data {
		v := kafkaUserEntry{ID: types.StringValue(u.ID), Name: types.StringValue(u.Name), Username: types.StringValue(u.Username), Status: types.StringValue(u.Status), CreatedAt: types.StringPointerValue(u.CreatedAt), UpdatedAt: types.StringPointerValue(u.UpdatedAt), StatusMessage: types.StringPointerValue(u.StatusMessage), ACLs: make([]kafkaUserRule, len(u.ACLs))}
		for j, r := range u.ACLs {
			rule := kafkaUserRule{ResourceType: types.StringValue(r.ResourceType), Operations: make([]types.String, len(r.Operations))}
			if r.Name != "" {
				rule.Name = types.StringValue(r.Name)
			}
			if r.Pattern != "" {
				rule.Pattern = types.StringValue(r.Pattern)
			}
			for k, op := range r.Operations {
				rule.Operations[k] = types.StringValue(op)
			}
			v.ACLs[j] = rule
		}
		state.Users[i] = v
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
