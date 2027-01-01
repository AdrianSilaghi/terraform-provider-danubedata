package client

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestServerlessAndStaticSiteRejectMalformedReadback(t *testing.T) {
	ctx := context.Background()
	s := newTestServer(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, `{}`) })
	defer s.Close()
	c := newTestClient(s)
	_, e1 := c.GetServerless(ctx, "a")
	_, e2 := c.GetStaticSite(ctx, "a")
	_, e3 := c.FindStaticSiteDomain(ctx, "a", "example.test")
	for _, e := range []error{e1, e2, e3} {
		if e == nil || IsNotFound(e) {
			t.Fatal("malformed response looked successful or absent")
		}
	}
}
func TestServerlessReadbackDoesNotEchoUpstreamData(t *testing.T) {
	s := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(403)
		io.WriteString(w, `{"message":"sensitive-fixture"}`)
	})
	defer s.Close()
	_, e := newTestClient(s).GetServerless(context.Background(), "a")
	if e == nil || strings.Contains(e.Error(), "sensitive-fixture") {
		t.Fatal("readback echoed upstream data")
	}
}
