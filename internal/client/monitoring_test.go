package client

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

func TestMonitoringErrorsAndEnableVerification(t *testing.T) {
	const id = "11000111-1222-1333-1444-155555555555"
	for _, tc := range []struct {
		name, body string
		code       int
	}{
		{"missing identity", `{"check":{"enabled":false}}`, 200},
		{"wrong state", `{"check":{"id":"11000111-1222-1333-1444-155555555555","enabled":true}}`, 200},
		{"empty success", "", 204},
		{"echoed secret", `{"message":"backend echoed secret-token-value"}`, 422},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := newTestServer(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == "GET" {
					_, _ = w.Write([]byte(`{"check":{"id":"11000111-1222-1333-1444-155555555555","enabled":true}}`))
					return
				}
				if r.Method != "PATCH" || r.URL.Path != "/uptime-checks/"+id+"/toggle" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				w.WriteHeader(tc.code)
				_, _ = w.Write([]byte(tc.body))
			})
			defer srv.Close()
			err := newTestClient(srv).SetMonitoringEnabled(context.Background(), UptimeCheck, id, false)
			if err == nil || strings.Contains(err.Error(), "secret-token-value") {
				t.Fatalf("unexpected result: %v", err)
			}
		})
	}
}
