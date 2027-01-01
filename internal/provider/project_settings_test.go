package provider_test

import (
	"encoding/json"
	"fmt"
	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestOfflineProjectSettings(t *testing.T) {
	var mu sync.Mutex
	var webhookURL *string
	enabled := false
	var writes int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.Header.Get("X-Team-Id") != "17" {
			t.Error("project scope missing")
			w.WriteHeader(403)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/webhooks/config":
			var secret *string
			if r.Method == "PUT" {
				var b struct {
					URL     string `json:"webhook_url"`
					Enabled bool   `json:"webhook_enabled"`
				}
				if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
					t.Error(err)
				}
				if webhookURL == nil {
					v := "test-signature"
					secret = &v
				}
				webhookURL = &b.URL
				enabled = b.Enabled
			}
			json.NewEncoder(w).Encode(map[string]any{"webhook_url": webhookURL, "webhook_enabled": enabled, "webhook_secret": secret})
		case "/notification-preferences":
			if r.Method == "PUT" {
				writes++
				var b struct {
					Preferences []struct {
						Enabled bool `json:"enabled"`
					} `json:"preferences"`
				}
				if err := json.NewDecoder(r.Body).Decode(&b); err != nil || len(b.Preferences) != 1 {
					t.Error("expected one preference update")
				}
				json.NewEncoder(w).Encode(map[string]any{})
				return
			}
			fmt.Fprintf(w, `{"user_id":8,"project_id":17,"preferences":[{"category":"billing","channel":"email","enabled":%t,"digest_frequency":"instant"}]}`, writes == 1)
		default:
			t.Errorf("unexpected %s", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	conf := func(on bool) string {
		return fmt.Sprintf(`provider "danubedata" {
 base_url=%q
 api_token="offline-test"
 team_id=17
}
resource "danubedata_webhook_config" "test" {
 project_id=17
 enabled=%t
 url="https://webhook.example.test"
}
resource "danubedata_notification_preference" "test" {
 project_id=17
 user_id=8
 category="billing"
 channel="email"
 enabled=%t
 digest_frequency="instant"
}
`, server.URL, on, on)
	}
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){"danubedata": providerserver.NewProtocol6WithError(provider.New("test")())}, Steps: []resource.TestStep{
		{Config: conf(true), Check: resource.TestCheckResourceAttr("danubedata_webhook_config.test", "signing_secret", "test-signature")},
		{Config: conf(false), Check: resource.TestCheckResourceAttr("danubedata_webhook_config.test", "signing_secret", "test-signature")},
		{ResourceName: "danubedata_notification_preference.test", ImportState: true, ImportStateId: "17/8/billing/email", ImportStateVerify: true, ImportStateVerifyIdentifierAttribute: "category"},
		{ResourceName: "danubedata_webhook_config.test", ImportState: true, ImportStateId: "17", ImportStateVerify: true, ImportStateVerifyIdentifierAttribute: "project_id", ImportStateVerifyIgnore: []string{"signing_secret"}},
	}})
}
