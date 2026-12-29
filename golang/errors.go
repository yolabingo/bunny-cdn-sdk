package bunnycdn

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
)

// Errors that an [*APIError] matches with [errors.Is], by status code.
var (
	ErrAuthentication = errors.New("bunnycdn: authentication failed") // 401
	ErrNotFound       = errors.New("bunnycdn: not found")             // 404
	ErrRateLimit      = errors.New("bunnycdn: rate limited")          // 429
	ErrServer         = errors.New("bunnycdn: server error")          // 5xx
)

// APIError is any response from Bunny that isn't a success (2xx).
type APIError struct {
	StatusCode int
	Message    string // Bunny's message, or else the response text
	Header     http.Header
	Body       []byte
}

func (e *APIError) Error() string {
	return fmt.Sprintf("bunnycdn: HTTP %d: %s", e.StatusCode, e.Message)
}

// Is reports whether target is the sentinel error for e's status code.
func (e *APIError) Is(target error) bool {
	switch target {
	case ErrAuthentication:
		return e.StatusCode == http.StatusUnauthorized
	case ErrNotFound:
		return e.StatusCode == http.StatusNotFound
	case ErrRateLimit:
		return e.StatusCode == http.StatusTooManyRequests
	case ErrServer:
		return e.StatusCode >= 500 && e.StatusCode < 600
	}
	return false
}

// ConnectionError means that no complete response arrived: the connection failed or was
// dropped, the request timed out, or its context ended (check with [errors.Is]).
type ConnectionError struct {
	Method string
	URL    string // secrets redacted
	Err    error
}

func (e *ConnectionError) Error() string {
	return fmt.Sprintf("bunnycdn: %s %s: %v", e.Method, e.URL, e.Err)
}

func (e *ConnectionError) Unwrap() error { return e.Err }

// Timeout reports whether the request timed out.
func (e *ConnectionError) Timeout() bool { return isTimeout(e.Err) }

func isTimeout(err error) bool {
	ne, ok := errors.AsType[net.Error](err)
	return ok && ne.Timeout()
}

func errorMessage(body []byte, status int) string {
	var parsed struct{ Message string }
	if json.Unmarshal(body, &parsed) == nil && parsed.Message != "" {
		return parsed.Message
	}
	if len(body) > 0 {
		return string(body)
	}
	return http.StatusText(status)
}
