package bunnycdn

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newTestStorage(t *testing.T, handler http.HandlerFunc, opts ...Option) *StorageClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	c, err := NewStorageClient("zone", "key", "ny", append(opts, WithBaseURL(server.URL))...)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestStorageEndpoints(t *testing.T) {
	testEndpoints(t, "storage", "", func(u string) *StorageClient {
		c, _ := NewStorageClient("zone", "key", "", WithBaseURL(u))
		return c
	}, []endpoint[*StorageClient]{
		{
			name: "Upload", want: "PUT /zone/dir/a.json", body: `{"a":1}`,
			call: func(ctx context.Context, c *StorageClient) error {
				return c.Upload(ctx, "/dir/a.json", strings.NewReader(`{"a":1}`), "application/json")
			},
		},
		{
			name: "Download", want: "GET /zone/dir/a%20b%2B%23%3F.txt", response: "data",
			call: func(ctx context.Context, c *StorageClient) error {
				data, err := c.Download(ctx, "dir/a b+#?.txt")
				if string(data) != "data" {
					t.Errorf("downloaded %q", data)
				}
				return err
			},
		},
		{
			name: "Delete", want: "DELETE /zone/dir/a.txt",
			call: func(ctx context.Context, c *StorageClient) error { return c.Delete(ctx, "dir/a.txt") },
		},
		{
			name: "List", want: "GET /zone/dir/", response: `[{"ObjectName":"a.txt","Length":3}]`,
			call: func(ctx context.Context, c *StorageClient) error {
				files, err := c.List(ctx, "dir/")
				if len(files) != 1 || *files[0].ObjectName != "a.txt" {
					t.Errorf("listed %+v", files)
				}
				return err
			},
		},
	})
}

func TestStorageRegions(t *testing.T) {
	c, err := NewStorageClient("zone", "key", "")
	if err != nil || c.baseURL != "https://storage.bunnycdn.com" {
		t.Errorf("default region: %v, %v", c, err)
	}
	if _, err := NewStorageClient("zone", "key", "mars"); err == nil || !strings.Contains(err.Error(), "falkenstein") {
		t.Errorf("unknown region: %v", err)
	}
}

// A retried upload must send the whole file again, never an empty or partial one.
func TestUploadRetries(t *testing.T) {
	name := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(name, []byte("skip:content"), 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(name) //nolint:gosec // a temporary file
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	if _, err := file.Seek(5, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name     string
		data     io.Reader
		attempts int
		length   int64
	}{
		{"file from its offset", file, 2, 7},
		{"memory", bytes.NewReader([]byte("content")), 2, 7},
		{"stream", io.MultiReader(strings.NewReader("content")), 1, -1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			attempts := 0
			c := newTestStorage(t, func(w http.ResponseWriter, r *http.Request) {
				attempts++
				data, _ := io.ReadAll(r.Body)
				if string(data) != "content" || r.ContentLength != tt.length {
					t.Errorf("attempt %d sent %q, length %d", attempts, data, r.ContentLength)
				}
				if attempts == 1 {
					w.WriteHeader(http.StatusTooManyRequests)
				}
			}, WithMaxRetries(3), WithBackoffBase(time.Nanosecond))
			err := c.Upload(t.Context(), "f", tt.data, "")
			if attempts != tt.attempts || (err == nil) != (tt.attempts == 2) {
				t.Errorf("%d attempts, err %v", attempts, err)
			}
		})
	}
	if _, err := file.Stat(); err != nil {
		t.Error("Upload closed the caller's file")
	}
}

func TestUploadEmptyFile(t *testing.T) {
	c := newTestStorage(t, func(_ http.ResponseWriter, r *http.Request) {
		if r.ContentLength != 0 {
			t.Errorf("length %d", r.ContentLength)
		}
	})
	if err := c.Upload(t.Context(), "empty", strings.NewReader(""), ""); err != nil {
		t.Fatal(err)
	}
}
