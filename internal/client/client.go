package client

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	baseURL    string
	apiToken   string
	httpClient *http.Client
	userAgent  string
	teamID     int64
}

type Config struct {
	BaseURL   string
	APIToken  string
	UserAgent string
	TeamID    int64
}

// Pagination represents pagination information from API responses
type Pagination struct {
	CurrentPage int `json:"current_page"`
	LastPage    int `json:"last_page"`
	PerPage     int `json:"per_page"`
	Total       int `json:"total"`
}

func New(config Config) *Client {
	return &Client{
		baseURL:  strings.TrimRight(config.BaseURL, "/"),
		apiToken: config.APIToken,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		userAgent: config.UserAgent,
		teamID:    config.TeamID,
	}
}

// doRequest sends one API call. Reads are repeated on 429, 5xx and network errors; a create the API can
// replay carries an Idempotency-Key and is repeated with the same one when its answer is lost.
func (c *Client) doRequest(ctx context.Context, method, path string, body interface{}, result interface{}) error {
	var payload []byte
	if body != nil {
		var err error
		if payload, err = json.Marshal(body); err != nil {
			return fmt.Errorf("failed to marshal request body: %w", err)
		}
	}

	key := ""
	if method == http.MethodPost && idempotentCreate.MatchString(path) {
		key = rand.Text()
	}

	return withRetries(ctx, func() error { return c.send(ctx, method, path, key, payload, result) })
}

func (c *Client) send(ctx context.Context, method, path, key string, payload []byte, result interface{}) error {
	var bodyReader io.Reader
	if payload != nil {
		bodyReader = bytes.NewReader(payload)
	}

	url := fmt.Sprintf("%s%s", c.baseURL, path)
	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiToken)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	if c.teamID > 0 {
		req.Header.Set("X-Team-Id", strconv.FormatInt(c.teamID, 10))
	}
	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}

	repeatable := method == http.MethodGet || key != ""
	lost := func(err error) error {
		// A host that does not resolve is most likely a mistyped base_url; only a wait, which has
		// already reached it, keeps trying.
		var dns *net.DNSError
		if errors.As(err, &dns) && dns.IsNotFound && !isPolling(ctx) {
			return err
		}
		if repeatable && ctx.Err() == nil {
			return &retryable{err: err}
		}
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return lost(fmt.Errorf("failed to execute request: %w", err))
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return lost(fmt.Errorf("failed to read response body: %w", err))
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := parseAPIError(resp.StatusCode, respBody)
		throttled := resp.StatusCode == http.StatusTooManyRequests
		// A create is not repeated after the API's own 5xx: it forgets the key, so it could run twice. A
		// gateway's answer (not JSON) says nothing of the create, which the key makes safe to send again.
		gateway := (resp.StatusCode == http.StatusBadGateway || resp.StatusCode == http.StatusGatewayTimeout) && !json.Valid(respBody)
		if (method == http.MethodGet && (throttled || resp.StatusCode >= 500)) ||
			(key != "" && (throttled || gateway || bytes.Contains(respBody, []byte("idempotency.in_progress")))) {
			return &retryable{err: apiErr, after: retryAfter(resp.Header.Get("Retry-After"))}
		}
		return apiErr
	}

	if result != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("failed to unmarshal response: %w", err)
		}
	}

	return nil
}
