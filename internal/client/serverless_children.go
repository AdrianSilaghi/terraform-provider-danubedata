package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

func serverlessChildRequest(ctx context.Context, c *Client, method, parent, collection, id string, body, result any) error {
	if !ValidUUID(parent) || (method != http.MethodPost && !ValidUUID(id)) {
		return fmt.Errorf("invalid serverless container or child UUID")
	}
	endpoint := "/serverless/" + parent + "/" + collection
	if id != "" {
		endpoint += "/" + id
	}
	err := c.doRequest(ctx, method, endpoint, body, result)
	if e, ok := err.(*APIError); ok {
		var env struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		_ = json.Unmarshal([]byte(e.Message), &env)
		if env.Error.Code == "serverless.runs_not_enabled" {
			return fmt.Errorf("scheduled runs are disabled for this account")
		}
		return &APIError{StatusCode: e.StatusCode, Message: "serverless " + collection + " request failed"}
	}
	return err
}

type ServerlessScheduleSettings struct {
	Name           string   `json:"name"`
	CronExpression string   `json:"cron_expression"`
	Timezone       string   `json:"timezone"`
	TimeoutSeconds int64    `json:"timeout_seconds"`
	Enabled        bool     `json:"enabled"`
	Command        []string `json:"command"`
	ImageTag       *string  `json:"image_tag"`
}
type ServerlessSchedule struct {
	ID string `json:"id"`
	ServerlessScheduleSettings
}

func (c *Client) schedule(ctx context.Context, method, parent, id string, body any) (*ServerlessSchedule, error) {
	var env struct {
		Data *ServerlessSchedule `json:"data"`
	}
	if err := serverlessChildRequest(ctx, c, method, parent, "schedules", id, body, &env); err != nil {
		return nil, err
	}
	if env.Data == nil || !ValidUUID(env.Data.ID) || (id != "" && env.Data.ID != id) {
		return nil, fmt.Errorf("schedule response missing expected identity")
	}
	return env.Data, nil
}
func (c *Client) CreateServerlessSchedule(ctx context.Context, parent string, s ServerlessScheduleSettings) (*ServerlessSchedule, error) {
	return c.schedule(ctx, http.MethodPost, parent, "", s)
}
func (c *Client) GetServerlessSchedule(ctx context.Context, parent, id string) (*ServerlessSchedule, error) {
	return c.schedule(ctx, http.MethodGet, parent, id, nil)
}
func (c *Client) UpdateServerlessSchedule(ctx context.Context, parent, id string, s ServerlessScheduleSettings) (*ServerlessSchedule, error) {
	return c.schedule(ctx, http.MethodPut, parent, id, s)
}
func (c *Client) DeleteServerlessSchedule(ctx context.Context, parent, id string) error {
	return serverlessChildRequest(ctx, c, http.MethodDelete, parent, "schedules", id, nil, nil)
}

type ServerlessVolumeSpec struct {
	SizeGB    int64  `json:"size_gb"`
	MountPath string `json:"mount_path"`
}

type ServerlessVolume struct {
	ID        string `json:"id"`
	SizeGB    int64  `json:"size_gb"`
	MountPath string `json:"mount_path"`
	Status    string `json:"status"`
}
type ServerlessVolumeBackup struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	VolumeID *string `json:"volume_id"`
	Status   string  `json:"status"`
}

func serverlessVolumeRequest[T any](ctx context.Context, c *Client, method, parent, collection, id string, body any) (*T, error) {
	var env struct {
		Data *T `json:"data"`
	}
	if err := serverlessChildRequest(ctx, c, method, parent, collection, id, body, &env); err != nil {
		return nil, err
	}
	if env.Data == nil {
		return nil, fmt.Errorf("missing %s response", collection)
	}
	var actualID, status string
	switch d := any(env.Data).(type) {
	case *ServerlessVolume:
		actualID, status = d.ID, d.Status
	case *ServerlessVolumeBackup:
		actualID, status = d.ID, d.Status
	}
	if !ValidUUID(actualID) || status == "" || (id != "" && id != actualID) {
		return nil, fmt.Errorf("invalid %s response identity or status", collection)
	}
	return env.Data, nil
}
func (c *Client) CreateServerlessVolume(ctx context.Context, parent string, size int64, mount string) (*ServerlessVolume, error) {
	return serverlessVolumeRequest[ServerlessVolume](ctx, c, http.MethodPost, parent, "volumes", "", ServerlessVolumeSpec{SizeGB: size, MountPath: mount})
}
func (c *Client) GetServerlessVolume(ctx context.Context, parent, id string) (*ServerlessVolume, error) {
	return serverlessVolumeRequest[ServerlessVolume](ctx, c, http.MethodGet, parent, "volumes", id, nil)
}
func (c *Client) GrowServerlessVolume(ctx context.Context, parent, id string, size int64) (*ServerlessVolume, error) {
	return serverlessVolumeRequest[ServerlessVolume](ctx, c, http.MethodPut, parent, "volumes", id, map[string]int64{"size_gb": size})
}
func (c *Client) MoveServerlessVolume(ctx context.Context, parent, id, mount string) (*ServerlessVolume, error) {
	return serverlessVolumeRequest[ServerlessVolume](ctx, c, http.MethodPut, parent, "volumes", id, map[string]string{"mount_path": mount})
}
func (c *Client) DeleteServerlessVolume(ctx context.Context, parent, id string) error {
	_, err := serverlessVolumeRequest[ServerlessVolume](ctx, c, http.MethodDelete, parent, "volumes", id, nil)
	return err
}

func (c *Client) CreateServerlessVolumeBackup(ctx context.Context, parent string, name *string) (*ServerlessVolumeBackup, error) {
	return serverlessVolumeRequest[ServerlessVolumeBackup](ctx, c, http.MethodPost, parent, "volume-backups", "", struct {
		Name *string `json:"name,omitempty"`
	}{name})
}
func (c *Client) GetServerlessVolumeBackup(ctx context.Context, parent, id string) (*ServerlessVolumeBackup, error) {
	return serverlessVolumeRequest[ServerlessVolumeBackup](ctx, c, http.MethodGet, parent, "volume-backups", id, nil)
}
func (c *Client) DeleteServerlessVolumeBackup(ctx context.Context, parent, id string) error {
	_, err := serverlessVolumeRequest[ServerlessVolumeBackup](ctx, c, http.MethodDelete, parent, "volume-backups", id, nil)
	return err
}
