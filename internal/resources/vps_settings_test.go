package resources

import (
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"testing"
)

func TestVpsSettingsReadbackAndPartialWrite(t *testing.T) {
	initial := VpsResourceModel{AutoStart: types.BoolUnknown(), BackupEnabled: types.BoolValue(false)}
	cfg := initial.switches()
	if cfg.AutoStart != nil || cfg.BackupEnabled == nil || *cfg.BackupEnabled || cfg.MonitoringEnabled != nil {
		t.Fatalf("incorrect partial request: %+v", cfg)
	}
	enabled := true
	(&VpsResource{}).mapVpsToState(&client.VpsInstance{Configuration: &client.VpsConfiguration{AutoStart: &enabled}, AutomatedSnapshotsEnabled: &enabled}, &initial)
	if !initial.AutoStart.ValueBool() || !initial.AutomatedSnapshotsEnabled.ValueBool() || !initial.BackupEnabled.IsNull() {
		t.Fatalf("settings were not refreshed")
	}
}
