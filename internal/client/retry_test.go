package client

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestRetries(t *testing.T) {
	const ok = `{}`
	inProgress := `{"error":{"code":"idempotency.in_progress"}}`
	for _, tc := range []struct {
		name, method, path string
		statuses           []int // 0 drops the connection; the call after the last one answers 200
		body               string
		wantCalls          int
		wantErr, wantKey   bool
	}{
		{"read after 502 and 429", "GET", "/queue", []int{502, 429}, ok, 3, false, false},
		{"read after a dropped connection", "GET", "/queue", []int{0}, ok, 2, false, false},
		{"read refused", "GET", "/queue", []int{403}, ok, 1, true, false},
		{"read that never recovers", "GET", "/queue", slices.Repeat([]int{500}, 20), ok, maxAttempts, true, false},
		{"create with a lost answer", "POST", "/queue", []int{0}, ok, 2, false, true},
		{"create still running", "POST", "/vps", []int{409}, inProgress, 2, false, true},
		{"nested create", "POST", "/kubernetes/x/pools", []int{0}, ok, 2, false, true},
		{"create refused", "POST", "/queue", []int{409}, ok, 1, true, true},
		{"create is not repeated on 500", "POST", "/queue", []int{500}, ok, 1, true, true},
		{"create the API answers 502", "POST", "/queue", []int{502}, ok, 1, true, true},
		{"create behind a gateway timeout", "POST", "/queue", []int{504}, "<html>504</html>", 2, false, true},
		{"create behind a bad gateway", "POST", "/queue", []int{502}, "<html>502</html>", 2, false, true},
		{"create the API cannot replay", "POST", "/firewalls", []int{0}, ok, 1, true, false},
		{"update", "PUT", "/queue/x", []int{502}, ok, 1, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex // a dropped connection lets the client move on before its handler ends
			var keys, bodies []string
			s := newTestServer(func(w http.ResponseWriter, r *http.Request) {
				sent, _ := io.ReadAll(r.Body)
				mu.Lock()
				n := len(keys)
				keys, bodies = append(keys, r.Header.Get("Idempotency-Key")), append(bodies, string(sent))
				mu.Unlock()
				if n >= len(tc.statuses) {
					io.WriteString(w, ok)
					return
				}
				if tc.statuses[n] == 0 {
					conn, _, _ := w.(http.Hijacker).Hijack()
					conn.Close()
					return
				}
				w.WriteHeader(tc.statuses[n])
				io.WriteString(w, tc.body)
			})
			defer s.Close()
			// A fresh connection each time, so net/http's own replay of keyed requests stays out of the count.
			c := newTestClient(s)
			c.httpClient.Transport = &http.Transport{DisableKeepAlives: true}
			err := c.doRequest(context.Background(), tc.method, tc.path, map[string]string{"name": "a"}, nil)
			mu.Lock()
			defer mu.Unlock()
			if (err != nil) != tc.wantErr || len(keys) != tc.wantCalls {
				t.Fatalf("err=%v calls=%d, want error %v and %d calls", err, len(keys), tc.wantErr, tc.wantCalls)
			}
			for i := range keys {
				if (keys[i] != "") != tc.wantKey || keys[i] != keys[0] || bodies[i] != bodies[0] {
					t.Fatalf("keys %q bodies %q", keys, bodies)
				}
			}
		})
	}
}

func TestRetryAfterIsHonouredWithinTheDeadline(t *testing.T) {
	s := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "3600")
		w.WriteHeader(429)
	})
	defer s.Close()
	c := newTestClient(s)
	// Nothing to bound the wait: an hour is not slept through.
	if err := c.doRequest(context.Background(), "GET", "/queue", nil, nil); err == nil || !strings.Contains(err.Error(), "429") {
		t.Fatalf("got %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	started := time.Now()
	err := c.doRequest(ctx, "GET", "/queue", nil, nil)
	if err == nil || !strings.Contains(err.Error(), "429") || time.Since(started) < 50*time.Millisecond {
		t.Fatalf("got %v after %s", err, time.Since(started))
	}
}

func TestFailedResizeEndsTheWait(t *testing.T) {
	const parent, id = "11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222"
	s := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"volume":{"id":"`+id+`","vps_instance_id":"`+parent+`","size_gb":10,"status":"attached","failure_reason":"disk pool full"}}`)
	})
	defer s.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_, err := newTestClient(s).WaitVpsVolume(ctx, parent, id, 20)
	if err == nil || !strings.Contains(err.Error(), "disk pool full") {
		t.Fatalf("got %v", err)
	}
}

type unresolved struct{ calls int }

func (u *unresolved) RoundTrip(*http.Request) (*http.Response, error) {
	u.calls++
	return nil, &net.DNSError{Err: "no such host", Name: "api.invalid", IsNotFound: true}
}

// answers fails each call with the next error, then answers 200.
type answers struct {
	errs  []error
	calls int
}

func (a *answers) RoundTrip(*http.Request) (*http.Response, error) {
	a.calls++
	if a.calls <= len(a.errs) {
		return nil, a.errs[a.calls-1]
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{}`))}, nil
}

