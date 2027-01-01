package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"time"
)

// RetryDelay is the pause before the first retry; it doubles each time, up to 30s. Tests shorten it.
var RetryDelay = time.Second

// pollInterval spaces the status checks of a wait: the API's request limit is shared by a whole project.
const pollInterval = 10 * time.Second

// maxAttempts bounds one request (about 90s of pauses), so a broken API cannot hang a plan.
const maxAttempts = 8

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
	delay := RetryDelay
	for n := 1; ; n++ {
		err := attempt()
		var again *retryable
		if !errors.As(err, &again) {
			return err
		}
		wait := max(delay, again.after)
		_, bounded := ctx.Deadline()
		if n == maxAttempts || (!bounded && wait > time.Minute) {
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
	if _, ok := ctx.Deadline(); ok {
		return context.WithCancel(ctx)
	}
	return context.WithTimeout(ctx, def)
}
