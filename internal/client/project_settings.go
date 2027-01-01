package client

import (
	"context"
	"errors"
	"fmt"
)

type Webhook struct {
	URL     *string `json:"webhook_url"`
	Enabled *bool   `json:"webhook_enabled"`
	Secret  *string `json:"webhook_secret"`
}

func (c *Client) checkSettingsTeam(team int64) error {
	if team <= 0 || c.teamID != team {
		return fmt.Errorf("configure the provider team_id to match resource project_id %d", team)
	}
	return nil
}

// Settings responses can contain signing secrets and callback URLs with tokens.
func settingsError(err error) error {
	var api *APIError
	if errors.As(err, &api) {
		return fmt.Errorf("settings request failed (HTTP %d)", api.StatusCode)
	}
	return errors.New("settings request failed; verify API connectivity and response format")
}

func (c *Client) GetWebhook(ctx context.Context, team int64) (*Webhook, error) {
	if err := c.checkSettingsTeam(team); err != nil {
		return nil, err
	}
	var result Webhook
	if err := c.doRequest(ctx, "GET", "/webhooks/config", nil, &result); err != nil {
		return nil, settingsError(err)
	}
	if result.Enabled == nil {
		return nil, errors.New("incomplete webhook configuration response")
	}
	return &result, nil
}
func (c *Client) SetWebhook(ctx context.Context, team int64, url string, enabled bool) (*Webhook, error) {
	if err := c.checkSettingsTeam(team); err != nil {
		return nil, err
	}
	var result Webhook
	if err := c.doRequest(ctx, "PUT", "/webhooks/config", map[string]any{"webhook_url": url, "webhook_enabled": enabled}, &result); err != nil {
		return nil, settingsError(err)
	}
	if result.Enabled == nil || result.URL == nil || *result.URL != url || *result.Enabled != enabled {
		return nil, errors.New("server returned unexpected webhook configuration; refresh before retrying")
	}
	return &result, nil
}

type Preference struct {
	Category string `json:"category"`
	Channel  string `json:"channel"`
	Enabled  bool   `json:"enabled"`
	Digest   string `json:"digest_frequency"`
}

func (c *Client) GetPreference(ctx context.Context, team, user int64, category, channel string) (*Preference, error) {
	if err := c.checkSettingsTeam(team); err != nil {
		return nil, err
	}
	var result struct {
		User    int64        `json:"user_id"`
		Project int64        `json:"project_id"`
		Prefs   []Preference `json:"preferences"`
	}
	if err := c.doRequest(ctx, "GET", "/notification-preferences", nil, &result); err != nil {
		return nil, settingsError(err)
	}
	if user <= 0 || result.User != user || result.Project != team {
		return nil, errors.New("the API must confirm the configured project and user before managing notification preferences")
	}
	for _, p := range result.Prefs {
		if p.Category == category && p.Channel == channel {
			return &p, nil
		}
	}
	return nil, errors.New("notification category or channel is unavailable")
}
func (c *Client) SetPreference(ctx context.Context, team, user int64, p Preference) error {
	if _, err := c.GetPreference(ctx, team, user, p.Category, p.Channel); err != nil {
		return err
	}
	if err := c.doRequest(ctx, "PUT", "/notification-preferences", map[string]any{"preferences": []Preference{p}}, nil); err != nil {
		return settingsError(err)
	}
	return nil
}
