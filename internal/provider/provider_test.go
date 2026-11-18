package provider

import (
	"context"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
)

// TestProvider_HasResources verifies the provider has the expected resources
func TestProvider_HasResources(t *testing.T) {
	p := New("test")()

	resp := &provider.MetadataResponse{}
	p.Metadata(context.Background(), provider.MetadataRequest{}, resp)

	if resp.TypeName != "danubedata" {
		t.Errorf("expected provider type name 'danubedata', got %s", resp.TypeName)
	}
}

// Compare published type names against the registered schemas, including accidental duplicates.
func TestProvider_DocumentedTypes(t *testing.T) {
	ctx := context.Background()
	p := New("test")()
	for _, kind := range []string{"resources", "data-sources"} {
		names := map[string]bool{}
		add := func(name string) {
			if names[name] {
				t.Errorf("duplicate %s %s", kind, name)
			}
			names[name] = true
		}
		if kind == "resources" {
			for _, f := range p.Resources(ctx) {
				var r resource.MetadataResponse
				f().Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "danubedata"}, &r)
				add(r.TypeName)
			}
		} else {
			for _, f := range p.DataSources(ctx) {
				var r datasource.MetadataResponse
				f().Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "danubedata"}, &r)
				add(r.TypeName)
			}
		}
		entries, err := os.ReadDir(filepath.Join("..", "..", "docs", kind))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
				continue
			}
			n := "danubedata_" + strings.TrimSuffix(e.Name(), ".md")
			if !names[n] {
				t.Errorf("documented %s missing from %s", n, kind)
			}
			delete(names, n)
		}
		for n := range names {
			t.Errorf("%s lacks %s documentation", n, kind)
		}
	}
}
