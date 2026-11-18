package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"reflect"
)

type bucketPolicyResource struct{ client *client.Client }
type bucketPolicyModel struct {
	Bucket     types.String `tfsdk:"bucket_id"`
	Statements types.String `tfsdk:"statements_json"`
}

func NewBucketPolicyResource() resource.Resource { return &bucketPolicyResource{} }
func (r *bucketPolicyResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_storage_bucket_policy"
}
func (r *bucketPolicyResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		var ok bool
		r.client, ok = req.ProviderData.(*client.Client)
		if !ok {
			resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("Got %T", req.ProviderData))
		}
	}
}
func (r *bucketPolicyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Description: "Owns all custom policy statements on one storage bucket, including folder grants. Platform-managed statements stay under platform control.", Attributes: map[string]schema.Attribute{
		"bucket_id":       schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		"statements_json": schema.StringAttribute{Required: true, Description: "JSON array of custom policy statements in evaluation order. Use jsonencode to construct it."},
	}}
}
func decodePolicy(s string) ([]map[string]any, error) {
	var out []map[string]any
	if err := json.Unmarshal([]byte(s), &out); err != nil || out == nil {
		return nil, fmt.Errorf("expected a JSON array of policy statements")
	}
	for _, statement := range out {
		if statement == nil {
			return nil, fmt.Errorf("each statement must be an object")
		}
	}
	return out, nil
}
func (r *bucketPolicyResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var s types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("statements_json"), &s)...)
	if !s.IsNull() && !s.IsUnknown() {
		if _, err := decodePolicy(s.ValueString()); err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("statements_json"), "Invalid policy statements", err.Error())
		}
	}
}
func (r *bucketPolicyResource) write(ctx context.Context, m bucketPolicyModel, create bool) error {
	desired, err := decodePolicy(m.Statements.ValueString())
	if err != nil {
		return err
	}
	if create {
		existing, err := r.client.BucketPolicy(ctx, m.Bucket.ValueString(), nil)
		if err != nil {
			return err
		}
		if len(existing) > 0 {
			return fmt.Errorf("bucket already has custom statements; import the policy before editing it")
		}
	}
	actual, err := r.client.BucketPolicy(ctx, m.Bucket.ValueString(), desired)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(actual, desired) {
		return fmt.Errorf("stored policy differs from the requested statements")
	}
	return nil
}
func (r *bucketPolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m bucketPolicyModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.write(ctx, m, true); err != nil {
		resp.Diagnostics.AddError("Set bucket policy", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *bucketPolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m bucketPolicyModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.write(ctx, m, false); err != nil {
		resp.Diagnostics.AddError("Update bucket policy", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *bucketPolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m bucketPolicyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	actual, err := r.client.BucketPolicy(ctx, m.Bucket.ValueString(), nil)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Read bucket policy", err.Error())
		return
	}
	stored, _ := decodePolicy(m.Statements.ValueString())
	if !reflect.DeepEqual(actual, stored) {
		data, err := json.Marshal(actual)
		if err != nil {
			resp.Diagnostics.AddError("Encode bucket policy", err.Error())
			return
		}
		m.Statements = types.StringValue(string(data))
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *bucketPolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m bucketPolicyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	_, err := r.client.BucketPolicy(ctx, m.Bucket.ValueString(), []map[string]any{})
	if err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Clear bucket policy", err.Error())
	}
}
func (r *bucketPolicyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if !client.ValidUUID(req.ID) {
		resp.Diagnostics.AddError("Invalid bucket import ID", "Use the bucket UUID.")
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("bucket_id"), req, resp)
}
