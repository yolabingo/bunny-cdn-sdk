package bunnycdn

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yolabingo/bunny-cdn-sdk/golang/models/core"
)

// serve starts a server and returns the shared client core for it.
func serve(t *testing.T, handler http.HandlerFunc, opts ...Option) *client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	c := newClient("key", server.URL, opts)
	return &c
}

func debugLogger(buf *bytes.Buffer) *slog.Logger {
	return slog.New(slog.NewJSONHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
}

func TestAPIErrors(t *testing.T) {
	sentinels := []error{ErrAuthentication, ErrNotFound, ErrRateLimit, ErrServer}
	for _, tt := range []struct {
		status        int
		body, message string
		is            error
	}{
		{401, `{"Message":"bad key"}`, "bad key", ErrAuthentication},
		{404, `not json`, "not json", ErrNotFound},
		{429, ``, "Too Many Requests", ErrRateLimit},
		{503, `{"Message":""}`, `{"Message":""}`, ErrServer},
		{400, `["x"]`, `["x"]`, nil},
	} {
		c := serve(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(tt.status)
			_, _ = io.WriteString(w, tt.body)
		})
		err := c.Do(t.Context(), "GET", "/x", nil, nil, nil)
		apiErr, ok := errors.AsType[*APIError](err)
		if !ok || apiErr.StatusCode != tt.status || apiErr.Message != tt.message || string(apiErr.Body) != tt.body {
			t.Errorf("status %d: got %#v", tt.status, err)
		}
		for _, sentinel := range sentinels {
			if errors.Is(err, sentinel) != (sentinel == tt.is) { //nolint:errorlint // compares the sentinels themselves
				t.Errorf("status %d: errors.Is(%v) is wrong", tt.status, sentinel)
			}
		}
	}
}

// Following a redirect would send the AccessKey header to another host.
func TestRedirectsDoNotLeakTheKey(t *testing.T) {
	leaked := false
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { leaked = true }))
	defer other.Close()
	redirect := func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, other.URL, http.StatusFound) }
	for _, opts := range [][]Option{nil, {WithHTTPClient(&http.Client{})}, {WithMaxRetries(1)}} {
		err := serve(t, redirect, opts...).Do(t.Context(), "GET", "/x", nil, nil, nil)
		if apiErr, ok := errors.AsType[*APIError](err); !ok || apiErr.StatusCode != http.StatusFound || leaked {
			t.Errorf("err = %v, leaked = %v", err, leaked)
		}
	}
}

func TestWithHTTPClientLeavesTheClientUnchanged(t *testing.T) {
	hc := &http.Client{}
	newClient("key", "http://x", []Option{WithHTTPClient(hc), WithMaxRetries(2)})
	if hc.Transport != nil || hc.CheckRedirect != nil {
		t.Error("changed the caller's http.Client")
	}
}

func TestConnectionErrors(t *testing.T) {
	c := newClient("key", "http://127.0.0.1:1", nil)
	err := c.Do(t.Context(), "GET", "/x?token=hunter2", nil, nil, nil)
	connErr, ok := errors.AsType[*ConnectionError](err)
	if !ok || connErr.Timeout() || strings.Contains(err.Error(), "hunter2") {
		t.Errorf("refused: %v", err)
	}

	release := make(chan struct{})
	slow := serve(t, func(http.ResponseWriter, *http.Request) { <-release })
	defer close(release)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	err = slow.Do(ctx, "GET", "/x", nil, nil, nil)
	if connErr, ok := errors.AsType[*ConnectionError](err); !ok || !connErr.Timeout() || !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("timeout: %v", err)
	}

	cut := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "10")
		_, _ = io.WriteString(w, "half")
	})
	if _, ok := errors.AsType[*ConnectionError](cut.Do(t.Context(), "GET", "/x", nil, nil, nil)); !ok {
		t.Error("a truncated response must be a ConnectionError")
	}
}

func TestRequestsSendOnlySetFields(t *testing.T) {
	for _, tt := range []struct {
		body any
		want string
	}{
		{core.UpdateDnsZoneModel{}, `{}`},
		{core.UpdateDnsZoneModel{SoaEmail: new("")}, `{"SoaEmail":""}`},
		{core.PullZoneSettingsModel{EnableLogging: new(false), BlockedCountries: []string{}}, `{"EnableLogging":false,"BlockedCountries":[]}`},
		{map[string]any{"Name": nil}, `{"Name":null}`},
	} {
		var got string
		c := serve(t, func(_ http.ResponseWriter, r *http.Request) {
			data, _ := io.ReadAll(r.Body)
			got = string(data)
		})
		if err := c.Do(t.Context(), "POST", "/x", nil, tt.body, nil); err != nil {
			t.Fatal(err)
		}
		if !sameJSON(got, tt.want) {
			t.Errorf("sent %s, want %s", got, tt.want)
		}
	}
}

