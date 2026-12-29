package bunnycdn

import (
	"context"
	"fmt"
	"iter"
	"maps"
	"net/http"
	"net/url"
	"strconv"

	"github.com/yolabingo/bunny-cdn-sdk/golang/models/logging"
)

// LoggingClient reads pull zone request logs (the v2 Logging API).
type LoggingClient struct{ client }

// NewLoggingClient returns a client that uses the account API key.
func NewLoggingClient(apiKey string, opts ...Option) *LoggingClient {
	return &LoggingClient{newClient(apiKey, "https://logging.bunnycdn.com", opts)}
}

// GetLogs returns one page of a pull zone's request logs. Query parameters: from and to
// (ISO 8601 UTC, at most 3 days apart; logs are kept for 3 days), status, cacheStatus, country,
// edgeLocation, remoteIp, urlContains, userAgentContains, refererContains, search, requestId,
// includeOriginShield, limit (at most 10000), offset and order (asc or desc).
func (c *LoggingClient) GetLogs(
	ctx context.Context, pullZoneID int64, query url.Values,
) (*logging.LogQueryResponse, error) {
	var out logging.LogQueryResponse
	err := c.Do(ctx, http.MethodGet, fmt.Sprintf("/v2/pullzones/%d/logs", pullZoneID), query, nil, &out)
	return &out, err
}

// IterLogs iterates over every matching log entry. The query is that of GetLogs, where limit
// is the page size (default 1000) and offset the entry to start from.
func (c *LoggingClient) IterLogs(
	ctx context.Context, pullZoneID int64, query url.Values,
) iter.Seq2[logging.LogEntry, error] {
	return func(yield func(logging.LogEntry, error) bool) {
		q := maps.Clone(query)
		if q == nil {
			q = url.Values{}
		}
		if !q.Has("limit") {
			q.Set("limit", "1000")
		}
		offset := int64(0)
		if q.Has("offset") {
			var err error
			if offset, err = strconv.ParseInt(q.Get("offset"), 10, 64); err != nil {
				yield(logging.LogEntry{}, fmt.Errorf("bunnycdn: offset: %w", err))
				return
			}
		}
		for {
			q.Set("offset", strconv.FormatInt(offset, 10))
			resp, err := c.GetLogs(ctx, pullZoneID, q)
			if err != nil {
				yield(logging.LogEntry{}, err)
				return
			}
			for _, entry := range resp.Data {
				if !yield(entry, nil) {
					return
				}
			}
			page := value(resp.Pagination)
			if !value(page.HasMore) || value(page.Returned) <= 0 {
				return
			}
			// Pin the window that the API resolved, so that "now" can't move between pages.
			window := value(resp.Query)
			if !q.Has("from") && window.From != nil {
				q.Set("from", *window.From)
			}
			if !q.Has("to") && window.To != nil {
				q.Set("to", *window.To)
			}
			offset += *page.Returned
		}
	}
}
