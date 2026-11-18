package client

import (
	"context"
	"errors"
	"fmt"
)

func (c *Client) DatabaseHA(ctx context.Context, id string) (*DatabaseInstance, error) {
	if !ValidUUID(id) {
		return nil, errors.New("expected a database UUID")
	}
	db, err := c.GetDatabase(ctx, id)
	if err != nil {
		return nil, err
	}
	if db.ID != id {
		return nil, errors.New("database response did not match requested ID")
	}
	if db.Engine.Name != "mysql" {
		return nil, fmt.Errorf("database high availability requires MySQL, received %q", db.Engine.Name)
	}
	if db.HAEnabled == nil {
		return nil, errors.New("database response is missing ha_enabled; this API version cannot safely manage high availability")
	}
	return db, nil
}

func (c *Client) SetDatabaseHA(ctx context.Context, id string, enabled bool) error {
	db, err := c.DatabaseHA(ctx, id)
	if err != nil {
		return err
	}
	if *db.HAEnabled == enabled {
		return nil
	}
	if db.Status != "running" {
		return fmt.Errorf("database must be running to change high availability (status %q)", db.Status)
	}
	var response struct {
		Enabled *bool `json:"ha_enabled"`
	}
	if err = c.doRequest(ctx, "POST", "/database/"+id+"/high-availability", map[string]bool{"enabled": enabled}, &response); err != nil {
		return err
	}
	if response.Enabled == nil || *response.Enabled != enabled {
		return errors.New("database high availability response did not confirm requested topology")
	}
	return nil
}
