package client

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type VpsConfiguration struct {
	AutoStart         *bool `json:"auto_start,omitempty"`
	MonitoringEnabled *bool `json:"monitoring_enabled,omitempty"`
}

// VpsInstance represents a VPS instance from the API
type VpsInstance struct {
	Configuration             *VpsConfiguration `json:"configuration,omitempty"`
	AutomatedSnapshotsEnabled *bool             `json:"automated_snapshots_enabled,omitempty"`
	ID                        string            `json:"id"`
	Name                      string            `json:"name"`
	Status                    string            `json:"status"`
	StatusLabel               string            `json:"status_label"`
	ResourceProfile           string            `json:"resource_profile"`
	CPUAllocationType         string            `json:"cpu_allocation_type"`
	CPUPlatform               string            `json:"cpu_platform"`
	NetworkTier               string            `json:"network_tier"`
	CPUCores                  int               `json:"cpu_cores"`
	MemorySizeGB              int               `json:"memory_size_gb"`
	StorageSizeGB             int               `json:"storage_size_gb"`
	Image                     string            `json:"image"`
	Datacenter                string            `json:"datacenter"`
	Node                      *string           `json:"node"`
	PublicIP                  *string           `json:"public_ip"`
	PrivateIP                 *string           `json:"private_ip"`
	IPv6Address               *string           `json:"ipv6_address"`
	VNCAccessURL              *string           `json:"vnc_access_url"`
	MonthlyCostCents          int               `json:"monthly_cost_cents"`
	MonthlyCost               float64           `json:"monthly_cost_dollars"`
	DeployedAt                *string           `json:"deployed_at"`
	CreatedAt                 string            `json:"created_at"`
	UpdatedAt                 string            `json:"updated_at"`
	TeamID                    int               `json:"team_id"`
	UserID                    int               `json:"user_id"`
	SSHKeyID                  *int64            `json:"ssh_key_id"`
	PrimaryIPv4FloatingIPID   *string           `json:"primary_ipv4_floating_ip_id"`
	PrimaryIPv6FloatingIPID   *string           `json:"primary_ipv6_floating_ip_id"`
	CanBeStarted              bool              `json:"can_be_started"`
	CanBeStopped              bool              `json:"can_be_stopped"`
	CanBeRebooted             bool              `json:"can_be_rebooted"`
	CanBeDestroyed            bool              `json:"can_be_destroyed"`
	DeleteProtection          *bool             `json:"delete_protection"`
	// Set while a delete is waiting to be erased.
	DeleteAfter *string `json:"delete_after"`
}

// CreateVpsRequest represents a request to create a VPS
type CreateVpsRequest struct {
	Configuration             *VpsConfiguration `json:"configuration,omitempty"`
	AutomatedSnapshotsEnabled *bool             `json:"automated_snapshots_enabled,omitempty"`
	MarketplaceAppID          *int64            `json:"marketplace_app_id,omitempty"`
	Name                      string            `json:"name"`
	ResourceProfile           string            `json:"resource_profile,omitempty"`
	CPUAllocationType         string            `json:"cpu_allocation_type,omitempty"`
	CPUPlatform               string            `json:"cpu_platform"`
	NetworkTier               string            `json:"network_tier,omitempty"`
	Image                     string            `json:"image"`
	Datacenter                string            `json:"datacenter"`
	NetworkStack              string            `json:"network_stack,omitempty"`
	AuthMethod                string            `json:"auth_method"`
	SSHKeyID                  *int64            `json:"ssh_key_id,omitempty"`
	PrimaryIPv4FloatingIPID   *string           `json:"primary_ipv4_floating_ip_id,omitempty"`
	PrimaryIPv6FloatingIPID   *string           `json:"primary_ipv6_floating_ip_id,omitempty"`
	Password                  *string           `json:"password,omitempty"`
	PasswordConfirm           *string           `json:"password_confirmation,omitempty"`
	CustomCloudInit           *string           `json:"custom_cloud_init,omitempty"`
	DeleteProtection          *bool             `json:"delete_protection,omitempty"`
}

