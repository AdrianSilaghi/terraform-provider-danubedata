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

type appCatalog struct{ client *client.Client }

func NewManagedAppCatalogDataSource() datasource.DataSource { return &appCatalog{} }
func (d *appCatalog) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_managed_app_catalog"
}
func (d *appCatalog) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData != nil {
		var ok bool
		d.client, ok = req.ProviderData.(*client.Client)
		if !ok {
			resp.Diagnostics.AddError("Unexpected app catalog client", fmt.Sprintf("Got %T", req.ProviderData))
		}
	}
}
func (d *appCatalog) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{"app_type": schema.StringAttribute{Required: true}, "versions": schema.MapAttribute{Computed: true, ElementType: types.BoolType, Description: "Published versions. A true value marks the default."}, "resource_profiles": schema.MapAttribute{Computed: true, ElementType: types.BoolType, Description: "Resource profile slugs and whether they are currently available."}}}
}
func (d *appCatalog) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var kind string
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("app_type"), &kind)...)
	if resp.Diagnostics.HasError() {
		return
	}
	v, e := d.client.GetManagedAppCatalog(ctx, kind)
	if e != nil {
		resp.Diagnostics.AddError("Read managed app catalog", e.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("app_type"), kind)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("versions"), v.Versions)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("resource_profiles"), v.Profiles)...)
}
