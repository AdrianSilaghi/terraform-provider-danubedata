package client

import (
	"context"
	"fmt"
	"time"
)

type FloatingIP struct {
	ID                string            `json:"id"`
	Name              string            `json:"name"`
	Labels            map[string]string `json:"labels"`
	Version           int64             `json:"ip_version"`
	Address           string            `json:"ip_address"`
	Datacenter        string            `json:"datacenter"`
	Status            string            `json:"status"`
	Desired           *string           `json:"desired_vps_instance_id"`
	Applied           *string           `json:"applied_vps_instance_id"`
	Generation        *int64            `json:"generation"`
	AppliedGeneration *int64            `json:"applied_generation"`
	Primary           bool              `json:"is_primary"`
	CanRelease        bool              `json:"can_release"`
	Error             *string           `json:"error_message"`
}

func (c *Client) floatingIP(ctx context.Context, method, id, suffix string, data any) (*FloatingIP, error) {
	p := "/floating-ips"
	if id != "" {
		if !ValidUUID(id) {
			return nil, fmt.Errorf("invalid floating IP ID")
		}
		p += "/" + id
	} else if method != "POST" || suffix != "" {
		return nil, fmt.Errorf("floating IP ID required")
	}
	var out struct {
		Data *FloatingIP `json:"data"`
	}
	if err := c.doRequest(ctx, method, p+suffix, data, &out); err != nil {
		return nil, err
	}
	f := out.Data
	if f == nil || !ValidUUID(f.ID) || (id != "" && id != f.ID) || f.Generation == nil || f.AppliedGeneration == nil {
		return nil, fmt.Errorf("incomplete floating IP response")
	}
	return f, nil
}
func (c *Client) GetFloatingIP(ctx context.Context, id string) (*FloatingIP, error) {
	return c.floatingIP(ctx, "GET", id, "", nil)
}
func (c *Client) ReserveFloatingIP(ctx context.Context, name, dc string, version int64, labels map[string]string) (*FloatingIP, error) {
	return c.floatingIP(ctx, "POST", "", "", map[string]any{"name": name, "labels": labels, "datacenter": dc, "ip_version": version})
}
func (c *Client) UpdateFloatingIP(ctx context.Context, id, name string, labels map[string]string) (*FloatingIP, error) {
	return c.floatingIP(ctx, "PUT", id, "", map[string]any{"name": name, "labels": labels})
}
func (c *Client) ReleaseFloatingIP(ctx context.Context, f *FloatingIP) error {
	_, err := c.floatingIP(ctx, "DELETE", f.ID, "", map[string]any{"expected_generation": *f.Generation})
	return err
}
func (c *Client) AssignFloatingIP(ctx context.Context, f *FloatingIP, target string) (*FloatingIP, error) {
	body := map[string]any{"expected_generation": *f.Generation}
	suffix := "/unassign"
	if target != "" {
		if !ValidUUID(target) {
			return nil, fmt.Errorf("invalid VPS ID")
		}
		body["vps_instance_id"] = target
		suffix = "/assign"
	}
	return c.floatingIP(ctx, "POST", f.ID, suffix, body)
}
func (f *FloatingIP) AssignedTo(target string) bool { return f.Desired != nil && *f.Desired == target }
func (f *FloatingIP) AppliedTo(target string) bool  { return f.Applied != nil && *f.Applied == target }
func (c *Client) WaitFloatingIP(ctx context.Context, f *FloatingIP, target string, release bool) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	for {
		cur, err := c.GetFloatingIP(ctx, f.ID)
		if release && IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if *cur.Generation != *f.Generation {
			return fmt.Errorf("floating IP generation changed during reconciliation")
		}
		if cur.Status == "error" || cur.Error != nil {
			return fmt.Errorf("floating IP reconciliation failed; inspect its status")
		}
		if release && cur.Status != "releasing" {
			return fmt.Errorf("floating IP release stopped in %s", cur.Status)
		}
		if !release && *cur.Generation == *cur.AppliedGeneration {
			if target != "" && cur.Status == "attached" && cur.AssignedTo(target) && cur.AppliedTo(target) {
				return nil
			}
			if target == "" && cur.Status == "reserved" && cur.Desired == nil && cur.Applied == nil {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(5 * time.Second):
		}
	}
}
