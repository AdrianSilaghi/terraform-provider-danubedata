package client

import (
	"context"
	"errors"
	"fmt"
)

type Project struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	Namespace *string `json:"registry_namespace"`
}

func (c *Client) project(ctx context.Context, method string, id int64, name string) (*Project, error) {
	target := "/projects"
	if method != "POST" {
		if id <= 0 {
			return nil, errors.New("invalid project ID")
		}
		target = fmt.Sprintf("/projects/%d", id)
	}
	var body any
	if method != "GET" {
		body = map[string]string{"name": name}
	}
	var res struct {
		Data Project `json:"data"`
	}
	if e := c.doRequest(ctx, method, target, body, &res); e != nil {
		return nil, e
	}
	if res.Data.ID <= 0 || id != 0 && res.Data.ID != id || res.Data.Name == "" {
		return nil, errors.New("project response has unexpected identity or missing name")
	}
	return &res.Data, nil
}
func (c *Client) CreateProject(ctx context.Context, name string) (*Project, error) {
	return c.project(ctx, "POST", 0, name)
}
func (c *Client) GetProject(ctx context.Context, id int64) (*Project, error) {
	return c.project(ctx, "GET", id, "")
}
func (c *Client) RenameProject(ctx context.Context, id int64, name string) (*Project, error) {
	return c.project(ctx, "PATCH", id, name)
}
func (c *Client) DeleteProject(ctx context.Context, id int64) error {
	if id <= 0 {
		return errors.New("invalid project ID")
	}
	return c.doRequest(ctx, "DELETE", fmt.Sprintf("/projects/%d", id), nil, nil)
}
