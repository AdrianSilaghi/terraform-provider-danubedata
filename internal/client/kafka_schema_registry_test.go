package client

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestKafkaSchemaRegistryResponses(t *testing.T) {
	const id = "49d0a812-97d6-4bf1-ad7c-e7b66f0750d2"
	var method, body string
	var code, hits int
	s := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if r.Method != method || r.URL.Path != "/queue/"+id+"/schema-registry" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(code)
		io.WriteString(w, body)
	})
	defer s.Close()
	c := newTestClient(s)
	for _, tt := range []struct {
		method, body string
		code         int
		ok, absent   bool
	}{
		{"POST", `{"data":{"enabled":true,"status":"provisioning","url":"https://example.test","password":"credential-canary"}}`, 202, true, false},
		{"GET", `{"data":{"enabled":false,"status":"disabled"}}`, 200, true, true},
		{"GET", `{"data":{}}`, 200, false, false},
		{"GET", `{"password":"credential-canary"}`, 200, false, false},
		{"DELETE", `{"data":{"enabled":true,"status":"ready","url":"https://example.test"}}`, 202, false, false},
		{"DELETE", `{"data":{"enabled":false,"status":"disabled"}}`, 202, true, true},
		{"GET", `credential-canary`, 403, false, false},
	} {
		method, body, code = tt.method, tt.body, tt.code
		result, err := c.kafkaSchemaRegistry(context.Background(), method, id)
		if (err == nil) != tt.ok || (err != nil && strings.Contains(err.Error(), "credential-canary")) {
			t.Fatalf("%s: unexpected result or exposed secret", method)
		}
		if err == nil && (result == nil) != tt.absent {
			t.Fatal("wrong enabled state")
		}
	}
	before := hits
	if _, err := c.kafkaSchemaRegistry(context.Background(), "DELETE", "../other"); err == nil || hits != before {
		t.Fatal("unsafe ID was sent")
	}
}
