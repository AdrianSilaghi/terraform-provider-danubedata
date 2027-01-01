package client

import (
	"context"
	"fmt"
)

type deleteProtectionRequest struct {
	Enabled bool `json:"enabled"`
}

// SetVpsDeleteProtection turns delete protection of a VPS on or off.
func (c *Client) SetVpsDeleteProtection(ctx context.Context, id string, enabled bool) error {
	return c.doRequest(ctx, "PUT", fmt.Sprintf("/vps/%s/delete-protection", id), deleteProtectionRequest{enabled}, nil)
}

// SetDatabaseDeleteProtection turns delete protection of a database instance on or off.
func (c *Client) SetDatabaseDeleteProtection(ctx context.Context, id string, enabled bool) error {
	return c.doRequest(ctx, "PUT", fmt.Sprintf("/database/%s/delete-protection", id), deleteProtectionRequest{enabled}, nil)
}

// SetStorageBucketDeleteProtection turns delete protection of a storage bucket on or off.
func (c *Client) SetStorageBucketDeleteProtection(ctx context.Context, id string, enabled bool) error {
	return c.doRequest(ctx, "PUT", fmt.Sprintf("/storage/buckets/%s/delete-protection", id), deleteProtectionRequest{enabled}, nil)
}
