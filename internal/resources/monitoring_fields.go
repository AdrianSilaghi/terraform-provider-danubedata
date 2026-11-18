package resources

import (
	"encoding/json"
	"fmt"
	"math/big"

	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type monitorField struct {
	kind                          string
	required, immutable, nullable bool
}

func uptimeFields() map[string]monitorField {
	fields := map[string]monitorField{
		"id":                    {kind: "string"},
		"name":                  {kind: "string", required: true},
		"url":                   {kind: "string", required: true},
		"method":                {kind: "string"},
		"expected_status":       {kind: "string"},
		"body_keyword":          {kind: "string", nullable: true},
		"notification_channels": {kind: "set"},
	}
	for _, n := range []string{"interval_seconds", "timeout_seconds", "failure_threshold", "ssl_expiry_threshold_days"} {
		fields[n] = monitorField{kind: "int"}
	}
	for _, n := range []string{"enabled", "follow_redirects", "verify_tls", "check_ssl_expiry", "notify_on_recovery"} {
		fields[n] = monitorField{kind: "bool"}
	}
	return fields
}

func ruleFields() map[string]monitorField {
	return map[string]monitorField{
		"id":                    {kind: "string"},
		"resource_type":         {kind: "string", required: true, immutable: true},
		"resource_id":           {kind: "string", required: true, immutable: true},
		"selector":              {kind: "map", immutable: true, nullable: true},
		"signal_key":            {kind: "string", required: true, immutable: true},
		"comparison_operator":   {kind: "string", required: true},
		"threshold_value":       {kind: "number", required: true},
		"duration_minutes":      {kind: "int"},
		"name":                  {kind: "string", nullable: true},
		"description":           {kind: "string", nullable: true},
		"notification_channels": {kind: "set"},
		"severity":              {kind: "string"},
		"enabled":               {kind: "bool"},
	}
}

func (f monitorField) attribute(key string) schema.Attribute {
	optional := !f.required
	computed := optional && !f.nullable
	if key == "id" {
		return schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}
	}
	switch f.kind {
	case "string":
		a := schema.StringAttribute{Required: f.required, Optional: optional, Computed: computed, Sensitive: key == "url" || key == "body_keyword"}
		if f.immutable {
			a.PlanModifiers = []planmodifier.String{stringplanmodifier.RequiresReplace()}
		}
		return a
	case "number":
		return schema.NumberAttribute{Required: true}
	case "bool":
		return schema.BoolAttribute{Optional: true, Computed: true}
	case "int":
		return schema.Int64Attribute{Optional: true, Computed: true}
	case "set":
		return schema.SetAttribute{ElementType: types.StringType, Optional: true, Computed: true}
	case "map":
		return schema.MapAttribute{ElementType: types.StringType, Optional: true, Validators: []validator.Map{mapvalidator.SizeAtLeast(1)}, PlanModifiers: []planmodifier.Map{mapplanmodifier.RequiresReplace()}}
	default:
		panic("unknown monitoring field")
	}
}

func (f monitorField) decode(raw json.RawMessage) (attr.Value, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("field missing")
	}
	switch f.kind {
	case "string":
		var v *string
		err := json.Unmarshal(raw, &v)
		return types.StringPointerValue(v), err
	case "bool":
		var v *bool
		err := json.Unmarshal(raw, &v)
		return types.BoolPointerValue(v), err
	case "int":
		var v *int64
		err := json.Unmarshal(raw, &v)
		return types.Int64PointerValue(v), err
	case "number":
		var v json.Number
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, err
		}
		n, _, err := big.ParseFloat(v.String(), 10, 512, big.ToNearestEven)
		if err != nil {
			return nil, err
		}
		return types.NumberValue(n), nil
	case "set":
		var v []string
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, err
		}
		if v == nil {
			return types.SetNull(types.StringType), nil
		}
		values := make([]attr.Value, 0, len(v))
		for _, s := range v {
			values = append(values, types.StringValue(s))
		}
		return types.SetValueMust(types.StringType, values), nil
	case "map":
		var v map[string]string
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, err
		}
		if v == nil {
			return types.MapNull(types.StringType), nil
		}
		values := map[string]attr.Value{}
		for k, s := range v {
			values[k] = types.StringValue(s)
		}
		return types.MapValueMust(types.StringType, values), nil
	}
	return nil, fmt.Errorf("unknown monitoring field type")
}

func monitoringValue(v attr.Value) (any, error) {
	if v.IsUnknown() {
		return nil, fmt.Errorf("unknown value during apply")
	}
	if v.IsNull() {
		return nil, nil
	}
	switch x := v.(type) {
	case types.String:
		return x.ValueString(), nil
	case types.Bool:
		return x.ValueBool(), nil
	case types.Int64:
		return x.ValueInt64(), nil
	case types.Number:
		// Laravel accepts numeric strings. Quoting here preserves fractions wider
		// than PHP's native double before the service normalizes its DECIMAL(24,6).
		return x.ValueBigFloat().Text('f', -1), nil
	case types.Map:
		m := map[string]string{}
		for k, v := range x.Elements() {
			s := v.(types.String)
			if s.IsUnknown() || s.IsNull() {
				return nil, fmt.Errorf("invalid selector value")
			}
			m[k] = s.ValueString()
		}
		return m, nil
	case types.Set:
		l := []string{}
		for _, v := range x.Elements() {
			s := v.(types.String)
			if s.IsUnknown() || s.IsNull() {
				return nil, fmt.Errorf("invalid channel")
			}
			l = append(l, s.ValueString())
		}
		return l, nil
	}
	return nil, fmt.Errorf("unsupported monitoring value")
}
