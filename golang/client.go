package bunnycdn

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	userAgent      = "bunny-cdn-sdk-go"
	maxConcurrency = 20 // parallel requests in batch methods
)

type options struct {
	baseURL     string
	httpClient  *http.Client
	maxRetries  int
	backoffBase time.Duration
	logger      *slog.Logger
}

// Option configures a client.
type Option func(*options)

// WithBaseURL replaces the API's base URL.
func WithBaseURL(baseURL string) Option { return func(o *options) { o.baseURL = baseURL } }

// WithHTTPClient sends requests through a copy of client, for example to set a proxy or a
// timeout. Unless its CheckRedirect is set, redirects are returned as errors, because
// following one would send the API key to the new host.
func WithHTTPClient(client *http.Client) Option { return func(o *options) { o.httpClient = client } }

// WithMaxRetries retries a failed request up to n times (default 0); see [RetryTransport].
func WithMaxRetries(n int) Option { return func(o *options) { o.maxRetries = n } }

// WithBackoffBase sets the first retry's maximum delay (default 500ms); see [RetryTransport].
func WithBackoffBase(d time.Duration) Option { return func(o *options) { o.backoffBase = d } }

// WithLogger sets the logger (default [slog.Default]). Failed requests and retries are logged
// at debug level, and response values that don't fit Bunny's spec at warn level. Secrets are
// redacted.
func WithLogger(logger *slog.Logger) Option { return func(o *options) { o.logger = logger } }

// client is the HTTP core that the service clients share.
type client struct {
	apiKey  string
	baseURL string
	http    *http.Client
	logger  *slog.Logger
}

// defaultTransport is shared, so that clients reuse connections.
var defaultTransport = sync.OnceValue(func() *http.Transport {
	return &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   maxConcurrency,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 60 * time.Second,
	}
})

func newClient(apiKey, baseURL string, opts []Option) client {
	o := options{baseURL: baseURL, backoffBase: defaultBackoffBase}
	for _, opt := range opts {
		opt(&o)
	}
	if o.logger == nil {
		o.logger = slog.Default()
	}
	hc := http.Client{Transport: defaultTransport()}
	if o.httpClient != nil {
		hc = *o.httpClient
	}
	if hc.CheckRedirect == nil {
		hc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	}
	if o.maxRetries > 0 {
		hc.Transport = &RetryTransport{
			Base: hc.Transport, MaxRetries: o.maxRetries, BackoffBase: o.backoffBase, Logger: o.logger,
		}
	}
	return client{apiKey: apiKey, baseURL: strings.TrimRight(o.baseURL, "/"), http: &hc, logger: o.logger}
}

// Do calls an endpoint that has no method here, or sends a body that the typed methods can't,
// such as an explicit null. The path is relative to the client's base URL and must already be
// escaped. A nil body sends none. A non-nil out receives the decoded JSON response; it is left
// unchanged when the response is empty.
func (c *client) Do(ctx context.Context, method, path string, query url.Values, body, out any) error {
	var payload io.Reader
	header := http.Header{}
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("bunnycdn: encoding the request body: %w", err)
		}
		payload = bytes.NewReader(data)
		header.Set("Content-Type", "application/json")
	}
	data, err := c.send(ctx, method, path, query, header, payload)
	if err != nil || out == nil || len(data) == 0 {
		return err
	}
	return c.decode(ctx, method, path, data, out)
}

func (c *client) decode(ctx context.Context, method, path string, data []byte, out any) error {
	mismatches, err := decodeLenient(data, out)
	if err != nil {
		return fmt.Errorf("bunnycdn: decoding the response of %s %s: %w", method, path, err)
	}
	if len(mismatches) > 0 {
		c.logger.LogAttrs(ctx, slog.LevelWarn, "bunnycdn: response_type_mismatch",
			slog.String("method", method), slog.String("path", redactString(path)), slog.Any("mismatches", mismatches))
	}
	return nil
}

// send makes one API call and returns the response body.
func (c *client) send(
	ctx context.Context, method, path string, query url.Values, header http.Header, body io.Reader,
) ([]byte, error) {
	target := c.baseURL + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return nil, fmt.Errorf("bunnycdn: building the request: %w", err)
	}
	if header != nil {
		req.Header = header
	}
	req.Header.Set("AccessKey", c.apiKey)
	req.Header.Set("User-Agent", userAgent)
	return c.roundTrip(req)
}

func (c *client) roundTrip(req *http.Request) ([]byte, error) {
	resp, err := c.http.Do(req) //nolint:gosec // the caller chooses the base URL
	if err != nil {
		return nil, c.connectionError(req, err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, c.connectionError(req, err)
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return data, nil
	}
	logFailure(c.logger, req, resp, data)
	return nil, &APIError{
		StatusCode: resp.StatusCode, Message: errorMessage(data, resp.StatusCode), Header: resp.Header, Body: data,
	}
}

func (c *client) connectionError(req *http.Request, err error) error {
	// url.Error repeats the URL, which can hold a secret; ConnectionError adds a redacted one.
	if ue, ok := errors.AsType[*url.Error](err); ok {
		err = ue.Err
	}
	target := redactString(req.URL.String())
	c.logger.LogAttrs(req.Context(), slog.LevelDebug, "bunnycdn: request_error",
		slog.String("method", req.Method), slog.String("url", target), slog.String("error", err.Error()))
	return &ConnectionError{Method: req.Method, URL: target, Err: err}
}

// segment escapes s as one path segment.
func segment(s string) string {
	// QueryEscape also escapes the sub-delimiters that PathEscape leaves, such as "+".
	return strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
}

func value[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}
