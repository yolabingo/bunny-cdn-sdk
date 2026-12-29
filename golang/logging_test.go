package bunnycdn

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
)

func TestLoggingEndpoints(t *testing.T) {
	testEndpoints(t, "logging", "", func(u string) *LoggingClient { return NewLoggingClient("key", WithBaseURL(u)) },
		[]endpoint[*LoggingClient]{
			{
				name: "GetLogs",
				call: func(ctx context.Context, c *LoggingClient) error {
					_, err := c.GetLogs(ctx, 1, url.Values{"status": {"404"}})
					return err
				},
				want: "GET /v2/pullzones/1/logs?status=404",
			},
			{
				name: "IterLogs",
				call: func(ctx context.Context, c *LoggingClient) error {
					for _, err := range c.IterLogs(ctx, 1, nil) {
						return err
					}
					return nil
				},
				want: "GET /v2/pullzones/1/logs?limit=1000&offset=0",
			},
		}, "IterLogs")
}

func TestIterLogsPinsTheWindow(t *testing.T) {
	var queries []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		queries = append(queries, r.URL.RawQuery)
		more := "true"
		if len(queries) == 2 {
			more = "false"
		}
		_, _ = w.Write([]byte(`{"data":[{"path":"/a"}],"pagination":{"hasMore":` + more +
			`,"returned":1},"query":{"from":"F","to":"T"}}`))
	}))
	defer server.Close()
	query := url.Values{"limit": {"1"}, "offset": {"5"}}
	n := 0
	for _, err := range NewLoggingClient("key", WithBaseURL(server.URL)).IterLogs(t.Context(), 1, query) {
		if err != nil {
			t.Fatal(err)
		}
		n++
	}
	if want := []string{"limit=1&offset=5", "from=F&limit=1&offset=6&to=T"}; n != 2 || !reflect.DeepEqual(queries, want) {
		t.Errorf("%d entries, queries %v, want %v", n, queries, want)
	}
	if query.Has("from") {
		t.Error("changed the caller's query")
	}
}