// The network drops after a request went out: the retry cannot resolve the host until it is back.
func TestHostLostAfterTheFirstAttemptIsRetried(t *testing.T) {
	for _, method := range []string{"GET", "POST"} {
		network := &answers{errs: []error{errors.New("connection reset"), &net.DNSError{Err: "no such host", Name: "api.invalid", IsNotFound: true}}}
		c := New(Config{BaseURL: "http://api.invalid", APIToken: "x"})
		c.httpClient.Transport = network
		if err := c.doRequest(context.Background(), method, "/queue", nil, nil); err != nil || network.calls != 3 {
			t.Errorf("%s: err=%v calls=%d", method, err, network.calls)
		}
	}
}

func TestOutages(t *testing.T) {
	down := &unresolved{}
	c := New(Config{BaseURL: "http://api.invalid", APIToken: "x"})
	c.httpClient.Transport = down
	if err := c.doRequest(context.Background(), "GET", "/queue", nil, nil); err == nil || down.calls != 1 {
		t.Fatalf("a mistyped host: err=%v calls=%d", err, down.calls)
	}
	// A wait goes on for outagePauses, well past a single read's attempts, and then gives up.
	down.calls = 0
	started := time.Now()
	err := c.doRequest(polling(context.Background()), "GET", "/queue", nil, nil)
	if err == nil || down.calls <= maxAttempts || time.Since(started) < outagePauses*RetryDelay {
		t.Fatalf("a wait: err=%v calls=%d after %s", err, down.calls, time.Since(started))
	}
}

func TestResizeIgnoresAnEarlierFailureOnTheFirstRead(t *testing.T) {
	const parent, id = "11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222"
	reads := 0
	s := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		reads++
		state := `"size_gb":10,"status":"attached","failure_reason":"earlier"`
		if reads > 1 {
			state = `"size_gb":20,"status":"attached"`
		}
		io.WriteString(w, `{"volume":{"id":"`+id+`","vps_instance_id":"`+parent+`",`+state+`}}`)
	})
	defer s.Close()
	if _, err := newTestClient(s).WaitVpsVolume(context.Background(), parent, id, 20); err != nil {
		t.Fatal(err)
	}
}

func TestServerlessRefusalKeepsTheReason(t *testing.T) {
	for status, shown := range map[int]bool{403: true, 409: true, 429: true, 500: false} {
		s := newTestServer(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(status)
			io.WriteString(w, `{"error":"A deployment is already in progress, not plain-fixture."}`)
		})
		_, err := newTestClient(s).CreateServerless(context.Background(), CreateServerlessRequest{EnvironmentVariables: map[string]string{"TOKEN": "plain-fixture"}})
		got := err.Error()
		if strings.Contains(got, "in progress") != shown || strings.Contains(got, "plain-fixture") {
			t.Errorf("%d: %s", status, got)
		}
		s.Close()
	}
}

func TestServerlessValidationKeepsTheReason(t *testing.T) {
	s := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(422)
		io.WriteString(w, `{"message":"x","errors":{"name":["The name has already been taken, not plain-fixture."],"environment_variables.TOKEN":["bad env-fixture"]}}`)
	})
	defer s.Close()
	_, err := newTestClient(s).CreateServerless(context.Background(), CreateServerlessRequest{EnvironmentVariables: map[string]string{"TOKEN": "plain-fixture"}})
	got := err.Error()
	if !strings.Contains(got, "already been taken") || strings.Contains(got, "plain-fixture") || strings.Contains(got, "env-fixture") {
		t.Fatalf("got %s", got)
	}
}
