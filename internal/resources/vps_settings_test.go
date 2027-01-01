package resources

import (
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"testing"
)

func TestVpsSettingsReadbackAndPartialWrite(t *testing.T) {
	initial := VpsResourceModel{AutoStart: types.BoolUnknown(), MonitoringEnabled: types.BoolValue(false)}
	cfg := initial.switches()
	if cfg.AutoStart != nil || cfg.MonitoringEnabled == nil || *cfg.MonitoringEnabled {
		t.Fatalf("incorrect partial request: %+v", cfg)
	}
	enabled := true
	(&VpsResource{}).mapVpsToState(&client.VpsInstance{Configuration: &client.VpsConfiguration{AutoStart: &enabled}, AutomatedSnapshotsEnabled: &enabled}, &initial)
	if !initial.AutoStart.ValueBool() || !initial.AutomatedSnapshotsEnabled.ValueBool() || !initial.MonitoringEnabled.IsNull() {
		t.Fatalf("settings were not refreshed")
	}
}
