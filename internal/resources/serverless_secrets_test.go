package resources

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestServerlessSecretPatchOwnsOnlyConfiguredKeys(t *testing.T) {
	ctx := context.Background()
	t.Setenv("SERVERLESS_TEST_NEW", "fixture")
	refs := func(v map[string]string) types.Map {
		result, d := types.MapValueFrom(ctx, types.StringType, v)
		if d.HasError() {
			t.Fatal(d)
		}
		return result
	}
	prior := ServerlessResourceModel{SecretEnvironmentSources: refs(map[string]string{"OLD": "UNSET", "KEEP": "UNSET"})}
	next := ServerlessResourceModel{SecretEnvironmentSources: refs(map[string]string{"NEW": "SERVERLESS_TEST_NEW", "KEEP": "UNSET"})}
	patch, d := next.secretPatch(ctx, prior)
	if d.HasError() {
		t.Fatal(d)
	}
	if len(patch) != 2 || patch["NEW"] == nil || *patch["NEW"] != "fixture" {
		t.Fatal("missing changed secret")
	}
	if p, ok := patch["OLD"]; !ok || p != nil {
		t.Fatal("missing removal")
	}
	next.SecretEnvironmentRevision = types.Int64Value(2)
	if _, d := next.secretPatch(ctx, prior); !d.HasError() {
		t.Fatal("rotation with missing source must fail")
	}
}
