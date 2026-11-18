package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

const guardParent = "00000000-0000-4000-8000-000000000011"
const guardChild = "00000000-0000-4000-8000-000000000012"

func TestFloatingIPConfirmationRequiresCurrentGenerationAndAppliedTarget(t *testing.T) {
	generation := int64(3)
	target := guardChild
	for _, tc := range []struct {
		name, status                string
		generation, applied         int64
		desired, routed             *string
		release, missing, wantError bool
	}{
		{"attached", "attached", 3, 3, &target, &target, false, false, false},
		{"detached", "reserved", 3, 3, nil, nil, false, false, false},
		{"stale acknowledgment", "attached", 4, 4, &target, &target, false, false, true},
		{"reported routing failure", "error", 3, 3, nil, nil, false, false, true},
		{"release refused", "reserved", 3, 3, nil, nil, true, false, true},
		{"confirmed release", "", 0, 0, nil, nil, true, true, false},
		{"missing during attach", "", 0, 0, nil, nil, false, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := newTestServer(func(w http.ResponseWriter, r *http.Request) {
				if tc.missing {
					w.WriteHeader(404)
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"data": FloatingIP{ID: guardParent, Status: tc.status, Generation: &tc.generation, AppliedGeneration: &tc.applied, Desired: tc.desired, Applied: tc.routed}})
			})
			defer server.Close()
			wanted := ""
			if tc.desired != nil {
				wanted = *tc.desired
			}
			e := newTestClient(server).WaitFloatingIP(context.Background(), &FloatingIP{ID: guardParent, Generation: &generation}, wanted, tc.release)
			if (e != nil) != tc.wantError {
				t.Fatalf("confirmation error %v", e)
			}
		})
	}
}

func TestRegistryKeyRevocationNeedsMatchingRevocationReceipt(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		status     int
		wantError  bool
	}{
		{"idempotent missing", "", 404, false}, {"permission denied", "", 403, true}, {"ambiguous success", "{}", 200, true}, {"wrong key", fmt.Sprintf(`{"data":{"id":%q,"revoked_at":"now"}}`, guardParent), 200, true}, {"revoked", fmt.Sprintf(`{"data":{"id":%q,"revoked_at":"now"}}`, guardChild), 200, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := newTestServer(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "DELETE" || r.URL.Path != "/registry/access-keys/"+guardChild || r.Header.Get("X-Team-Id") != "7" {
					t.Errorf("invalid revoke target")
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			})
			defer server.Close()
			err := New(Config{BaseURL: server.URL, TeamID: 7}).RevokeRegistryKey(context.Background(), 7, guardChild)
			if (err != nil) != tc.wantError {
				t.Fatalf("revocation error %v", err)
			}
		})
	}
}

