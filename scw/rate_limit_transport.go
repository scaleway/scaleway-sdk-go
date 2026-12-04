package scw

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/cloudflare/backoff"
	"github.com/scaleway/scaleway-sdk-go/logger"
)

const (
	defaultMaxRetries = 5

	// minBackoffSeconds is the minimum time to wait after a 429, independently
	// from the RetryAfter header
	minBackoffSeconds = 1
	// maxBackoffSeconds is the maximum time to wait after a 429
	maxBackoffSeconds = 30

	// responseHeaderTimeout is the per-attempt timeout for time-to-first-header
	responseHeaderTimeout = 30 * time.Second

	// defaultClientTimeout bounds the whole Do call: attempts, retry sleeps
	// and the response body read. It must comfortably exceed the worst
	// legitimate rate-limit sequence (5 retries x 30s backoff plus attempt
	// time, about 3 minutes).
	defaultClientTimeout = 5 * time.Minute
)

const (
	headerRateLimitRemaining = "RateLimit-Remaining"
	headerRateLimitReset     = "RateLimit-Reset"
)

// rateLimitState stores the current limit state
type rateLimitState struct {
	// mu protects rateLimitState from concurrent edits by different
	// goroutines
	mu sync.Mutex

	// remaining is the number of requests still available for this time window
	remaining int

	// resetTime is the time of window change
	resetTime time.Time
}

// update updates the limit state with the headers values
func (s *rateLimitState) update(remaining int, resetInSeconds int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Cap resetInSeconds to guard against a reset value in an unexpected format
	resetInSeconds = min(resetInSeconds, maxBackoffSeconds)
	s.remaining = remaining
	s.resetTime = time.Now().Add(time.Duration(resetInSeconds) * time.Second)
}

// getWaitDuration computes the time to wait before the next request
func (s *rateLimitState) getWaitDuration() time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.remaining > 0 {
		return 0
	}

	now := time.Now()
	if s.resetTime.After(now) {
		return s.resetTime.Sub(now)
	}

	return 0
}

// RateLimitTransport implements http.RoundTripper
type RateLimitTransport struct {
	Base http.RoundTripper

	// State stores the current limit state values
	State *rateLimitState

	// MaxRetries is the maximum number of 429 retries before returning
	// the response to the caller. Defaults to 5. Can be overridden by accessing
	// the transport via client.Transport.(*RateLimitTransport).
	MaxRetries int
}

// RoundTrip intercepts each SDK request
func (t *RateLimitTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// Use the caller's context to respect its cancellation
	parentCtx := req.Context()

	b := backoff.New(maxBackoffSeconds*time.Second, minBackoffSeconds*time.Second)

	for retry := 0; ; retry++ {
		// Proactive strategy: check if we should wait
		if wait := t.State.getWaitDuration(); wait > 0 {
			if err := sleepWithContext(parentCtx, wait); err != nil {
				return nil, err
			}
		}

		resp, err := t.Base.RoundTrip(req)
		if err != nil {
			return resp, err
		}

		remaining, resetSec, ok := parseRateLimitHeaders(
			getRateLimitHeader(resp.Header, headerRateLimitRemaining),
			getRateLimitHeader(resp.Header, headerRateLimitReset),
		)
		if ok {
			t.State.update(remaining, resetSec)
		}

		// Reactive strategy: 429 handling
		if resp.StatusCode == http.StatusTooManyRequests && retry < t.MaxRetries {
			// Only retry when the body can be safely replayed
			if req.GetBody == nil && req.Body != nil {
				return resp, nil
			}

			if req.GetBody != nil {
				req.Body, err = req.GetBody()
				if err != nil {
					_ = resp.Body.Close()
					return nil, err
				}
			}

			// retryAfterSec := 0
			// if v, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil {
			// 	retryAfterSec = v
			// } else if ok && resetSec > 0 {
			// 	retryAfterSec = resetSec
			// }
			// retryAfterSec = clampRetryAfterSeconds(retryAfterSec, retry)

			err = resp.Body.Close()
			if err != nil {
				return resp, err
			}

			retryAfterSec := int(b.Duration().Seconds())

			logger.Debugf(
				"client: got 429 Too Many Requests, retrying (attempt %d/%d) in %ds\n",
				retry+1, t.MaxRetries, retryAfterSec,
			)

			t.State.update(0, retryAfterSec)

			continue
		}

		// Success, or 404, 500... or exceeded t.MaxRetries of 429s
		return resp, nil
	}
}

func (t *RateLimitTransport) SetInsecureTransport() {
	transport, ok := t.Base.(*http.Transport)
	if !ok {
		// Probably doesn't have a TLSClientConfig anyway
		return
	}

	setInsecureSkipVerify(transport)
}

// sleepWithContext pauses the goroutine, while still listening to context's cancellation.
func sleepWithContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-timer.C:
		// Timer went up
		return nil
	case <-ctx.Done():
		// Request was cancelled
		return ctx.Err()
	}
}

// clampRetryAfterSeconds returns the number of seconds to actually wait before
// a 429 retry.
// - retryAfterSec: the time to wait the server asked for
// - retry: the current attempt number
// It guarantees the wait is never too small (hammering) and never too large (a
// bogus Retry-After: 86400 stalling the whole client).
func clampRetryAfterSeconds(retryAfterSec, retry int) int {
	if floor := minBackoffSeconds << min(retry, 5); retryAfterSec < floor {
		retryAfterSec = floor
	}

	return min(retryAfterSec, maxBackoffSeconds)
}

// getRateLimitHeader returns the value of the standard RateLimit-* header,
// falling back to the legacy "X-" prefixed variant.
func getRateLimitHeader(h http.Header, standardName string) string {
	if v := h.Get(standardName); v != "" {
		return v
	}

	return h.Get("X-" + standardName)
}

// parseRateLimitHeaders parses the RateLimit-Remaining and RateLimit-Reset
// header values.
func parseRateLimitHeaders(remainingStr, resetStr string) (remaining, resetSec int, ok bool) {
	remaining, err := strconv.Atoi(strings.TrimSpace(remainingStr))
	if err != nil || remaining < 0 {
		return 0, 0, false
	}

	resetSec, err = strconv.Atoi(strings.TrimSpace(resetStr))
	if err != nil || resetSec < 0 {
		return 0, 0, false
	}

	return remaining, resetSec, true
}
