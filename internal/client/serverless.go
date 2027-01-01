package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type environmentVariables map[string]string

func (v *environmentVariables) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if string(data) == "[]" || string(data) == "null" {
		*v = nil
		return nil
	}
	return json.Unmarshal(data, (*map[string]string)(v))
}

type serverlessMonthlyCost float64

func (v *serverlessMonthlyCost) UnmarshalJSON(data []byte) error {
	var amount string
	if len(data) > 0 && data[0] == '"' {
		if err := json.Unmarshal(data, &amount); err != nil {
			return err
		}
	} else {
		amount = string(data)
	}
	parsed, err := strconv.ParseFloat(amount, 64)
	if err != nil {
		return err
	}
	*v = serverlessMonthlyCost(parsed)
	return nil
}

type ServerlessSettings struct {
	Description             *string `json:"description,omitempty"`
	RegistryCredentialID    *string `json:"registry_credential_id,omitempty"`
	ConcurrencyTarget       *int64  `json:"concurrency_target,omitempty"`
	ScalingMetric           *string `json:"scaling_metric,omitempty"`
	ScalingTarget           *int64  `json:"scaling_target,omitempty"`
	TimeoutSeconds          *int64  `json:"timeout_seconds,omitempty"`
	ProgressDeadlineSeconds *int64  `json:"progress_deadline_seconds,omitempty"`
	InitialScale            *int64  `json:"initial_scale,omitempty"`
	ScaleDownDelaySeconds   *int64  `json:"scale_down_delay_seconds,omitempty"`
	CPURequest              *string `json:"cpu_request,omitempty"`
	CPULimit                *string `json:"cpu_limit,omitempty"`
	MemoryRequest           *string `json:"memory_request,omitempty"`
	MemoryLimit             *string `json:"memory_limit,omitempty"`
	HealthCheckPath         *string `json:"health_check_path,omitempty"`
	BuildContextPath        *string `json:"build_context_path,omitempty"`
	DockerfilePath          *string `json:"dockerfile_path,omitempty"`
	BuildpackBuilder        *string `json:"buildpack_builder,omitempty"`
	AutoBuildOnPush         *bool   `json:"auto_build_on_push,omitempty"`
	AutoDeploy              *bool   `json:"auto_deploy,omitempty"`
	BuildCacheEnabled       *bool   `json:"build_cache_enabled,omitempty"`
}

// ServerlessContainer represents a serverless container from the API
type ServerlessContainer struct {
	Volume                *ServerlessVolume `json:"volume"`
	SecretEnvironmentKeys []string          `json:"secret_environment_keys"`
	ServerlessSettings
	EnvironmentSnapshot string `json:"environment_snapshot,omitempty"`
	ID                  string `json:"id"`
	Slug                string `json:"slug"`
	SpecGeneration      int    `json:"spec_generation"`
	ObservedGeneration  int    `json:"observed_generation"`
	StatusDetails       struct {
		Summary   string `json:"summary"`
		Operation struct {
			Terminal bool `json:"terminal"`
		} `json:"operation"`
	} `json:"status_details"`
	TeamID               int                  `json:"team_id"`
	UserID               int                  `json:"user_id"`
	Name                 string               `json:"name"`
	Status               string               `json:"status"`
	ResourceProfile      string               `json:"resource_profile"`
	DeploymentType       string               `json:"deployment_type"`
	SourceType           *string              `json:"source_type"`
	Image                *string              `json:"image"`
	ImageTag             string               `json:"image_tag"`
	RepositoryURL        *string              `json:"repository_url"`
	RepositoryBranch     string               `json:"repository_branch"`
	GitAuthType          string               `json:"git_auth_type"`
	Port                 int                  `json:"port"`
	MinScale             int                  `json:"min_scale"`
	MaxScale             int                  `json:"max_scale"`
	EnvironmentVariables environmentVariables `json:"environment_variables"`
	URL                  string               `json:"url"`
	CreatedAt            string               `json:"created_at"`
	UpdatedAt            string               `json:"updated_at"`

	// MonthlyCost is not a container column. It is the sibling `monthly_cost`
	// field (current_month_cost_cents / 100) the show endpoint returns
	// alongside `container`; GetServerless copies it on after decoding.
	MonthlyCost float64 `json:"-"`
}

