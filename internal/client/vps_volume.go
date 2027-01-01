package client

import (
	"context"
	"fmt"
	"regexp"
	"time"
)

var uuidPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func ValidUUID(id string) bool { return uuidPattern.MatchString(id) }

type VpsVolume struct {
	ID     string `json:"id"`
	VpsID  string `json:"vps_instance_id"`
	Name   string `json:"name"`
	Size   int64  `json:"size_gb"`
	Status string `json:"status"`
	// Why the last resize failed; the volume goes back to "attached" then.
	FailureReason string `json:"failure_reason"`
}

func (c *Client) vpsVolume(ctx context.Context, method, parent, id string, body any) (*VpsVolume, error) {
	if !ValidUUID(parent) {
		return nil, fmt.Errorf("invalid VPS ID")
	}
	endpoint := "/vps/" + parent + "/volumes"
	if id != "" {
		if !ValidUUID(id) {
			return nil, fmt.Errorf("invalid volume ID")
		}
		endpoint += "/" + id
	} else if method != "POST" {
		return nil, fmt.Errorf("volume ID required")
	}
	if method == "DELETE" {
		return nil, c.doRequest(ctx, method, endpoint, nil, nil)
	}
	var envelope struct {
		Volume VpsVolume `json:"volume"`
	}
	if err := c.doRequest(ctx, method, endpoint, body, &envelope); err != nil {
		return nil, err
	}
	v := envelope.Volume
	if !ValidUUID(v.ID) || (id != "" && v.ID != id) || v.VpsID != parent {
		return nil, fmt.Errorf("volume response has unexpected ID or VPS parent")
	}
	return &v, nil
}
func (c *Client) CreateVpsVolume(ctx context.Context, parent, name string, size int64) (*VpsVolume, error) {
	return c.vpsVolume(ctx, "POST", parent, "", map[string]any{"name": name, "size_gb": size})
}
func (c *Client) ReadVpsVolume(ctx context.Context, parent, id string) (*VpsVolume, error) {
	return c.vpsVolume(ctx, "GET", parent, id, nil)
}
func (c *Client) ResizeVpsVolume(ctx context.Context, parent, id string, size int64) (*VpsVolume, error) {
	return c.vpsVolume(ctx, "PUT", parent, id, map[string]any{"size_gb": size})
}
func (c *Client) DeleteVpsVolume(ctx context.Context, parent, id string) error {
	_, err := c.vpsVolume(ctx, "DELETE", parent, id, nil)
	return err
}

// A zero target size waits for confirmed absence after deletion.
func (c *Client) WaitVpsVolume(ctx context.Context, parent, id string, size int64) (*VpsVolume, error) {
	ctx, cancel := waitContext(ctx, 30*time.Minute)
	defer cancel()
	for first := true; ; first = false {
		v, err := c.ReadVpsVolume(ctx, parent, id)
		if size == 0 && IsNotFound(err) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		if v.Status == "failed" {
			return nil, fmt.Errorf("volume %s reported failed", id)
		}
		if size > 0 && v.Status == "attached" && v.Size == size {
			return v, nil
		}
		// An accepted resize is "resizing" until its job ends, so "attached" at another size is a failure.
		// Not on the first read: a lagging replica may still show the reason of an earlier resize.
		if !first && size > 0 && v.Status == "attached" && v.FailureReason != "" {
			return nil, fmt.Errorf("volume %s is still %d GB: %s", id, v.Size, v.FailureReason)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(pollInterval):
		}
	}
}
