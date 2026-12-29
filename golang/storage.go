package bunnycdn

import (
	"context"
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/yolabingo/bunny-cdn-sdk/golang/models/storage"
)

var storageRegions = map[string]string{
	"falkenstein": "https://storage.bunnycdn.com",
	"de":          "https://de.storage.bunnycdn.com",
	"ny":          "https://ny.storage.bunnycdn.com",
	"la":          "https://la.storage.bunnycdn.com",
	"sg":          "https://sg.storage.bunnycdn.com",
	"syd":         "https://syd.storage.bunnycdn.com",
	"uk":          "https://uk.storage.bunnycdn.com",
	"se":          "https://se.storage.bunnycdn.com",
	"br":          "https://br.storage.bunnycdn.com",
	"jh":          "https://jh.storage.bunnycdn.com",
}

// StorageClient manages the files in one Edge Storage zone.
type StorageClient struct {
	client
	zone string
}

// NewStorageClient returns a client for a storage zone. The password is the zone's own, not the
// account API key. The region is falkenstein (also used for ""), de, ny, la, sg, syd, uk, se, br
// or jh.
func NewStorageClient(zone, password, region string, opts ...Option) (*StorageClient, error) {
	if region == "" {
		region = "falkenstein"
	}
	baseURL, ok := storageRegions[region]
	if !ok {
		return nil, fmt.Errorf("bunnycdn: unknown storage region %q; valid regions: %s",
			region, strings.Join(slices.Sorted(maps.Keys(storageRegions)), ", "))
	}
	return &StorageClient{newClient(password, baseURL, opts), zone}, nil
}

func (c *StorageClient) path(p string) string {
	p = strings.ReplaceAll(segment(strings.TrimLeft(p, "/")), "%2F", "/")
	return "/" + segment(c.zone) + "/" + p
}

// Upload writes data to path. An empty contentType means application/octet-stream. Files and
// in-memory readers can be retried; other readers are sent once. Upload does not close data.
func (c *StorageClient) Upload(ctx context.Context, path string, data io.Reader, contentType string) error {
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	target := c.baseURL + c.path(path)
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, target, io.NopCloser(data))
	if err != nil {
		return fmt.Errorf("bunnycdn: building the request: %w", err)
	}
	if size, open := reopenable(data); open != nil {
		req.ContentLength = size
		req.GetBody = open
		req.Body, _ = open()
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("AccessKey", c.apiKey)
	req.Header.Set("User-Agent", userAgent)
	_, err = c.roundTrip(req)
	return err
}

// reopenable returns the unread size of data and a function that reads it from there again, or
// nil when data can't be read twice. Each reader has its own offset, so a retry is safe while
// the previous attempt is still reading.
func reopenable(data io.Reader) (int64, func() (io.ReadCloser, error)) {
	r, ok := data.(interface {
		io.ReaderAt
		io.Seeker
	})
	if !ok {
		return 0, nil
	}
	start, err := r.Seek(0, io.SeekCurrent)
	if err != nil {
		return 0, nil
	}
	end, err := r.Seek(0, io.SeekEnd)
	if err != nil {
		return 0, nil
	}
	if _, err := r.Seek(start, io.SeekStart); err != nil {
		return 0, nil
	}
	if end <= start {
		// Devices and /proc files report no size but still have content: stream those.
		if n, _ := r.ReadAt(make([]byte, 1), start); n > 0 {
			return 0, nil
		}
		return 0, func() (io.ReadCloser, error) { return http.NoBody, nil }
	}
	return end - start, func() (io.ReadCloser, error) {
		return io.NopCloser(io.NewSectionReader(r, start, end-start)), nil
	}
}

// Download returns the file at path.
func (c *StorageClient) Download(ctx context.Context, path string) ([]byte, error) {
	return c.send(ctx, http.MethodGet, c.path(path), nil, nil, nil)
}

// Delete deletes the file at path.
func (c *StorageClient) Delete(ctx context.Context, path string) error {
	return c.Do(ctx, http.MethodDelete, c.path(path), nil, nil, nil)
}

// List returns the files and directories in the directory at path, which should end with "/".
// Use "/" for the top of the zone.
func (c *StorageClient) List(ctx context.Context, path string) ([]storage.StorageObject, error) {
	var out []storage.StorageObject
	err := c.Do(ctx, http.MethodGet, c.path(path), nil, nil, &out)
	return out, err
}