// CreateServerlessRequest represents a request to create a serverless container
type CreateServerlessRequest struct {
	Volume                     *ServerlessVolumeSpec `json:"volume,omitempty"`
	NetworkTier                string                `json:"network_tier,omitempty"`
	SecretEnvironmentVariables map[string]*string    `json:"secret_environment_variables,omitempty"`
	ServerlessSettings
	Name                 string            `json:"name"`
	Slug                 string            `json:"slug"`
	DeploymentType       string            `json:"deployment_type"`
	ResourceProfile      string            `json:"resource_profile,omitempty"`
	Image                string            `json:"image,omitempty"`
	ImageTag             string            `json:"image_tag,omitempty"`
	RepositoryURL        string            `json:"repository_url,omitempty"`
	RepositoryBranch     string            `json:"repository_branch,omitempty"`
	SourceType           string            `json:"source_type,omitempty"`
	GitAuthType          string            `json:"git_auth_type,omitempty"`
	GitCredentials       string            `json:"git_credentials,omitempty"`
	Port                 int               `json:"port,omitempty"`
	MinScale             int               `json:"min_scale,omitempty"`
	MaxScale             int               `json:"max_scale,omitempty"`
	EnvironmentVariables map[string]string `json:"environment_variables,omitempty"`
}

// UpdateServerlessRequest represents a request to update a serverless container
type UpdateServerlessRequest struct {
	SecretEnvironmentVariables map[string]*string `json:"secret_environment_variables,omitempty"`
	ServerlessSettings
	EnvironmentSnapshot  string             `json:"environment_snapshot,omitempty"`
	Name                 string             `json:"name,omitempty"`
	ResourceProfile      string             `json:"resource_profile,omitempty"`
	Image                string             `json:"image,omitempty"`
	ImageTag             string             `json:"image_tag,omitempty"`
	RepositoryURL        string             `json:"repository_url,omitempty"`
	RepositoryBranch     string             `json:"repository_branch,omitempty"`
	SourceType           string             `json:"source_type,omitempty"`
	GitAuthType          string             `json:"git_auth_type,omitempty"`
	Port                 int                `json:"port,omitempty"`
	MinScale             *int               `json:"min_scale,omitempty"`
	MaxScale             *int               `json:"max_scale,omitempty"`
	EnvironmentVariables *map[string]string `json:"environment_variables,omitempty"`
}

type createServerlessResponse struct {
	Message   string              `json:"message"`
	Container ServerlessContainer `json:"container"`
}

type showServerlessResponse struct {
	Container   ServerlessContainer   `json:"container"`
	URL         string                `json:"url"`
	MonthlyCost serverlessMonthlyCost `json:"monthly_cost"`
}

type listServerlessResponse struct {
	Data       []ServerlessContainer `json:"data"`
	Pagination Pagination            `json:"pagination"`
}