// UpdateVpsRequest represents a request to update a VPS.
type UpdateVpsRequest struct {
	Configuration             *VpsConfiguration `json:"configuration,omitempty"`
	AutomatedSnapshotsEnabled *bool             `json:"automated_snapshots_enabled,omitempty"`
	ResourceProfile           string            `json:"resource_profile,omitempty"`
	CPUAllocationType         string            `json:"cpu_allocation_type,omitempty"`
}

// VpsImage represents an available VPS image
type VpsImage struct {
	ID          string      `json:"id"`
	Image       string      `json:"image"`
	Label       string      `json:"label"`
	Description string      `json:"description"`
	Distro      string      `json:"distro"`
	Version     interface{} `json:"version"` // Can be string or number from PHP
	Family      *string     `json:"family"`
	DefaultUser string      `json:"default_user"`
}

// GetVersion returns the version as a string regardless of JSON type
func (v *VpsImage) GetVersion() string {
	switch val := v.Version.(type) {
	case string:
		return val
	case float64:
		// JSON numbers are decoded as float64
		if val == float64(int(val)) {
			return fmt.Sprintf("%d", int(val))
		}
		return fmt.Sprintf("%g", val)
	default:
		return fmt.Sprintf("%v", val)
	}
}

type createVpsResponse struct {
	Message         string      `json:"message"`
	Instance        VpsInstance `json:"instance"`
	FirewallCreated bool        `json:"firewall_created"`
}

type showVpsResponse struct {
	Instance       VpsInstance        `json:"instance"`
	ConnectionInfo *vpsConnectionInfo `json:"connection_info"`
}

// vpsConnectionInfo mirrors the show endpoint's connection_info object. Only
// private_ip is consumed: it is the only field here not already present at
// the top level of VpsInstanceResource.
type vpsConnectionInfo struct {
	PrivateIP *string `json:"private_ip"`
}

type statusVpsResponse struct {
	Status      string `json:"status"`
	StatusLabel string `json:"status_label"`
}

type listImagesResponse struct {
	Images []VpsImage `json:"images"`
}

type listVpsResponse struct {
	Data       []VpsInstance `json:"data"`
	Pagination Pagination    `json:"pagination"`
}

