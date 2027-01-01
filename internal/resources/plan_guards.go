package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// plansReplacement runs the attributes' own plan modifiers: a resource-level ModifyPlan is not told
// which of them asked for a replacement.
func plansReplacement(ctx context.Context, req resource.ModifyPlanRequest) bool {
	current, ok := req.State.Schema.(schema.Schema)
	if !ok {
		return false
	}
	for name, attribute := range current.Attributes {
		p := path.Root(name)
		switch a := attribute.(type) {
		case schema.StringAttribute:
			var config, state, plan types.String
			if req.Config.GetAttribute(ctx, p, &config).HasError() || req.State.GetAttribute(ctx, p, &state).HasError() || req.Plan.GetAttribute(ctx, p, &plan).HasError() {
				continue
			}
			for _, modifier := range a.PlanModifiers {
				out := &planmodifier.StringResponse{PlanValue: plan}
				modifier.PlanModifyString(ctx, planmodifier.StringRequest{Path: p, Config: req.Config, ConfigValue: config, Plan: req.Plan, PlanValue: plan, State: req.State, StateValue: state}, out)
				if out.RequiresReplace {
					return true
				}
			}
		case schema.BoolAttribute:
			var config, state, plan types.Bool
			if req.Config.GetAttribute(ctx, p, &config).HasError() || req.State.GetAttribute(ctx, p, &state).HasError() || req.Plan.GetAttribute(ctx, p, &plan).HasError() {
				continue
			}
			for _, modifier := range a.PlanModifiers {
				out := &planmodifier.BoolResponse{PlanValue: plan}
				modifier.PlanModifyBool(ctx, planmodifier.BoolRequest{Path: p, Config: req.Config, ConfigValue: config, Plan: req.Plan, PlanValue: plan, State: req.State, StateValue: state}, out)
				if out.RequiresReplace {
					return true
				}
			}
		case schema.Int64Attribute:
			var config, state, plan types.Int64
			if req.Config.GetAttribute(ctx, p, &config).HasError() || req.State.GetAttribute(ctx, p, &state).HasError() || req.Plan.GetAttribute(ctx, p, &plan).HasError() {
				continue
			}
			for _, modifier := range a.PlanModifiers {
				out := &planmodifier.Int64Response{PlanValue: plan}
				modifier.PlanModifyInt64(ctx, planmodifier.Int64Request{Path: p, Config: req.Config, ConfigValue: config, Plan: req.Plan, PlanValue: plan, State: req.State, StateValue: state}, out)
				if out.RequiresReplace {
					return true
				}
			}
		}
	}
	return false
}

// refuseProtectedRemoval fails the plan that would destroy a protected resource. Terraform destroys
// dependents (volumes, replicas, snapshots) first, so the API's refusal would come after they are gone.
// shortcut: Terraform does not ask about a tainted or `-replace` replacement, so those still remove
// dependents before the API refuses; only an API-side check on the dependents would cover them.
func refuseProtectedRemoval(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() {
		return
	}
	var protected types.Bool
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("delete_protection"), &protected)...)
	if !protected.ValueBool() || (!req.Plan.Raw.IsNull() && !plansReplacement(ctx, req)) {
		return
	}
	resp.Diagnostics.AddError("Delete protection is on",
		"This plan would delete or replace a protected resource, so nothing was changed. Set delete_protection = false, apply that on its own, then run this again.")
}

// versionSetAtCreate refuses a version change. The platform upgrades a running instance in place, so a
// replacement would only delete its data. A new value is accepted once the instance already runs it.
func versionSetAtCreate(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, running func(context.Context, string) (string, error)) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	var wanted, have, id types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("version"), &wanted)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("version"), &have)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("id"), &id)...)
	// An unknown value is checked again at apply, once Terraform knows it.
	if wanted.IsNull() || wanted.IsUnknown() || wanted.Equal(have) || plansReplacement(ctx, req) {
		return
	}
	now, err := running(ctx, id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read the running version", err.Error())
		return
	}
	if now == wanted.ValueString() {
		return
	}
	resp.Diagnostics.AddAttributeError(path.Root("version"), "The version cannot be changed here", fmt.Sprintf(
		"Terraform sets the version only when it creates the instance, and this one runs %s. Upgrade it in the console, then set version to what it runs or remove it. Nothing was changed.", now))
}

// withTimeout bounds one operation by the resource's timeouts block, else by def.
func withTimeout(ctx context.Context, get func(context.Context, time.Duration) (time.Duration, diag.Diagnostics), def time.Duration, diags *diag.Diagnostics) (context.Context, context.CancelFunc) {
	limit, d := get(ctx, def)
	diags.Append(d...)
	return context.WithTimeout(ctx, limit)
}

func timeoutBlocks(ctx context.Context, opts timeouts.Opts) map[string]schema.Block {
	return map[string]schema.Block{"timeouts": timeouts.Block(ctx, opts)}
}
