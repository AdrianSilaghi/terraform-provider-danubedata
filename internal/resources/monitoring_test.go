package resources

import (
	"encoding/json"
	"math/big"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestMonitoringValues(t *testing.T) {
	fields := ruleFields()
	threshold, err := fields["threshold_value"].decode(json.RawMessage(`"90.500000"`))
	if err != nil || !threshold.Equal(types.NumberValue(big.NewFloat(90.5))) {
		t.Fatalf("decimal readback %v %v", threshold, err)
	}
	precise, err := fields["threshold_value"].decode(json.RawMessage(`"9007199254740993.125000"`))
	if err != nil {
		t.Fatal(err)
	}
	n, err := monitoringValue(precise)
	if err != nil || n.(string) != "9007199254740993.125" {
		t.Fatalf("lost threshold precision: %v %v", n, err)
	}
	scope, err := fields["selector"].decode(json.RawMessage(`{"interface":"eth0"}`))
	if err != nil {
		t.Fatal(err)
	}
	payload, err := monitoringValue(scope)
	if err != nil || payload.(map[string]string)["interface"] != "eth0" {
		t.Fatalf("selector %v %v", payload, err)
	}
	if _, err := fields["duration_minutes"].decode(json.RawMessage(`"oops"`)); err == nil {
		t.Fatal("invalid response accepted")
	}
}
