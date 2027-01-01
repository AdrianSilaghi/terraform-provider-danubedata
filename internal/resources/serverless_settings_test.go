package resources

import (
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestServerlessSettingsSendExplicitZeroAndFalse(t *testing.T) {
	old := ServerlessResourceModel{InitialScale: types.Int64Value(2), AutoDeploy: types.BoolValue(true), Description: types.StringValue("old")}
	next := ServerlessResourceModel{InitialScale: types.Int64Value(0), AutoDeploy: types.BoolValue(false), Description: types.StringUnknown()}
	got, err := json.Marshal(next.settingsChanges(old))
	if err != nil {
		t.Fatal(err)
	}
	var values map[string]any
	if err := json.Unmarshal(got, &values); err != nil {
		t.Fatal(err)
	}
	if len(values) != 2 || values["initial_scale"] != float64(0) || values["auto_deploy"] != false {
		t.Fatalf("unexpected patch %s", got)
	}
}

func TestServerlessVolumeAtFirstRollout(t *testing.T) {
	config := ServerlessResourceModel{InitialVolumeSizeGB: types.Int64Value(8), InitialVolumeMountPath: types.StringValue("/data")}
	payload, err := json.Marshal(config.initialVolume())
	if err != nil || string(payload) != `{"size_gb":8,"mount_path":"/data"}` {
		t.Fatalf("initial volume payload %s, err %v", payload, err)
	}
	if (ServerlessResourceModel{}).initialVolume() != nil {
		t.Fatal("unconfigured volume must be omitted")
	}
}
