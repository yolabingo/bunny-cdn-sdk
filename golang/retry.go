package bunnycdn

import (
	"errors"
	"io"
	"log/slog"
	"math"
	"math/rand/v2"
	"net"
	"net/http"
	"strconv"
	"time"
)

const (
	defaultBackoffBase = 500 * time.Millisecond
	maxDelay           = time.Minute
)

// RetryTransport retries failed requests with exponential backoff and full jitter. Clients made
// with [WithMaxRetries] use it; wrap your own transport with it for anything else.
//
// It retries a connection that was never made and HTTP 429 (after Retry-After, up to a minute)
// for every method. It retries 5xx responses and other timeouts only for GET, HEAD, OPTIONS and
// DELETE, because Bunny may already have applied the others: it uses PUT to add DNS records.
// A body that can't be sent twice (GetBody is nil) is never retried.
type RetryTransport struct {
	Base        http.RoundTripper // default http.DefaultTransport
	MaxRetries  int               // retries after the first attempt
	BackoffBase time.Duration     // retry n (from 0) waits up to BackoffBase * 2^n, at most a minute
	Logger      *slog.Logger      // optional
}

// RoundTrip implements [http.RoundTripper].
func (t *RetryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	base := t.Base
	if base == nil {
		base = http.DefaultTransport
	}
	hasBody := req.Body != nil && req.Body != http.NoBody
	if hasBody && req.GetBody == nil {
		return base.RoundTrip(req)
	}
	attemptReq := req
	for attempt := 0; ; attempt++ {
		resp, err := base.RoundTrip(attemptReq)
		if attempt >= t.MaxRetries || req.Context().Err() != nil || !shouldRetry(req.Method, resp, err) {
			return resp, err
		}
		delay := t.delay(attempt, resp)
		t.log(req, attempt+1, delay, resp, err)
		if resp != nil {
			// Read what is left, so that the connection can be reused.
			_, _ = io.CopyN(io.Discard, resp.Body, 64<<10)
			_ = resp.Body.Close()
		}
		timer := time.NewTimer(delay)
		select {
		case <-timer.C:
		case <-req.Context().Done():
			timer.Stop()
			return nil, req.Context().Err()
		}
		attemptReq = req.Clone(req.Context())
		if hasBody {
			if attemptReq.Body, err = req.GetBody(); err != nil {
				return nil, err
			}
		}
	}
}

func shouldRetry(method string, resp *http.Response, err error) bool {
	safe := method == http.MethodGet || method == http.MethodHead ||
		method == http.MethodOptions || method == http.MethodDelete
	if err != nil {
		op, ok := errors.AsType[*net.OpError](err)
		neverSent := ok && (op.Op == "dial" || op.Op == "proxyconnect")
		return neverSent || (safe && isTimeout(err))
	}
	return resp.StatusCode == http.StatusTooManyRequests ||
		(safe && resp.StatusCode >= 500 && resp.StatusCode < 600)
}

func (t *RetryTransport) delay(attempt int, resp *http.Response) time.Duration {
	if resp != nil && resp.StatusCode == http.StatusTooManyRequests {
		if after := resp.Header.Get("Retry-After"); after != "" {
			return parseRetryAfter(after)
		}
	}
	limit := min(float64(maxDelay), float64(t.BackoffBase)*math.Pow(2, float64(attempt)))
	return time.Duration(rand.Float64() * limit) //nolint:gosec // jitter needs no secure randomness
}

// parseRetryAfter reads seconds or an HTTP date, limited to 0..maxDelay. Anything else is 0.
func parseRetryAfter(s string) time.Duration {
	if secs, err := strconv.ParseFloat(s, 64); err == nil && !math.IsNaN(secs) {
		return time.Duration(min(max(secs, 0), maxDelay.Seconds()) * float64(time.Second))
	}
	if at, err := http.ParseTime(s); err == nil {
		return min(max(time.Until(at), 0), maxDelay)
	}
	return 0
}

func (t *RetryTransport) log(req *http.Request, attempt int, delay time.Duration, resp *http.Response, err error) {
	if t.Logger == nil {
		return
	}
	var reason string
	if err != nil {
		reason = err.Error()
	} else {
		reason = resp.Status
	}
	t.Logger.LogAttrs(req.Context(), slog.LevelDebug, "bunnycdn: request_retry",
		slog.String("method", req.Method), slog.String("url", redactString(req.URL.String())),
		slog.Int("attempt", attempt), slog.Int("max_retries", t.MaxRetries),
		slog.Duration("delay", delay), slog.String("reason", reason))
}