func TestVolumeConfirmationDistinguishesWrongParentMissingAndForbidden(t *testing.T) {
	for _, tc := range []struct {
		name, parent, status string
		httpStatus           int
		size                 int64
		wantError            bool
	}{
		{"attached", guardParent, "attached", 200, 8, false}, {"foreign child", guardChild, "attached", 200, 8, true}, {"failed attachment", guardParent, "failed", 200, 8, true}, {"deleted", "", "", 404, 0, false}, {"inaccessible", "", "", 403, 0, true}, {"missing after create", "", "", 404, 8, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := newTestServer(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.httpStatus)
				if tc.httpStatus == 200 {
					_ = json.NewEncoder(w).Encode(map[string]any{"volume": VpsVolume{ID: guardChild, VpsID: tc.parent, Size: 8, Status: tc.status}})
				}
			})
			defer server.Close()
			v, e := newTestClient(server).WaitVpsVolume(context.Background(), guardParent, guardChild, tc.size)
			if (e != nil) != tc.wantError || !tc.wantError && (v == nil) != (tc.size == 0) {
				t.Fatalf("volume=%v error=%v", v, e)
			}
		})
	}
}
func TestBucketPolicyEmptyReadbackIsRequiredForClear(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		wantError  bool
	}{
		{"cleared", `{"custom_policy_statements":[]}`, false}, {"missing", `{}`, true}, {"null", `{"custom_policy_statements":null}`, true}, {"invalid", `{"custom_policy_statements":123}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := newTestServer(func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					Statements []map[string]any `json:"custom_policy_statements"`
				}
				if r.Method != "PUT" || json.NewDecoder(r.Body).Decode(&body) != nil || body.Statements == nil || len(body.Statements) != 0 {
					t.Error("clear requires an explicit empty array")
				}
				fmt.Fprint(w, tc.body)
			})
			defer server.Close()
			_, e := newTestClient(server).BucketPolicy(context.Background(), guardParent, []map[string]any{})
			if (e != nil) != tc.wantError {
				t.Fatalf("clear error=%v", e)
			}
		})
	}
}

func TestRegistryKeyRefusesInvalidInputsBeforeRequest(t *testing.T) {
	server := newTestServer(func(w http.ResponseWriter, r *http.Request) { t.Error("unexpected API call") })
	defer server.Close()
	c := New(Config{BaseURL: server.URL, TeamID: 7})
	ctx := context.Background()
	if _, _, err := c.CreateRegistryKey(ctx, 8, "reader", "pull", nil); err == nil {
		t.Error("foreign project key creation accepted")
	}
	for _, scope := range []struct {
		team int64
		id   string
	}{{8, guardChild}, {7, "invalid"}} {
		if _, err := c.FindRegistryKey(ctx, scope.team, scope.id); err == nil {
			t.Error("invalid lookup accepted")
		}
		if err := c.RevokeRegistryKey(ctx, scope.team, scope.id); err == nil {
			t.Error("invalid revocation accepted")
		}
	}
}

func TestRegistryKeyLookupRequiresCompleteMetadata(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		status     int
	}{
		{"missing list", "{}", 200},
		{"unexpected page", `{"data":[],"pagination":{"current_page":2,"last_page":2}}`, 200},
		{"incomplete item", `{"data":[{}],"pagination":{"current_page":1,"last_page":1}}`, 200},
		{"access denied", "", 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := newTestServer(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(tc.status); fmt.Fprint(w, tc.body) })
			defer server.Close()
			_, err := New(Config{BaseURL: server.URL, TeamID: 7}).FindRegistryKey(context.Background(), 7, guardChild)
			if err == nil || IsNotFound(err) {
				t.Fatalf("uncertain lookup treated as missing: %v", err)
			}
		})
	}
}

func TestWebhookGuardsRejectScopeMismatchAndInvalidReceipts(t *testing.T) {
	for _, tc := range []struct {
		name   string
		team   int64
		body   string
		status int
	}{
		{"foreign project", 8, "", 200}, {"missing enabled", 7, "{}", 200}, {"non-JSON error", 7, "malformed", 200}, {"denied", 7, "hidden credential", 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := newTestServer(func(w http.ResponseWriter, r *http.Request) {
				if tc.team != 7 {
					t.Error("foreign project request sent")
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			})
			defer server.Close()
			c := New(Config{BaseURL: server.URL, TeamID: 7})
			ctx := context.Background()
			if _, err := c.GetWebhook(ctx, tc.team); err == nil || strings.Contains(err.Error(), "hidden credential") {
				t.Errorf("invalid read diagnostics: %v", err)
			}
			if _, err := c.SetWebhook(ctx, tc.team, "https://example.invalid/", true); err == nil || strings.Contains(err.Error(), "hidden credential") {
				t.Errorf("invalid update diagnostics: %v", err)
			}
		})
	}
}

func TestNotificationPreferenceRefusesUnconfirmedUpdates(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		httpStatus int
		team       int64
	}{
		{"foreign team", "", 200, 8}, {"missing identity", "{}", 200, 7}, {"wrong user", `{"project_id":7,"user_id":2}`, 200, 7}, {"unavailable channel", `{"project_id":7,"user_id":1,"preferences":[]}`, 200, 7}, {"server error", "", 500, 7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := newTestServer(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || tc.team != 7 {
					t.Errorf("unexpected %s for team %d", r.Method, tc.team)
				}
				w.WriteHeader(tc.httpStatus)
				fmt.Fprint(w, tc.body)
			})
			defer server.Close()
			e := New(Config{BaseURL: server.URL, TeamID: 7}).SetPreference(context.Background(), tc.team, 1, Preference{Category: "billing", Channel: "email"})
			if e == nil {
				t.Fatal("unconfirmed update accepted")
			}
		})
	}
}

func TestVpsReadRejectsMismatchedConfigurationIdentity(t *testing.T) {
	for _, id := range []string{"", guardChild} {
		server := newTestServer(func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]any{"instance": map[string]any{"id": id, "configuration": map[string]bool{"auto_start": true}}})
		})
		vps, err := newTestClient(server).GetVps(context.Background(), guardParent)
		server.Close()
		if err == nil || vps != nil {
			t.Errorf("accepted unconfirmed VPS identity %q", id)
		}
	}
}
