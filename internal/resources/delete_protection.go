package resources

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// No default: a configuration that does not mention the switch must not turn off one set in the console.
func deleteProtectionAttribute(refuses string) schema.BoolAttribute {
	return schema.BoolAttribute{
		Description:   "While true, DanubeData refuses " + refuses + ". Leaving it out keeps the current setting; set false, and apply, before destroying or replacing.",
		Optional:      true,
		Computed:      true,
		PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
	}
}

func mapDeleteProtection(api *bool, state *types.Bool) {
	if api != nil || state.IsUnknown() {
		*state = types.BoolPointerValue(api)
	}
}

// requireDeleteProtection reports an API that ignored delete_protection on create, and clears it from state.
func requireDeleteProtection(wanted bool, api *bool, state *types.Bool, id string) error {
	if !wanted || (api != nil && *api) {
		return nil
	}
	*state = types.BoolNull()
	return fmt.Errorf("%s was created, but delete protection is not on: this API does not support delete_protection. Run `terraform untaint` on it before applying again, or the next apply destroys it and creates it anew", id)
}

// changeDeleteProtection calls set when the plan holds a known value that differs from state.
func changeDeleteProtection(ctx context.Context, plan, state types.Bool, id string, set func(context.Context, string, bool) error) error {
	if plan.IsUnknown() || plan.IsNull() || plan.Equal(state) {
		return nil
	}
	return set(ctx, id, plan.ValueBool())
}
