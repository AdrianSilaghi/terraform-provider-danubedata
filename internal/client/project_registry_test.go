package client

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

const sampleKey = "00000000-0000-4000-8000-000000000001"

func TestRegistryKeyReadPaginatesAndChecksTeam(t *testing.T) {
	calls := 0
	s := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Header.Get("X-Team-Id") != "7" {
			t.Error("wrong project")
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if r.URL.Query().Get("page") == "1" {
			fmt.Fprint(w, `{"data":[],"pagination":{"current_page":1,"last_page":2}}`)
			return
		}
		fmt.Fprintf(w, `{"data":[{"id":%q,"name":"bot","scope":"pull","username":"bot"}],"pagination":{"current_page":2,"last_page":2}}`, sampleKey)
	})
	defer s.Close()
	c := New(Config{BaseURL: s.URL, TeamID: 7})
	if _, e := c.FindRegistryKey(context.Background(), 6, sampleKey); e == nil || calls != 0 {
		t.Fatal("accepted mismatched project")
	}
	k, e := c.FindRegistryKey(context.Background(), 7, sampleKey)
	if e != nil || k.Name != "bot" || calls != 2 {
		t.Fatalf("got %+v %v calls %d", k, e, calls)
	}
}
func TestRegistryKeyRedactsError(t *testing.T) {
	s := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(422)
		fmt.Fprint(w, `{"message":"SENSITIVE-TEST-VALUE"}`)
	})
	defer s.Close()
	_, _, e := New(Config{BaseURL: s.URL, TeamID: 7}).CreateRegistryKey(context.Background(), 7, "bot", "pull", nil)
	if e == nil || strings.Contains(e.Error(), "SENSITIVE-TEST-VALUE") {
		t.Fatal("sensitive API diagnostic")
	}
}
func TestProjectIdentityAndRename(t *testing.T) {
	s := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PATCH" || r.URL.Path != "/projects/17" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		fmt.Fprint(w, `{"data":{"id":18,"name":"new"}}`)
	})
	defer s.Close()
	_, e := newTestClient(s).RenameProject(context.Background(), 17, "new")
	if e == nil {
		t.Fatal("accepted wrong project identity")
	}
}
