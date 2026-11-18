package client

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

type KafkaSchemaRegistry struct {
	Enabled *bool   `json:"enabled"`
	Status  string  `json:"status"`
	URL     *string `json:"url"`
}

func (c *Client) kafkaSchemaRegistry(ctx context.Context, method, queueID string) (*KafkaSchemaRegistry, error) {
	if !ValidUUID(queueID) {
		return nil, fmt.Errorf("queue_id must be a UUID")
	}
	var response struct {
		Data *KafkaSchemaRegistry `json:"data"`
	}
	err := c.doRequest(ctx, method, "/queue/"+queueID+"/schema-registry", nil, &response)
	if err != nil {
		// Registry responses can contain credentials, including in an upstream error body.
		if e, ok := err.(*APIError); ok {
			return nil, &APIError{StatusCode: e.StatusCode, Message: "schema registry request failed"}
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("could not complete schema registry request")
	}
	d := response.Data
	if d == nil || d.Enabled == nil || d.Status == "" {
		return nil, fmt.Errorf("schema registry response is missing its enabled flag or status")
	}
	if method == http.MethodDelete && *d.Enabled {
		return nil, fmt.Errorf("schema registry is still enabled")
	}
	if !*d.Enabled {
		if method == http.MethodPost {
			return nil, fmt.Errorf("schema registry was not enabled")
		}
		return nil, nil
	}
	if d.URL == nil || *d.URL == "" {
		return nil, fmt.Errorf("enabled schema registry is missing its URL")
	}
	return d, nil
}

func (c *Client) EnableKafkaSchemaRegistry(ctx context.Context, id string) (*KafkaSchemaRegistry, error) {
	return c.kafkaSchemaRegistry(ctx, http.MethodPost, id)
}
func (c *Client) GetKafkaSchemaRegistry(ctx context.Context, id string) (*KafkaSchemaRegistry, error) {
	return c.kafkaSchemaRegistry(ctx, http.MethodGet, id)
}
func (c *Client) DisableKafkaSchemaRegistry(ctx context.Context, id string) error {
	_, err := c.kafkaSchemaRegistry(ctx, http.MethodDelete, id)
	return err
}

func (c *Client) WaitKafkaSchemaRegistry(ctx context.Context, id string) (*KafkaSchemaRegistry, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	for {
		d, e := c.GetKafkaSchemaRegistry(ctx, id)
		if e != nil {
			return nil, e
		}
		if d == nil {
			return nil, fmt.Errorf("registry was disabled while waiting for readiness")
		}
		switch d.Status {
		case "ready":
			return d, nil
		case "provisioning":
		default:
			return nil, fmt.Errorf("registry failed to reach ready status")
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(5 * time.Second):
		}
	}
}
