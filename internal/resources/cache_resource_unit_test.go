package resources

import (
	"encoding/json"
	"testing"

	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestMapCacheToState_PreservesParameterGroupIDWhenAbsent(t *testing.T) {
	r := &CacheResource{}
	data := &CacheResourceModel{
		ParameterGroupID: types.StringValue("pg-123"),
	}
	cache := &client.CacheInstance{
		ID:               "cache-1",
		Name:             "my-cache",
		Status:           "running",
		Provider:         client.CacheProvider{ID: 1, Name: "Redis", Type: "redis"},
		ParameterGroupID: nil,
	}

	r.mapCacheToState(cache, data)

	if data.ParameterGroupID.IsNull() {
		t.Fatal("ParameterGroupID = null, want preserved value pg-123")
	}
	if data.ParameterGroupID.ValueString() != "pg-123" {
		t.Errorf("ParameterGroupID = %v, want pg-123", data.ParameterGroupID.ValueString())
	}
}

func TestMapCacheToState_UpdatesParameterGroupIDWhenPresent(t *testing.T) {
	r := &CacheResource{}
	data := &CacheResourceModel{
		ParameterGroupID: types.StringValue("pg-old"),
	}
	newID := json.Number("123")
	cache := &client.CacheInstance{
		ID:               "cache-1",
		Name:             "my-cache",
		Status:           "running",
		Provider:         client.CacheProvider{ID: 1, Name: "Redis", Type: "redis"},
		ParameterGroupID: &newID,
	}

	r.mapCacheToState(cache, data)

	if data.ParameterGroupID.ValueString() != "123" {
		t.Errorf("ParameterGroupID = %v, want 123", data.ParameterGroupID.ValueString())
	}
}

func TestMapCacheToState_ProviderPrefersType(t *testing.T) {
	r := &CacheResource{}
	data := &CacheResourceModel{}
	cache := &client.CacheInstance{
		ID:       "cache-1",
		Name:     "my-cache",
		Status:   "running",
		Provider: client.CacheProvider{ID: 1, Name: "Redis", Type: "redis"},
	}

	r.mapCacheToState(cache, data)

	if data.CacheProvider.ValueString() != "redis" {
		t.Errorf("CacheProvider = %v, want redis", data.CacheProvider.ValueString())
	}
}

func TestMapCacheToState_ProviderFallsBackToLowercasedName(t *testing.T) {
	r := &CacheResource{}
	data := &CacheResourceModel{}
	cache := &client.CacheInstance{
		ID:       "cache-1",
		Name:     "my-cache",
		Status:   "running",
		Provider: client.CacheProvider{ID: 1, Name: "Redis"},
	}

	r.mapCacheToState(cache, data)

	if data.CacheProvider.ValueString() != "redis" {
		t.Errorf("CacheProvider = %v, want redis (lowercased fallback)", data.CacheProvider.ValueString())
	}
}

func TestCacheSettingsRefresh(t *testing.T) {
	data := CacheResourceModel{ParameterGroupID: types.StringValue("42"), Configuration: types.MapValueMust(types.StringType, map[string]attr.Value{"timeout": types.StringValue("4"), "custom": types.StringValue("retained")})}
	enabled := true
	cache := client.CacheInstance{ReadableConfigurationKeys: []string{"timeout", "databases"}, Configuration: map[string]string{"databases": "12"}, AutomatedSnapshotsEnabled: &enabled}
	(&CacheResource{}).mapCacheToState(&cache, &data)
	values := data.Configuration.Elements()
	if !data.ParameterGroupID.IsNull() || !data.AutomatedSnapshotsEnabled.ValueBool() || values["timeout"] != nil || len(values) != 2 || !values["databases"].Equal(types.StringValue("12")) || !values["custom"].Equal(types.StringValue("retained")) {
		t.Fatalf("incorrect refreshed settings: %+v", data)
	}
	imported := CacheResourceModel{}
	(&CacheResource{}).mapCacheToState(&cache, &imported)
	if len(imported.Configuration.Elements()) != 1 || !imported.Configuration.Elements()["databases"].Equal(types.StringValue("12")) {
		t.Fatalf("incorrect import settings: %v", imported.Configuration)
	}
}
