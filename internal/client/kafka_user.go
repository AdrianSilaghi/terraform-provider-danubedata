package client

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

type KafkaACL struct {
	ResourceType string   `json:"resource_type"`
	Name         string   `json:"name,omitempty"`
	Pattern      string   `json:"pattern,omitempty"`
	Operations   []string `json:"operations"`
}
type KafkaUser struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	Username      string     `json:"username"`
	ACLs          []KafkaACL `json:"acls"`
	Status        string     `json:"status"`
	StatusMessage *string    `json:"status_message"`
	CreatedAt     *string    `json:"created_at"`
	UpdatedAt     *string    `json:"updated_at"`
	Password      *string    `json:"password"`
}

func kafkaUserPath(queue string, ids ...string) (string, error) {
	for _, s := range append([]string{queue}, ids...) {
		if s == "" || s == "." || s == ".." || strings.ContainsAny(s, "/\\?#%") {
			return "", errors.New("invalid Kafka queue or user ID")
		}
	}
	p := "/queue/" + url.PathEscape(queue) + "/kafka-users"
	for _, id := range ids {
		p += "/" + url.PathEscape(id)
	}
	return p, nil
}

type KafkaUsersPage struct {
	Data []KafkaUser
	Meta struct {
		MaxUsers      int64 `json:"max_users"`
		MaxACLRules   int64 `json:"max_acl_rules"`
		MaxNameLength int64 `json:"max_name_length"`
	}
}

func (c *Client) ListKafkaUsers(ctx context.Context, q string) (*KafkaUsersPage, error) {
	p, e := kafkaUserPath(q)
	if e != nil {
		return nil, e
	}
	var r KafkaUsersPage
	if e = c.doRequest(ctx, "GET", p, nil, &r); e != nil {
		return nil, kafkaUserError(ctx, e)
	}
	if r.Data == nil {
		return nil, errors.New("Kafka user list missing data")
	}
	return &r, nil
}
func (c *Client) GetKafkaUser(ctx context.Context, q, id string) (*KafkaUser, error) {
	if _, e := kafkaUserPath(q, id); e != nil {
		return nil, e
	}
	users, e := c.ListKafkaUsers(ctx, q)
	if e != nil {
		return nil, e
	}
	for i := range users.Data {
		if users.Data[i].ID == id {
			return &users.Data[i], nil
		}
	}
	return nil, &NotFoundError{Resource: "Kafka user", ID: id}
}
func (c *Client) CreateKafkaUser(ctx context.Context, q, name string, acls []KafkaACL) (*KafkaUser, error) {
	p, e := kafkaUserPath(q)
	if e != nil {
		return nil, e
	}
	return c.writeKafkaUser(ctx, "POST", p, map[string]any{"name": name, "acls": acls})
}
func (c *Client) UpdateKafkaUser(ctx context.Context, q, id string, acls []KafkaACL) (*KafkaUser, error) {
	p, e := kafkaUserPath(q, id)
	if e != nil {
		return nil, e
	}
	u, e := c.writeKafkaUser(ctx, "PUT", p, map[string]any{"acls": acls})
	if e == nil && u.ID != id {
		return nil, fmt.Errorf("Kafka user update returned a different ID")
	}
	return u, e
}
func (c *Client) writeKafkaUser(ctx context.Context, method, p string, body map[string]any) (*KafkaUser, error) {
	var r struct{ Data KafkaUser }
	if e := c.doRequest(ctx, method, p, body, &r); e != nil {
		return nil, kafkaUserError(ctx, e)
	}
	if r.Data.ID == "" {
		return nil, errors.New("Kafka user response missing ID")
	}
	return &r.Data, nil
}
func (c *Client) DeleteKafkaUser(ctx context.Context, q, id string) error {
	p, e := kafkaUserPath(q, id)
	if e != nil {
		return e
	}
	return kafkaUserError(ctx, c.doRequest(ctx, "DELETE", p, nil, nil))
}

// Principal operations can return a password. Never expose the raw response body on failure.
func kafkaUserError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	if e, ok := err.(*APIError); ok {
		return &APIError{StatusCode: e.StatusCode, Message: "Kafka user request failed"}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return errors.New("Kafka user request failed")
}
