package datasources

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func readDataSource(t *testing.T, d datasource.DataSource, body map[string]string, target any) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, ok := body[r.URL.Path+"?page="+r.URL.Query().Get("page")]
		if !ok {
			t.Errorf("unexpected %s", r.URL)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(page))
	}))
	t.Cleanup(server.Close)
	ctx := context.Background()
	configured := d.(datasource.DataSourceWithConfigure)
	configured.Configure(ctx, datasource.ConfigureRequest{ProviderData: client.New(client.Config{BaseURL: server.URL})}, &datasource.ConfigureResponse{})
	var schemaResp datasource.SchemaResponse
	d.Schema(ctx, datasource.SchemaRequest{}, &schemaResp)
	// The framework hands Read a state typed by the schema.
	empty := tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil)
	resp := &datasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: empty}}
	d.Read(ctx, datasource.ReadRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	if diags := resp.State.Get(ctx, target); diags.HasError() {
		t.Fatal(diags)
	}
}

func TestInventoryDataSourcesReadEveryPage(t *testing.T) {
	var clusters struct {
		Clusters []kubernetesClusterItem `tfsdk:"clusters"`
	}
	readDataSource(t, NewKubernetesClustersDataSource(), map[string]string{
		"/kubernetes?page=1": `{"data":[{"id":"a","name":"one","status":"running","k8s_version":"1.34","ip_family":"ipv4","endpoint":"https://one","node_count":3}],"pagination":{"current_page":1,"last_page":2}}`,
		"/kubernetes?page=2": `{"data":[{"id":"b","name":"two"}],"pagination":{"current_page":2,"last_page":2}}`,
	}, &clusters)
	if len(clusters.Clusters) != 2 || clusters.Clusters[0].Version.ValueString() != "1.34" || clusters.Clusters[0].Nodes.ValueInt64() != 3 {
		t.Fatalf("clusters = %#v", clusters.Clusters)
	}

	var apps struct {
		Apps []managedAppItem `tfsdk:"apps"`
	}
	readDataSource(t, NewManagedAppsDataSource(), map[string]string{
		"/apps?page=1": `{"data":[{"id":"a","name":"blog","app_type":"wordpress","status":"running","resource_profile":"small","url":"https://blog"}],"pagination":{"current_page":1,"last_page":1}}`,
	}, &apps)
	if len(apps.Apps) != 1 || apps.Apps[0].Kind.ValueString() != "wordpress" || apps.Apps[0].URL.ValueString() != "https://blog" {
		t.Fatalf("apps = %#v", apps.Apps)
	}

	var volumes struct {
		Volumes []vpsVolumeItem `tfsdk:"volumes"`
	}
	readDataSource(t, NewVpsVolumesDataSource(), map[string]string{
		"/volumes?page=1": `{"data":[{"id":"a","name":"data","vps_instance_id":"v","size_gb":50,"status":"attached"}],"pagination":{"current_page":1,"last_page":1}}`,
	}, &volumes)
	if len(volumes.Volumes) != 1 || volumes.Volumes[0].VpsID.ValueString() != "v" || volumes.Volumes[0].Size.ValueInt64() != 50 {
		t.Fatalf("volumes = %#v", volumes.Volumes)
	}
}

func TestListDataSourcesReportDeleteProtection(t *testing.T) {
	row := `{"data":[{"id":"a","delete_protection":true},{"id":"b"}],"pagination":{"current_page":1,"last_page":1}}`
	var vps VpssDataSourceModel
	readDataSource(t, NewVpssDataSource(), map[string]string{"/vps?page=1": row}, &vps)
	var databases DatabasesDataSourceModel
	readDataSource(t, NewDatabasesDataSource(), map[string]string{"/database?page=1": row}, &databases)
	var buckets StorageBucketsDataSourceModel
	readDataSource(t, NewStorageBucketsDataSource(), map[string]string{"/storage/buckets?page=1": row}, &buckets)

	for _, pair := range [][2]types.Bool{
		{vps.Instances[0].DeleteProtection, vps.Instances[1].DeleteProtection},
		{databases.Instances[0].DeleteProtection, databases.Instances[1].DeleteProtection},
		{buckets.Buckets[0].DeleteProtection, buckets.Buckets[1].DeleteProtection},
	} {
		// An API that does not say is unknown protection, not "off".
		if !pair[0].ValueBool() || !pair[1].IsNull() {
			t.Fatalf("delete_protection = %v, %v", pair[0], pair[1])
		}
	}
}