// Redact response bodies on container operations. They may include environment values. A refusal
// keeps its reason, minus the entries about environment variables and any value that was sent. Writes pass
// sent (empty, not nil, when they carry no values); a read has nothing to redact by, so keeps only a 422.
func serverlessRequestError(ctx context.Context, err error, sent ...string) error {
	if err == nil {
		return nil
	}
	if api, ok := err.(*APIError); ok {
		safe := &APIError{StatusCode: api.StatusCode, Message: "serverless container request failed"}
		switch api.StatusCode {
		case http.StatusUnprocessableEntity:
		case http.StatusForbidden, http.StatusConflict, http.StatusTooManyRequests:
			if sent == nil {
				return safe
			}
		default:
			return safe
		}
		var pairs []string
		for _, value := range sent {
			if len(value) >= 4 {
				pairs = append(pairs, value, "[redacted]")
			}
		}
		scrub := strings.NewReplacer(pairs...)
		if len(api.Errors) == 0 {
			safe.Message = scrub.Replace(api.Message)
		}
		for field, messages := range api.Errors {
			if strings.Contains(field, "environment_variables") {
				safe.Message = "environment variables were rejected"
				continue
			}
			if safe.Errors == nil {
				safe.Errors = map[string][]string{}
			}
			for _, message := range messages {
				safe.Errors[field] = append(safe.Errors[field], scrub.Replace(message))
			}
		}
		return safe
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return fmt.Errorf("invalid response or transport failure for serverless container")
}

func secretValues(plain map[string]string, secret map[string]*string) []string {
	values := []string{}
	for _, v := range plain {
		values = append(values, v)
	}
	for _, v := range secret {
		if v != nil {
			values = append(values, *v)
		}
	}
	return values
}

// CreateServerless creates a new serverless container
func (c *Client) CreateServerless(ctx context.Context, req CreateServerlessRequest) (*ServerlessContainer, error) {
	var resp createServerlessResponse
	if err := c.doRequest(ctx, "POST", "/serverless", req, &resp); err != nil {
		sent := secretValues(req.EnvironmentVariables, req.SecretEnvironmentVariables)
		return nil, serverlessRequestError(ctx, err, append(sent, req.GitCredentials)...)
	}
	if !managedResourceID.MatchString(resp.Container.ID) {
		return nil, fmt.Errorf("invalid created serverless container identity")
	}
	return &resp.Container, nil
}

// GetServerless retrieves a serverless container by ID
func (c *Client) GetServerless(ctx context.Context, id string) (*ServerlessContainer, error) {
	if !managedResourceID.MatchString(id) {
		return nil, fmt.Errorf("invalid serverless ID")
	}
	var resp showServerlessResponse
	if err := c.doRequest(ctx, "GET", fmt.Sprintf("/serverless/%s", id), nil, &resp); err != nil {
		return nil, serverlessRequestError(ctx, err)
	}
	if resp.Container.ID != id {
		return nil, fmt.Errorf("unexpected serverless container identity")
	}
	container := resp.Container
	container.URL = resp.URL
	container.MonthlyCost = float64(resp.MonthlyCost)
	return &container, nil
}

// ListServerless retrieves all serverless containers (handles pagination automatically)
func (c *Client) ListServerless(ctx context.Context) ([]ServerlessContainer, error) {
	var allContainers []ServerlessContainer
	page := 1

	for {
		var resp listServerlessResponse
		if err := c.doRequest(ctx, "GET", fmt.Sprintf("/serverless?page=%d", page), nil, &resp); err != nil {
			return nil, serverlessRequestError(ctx, err)
		}
		allContainers = append(allContainers, resp.Data...)

		if page >= resp.Pagination.LastPage || len(resp.Data) == 0 {
			break
		}
		page++
	}
	return allContainers, nil
}

// UpdateServerless updates a serverless container
func (c *Client) UpdateServerless(ctx context.Context, id string, req UpdateServerlessRequest) (*ServerlessContainer, error) {
	if !managedResourceID.MatchString(id) {
		return nil, fmt.Errorf("invalid serverless ID")
	}
	var resp showServerlessResponse
	if err := c.doRequest(ctx, "PUT", fmt.Sprintf("/serverless/%s", id), req, &resp); err != nil {
		var plain map[string]string
		if req.EnvironmentVariables != nil {
			plain = *req.EnvironmentVariables
		}
		return nil, serverlessRequestError(ctx, err, secretValues(plain, req.SecretEnvironmentVariables)...)
	}
	if resp.Container.ID != id {
		return nil, fmt.Errorf("unexpected serverless container identity")
	}
	return &resp.Container, nil
}

// DeleteServerless deletes a serverless container
func (c *Client) DeleteServerless(ctx context.Context, id string) error {
	if !managedResourceID.MatchString(id) {
		return fmt.Errorf("invalid serverless ID")
	}
	return serverlessRequestError(ctx, c.doRequest(ctx, "DELETE", fmt.Sprintf("/serverless/%s", id), nil, nil), []string{}...)
}

// GetServerlessStatus gets the status of a serverless container
func (c *Client) GetServerlessStatus(ctx context.Context, id string) (string, error) {
	container, err := c.GetServerless(ctx, id)
	if err != nil {
		return "", err
	}
	return container.Status, nil
}

// WaitForServerlessGeneration waits for the rollout caused by this write, not a
// previous revision that is still reported as running immediately after it.
func (c *Client) WaitForServerlessGeneration(ctx context.Context, id string, generation int) error {
	if generation < 1 {
		return fmt.Errorf("serverless container %s did not report a spec generation", id)
	}
	ctx = polling(ctx)
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for {
		container, err := c.GetServerless(ctx, id)
		if err != nil {
			return fmt.Errorf("checking serverless rollout: %w", err)
		}
		if container.ObservedGeneration >= generation && container.StatusDetails.Operation.Terminal {
			if container.StatusDetails.Summary == "ready" {
				return nil
			}
			return fmt.Errorf("serverless container %s rollout %d ended without reaching ready", id, generation)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("waiting for serverless container %s rollout %d: %w", id, generation, ctx.Err())
		case <-ticker.C:
		}
	}
}

// WaitForServerlessStatus waits for a serverless container to reach a target status
func (c *Client) WaitForServerlessStatus(ctx context.Context, id string, targetStatus string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(polling(ctx), timeout)
	defer cancel()
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	// Check immediately
	status, err := c.GetServerlessStatus(ctx, id)
	if err != nil {
		if IsNotFound(err) && targetStatus == "deleted" {
			return nil
		}
		return fmt.Errorf("error checking serverless status: %w", err)
	}
	if status == targetStatus {
		return nil
	}
	if status == "error" || status == "failed" {
		return fmt.Errorf("serverless container %s entered error state", id)
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			status, err := c.GetServerlessStatus(ctx, id)
			if err != nil {
				if IsNotFound(err) && targetStatus == "deleted" {
					return nil
				}
				return fmt.Errorf("error checking serverless status: %w", err)
			}

			if status == targetStatus {
				return nil
			}

			if status == "error" || status == "failed" {
				return fmt.Errorf("serverless container %s entered error state", id)
			}
		}
	}
}

// WaitForServerlessDeletion waits for a serverless container to be deleted
func (c *Client) WaitForServerlessDeletion(ctx context.Context, id string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(polling(ctx), timeout)
	defer cancel()
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		_, err := c.GetServerless(ctx, id)
		if err != nil {
			if IsNotFound(err) {
				return nil
			}
			return fmt.Errorf("error checking serverless container: %w", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
