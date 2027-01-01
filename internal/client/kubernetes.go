package client

import (
	"context"
	"fmt"
	"regexp"
	"time"
)

type KubernetesPool struct {
	Name   string `json:"name"`
	Plan   string `json:"plan"`
	Count  int64  `json:"count"`
	Status string `json:"status,omitempty"`
}
type KubernetesCluster struct {
	ID       string           `json:"id"`
	Name     string           `json:"name"`
	Version  string           `json:"k8s_version"`
	Family   string           `json:"ip_family"`
	Status   string           `json:"status"`
	Endpoint string           `json:"endpoint"`
	Nodes    int64            `json:"node_count"`
	Pools    []KubernetesPool `json:"pools"`
}
type KubernetesCreate struct {
	Name    string           `json:"name"`
	Version string           `json:"k8s_version"`
	Family  string           `json:"ip_family,omitempty"`
	Pools   []KubernetesPool `json:"pools"`
}

func (c *Client) CreateKubernetes(ctx context.Context, in KubernetesCreate) (*KubernetesCluster, error) {
	var capabilities struct {
		PoolDetails bool `json:"pool_details_available"`
	}
	if err := c.doRequest(ctx, "GET", "/kubernetes?per_page=1", nil, &capabilities); err != nil {
		return nil, err
	}
	if !capabilities.PoolDetails {
		return nil, fmt.Errorf("cluster creation requires the pool-readback API release")
	}
	var out struct {
		Data KubernetesCluster `json:"data"`
	}
	if err := c.doRequest(ctx, "POST", "/kubernetes", in, &out); err != nil {
		return nil, err
	}
	if !ValidUUID(out.Data.ID) {
		return nil, fmt.Errorf("create cluster returned invalid cluster ID")
	}
	return &out.Data, nil
}
func (c *Client) GetKubernetes(ctx context.Context, id string) (*KubernetesCluster, error) {
	var out struct {
		Data KubernetesCluster `json:"data"`
	}
	if !ValidUUID(id) {
		return nil, fmt.Errorf("invalid cluster UUID")
	}
	if err := c.doRequest(ctx, "GET", "/kubernetes/"+id, nil, &out); err != nil {
		return nil, err
	}
	if out.Data.ID != id || out.Data.Pools == nil {
		return nil, fmt.Errorf("cluster response missing expected identity or pools; the pool-readback API release is required")
	}
	return &out.Data, nil
}
func (c KubernetesCluster) Pool(name string) *KubernetesPool {
	for _, pool := range c.Pools {
		if pool.Name == name {
			return &pool
		}
	}
	return nil
}

var poolName = regexp.MustCompile("^[a-z0-9][-a-z0-9]{0,18}[a-z0-9]$")

func (c *Client) ChangeKubernetesPool(ctx context.Context, id, action string, p KubernetesPool) error {
	if !ValidUUID(id) || !poolName.MatchString(p.Name) {
		return fmt.Errorf("invalid cluster UUID or pool name")
	}
	route := "/kubernetes/" + id
	switch action {
	case "create":
		if _, err := c.GetKubernetes(ctx, id); err != nil {
			return err
		}
		return c.doRequest(ctx, "POST", route+"/pools", p, nil)
	case "scale":
		return c.doRequest(ctx, "POST", route+"/scale", map[string]any{"pool": p.Name, "count": p.Count}, nil)
	case "delete":
		return c.doRequest(ctx, "DELETE", route+"/pools/"+p.Name, nil, nil)
	}
	return fmt.Errorf("unknown pool action")
}
func (c *Client) DeleteKubernetes(ctx context.Context, id string) error {
	if !ValidUUID(id) {
		return fmt.Errorf("invalid cluster UUID")
	}
	return c.doRequest(ctx, "DELETE", "/kubernetes/"+id, nil, nil)
}

// An empty name waits for cluster deletion. Zero count waits for pool deletion.
func (c *Client) WaitKubernetes(ctx context.Context, id, name string, count int64) (*KubernetesCluster, error) {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Minute)
	defer cancel()
	for {
		q, e := c.GetKubernetes(ctx, id)
		if IsNotFound(e) && (name == "" || count == 0) {
			return nil, nil
		}
		if e != nil {
			return nil, e
		}
		if q.Status == "error" {
			return nil, fmt.Errorf("cluster %s entered error state", id)
		}
		if name != "" {
			p := q.Pool(name)
			if p == nil && count == 0 {
				return q, nil
			}
			if p != nil && p.Status == "error" {
				return nil, fmt.Errorf("pool %s entered error state", name)
			}
			if p != nil && q.Status == "running" && p.Status == "running" && p.Count == count {
				return q, nil
			}
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(5 * time.Second):
		}
	}
}
