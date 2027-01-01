package client

import (
	"context"
	"encoding/json"
	"fmt"
)

type ManagedAppCatalog struct {
	Versions map[string]bool
	Profiles map[string]bool
}

func (c *Client) GetManagedAppCatalog(ctx context.Context, kind string) (*ManagedAppCatalog, error) {
	var r struct {
		Data []struct {
			Kind     string          `json:"app_type"`
			Versions json.RawMessage `json:"versions"`
			Profiles []struct {
				Slug      string `json:"slug"`
				Available *bool  `json:"available"`
			} `json:"resource_profiles"`
		} `json:"data"`
	}
	if err := c.doRequest(ctx, "GET", "/apps/catalog", nil, &r); err != nil {
		return nil, err
	}
	for _, row := range r.Data {
		if row.Kind != kind {
			continue
		}
		out := &ManagedAppCatalog{Versions: map[string]bool{}, Profiles: map[string]bool{}}
		var versions map[string]struct {
			Default bool `json:"default"`
		}
		// An empty PHP associative array is serialized as [].
		if string(row.Versions) != "[]" {
			if err := json.Unmarshal(row.Versions, &versions); err != nil || versions == nil {
				return nil, fmt.Errorf("invalid versions in app catalog")
			}
		}
		for v, info := range versions {
			out.Versions[v] = info.Default
		}
		if row.Profiles == nil {
			return nil, fmt.Errorf("missing resource profiles in app catalog")
		}
		for _, profile := range row.Profiles {
			if profile.Slug == "" || profile.Available == nil {
				return nil, fmt.Errorf("missing profile slug or availability in app catalog")
			}
			out.Profiles[profile.Slug] = *profile.Available
		}
		return out, nil
	}
	return nil, fmt.Errorf("app type %q is absent from the catalog", kind)
}
