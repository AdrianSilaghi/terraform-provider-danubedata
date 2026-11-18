package client

import (
	"context"
	"encoding/json"
	"errors"
)

// MonitoringKind limits requests to the two customer-owned monitoring collections.
type MonitoringKind string

const (
	UptimeCheck       MonitoringKind = "/uptime-checks"
	ResourceAlertRule MonitoringKind = "/resource-alerts/rules"
)

type MonitoringObject map[string]json.RawMessage

func (o MonitoringObject) ID() string {
	var id string
	if json.Unmarshal(o["id"], &id) != nil {
		return ""
	}
	return id
}

func (c *Client) monitoring(ctx context.Context, kind MonitoringKind, method, id, suffix string, body any) (MonitoringObject, error) {
	if kind != UptimeCheck && kind != ResourceAlertRule {
		return nil, errors.New("invalid monitoring collection")
	}
	route := string(kind)
	if method != "POST" {
		if !ValidUUID(id) {
			return nil, errors.New("invalid monitoring resource UUID")
		}
		route += "/" + id
	}
	var envelope struct {
		Check MonitoringObject `json:"check"`
		Data  MonitoringObject `json:"data"`
	}
	if err := c.doRequest(ctx, method, route+suffix, body, &envelope); err != nil {
		if kind == UptimeCheck {
			var api *APIError
			if errors.As(err, &api) {
				return nil, &APIError{StatusCode: api.StatusCode, Message: "uptime request failed; check the target, settings and permissions"}
			}
			return nil, errors.New("uptime request failed; verify API connectivity and response format")
		}
		return nil, err
	}
	if method == "DELETE" {
		return nil, nil
	}
	object := envelope.Data
	if kind == UptimeCheck {
		object = envelope.Check
	}
	if !ValidUUID(object.ID()) || (id != "" && id != object.ID()) {
		return nil, errors.New("monitoring API returned an invalid resource ID")
	}
	return object, nil
}

func (c *Client) CreateMonitoring(ctx context.Context, k MonitoringKind, body map[string]any) (MonitoringObject, error) {
	return c.monitoring(ctx, k, "POST", "", "", body)
}

func (c *Client) GetMonitoring(ctx context.Context, k MonitoringKind, id string) (MonitoringObject, error) {
	return c.monitoring(ctx, k, "GET", id, "", nil)
}

func (c *Client) UpdateMonitoring(ctx context.Context, k MonitoringKind, id string, body map[string]any) (MonitoringObject, error) {
	return c.monitoring(ctx, k, "PUT", id, "", body)
}

func (c *Client) DeleteMonitoring(ctx context.Context, k MonitoringKind, id string) error {
	_, err := c.monitoring(ctx, k, "DELETE", id, "", nil)
	return err
}

func (c *Client) SetMonitoringEnabled(ctx context.Context, k MonitoringKind, id string, wanted bool) error {
	object, err := c.GetMonitoring(ctx, k, id)
	if err != nil {
		return err
	}
	var current *bool
	if err := json.Unmarshal(object["enabled"], &current); err != nil || current == nil {
		return errors.New("monitoring response omitted enabled")
	}
	if *current == wanted {
		return nil
	}
	if k == UptimeCheck {
		object, err = c.monitoring(ctx, k, "PATCH", id, "/toggle", nil)
	} else {
		object, err = c.monitoring(ctx, k, "PATCH", id, "/enabled", map[string]bool{"enabled": wanted})
	}
	if err != nil {
		return err
	}
	current = nil
	if json.Unmarshal(object["enabled"], &current) != nil || current == nil || *current != wanted {
		return errors.New("monitoring enabled state differed from the request; refresh before retrying")
	}
	return nil
}
