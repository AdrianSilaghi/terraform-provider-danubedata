package client

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestScheduleFeatureDisabledIsNotMissing(t *testing.T) {
	s := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
		io.WriteString(w, `{"error":{"code":"serverless.runs_not_enabled","message":"Disabled"}}`)
	})
	defer s.Close()
	_, err := newTestClient(s).GetServerlessSchedule(context.Background(), "11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222")
	if err == nil || IsNotFound(err) {
		t.Fatal("disabled feature must retain state")
	}
}

func TestServerlessChildUpdateMethods(t *testing.T) {
	const parent = "11111111-1111-4111-8111-111111111111"
	const child = "22222222-2222-4222-8222-222222222222"
	s := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("method = %s, want PUT", r.Method)
		}
		io.WriteString(w, `{"data":{"id":"`+child+`","status":"active"}}`)
	})
	defer s.Close()
	c := newTestClient(s)
	ctx := context.Background()
	if _, err := c.UpdateServerlessSchedule(ctx, parent, child, ServerlessScheduleSettings{}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.MoveServerlessVolume(ctx, parent, child, "/mnt/data"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.GrowServerlessVolume(ctx, parent, child, 8); err != nil {
		t.Fatal(err)
	}
}

func TestServerlessSecretWriteRedactsRejectedPayload(t *testing.T) {
	const fixture = "private-fixture-value"
	s := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(422)
		io.WriteString(w, `{"message":"validation failed for private-fixture-value"}`)
	})
	defer s.Close()
	c := newTestClient(s)
	value := fixture
	secrets := map[string]*string{"PRIVATE": &value}
	_, createErr := c.CreateServerless(context.Background(), CreateServerlessRequest{SecretEnvironmentVariables: secrets})
	_, updateErr := c.UpdateServerless(context.Background(), "fixture", UpdateServerlessRequest{SecretEnvironmentVariables: secrets})
	for _, err := range []error{createErr, updateErr} {
		if err == nil || strings.Contains(err.Error(), fixture) {
			t.Fatal("secret-bearing request must redact the API error body")
		}
	}
}
