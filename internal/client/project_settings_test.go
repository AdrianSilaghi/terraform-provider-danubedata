package client

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestWebhookScopeAndRedaction(t *testing.T) {
	calls := 0
	s := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Header.Get("X-Team-Id") != "17" {
			t.Error("wrong team")
		}
		w.WriteHeader(422)
		fmt.Fprint(w, "sensitive-response")
	})
	defer s.Close()
	c := New(Config{BaseURL: s.URL, TeamID: 17})
	if _, err := c.SetWebhook(context.Background(), 18, "https://example.org", true); err == nil || calls != 0 {
		t.Fatal("cross-project settings write")
	}
	if _, err := c.SetWebhook(context.Background(), 17, "https://example.org", true); err == nil || strings.Contains(err.Error(), "sensitive-response") || calls != 1 {
		t.Fatal("unexpected failure handling")
	}
}
