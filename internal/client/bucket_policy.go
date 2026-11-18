package client

import (
	"context"
	"encoding/json"
	"fmt"
)

func (c *Client) BucketPolicy(ctx context.Context, id string, statements []map[string]any) ([]map[string]any, error) {
	if !ValidUUID(id) {
		return nil, fmt.Errorf("invalid bucket UUID")
	}
	method := "GET"
	var body any
	if statements != nil {
		method = "PUT"
		body = map[string]any{"custom_policy_statements": statements}
	}
	var result struct {
		Raw json.RawMessage `json:"custom_policy_statements"`
	}
	if err := c.doRequest(ctx, method, "/storage/buckets/"+id+"/policy", body, &result); err != nil {
		return nil, err
	}
	var out []map[string]any
	if err := json.Unmarshal(result.Raw, &out); err != nil || out == nil {
		return nil, fmt.Errorf("invalid bucket policy response")
	}
	return out, nil
}
