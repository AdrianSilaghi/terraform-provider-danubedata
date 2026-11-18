package client

import (
	"context"
	"errors"
	"fmt"
)

type RegistryKey struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Scope     string  `json:"scope"`
	Username  string  `json:"username"`
	ExpiresAt *string `json:"expires_at"`
	RevokedAt *string `json:"revoked_at"`
}

func (k RegistryKey) valid() bool {
	return ValidUUID(k.ID) && k.Name != "" && k.Username != "" && (k.Scope == "pull" || k.Scope == "push_pull")
}
func (c *Client) CreateRegistryKey(ctx context.Context, team int64, name, scope string, expiry *string) (*RegistryKey, string, error) {
	if e := c.checkSettingsTeam(team); e != nil {
		return nil, "", e
	}
	var out struct {
		Key   RegistryKey `json:"key"`
		Token string      `json:"token"`
	}
	body := map[string]any{"name": name, "scope": scope}
	if expiry != nil {
		body["expires_at"] = *expiry
	}
	if e := c.doRequest(ctx, "POST", "/registry/access-keys", body, &out); e != nil {
		return nil, "", settingsError(e)
	}
	if !out.Key.valid() || out.Token == "" || out.Key.Name != name || out.Key.Scope != scope {
		return nil, "", errors.New("unexpected registry credential response; inspect project keys before retrying")
	}
	return &out.Key, out.Token, nil
}
func (c *Client) FindRegistryKey(ctx context.Context, team int64, id string) (*RegistryKey, error) {
	if e := c.checkSettingsTeam(team); e != nil {
		return nil, e
	}
	if !ValidUUID(id) {
		return nil, errors.New("invalid registry key UUID")
	}
	for page := 1; ; page++ {
		var out struct {
			Data       []RegistryKey `json:"data"`
			Pagination Pagination    `json:"pagination"`
		}
		if e := c.doRequest(ctx, "GET", fmt.Sprintf("/registry/access-keys?per_page=200&page=%d", page), nil, &out); e != nil {
			return nil, settingsError(e)
		}
		if out.Data == nil || out.Pagination.CurrentPage != page || out.Pagination.LastPage < page {
			return nil, errors.New("incomplete registry key list")
		}
		for _, k := range out.Data {
			if !k.valid() {
				return nil, errors.New("incomplete registry key metadata")
			}
			if k.ID == id {
				return &k, nil
			}
		}
		if page == out.Pagination.LastPage {
			return nil, &NotFoundError{Resource: "registry key", ID: id}
		}
	}
}
func (c *Client) RevokeRegistryKey(ctx context.Context, team int64, id string) error {
	if e := c.checkSettingsTeam(team); e != nil {
		return e
	}
	if !ValidUUID(id) {
		return errors.New("invalid registry key UUID")
	}
	var out struct {
		Data RegistryKey `json:"data"`
	}
	if e := c.doRequest(ctx, "DELETE", "/registry/access-keys/"+id, nil, &out); e != nil {
		if IsNotFound(e) {
			return nil
		}
		return settingsError(e)
	}
	if out.Data.ID != id || out.Data.RevokedAt == nil {
		return errors.New("registry did not confirm revocation")
	}
	return nil
}
