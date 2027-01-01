package resources

import (
	"context"
	"fmt"
	"os"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func serverlessSecretSources(ctx context.Context, value types.Map, diags *diag.Diagnostics) map[string]string {
	var sources map[string]string
	if !value.IsNull() {
		diags.Append(value.ElementsAs(ctx, &sources, false)...)
	}
	return sources
}

func (m ServerlessResourceModel) secretPatch(ctx context.Context, prior ServerlessResourceModel) (map[string]*string, diag.Diagnostics) {
	var diags diag.Diagnostics
	next := serverlessSecretSources(ctx, m.SecretEnvironmentSources, &diags)
	old := serverlessSecretSources(ctx, prior.SecretEnvironmentSources, &diags)
	if diags.HasError() {
		return nil, diags
	}
	changes := make(map[string]*string)
	for name := range old {
		if _, ok := next[name]; !ok {
			changes[name] = nil
		}
	}
	rotate := !m.SecretEnvironmentRevision.Equal(prior.SecretEnvironmentRevision)
	for name, source := range next {
		if !rotate && source == old[name] && source != "" {
			continue
		}
		value, ok := os.LookupEnv(source)
		if !ok || source == "" {
			diags.AddError("Missing environment variable for serverless secret", fmt.Sprintf("Set the local environment variable configured for %q.", name))
			continue
		}
		changes[name] = &value
	}
	return changes, diags
}

func (m *ServerlessResourceModel) refreshSecretSources(ctx context.Context, keys []string, diags *diag.Diagnostics) {
	if m.SecretEnvironmentSources.IsNull() {
		m.SecretEnvironmentSources = types.MapNull(types.StringType)
		return
	}
	if keys == nil {
		diags.AddError("Missing serverless secret metadata", "The container response omitted secret_environment_keys. Refresh requires the current list of keys.")
		return
	}
	refs := serverlessSecretSources(ctx, m.SecretEnvironmentSources, diags)
	kept := make(map[string]string)
	for key, source := range refs {
		if slices.Contains(keys, key) {
			kept[key] = source
		}
	}
	value, d := types.MapValueFrom(ctx, types.StringType, kept)
	diags.Append(d...)
	m.SecretEnvironmentSources = value
}