// CreateVps creates a new VPS instance
func (c *Client) CreateVps(ctx context.Context, req CreateVpsRequest) (*VpsInstance, error) {
	var resp createVpsResponse
	if err := c.doRequest(ctx, "POST", "/vps", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Instance, nil
}

// GetVps retrieves a VPS instance by ID
func (c *Client) GetVps(ctx context.Context, id string) (*VpsInstance, error) {
	var resp showVpsResponse
	if err := c.doRequest(ctx, "GET", fmt.Sprintf("/vps/%s", id), nil, &resp); err != nil {
		return nil, err
	}
	if id == "" || resp.Instance.ID != id {
		return nil, fmt.Errorf("unexpected VPS instance identity")
	}
	if resp.ConnectionInfo != nil {
		resp.Instance.PrivateIP = resp.ConnectionInfo.PrivateIP
	}
	return &resp.Instance, nil
}

// UpdateVps updates a VPS instance
func (c *Client) UpdateVps(ctx context.Context, id string, req UpdateVpsRequest) (*VpsInstance, error) {
	var resp showVpsResponse
	if err := c.doRequest(ctx, "PUT", fmt.Sprintf("/vps/%s", id), req, &resp); err != nil {
		return nil, err
	}
	return &resp.Instance, nil
}

// DeleteVps deletes a VPS instance. permanent=true skips the delete recovery window: destroy waits
// for a 404 and may recreate under the same name, which a held delete would break.
func (c *Client) DeleteVps(ctx context.Context, id string) error {
	return c.doRequest(ctx, "DELETE", fmt.Sprintf("/vps/%s?permanent=true", id), nil, nil)
}

// StartVps starts a VPS instance
func (c *Client) StartVps(ctx context.Context, id string) error {
	return c.doRequest(ctx, "POST", fmt.Sprintf("/vps/%s/start", id), nil, nil)
}

// StopVps stops a VPS instance
func (c *Client) StopVps(ctx context.Context, id string) error {
	return c.doRequest(ctx, "POST", fmt.Sprintf("/vps/%s/stop", id), nil, nil)
}

// RebootVps reboots a VPS instance
func (c *Client) RebootVps(ctx context.Context, id string) error {
	return c.doRequest(ctx, "POST", fmt.Sprintf("/vps/%s/reboot", id), nil, nil)
}

// ReinstallVpsRequest represents a request to reinstall a VPS
type ReinstallVpsRequest struct {
	Image           string  `json:"image"`
	CustomCloudInit *string `json:"custom_cloud_init,omitempty"`
}

// ReinstallVps reinstalls a VPS with a new OS image
func (c *Client) ReinstallVps(ctx context.Context, id string, req ReinstallVpsRequest) error {
	return c.doRequest(ctx, "POST", fmt.Sprintf("/vps/%s/reinstall", id), req, nil)
}

// GetVpsStatus gets the current status of a VPS instance
func (c *Client) GetVpsStatus(ctx context.Context, id string) (string, error) {
	var resp statusVpsResponse
	if err := c.doRequest(ctx, "GET", fmt.Sprintf("/vps/%s/status", id), nil, &resp); err != nil {
		return "", err
	}
	return resp.Status, nil
}

// VpsPassword represents the credential bundle for a VPS instance.
type VpsPassword struct {
	Password string  `json:"password"`
	Username string  `json:"username"`
	PublicIP *string `json:"public_ip"`
}

// GetVpsPassword retrieves the root password for a VPS instance.
func (c *Client) GetVpsPassword(ctx context.Context, id string) (*VpsPassword, error) {
	var resp VpsPassword
	if err := c.doRequest(ctx, "GET", fmt.Sprintf("/vps/%s/password", id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListVpsImages lists all available VPS images
func (c *Client) ListVpsImages(ctx context.Context) ([]VpsImage, error) {
	var resp listImagesResponse
	if err := c.doRequest(ctx, "GET", "/vps/images", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Images, nil
}

// ListVps lists all VPS instances (handles pagination automatically)
func (c *Client) ListVps(ctx context.Context) ([]VpsInstance, error) {
	var allInstances []VpsInstance
	page := 1

	for {
		var resp listVpsResponse
		if err := c.doRequest(ctx, "GET", fmt.Sprintf("/vps?page=%d", page), nil, &resp); err != nil {
			return nil, err
		}
		allInstances = append(allInstances, resp.Data...)

		if page >= resp.Pagination.LastPage || len(resp.Data) == 0 {
			break
		}
		page++
	}
	return allInstances, nil
}

// WaitForVpsStatus waits for a VPS to reach a target status
func (c *Client) WaitForVpsStatus(ctx context.Context, id string, targetStatus string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(polling(ctx), timeout)
	defer cancel()
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	// Check immediately before waiting
	status, err := c.GetVpsStatus(ctx, id)
	if err != nil {
		if IsNotFound(err) && targetStatus == "deleted" {
			return nil
		}
		return fmt.Errorf("error checking VPS status: %w", err)
	}
	status = strings.ToLower(status)
	if status == targetStatus {
		return nil
	}
	if status == "error" {
		return fmt.Errorf("VPS %s entered error state", id)
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			status, err := c.GetVpsStatus(ctx, id)
			if err != nil {
				if IsNotFound(err) && targetStatus == "deleted" {
					return nil
				}
				return fmt.Errorf("error checking VPS status: %w", err)
			}

			status = strings.ToLower(status)
			if status == targetStatus {
				return nil
			}

			if status == "error" {
				return fmt.Errorf("VPS %s entered error state", id)
			}
		}
	}
}

// WaitForVpsDeletion waits for a VPS to be deleted
func (c *Client) WaitForVpsDeletion(ctx context.Context, id string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(polling(ctx), timeout)
	defer cancel()
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	tick := time.After(0)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick:
			tick = ticker.C

			_, err := c.GetVps(ctx, id)
			if err != nil {
				if IsNotFound(err) {
					return nil
				}
				return fmt.Errorf("error checking VPS: %w", err)
			}
		}
	}
}
