package client

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

func TestManagedAppFailsOnTerminalProvisioningError(t *testing.T) {
	s := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"instance":{"id":"%s","status_details":{"operation":{"state":"failed","terminal":true}}}}`, testQueueID)
	})
	defer s.Close()
	if _, err := newTestClient(s).WaitManagedApp(context.Background(), testQueueID, false); err == nil {
		t.Fatal("failed operation reported success")
	}
}

func TestManagedAppCatalogVersionsAndProfiles(t *testing.T) {
	s := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/apps/catalog" {
			t.Errorf("wrong endpoint")
		}
		fmt.Fprint(w, `{"data":[{"app_type":"ghost","versions":{"6":{"default":true}},"resource_profiles":[{"slug":"small","available":false}]},{"app_type":"n8n","versions":[],"resource_profiles":[]}]}`)
	})
	defer s.Close()
	cat, err := newTestClient(s).GetManagedAppCatalog(context.Background(), "ghost")
	if err != nil || !cat.Versions["6"] || cat.Profiles["small"] {
		t.Fatalf("catalog %#v: %v", cat, err)
	}
}
