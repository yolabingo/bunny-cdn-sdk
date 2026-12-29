package bunnycdn

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func answer(status int, retryAfter string) *http.Response {
	h := http.Header{}
	if retryAfter != "" {
		h.Set("Retry-After", retryAfter)
	}
	return &http.Response{StatusCode: status, Header: h, Body: io.NopCloser(strings.NewReader("body"))}
}

type timeoutError struct{ error }

func (timeoutError) Timeout() bool   { return true }
func (timeoutError) Temporary() bool { return true }

func TestRetryDecisions(t *testing.T) {
	refused := &net.OpError{Op: "dial", Err: errors.New("refused")}
	reset := &net.OpError{Op: "read", Err: errors.New("reset")}
	timeout := timeoutError{errors.New("slow")}
	for _, tt := range []struct {
		name, method string
		status       int
		err          error
		attempts     int
	}{
		{"429 on any method", "POST", 429, nil, 3},
		{"5xx on GET", "GET", 503, nil, 3},
		{"5xx on DELETE", "DELETE", 500, nil, 3},
		{"5xx on PUT may have been applied", "PUT", 503, nil, 1},
		{"4xx", "GET", 404, nil, 1},
		{"never connected", "POST", 0, refused, 3},
		{"timeout on GET", "GET", 0, timeout, 3},
		{"timeout on POST may have been applied", "POST", 0, timeout, 1},
		{"dropped connection", "POST", 0, reset, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var bodies []string
				transport := &RetryTransport{MaxRetries: 2, BackoffBase: time.Second, Base: roundTripFunc(func(r *http.Request) (*http.Response, error) {
					data, _ := io.ReadAll(r.Body)
					bodies = append(bodies, string(data))
					if tt.err != nil {
						return nil, tt.err
					}
					return answer(tt.status, ""), nil
				})}
				req, _ := http.NewRequestWithContext(t.Context(), tt.method, "http://x", strings.NewReader("payload"))
				resp, err := transport.RoundTrip(req)
				if !errors.Is(err, tt.err) {
					t.Errorf("err = %v", err)
				}
				if resp != nil {
					_ = resp.Body.Close()
				}
				if want := slices.Repeat([]string{"payload"}, tt.attempts); !slices.Equal(bodies, want) {
					t.Errorf("sent bodies %q, want %q", bodies, want)
				}
			})
		})
	}
}

func TestRetryDelays(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		var at []time.Duration
		retryAfter := []string{"7", start.Add(20 * time.Second).UTC().Format(http.TimeFormat), "99999"}
		transport := &RetryTransport{MaxRetries: 5, Base: roundTripFunc(func(*http.Request) (*http.Response, error) {
			at = append(at, time.Since(start))
			if len(at) > len(retryAfter) {
				return answer(200, ""), nil
			}
			return answer(429, retryAfter[len(at)-1]), nil
		})}
		req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://x", nil)
		resp, err := transport.RoundTrip(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if want := []time.Duration{0, 7 * time.Second, 20 * time.Second, 80 * time.Second}; !slices.Equal(at, want) {
			t.Errorf("attempts at %v, want %v", at, want)
		}
	})
	transport := &RetryTransport{BackoffBase: time.Second}
	for attempt, limit := range map[int]time.Duration{0: time.Second, 3: 8 * time.Second, 5000: maxDelay} {
		for range 100 {
			if d := transport.delay(attempt, nil); d < 0 || d > limit {
				t.Errorf("attempt %d waits %v, more than %v", attempt, d, limit)
			}
		}
	}
	for _, bad := range []string{"soon", "-5", "NaN"} {
		if d := parseRetryAfter(bad); d != 0 {
			t.Errorf("Retry-After %q waits %v", bad, d)
		}
	}
}

func TestRetryStopsWithTheContext(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		start := time.Now()
		transport := &RetryTransport{MaxRetries: 5, Base: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return answer(429, "30"), nil
		})}
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "http://x", nil)
		resp, err := transport.RoundTrip(req)
		if resp != nil {
			_ = resp.Body.Close()
		}
		if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) != time.Second {
			t.Errorf("err %v after %v", err, time.Since(start))
		}
	})
}
