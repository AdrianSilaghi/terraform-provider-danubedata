package client

import (
	"context"
	"fmt"
	"time"
)

type ManagedAppCreate struct {
	Name      string `json:"name"`
	Kind      string `json:"app_type"`
	Subdomain string `json:"subdomain"`
	Profile   string `json:"resource_profile"`
	DC        string `json:"datacenter"`
	Version   string `json:"version,omitempty"`
	Admin     string `json:"admin_user,omitempty"`
}
type ManagedApp struct {
	ManagedAppCreate
	ID      string `json:"id"`
	Status  string `json:"status"`
	URL     string `json:"url"`
	Details struct {
		Operation struct {
			Terminal bool   `json:"terminal"`
			State    string `json:"state"`
		} `json:"operation"`
	} `json:"status_details"`
}

func (c *Client) managedApp(ctx context.Context, method, id string, in any) (*ManagedApp, error) {
	ep := "/apps"
	if method != "POST" {
		if !ValidUUID(id) {
			return nil, fmt.Errorf("invalid app UUID")
		}
		ep += "/" + id
	}
	var out struct {
		Instance *ManagedApp `json:"instance"`
	}
	if err := c.doRequest(ctx, method, ep, in, &out); err != nil {
		return nil, err
	}
	if out.Instance == nil || !ValidUUID(out.Instance.ID) || (id != "" && id != out.Instance.ID) {
		return nil, fmt.Errorf("invalid app instance in response")
	}
	return out.Instance, nil
}
func (c *Client) CreateManagedApp(ctx context.Context, in ManagedAppCreate) (*ManagedApp, error) {
	return c.managedApp(ctx, "POST", "", in)
}
func (c *Client) GetManagedApp(ctx context.Context, id string) (*ManagedApp, error) {
	return c.managedApp(ctx, "GET", id, nil)
}
func (c *Client) UpdateManagedApp(ctx context.Context, id, profile string) (*ManagedApp, error) {
	return c.managedApp(ctx, "PUT", id, map[string]string{"resource_profile": profile})
}
func (c *Client) DeleteManagedApp(ctx context.Context, id string) error {
	q, e := c.GetManagedApp(ctx, id)
	if IsNotFound(e) {
		return nil
	}
	if e != nil {
		return e
	}
	if q.Status != "destroying" {
		if e = c.doRequest(ctx, "DELETE", "/apps/"+id, nil, nil); e != nil {
			if IsNotFound(e) {
				return nil
			}
			return e
		}
	}
	_, e = c.WaitManagedApp(ctx, id, true)
	return e
}
func (c *Client) WaitManagedApp(ctx context.Context, id string, deleted bool) (*ManagedApp, error) {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Minute)
	defer cancel()
	for {
		q, e := c.GetManagedApp(ctx, id)
		if deleted && IsNotFound(e) {
			return nil, nil
		}
		if e != nil {
			return nil, e
		}
		op := q.Details.Operation
		if op.State == "" {
			return nil, fmt.Errorf("app response missing operation status")
		}
		if op.Terminal && op.State != "succeeded" {
			return nil, fmt.Errorf("app %s operation %s", id, op.State)
		}
		if !deleted && op.Terminal && op.State == "succeeded" && q.Status == "running" {
			return q, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(5 * time.Second):
		}
	}
}
