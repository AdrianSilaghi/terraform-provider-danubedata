package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"time"
)

type Queue struct {
	ID            string          `json:"id"`
	Name          string          `json:"name"`
	Broker        string          `json:"provider"`
	Version       string          `json:"version"`
	Profile       string          `json:"resource_profile"`
	Datacenter    string          `json:"datacenter"`
	Brokers       int64           `json:"broker_count"`
	Status        string          `json:"status"`
	Configuration json.RawMessage `json:"configuration"`
	Snapshots     bool            `json:"automated_snapshots_enabled"`
}
type QueueCreate struct {
	Name       string `json:"name"`
	Broker     string `json:"provider"`
	Profile    string `json:"resource_profile"`
	Version    string `json:"version,omitempty"`
	Datacenter string `json:"datacenter,omitempty"`
	Brokers    int64  `json:"broker_count,omitempty"`
}
type QueueUpdate struct {
	Profile       string          `json:"resource_profile,omitempty"`
	Configuration json.RawMessage `json:"configuration,omitempty"`
	Snapshots     *bool           `json:"automated_snapshots_enabled,omitempty"`
}
type queueResponse struct {
	Instance *Queue `json:"instance"`
	Details  struct {
		Operation struct {
			Terminal bool   `json:"terminal"`
			State    string `json:"state"`
		} `json:"operation"`
	} `json:"status_details"`
}

func (c *Client) queueRequest(ctx context.Context, method, id string, body any) (*queueResponse, error) {
	endpoint := "/queue"
	if method != "POST" {
		if !ValidUUID(id) {
			return nil, fmt.Errorf("invalid queue UUID")
		}
		endpoint += "/" + id
	}
	var out queueResponse
	if err := c.doRequest(ctx, method, endpoint, body, &out); err != nil {
		return nil, err
	}
	if out.Instance == nil || !ValidUUID(out.Instance.ID) || (id != "" && out.Instance.ID != id) {
		return nil, fmt.Errorf("invalid queue instance in API response")
	}
	return &out, nil
}
func (c *Client) CreateQueue(ctx context.Context, req QueueCreate) (*Queue, error) {
	r, e := c.queueRequest(ctx, "POST", "", req)
	if e != nil {
		return nil, e
	}
	return r.Instance, nil
}
func (c *Client) GetQueue(ctx context.Context, id string) (*Queue, error) {
	r, e := c.queueRequest(ctx, "GET", id, nil)
	if e != nil {
		return nil, e
	}
	return r.Instance, nil
}
func (c *Client) UpdateQueue(ctx context.Context, id string, req QueueUpdate) (*Queue, error) {
	r, e := c.queueRequest(ctx, "PUT", id, req)
	if e != nil {
		return nil, e
	}
	return r.Instance, nil
}
func (c *Client) WaitQueue(ctx context.Context, id, target string) (*Queue, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	for {
		r, err := c.queueRequest(ctx, "GET", id, nil)
		if err != nil {
			if target == "deleted" && IsNotFound(err) {
				return nil, nil
			}
			return nil, err
		}
		op := r.Details.Operation
		if op.State == "" {
			return nil, fmt.Errorf("queue %s response missing operation state", id)
		}
		if op.Terminal && op.State != "succeeded" {
			return nil, fmt.Errorf("queue %s operation %s", id, op.State)
		}
		if op.Terminal && op.State == "succeeded" && r.Instance.Status == target {
			return r.Instance, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(5 * time.Second):
		}
	}
}
func (c *Client) DeleteQueue(ctx context.Context, id string) error {
	q, e := c.GetQueue(ctx, id)
	if IsNotFound(e) {
		return nil
	}
	if e != nil {
		return e
	}
	if q.Status != "destroying" {
		if e = c.doRequest(ctx, "DELETE", "/queue/"+id, nil, nil); e != nil {
			if IsNotFound(e) {
				return nil
			}
			return e
		}
	}
	_, e = c.WaitQueue(ctx, id, "deleted")
	return e
}
func (c *Client) ListQueues(ctx context.Context, broker string) ([]Queue, error) {
	var all []Queue
	for page := 1; ; page++ {
		var r struct {
			Data       []Queue    `json:"data"`
			Pagination Pagination `json:"pagination"`
		}
		ep := fmt.Sprintf("/queue?page=%d", page)
		if broker != "" {
			ep += "&provider=" + url.QueryEscape(broker)
		}
		if e := c.doRequest(ctx, "GET", ep, nil, &r); e != nil {
			return nil, e
		}
		if r.Data == nil || r.Pagination.CurrentPage != page {
			return nil, fmt.Errorf("invalid queue listing response")
		}
		all = append(all, r.Data...)
		if page >= r.Pagination.LastPage {
			return all, nil
		}
	}
}
