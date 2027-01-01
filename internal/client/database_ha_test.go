package client

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDatabaseHAPreflight(t *testing.T) {
	const id = "00000000-0000-4000-8000-000000000001"
	for _, tc := range []struct {
		name, engine, field string
		posts               int
		fails               bool
	}{
		{"legacy API", "mysql", "", 0, true}, {"wrong engine", "postgresql", `,"ha_enabled":false`, 0, true}, {"already enabled", "mysql", `,"ha_enabled":true`, 0, false}, {"enable", "mysql", `,"ha_enabled":false`, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			posts := 0
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("X-Team-Id") != "9" {
					t.Error("missing project scope")
				}
				switch r.Method + " " + r.URL.Path {
				case "GET /database/" + id:
					field := tc.field
					if posts > 0 {
						field = `,"ha_enabled":true`
					}
					fmt.Fprintf(w, `{"instance":{"id":%q,"engine":{"name":%q},"status":"running"%s}}`, id, tc.engine, field)
				case "POST /database/" + id + "/high-availability":
					posts++
					fmt.Fprint(w, `{"ha_enabled":true}`)
				default:
					t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
					w.WriteHeader(404)
				}
			}))
			defer s.Close()
			c := New(Config{BaseURL: s.URL, TeamID: 9})
			e := c.SetDatabaseHA(context.Background(), id, true)
			if (e != nil) != tc.fails || posts != tc.posts {
				t.Fatalf("err=%v posts=%d", e, posts)
			}
		})
	}
}
