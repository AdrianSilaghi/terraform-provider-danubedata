package client

import (
	"context"
	"fmt"
)

func listAll[T any](ctx context.Context, c *Client, endpoint string) ([]T, error) {
	var all []T
	for page := 1; ; page++ {
		var r struct {
			Data       []T        `json:"data"`
			Pagination Pagination `json:"pagination"`
		}
		if err := c.doRequest(ctx, "GET", fmt.Sprintf("%s?page=%d", endpoint, page), nil, &r); err != nil {
			return nil, err
		}
		if r.Data == nil || r.Pagination.CurrentPage != page {
			return nil, fmt.Errorf("invalid %s listing response", endpoint)
		}
		all = append(all, r.Data...)
		if page >= r.Pagination.LastPage {
			return all, nil
		}
	}
}

// ListKubernetes lists the Kubernetes clusters of the project.
func (c *Client) ListKubernetes(ctx context.Context) ([]KubernetesCluster, error) {
	return listAll[KubernetesCluster](ctx, c, "/kubernetes")
}

// ListManagedApps lists the managed apps of the project.
func (c *Client) ListManagedApps(ctx context.Context) ([]ManagedApp, error) {
	return listAll[ManagedApp](ctx, c, "/apps")
}

// ListVpsVolumes lists the volumes of every VPS in the project.
func (c *Client) ListVpsVolumes(ctx context.Context) ([]VpsVolume, error) {
	return listAll[VpsVolume](ctx, c, "/volumes")
}
