package bunnycdn

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"unicode/utf8"
)

const (
	redacted     = "***"
	maxLogText   = 2000
	maxLogParsed = 64 << 10 // larger bodies are summarised
)

var (
	// Names whose values are secrets: AccessKey, Password, ZoneSecurityKey, tokens, cookies.
	secretName = regexp.MustCompile(`(?i)key|password|secret|token|authorization|signature|credential|cookie`)
	// The value of a secret-named query parameter in a URL.
	secretQuery = regexp.MustCompile(`(?i)([?&][^?=&#\s]*(?:key|password|secret|token|signature)[^?=&#\s]*=)[^&#\s]*`)
	// The same in a percent-encoded URL, such as PurgeURL's "?url=https%3A...%3Ftoken%3D...".
	secretEncodedQuery = regexp.MustCompile(
		`(?i)((?:key|password|secret|token|signature)[^=&#\s]*?%3D)(?:[^&#\s%]|%[^2&#\s]|%2[^6&#\s])*`)
)

func redactString(s string) string {
	s = secretQuery.ReplaceAllString(s, "${1}"+redacted)
	return secretEncodedQuery.ReplaceAllString(s, "${1}"+redacted)
}

// redact returns v, a decoded JSON value, without secrets.
func redact(v any) any {
	switch v := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for name, item := range v {
			if secretName.MatchString(name) && item != nil && item != "" {
				out[name] = redacted
			} else {
				out[name] = redact(item)
			}
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = redact(item)
		}
		return out
	case string:
		return redactString(v)
	}
	return v
}

func redactHeader(h http.Header) map[string]any {
	fields := make(map[string]any, len(h))
	for name, values := range h {
		fields[name] = fmt.Sprint(values)
	}
	return redact(fields).(map[string]any)
}

// logBody is a body for logging: redacted JSON, short text or a summary.
func logBody(data []byte) any {
	if len(data) == 0 {
		return nil
	}
	if len(data) > maxLogParsed {
		return fmt.Sprintf("<%d bytes, not logged>", len(data))
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var parsed any
	if dec.Decode(&parsed) == nil {
		return redact(parsed)
	}
	if !utf8.Valid(data) {
		return fmt.Sprintf("<%d bytes of binary data>", len(data))
	}
	text := []rune(redactString(string(data)))
	if len(text) > maxLogText {
		return fmt.Sprintf("%s... (%d chars)", string(text[:maxLogText]), len(text))
	}
	return string(text)
}

func logFailure(logger *slog.Logger, req *http.Request, resp *http.Response, body []byte) {
	if !logger.Enabled(req.Context(), slog.LevelDebug) {
		return
	}
	logger.LogAttrs(req.Context(), slog.LevelDebug, "bunnycdn: request_failed",
		slog.String("method", req.Method), slog.String("url", redactString(req.URL.String())),
		slog.Any("request_headers", redactHeader(req.Header)), slog.Any("request_body", requestBody(req)),
		slog.Int("status", resp.StatusCode),
		slog.Any("response_headers", redactHeader(resp.Header)), slog.Any("response_body", logBody(body)))
}

func requestBody(req *http.Request) any {
	if req.Body == nil || req.Body == http.NoBody {
		return nil
	}
	if req.Header.Get("Content-Type") != "application/json" || req.GetBody == nil {
		return "<file or stream, not logged>"
	}
	body, err := req.GetBody()
	if err != nil {
		return nil
	}
	defer func() { _ = body.Close() }()
	data, _ := io.ReadAll(io.LimitReader(body, maxLogParsed+1))
	return logBody(data)
}