func TestDecodeKeepsWhatFits(t *testing.T) {
	var out struct {
		ID    *int64             `json:"Id"`
		Big   *int64             `json:"Big"`
		Name  *string            `json:"Name"`
		Rate  *float64           `json:"Rate"`
		On    *bool              `json:"On"`
		Tags  []string           `json:"Tags"`
		Zone  *core.DnsZoneModel `json:"Zone"`
		Chart map[string]int64   `json:"Chart"`
		Any   any                `json:"Any"`
		Last  *string            `json:"Last"`
		Null  *string            `json:"Null"`
	}
	mismatches, err := decodeLenient([]byte(`{"Id":"x","Big":9007199254740993,"Name":5,"Rate":1,"On":"yes",
		"Tags":{},"Zone":{"Id":1.5,"Domain":"d","New":[1]},"Chart":{"a":1,"b":"2"},"Any":[1],"Last":"kept","Null":null}`), &out)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"/Id: expected int64, got string", "/Name: expected string, got number", "/On: expected bool, got string",
		"/Tags: expected []string, got {", "/Zone/Id: expected int64, got number", "/Chart/b: expected int64, got string",
	}
	if strings.Join(mismatches, "\n") != strings.Join(want, "\n") {
		t.Errorf("mismatches:\n%s", strings.Join(mismatches, "\n"))
	}
	if out.ID != nil || out.Name != nil || out.On != nil || out.Tags != nil || out.Zone.Id != nil || out.Null != nil {
		t.Error("a value that doesn't fit must be left unset")
	}
	if *out.Big != 9007199254740993 || *out.Rate != 1 || *out.Zone.Domain != "d" || out.Chart["a"] != 1 || *out.Last != "kept" {
		t.Errorf("lost values that fit: %+v", out)
	}
	if _, err := decodeLenient([]byte(`{"Id":`), &out); err == nil {
		t.Error("broken JSON must fail")
	}
	many := []byte(`{"Tags":[` + strings.Repeat("1,", 100) + `1]}`)
	if mismatches, _ := decodeLenient(many, &out); len(mismatches) != maxMismatches+1 {
		t.Errorf("reported %d mismatches", len(mismatches))
	}
}

func TestMismatchIsLoggedAsAWarning(t *testing.T) {
	var buf bytes.Buffer
	c := serve(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, `{"Id":"x"}`) },
		WithLogger(slog.New(slog.NewTextHandler(&buf, nil))))
	if err := c.Do(t.Context(), "GET", "/x", nil, nil, &core.DnsZoneModel{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "level=WARN") || !strings.Contains(buf.String(), "/Id: expected int64") {
		t.Errorf("logged %q", buf.String())
	}
}

func TestLogsHoldNoSecrets(t *testing.T) {
	var buf bytes.Buffer
	c := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Set-Cookie", "s3cret-cookie")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = io.WriteString(w, `{"Message":"visible","Zone":[{"ReadOnlyPassword":"s3cret-response"}]}`)
	}, WithLogger(debugLogger(&buf)), WithMaxRetries(1), WithBackoffBase(time.Nanosecond))
	c.apiKey = "s3cret-key"
	body := map[string]any{"Name": "visible-name", "ZoneSecurityKey": "s3cret-request"}
	path := "/purge?token=s3cret-query&url=https%3A%2F%2Fx%2Fa%3Fa%3D1%26api_key%3Ds3cret-encoded%252F%26b%3Dvisible-b"
	_ = c.Do(t.Context(), "DELETE", path, nil, body, nil)
	logged := buf.String()
	for _, event := range []string{"request_retry", "request_failed", "visible-name", "visible-b"} {
		if !strings.Contains(logged, event) {
			t.Errorf("%q is not in the log", event)
		}
	}
	if strings.Contains(logged, "s3cret") {
		t.Errorf("logged a secret: %s", logged)
	}
	for line := range strings.Lines(logged) {
		if !json.Valid([]byte(line)) {
			t.Errorf("not JSON: %s", line)
		}
	}
}

func TestDecodeHonorsCustomTypes(t *testing.T) {
	var raw json.RawMessage
	if mismatches, err := decodeLenient([]byte(`{"Id":1}`), &raw); err != nil || mismatches != nil || string(raw) != `{"Id":1}` {
		t.Errorf("raw = %s, %v, %v", raw, mismatches, err)
	}
	var out struct {
		At   *time.Time
		Data []byte
	}
	mismatches, err := decodeLenient([]byte(`{"At":"2026-01-31T00:00:00Z","Data":"aGk="}`), &out)
	if err != nil || mismatches != nil || out.At == nil || out.At.Year() != 2026 || string(out.Data) != "hi" {
		t.Errorf("out = %+v, %v, %v", out, mismatches, err)
	}
}
