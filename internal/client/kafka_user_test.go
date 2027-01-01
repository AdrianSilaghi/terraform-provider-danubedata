package client

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestKafkaUserACLReplacementAndMissing(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "PUT":
			b, _ := io.ReadAll(r.Body)
			if string(b) != "{\"acls\":[]}" || r.URL.Path != "/queue/q/kafka-users/u" {
				t.Errorf("unexpected request %s %s", r.URL.Path, b)
			}
			fmt.Fprint(w, `{"data":{"id":"u","name":"consumer","acls":[]}}`)
		case "GET":
			fmt.Fprint(w, `{"data":[]}`)
		}
	}))
	defer server.Close()
	c := New(Config{BaseURL: server.URL})
	ctx := context.Background()
	_, err := c.UpdateKafkaUser(ctx, "q", "u", []KafkaACL{})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.GetKafkaUser(ctx, "q", "u")
	if !IsNotFound(err) {
		t.Fatal(err)
	}
	_, err = c.GetKafkaUser(ctx, "..", "u")
	if err == nil || !strings.Contains(err.Error(), "ID") {
		t.Fatal(err)
	}
}
func TestKafkaUserCredentialErrorRedaction(t *testing.T) {
	s := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		fmt.Fprint(w, "one-time-password-canary")
	})
	defer s.Close()
	_, e := newTestClient(s).CreateKafkaUser(context.Background(), "q", "reader", nil)
	if e == nil || strings.Contains(e.Error(), "canary") {
		t.Fatalf("missing error or leaked body")
	}
}

func TestKafkaCreateRedactsCredentialResponseErrors(t *testing.T) {
	server := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		fmt.Fprint(w, `{"message":"credential-sentinel"}`)
	})
	defer server.Close()
	_, err := newTestClient(server).CreateKafkaUser(context.Background(), "queue", "consumer", nil)
	if err == nil || strings.Contains(err.Error(), "credential-sentinel") || !strings.Contains(err.Error(), "502") {
		t.Fatal("credential-producing endpoint must preserve HTTP status and redact the response body")
	}
}
