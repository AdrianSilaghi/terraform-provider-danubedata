package client

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"time"
)

// RetryDelay is the pause before the first retry; it doubles each time, up to 30s. Tests shorten it.
var RetryDelay = time.Second

// pollInterval spaces the status checks of a wait: the API's request limit is shared by a whole project.
var pollInterval = 10 * time.Second

// maxAttempts bounds one request (about 90s of pauses), so a broken API cannot hang a plan.
const maxAttempts = 8

// outagePauses is how long a wait's status check keeps trying, in RetryDelays: 10 minutes. Giving up
// sooner would taint a healthy resource, and the next apply would replace it.
const outagePauses = 600

type pollingKey struct{}

// polling marks the reads of a wait, which last through an outage instead of stopping at maxAttempts.
func polling(ctx context.Context) context.Context { return context.WithValue(ctx, pollingKey{}, true) }

func isPolling(ctx context.Context) bool { return ctx.Value(pollingKey{}) != nil }

// idempotentCreate matches the creates whose answer the API replays for a repeated Idempotency-Key.
var idempotentCreate = regexp.MustCompile(`^/(vps(/[^/]+/volumes)?|database(/[^/]+/replicas)?|cache|queue|apps|kubernetes(/[^/]+/pools)?|floating-ips|private-networks|serverless(/[^/]+/(schedules|volumes|volume-backups))?|static-sites|storage/buckets|snapshots/(vps|cache|database))$`)

// retryable marks a failed attempt that is safe to send again.
type retryable struct {
	err   error
	after time.Duration
}

func (r *retryable) Error() string { return r.err.Error() }

func retryAfter(header string) time.Duration {
	if seconds, err := strconv.Atoi(header); err == nil {
		return time.Duration(seconds) * time.Second
	}
	if at, err := http.ParseTime(header); err == nil {
		return time.Until(at)
	}
	return 0
}

// withRetries repeats attempt while it reports a retryable failure, and returns the API's own last error.
func withRetries(ctx context.Context, attempt func() error) error {
	delay, started := RetryDelay, time.Now()
	for n := 1; ; n++ {
		err := attempt()
		var again *retryable
		if !errors.As(err, &again) {
			return err
		}
		wait := max(delay, again.after)
		_, bounded := ctx.Deadline()
		// A host that does not resolve at the first try is most likely a mistyped base_url. Later on the
		// network has dropped, and giving up would lose the answer of a create.
		var dns *net.DNSError
		exhausted := n >= maxAttempts || (n == 1 && errors.As(again.err, &dns) && dns.IsNotFound)
		if isPolling(ctx) {
			exhausted = time.Since(started) >= outagePauses*RetryDelay
		}
		if exhausted || (!bounded && wait > time.Minute) {
			return again.err
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("%w; last answer: %w", ctx.Err(), again.err)
		case <-time.After(wait):
		}
		delay = min(2*delay, 30*time.Second)
	}
}

// waitContext bounds a wait by def unless the caller's timeouts block already set a deadline.
func waitContext(ctx context.Context, def time.Duration) (context.Context, context.CancelFunc) {
	ctx = polling(ctx)
	if _, ok := ctx.Deadline(); ok {
		return context.WithCancel(ctx)
	}
	return context.WithTimeout(ctx, def)
}
