package bunnycdn

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yolabingo/bunny-cdn-sdk/golang/models/core"
)

func TestCoreEndpoints(t *testing.T) {
	testEndpoints(t, "core", "", func(u string) *CoreClient { return NewCoreClient("key", WithBaseURL(u)) },
		[]endpoint[*CoreClient]{
			{
				name: "ListPullZones",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.ListPullZones(ctx, "")
					return err
				},
				want:     "GET /pullzone",
				response: `[]`,
			},
			{
				name: "IterPullZones",
				call: func(ctx context.Context, c *CoreClient) error {
					for _, err := range c.IterPullZones(ctx, "") {
						return err
					}
					return nil
				},
				want:     "GET /pullzone",
				response: `[]`,
			},
			{
				name: "GetPullZone",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.GetPullZone(ctx, 1)
					return err
				},
				want: "GET /pullzone/1",
			},
			{
				name: "GetPullZones",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.GetPullZones(ctx, []int64{1})
					return err
				},
				want: "GET /pullzone/1",
			},
			{
				name: "CreatePullZone",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.CreatePullZone(ctx, core.PullZoneAddModel{Name: new("web"), OriginUrl: new("https://o.example.com")})
					return err
				},
				want: "POST /pullzone",
				body: `{"Name":"web","OriginUrl":"https://o.example.com"}`,
			},
			{
				name: "UpdatePullZone",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.UpdatePullZone(ctx, 1, core.PullZoneSettingsModel{OriginUrl: new("https://o.example.com")})
					return err
				},
				want: "POST /pullzone/1",
				body: `{"OriginUrl":"https://o.example.com"}`,
			},
			{
				name: "DeletePullZone",
				call: func(ctx context.Context, c *CoreClient) error {
					return c.DeletePullZone(ctx, 1)
				},
				want: "DELETE /pullzone/1",
			},
			{
				name: "PurgePullZoneCache",
				call: func(ctx context.Context, c *CoreClient) error {
					return c.PurgePullZoneCache(ctx, 1, &core.PullZonePurgeModel{CacheTag: new("img")})
				},
				want: "POST /pullzone/1/purgeCache",
				body: `{"CacheTag":"img"}`,
			},
			{
				name: "AddCustomHostname",
				call: func(ctx context.Context, c *CoreClient) error {
					return c.AddCustomHostname(ctx, 1, "cdn.example.com")
				},
				want: "POST /pullzone/1/addHostname",
				body: `{"Hostname":"cdn.example.com"}`,
			},
			{
				name: "RemoveCustomHostname",
				call: func(ctx context.Context, c *CoreClient) error {
					return c.RemoveCustomHostname(ctx, 1, "cdn.example.com")
				},
				want: "DELETE /pullzone/1/removeHostname",
				body: `{"Hostname":"cdn.example.com"}`,
			},
			{
				name: "AddBlockedIP",
				call: func(ctx context.Context, c *CoreClient) error {
					return c.AddBlockedIP(ctx, 1, "192.0.2.1")
				},
				want: "POST /pullzone/1/addBlockedIp",
				body: `{"BlockedIp":"192.0.2.1"}`,
			},
			{
				name: "RemoveBlockedIP",
				call: func(ctx context.Context, c *CoreClient) error {
					return c.RemoveBlockedIP(ctx, 1, "192.0.2.1")
				},
				want: "POST /pullzone/1/removeBlockedIp",
				body: `{"BlockedIp":"192.0.2.1"}`,
			},
			{
				name: "GetPullZoneTags",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.GetPullZoneTags(ctx, 1)
					return err
				},
				want: "GET /pullzone/1/tags",
			},
			{
				name: "AddPullZoneTags",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.AddPullZoneTags(ctx, 1, []core.PullZoneTagModel{{Key: new("env"), Value: new("prod")}})
					return err
				},
				want: "POST /pullzone/1/tags",
				body: `{"Tags":[{"Key":"env","Value":"prod"}]}`,
			},
			{
				name: "RemovePullZoneTags",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.RemovePullZoneTags(ctx, 1, []string{"a", "b"})
					return err
				},
				want: "DELETE /pullzone/1/tags?keys=a&keys=b",
			},
			{
				name: "ListTaggedPullZones",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.ListTaggedPullZones(ctx, PageOptions{}, url.Values{"key": {"env"}})
					return err
				},
				want: "GET /pullzone/tags?key=env&page=1&perPage=1000",
			},
			{
				name: "IterTaggedPullZones",
				call: func(ctx context.Context, c *CoreClient) error {
					for _, err := range c.IterTaggedPullZones(ctx, 0, url.Values{"value": {""}}) {
						return err
					}
					return nil
				},
				want: "GET /pullzone/tags?page=1&perPage=1000&value=",
			},
			{
				name: "ListStorageZones",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.ListStorageZones(ctx, PageOptions{Page: 2, PerPage: 5})
					return err
				},
				want: "GET /storagezone?page=2&perPage=5",
			},
			{
				name: "IterStorageZones",
				call: func(ctx context.Context, c *CoreClient) error {
					for _, err := range c.IterStorageZones(ctx, 0) {
						return err
					}
					return nil
				},
				want: "GET /storagezone?page=1&perPage=1000",
			},
			{
				name: "GetStorageZone",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.GetStorageZone(ctx, 2)
					return err
				},
				want: "GET /storagezone/2",
			},
			{
				name: "CreateStorageZone",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.CreateStorageZone(ctx, core.StorageZoneModelAdd{Name: new("files"), Region: new("DE")})
					return err
				},
				want: "POST /storagezone",
				body: `{"Name":"files","Region":"DE"}`,
			},
			{
				name: "UpdateStorageZone",
				call: func(ctx context.Context, c *CoreClient) error {
					return c.UpdateStorageZone(ctx, 2, core.StorageZoneSettingsModel{Rewrite404To200: new(true)})
				},
				want: "POST /storagezone/2",
				body: `{"Rewrite404To200":true}`,
			},
			{
				name: "DeleteStorageZone",
				call: func(ctx context.Context, c *CoreClient) error {
					return c.DeleteStorageZone(ctx, 2)
				},
				want: "DELETE /storagezone/2",
			},
			{
				name: "ListDNSZones",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.ListDNSZones(ctx, PageOptions{}, "ex")
					return err
				},
				want: "GET /dnszone?page=1&perPage=1000&search=ex",
			},
			{
				name: "IterDNSZones",
				call: func(ctx context.Context, c *CoreClient) error {
					for _, err := range c.IterDNSZones(ctx, 0, "") {
						return err
					}
					return nil
				},
				want: "GET /dnszone?page=1&perPage=1000",
			},
			{
				name: "GetDNSZone",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.GetDNSZone(ctx, 3)
					return err
				},
				want: "GET /dnszone/3",
			},
			{
				name: "ResolveDNSZone",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.ResolveDNSZone(ctx, "example.com")
					return err
				},
				want: "GET /dnszone/resolve?domain=example.com",
			},
			{
				name: "CreateDNSZone",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.CreateDNSZone(ctx, core.DnsZoneAddModel{Domain: new("example.com")})
					return err
				},
				want: "POST /dnszone",
				body: `{"Domain":"example.com"}`,
			},
			{
				name: "UpdateDNSZone",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.UpdateDNSZone(ctx, 3, core.UpdateDnsZoneModel{LoggingEnabled: new(true)})
					return err
				},
				want: "POST /dnszone/3",
				body: `{"LoggingEnabled":true}`,
			},
			{
				name: "DeleteDNSZone",
				call: func(ctx context.Context, c *CoreClient) error {
					return c.DeleteDNSZone(ctx, 3)
				},
				want: "DELETE /dnszone/3",
			},
			{
				name: "AddDNSRecord",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.AddDNSRecord(ctx, 3, core.AddDnsRecordModel{Name: new("www"), Value: new("192.0.2.1")})
					return err
				},
				want: "PUT /dnszone/3/records",
				body: `{"Name":"www","Value":"192.0.2.1"}`,
			},
			{
				name: "UpdateDNSRecord",
				call: func(ctx context.Context, c *CoreClient) error {
					return c.UpdateDNSRecord(ctx, 3, 4, core.UpdateDnsRecordModel{Value: new("192.0.2.2")})
				},
				want: "POST /dnszone/3/records/4",
				body: `{"Value":"192.0.2.2"}`,
			},
			{
				name: "DeleteDNSRecord",
				call: func(ctx context.Context, c *CoreClient) error {
					return c.DeleteDNSRecord(ctx, 3, 4)
				},
				want: "DELETE /dnszone/3/records/4",
			},
			{
				name: "ListVideoLibraries",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.ListVideoLibraries(ctx, PageOptions{})
					return err
				},
				want: "GET /videolibrary?page=1&perPage=1000",
			},
			{
				name: "IterVideoLibraries",
				call: func(ctx context.Context, c *CoreClient) error {
					for _, err := range c.IterVideoLibraries(ctx, 0) {
						return err
					}
					return nil
				},
				want: "GET /videolibrary?page=1&perPage=1000",
			},
			{
				name: "GetVideoLibrary",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.GetVideoLibrary(ctx, 5)
					return err
				},
				want: "GET /videolibrary/5",
			},
			{
				name: "CreateVideoLibrary",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.CreateVideoLibrary(ctx, core.VideoLibraryCreateModel{Name: new("vids")})
					return err
				},
				want: "POST /videolibrary",
				body: `{"Name":"vids"}`,
			},
			{
				name: "UpdateVideoLibrary",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.UpdateVideoLibrary(ctx, 5, core.VideoLibraryUpdateModel{Name: new("vids2")})
					return err
				},
				want: "POST /videolibrary/5",
				body: `{"Name":"vids2"}`,
			},
			{
				name: "DeleteVideoLibrary",
				call: func(ctx context.Context, c *CoreClient) error {
					return c.DeleteVideoLibrary(ctx, 5)
				},
				want: "DELETE /videolibrary/5",
			},
			{
				name: "PurgeURL",
				call: func(ctx context.Context, c *CoreClient) error {
					return c.PurgeURL(ctx, "https://cdn.example.com/a b?x=1&y=2", url.Values{"async": {"true"}})
				},
				want: "POST /purge?async=true&url=https%3A%2F%2Fcdn.example.com%2Fa+b%3Fx%3D1%26y%3D2",
			},
			{
				name: "GetStatistics",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.GetStatistics(ctx, url.Values{"pullZone": {"1"}})
					return err
				},
				want: "GET /statistics?pullZone=1",
			},
			{
				name: "ListCountries",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.ListCountries(ctx)
					return err
				},
				want:     "GET /country",
				response: `[]`,
			},
			{
				name: "ListRegions",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.ListRegions(ctx)
					return err
				},
				want:     "GET /region",
				response: `[]`,
			},
			{
				name: "GetBilling",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.GetBilling(ctx)
					return err
				},
				want: "GET /billing",
			},
			{
				name: "AddOrUpdateEdgeRule",
				call: func(ctx context.Context, c *CoreClient) error {
					return c.AddOrUpdateEdgeRule(ctx, 1, core.EdgeRuleV2Model{Guid: new("g"), Enabled: new(true)})
				},
				want: "POST /pullzone/1/edgerules/addOrUpdate",
				body: `{"Guid":"g","Enabled":true}`,
			},
			{
				name: "DeleteEdgeRule",
				call: func(ctx context.Context, c *CoreClient) error {
					return c.DeleteEdgeRule(ctx, 1, "a/b")
				},
				want: "DELETE /pullzone/1/edgerules/a%2Fb",
			},
			{
				name: "SetEdgeRuleEnabled",
				call: func(ctx context.Context, c *CoreClient) error {
					return c.SetEdgeRuleEnabled(ctx, 1, "g", false)
				},
				want: "POST /pullzone/1/edgerules/g/setEdgeRuleEnabled",
				body: `{"Id":1,"Value":false}`,
			},
			{
				name: "ListLoadBalancers",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.ListLoadBalancers(ctx, 0, 0)
					return err
				},
				want:     "GET /loadbalancer?count=50&page=1",
				response: `[]`,
			},
			{
				name: "GetLoadBalancer",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.GetLoadBalancer(ctx, 6)
					return err
				},
				want: "GET /loadbalancer/6",
			},
			{
				name: "CreateLoadBalancer",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.CreateLoadBalancer(ctx, core.LoadBalancerSettingsModel{Name: new("lb")})
					return err
				},
				want: "POST /loadbalancer",
				body: `{"Name":"lb"}`,
			},
			{
				name: "UpdateLoadBalancer",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.UpdateLoadBalancer(ctx, 6, core.LoadBalancerSettingsModel{Name: new("lb2")})
					return err
				},
				want: "POST /loadbalancer/6",
				body: `{"Name":"lb2"}`,
			},
			{
				name: "DeleteLoadBalancer",
				call: func(ctx context.Context, c *CoreClient) error {
					return c.DeleteLoadBalancer(ctx, 6)
				},
				want: "DELETE /loadbalancer/6",
			},
			{
				name: "AddOriginGroup",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.AddOriginGroup(ctx, 6, core.OriginGroupCreateModel{Name: new("eu")})
					return err
				},
				want: "POST /loadbalancer/6/origingroup",
				body: `{"Name":"eu"}`,
			},
			{
				name: "UpdateOriginGroup",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.UpdateOriginGroup(ctx, 6, 7, core.OriginGroupCreateModel{Name: new("us")})
					return err
				},
				want: "POST /loadbalancer/6/origingroup/7",
				body: `{"Name":"us"}`,
			},
			{
				name: "DeleteOriginGroup",
				call: func(ctx context.Context, c *CoreClient) error {
					return c.DeleteOriginGroup(ctx, 6, 7)
				},
				want: "DELETE /loadbalancer/6/origingroup/7",
			},
			{
				name: "AddOrigin",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.AddOrigin(ctx, 6, 7, core.LoadBalancerOriginCreateModel{Name: new("o1")})
					return err
				},
				want: "POST /loadbalancer/6/origingroup/7/origin",
				body: `{"Name":"o1"}`,
			},
			{
				name: "UpdateOrigin",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.UpdateOrigin(ctx, 6, 7, 8, core.LoadBalancerOriginCreateModel{Name: new("o2")})
					return err
				},
				want: "POST /loadbalancer/6/origingroup/7/origin/8",
				body: `{"Name":"o2"}`,
			},
			{
				name: "DeleteOrigin",
				call: func(ctx context.Context, c *CoreClient) error {
					return c.DeleteOrigin(ctx, 6, 7, 8)
				},
				want: "DELETE /loadbalancer/6/origingroup/7/origin/8",
			},
			{
				name: "GetLoadBalancerStatistics",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.GetLoadBalancerStatistics(ctx, 6, url.Values{"hourly": {"true"}})
					return err
				},
				want: "GET /loadbalancer/6/statistics?hourly=true",
			},
			{
				name: "GetLoadBalancerPullZones",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.GetLoadBalancerPullZones(ctx, 6, nil)
					return err
				},
				want:     "GET /loadbalancer/6/pullzones",
				response: `[]`,
			},
			{
				name: "GetLoadBalancerAccountStatistics",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.GetLoadBalancerAccountStatistics(ctx, nil)
					return err
				},
				want:     "GET /loadbalancer/statistics",
				response: `[]`,
			},
			{
				name: "GetLoadBalancerUsage",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.GetLoadBalancerUsage(ctx, 6, url.Values{"year": {"2026"}})
					return err
				},
				want: "GET /loadbalancer/6/usage?year=2026",
			},
			{
				name: "ListScopedAPIKeys",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.ListScopedAPIKeys(ctx, PageOptions{})
					return err
				},
				want: "GET /apikey/scoped?page=1&perPage=1000",
			},
			{
				name: "IterScopedAPIKeys",
				call: func(ctx context.Context, c *CoreClient) error {
					for _, err := range c.IterScopedAPIKeys(ctx, 0) {
						return err
					}
					return nil
				},
				want: "GET /apikey/scoped?page=1&perPage=1000",
			},
			{
				name: "GetScopedAPIKeyPermissions",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.GetScopedAPIKeyPermissions(ctx)
					return err
				},
				want:     "GET /apikey/scoped/permissions",
				response: `{}`,
			},
			{
				name: "GetScopedAPIKey",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.GetScopedAPIKey(ctx, "k1")
					return err
				},
				want: "GET /apikey/scoped/k1",
			},
			{
				name: "CreateScopedAPIKey",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.CreateScopedAPIKey(ctx, core.CreateScopedApiKeyRequest{Name: new("ci"), GlobalAllow: new(true)}, false)
					return err
				},
				want: "POST /apikey/scoped",
				body: `{"Name":"ci","GlobalAllow":true}`,
			},
			{
				name: "CopyScopedAPIKey",
				call: func(ctx context.Context, c *CoreClient) error {
					_, err := c.CopyScopedAPIKey(ctx, "k1", core.CopyScopedApiKeyRequest{Name: new("ci2")}, false)
					return err
				},
				want: "POST /apikey/scoped/k1/copy",
				body: `{"Name":"ci2"}`,
			},
			{
				name: "DeleteScopedAPIKey",
				call: func(ctx context.Context, c *CoreClient) error {
					return c.DeleteScopedAPIKey(ctx, "k1")
				},
				want: "DELETE /apikey/scoped/k1",
			},
		},
		"CreatePullZone", "CreateDNSZone", "ListStorageZones", "AddBlockedIP", "RemoveBlockedIP", "AddCustomHostname", "RemoveCustomHostname", "AddPullZoneTags", "SetEdgeRuleEnabled", "PurgePullZoneCache", "GetPullZones", "IterPullZones", "IterTaggedPullZones", "IterStorageZones", "IterDNSZones", "IterVideoLibraries", "IterScopedAPIKeys")
}

func coreServer(t *testing.T, handler http.HandlerFunc) *CoreClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return NewCoreClient("key", WithBaseURL(server.URL))
}

func TestCoreIterPagesAndStopsEarly(t *testing.T) {
	var pages []string
	c := coreServer(t, func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		pages = append(pages, page+"/"+r.URL.Query().Get("perPage"))
		more := strconv.FormatBool(page == "1")
		_, _ = io.WriteString(w, `{"Items":[{"Id":`+page+`0},{"Id":`+page+`1}],"HasMoreItems":`+more+`}`) //nolint:gosec // test server
	})
	var ids []int64
	for zone, err := range c.IterDNSZones(t.Context(), 2, "") {
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, value(zone.Id))
	}
	if !slices.Equal(ids, []int64{10, 11, 20, 21}) || !slices.Equal(pages, []string{"1/2", "2/2"}) {
		t.Errorf("ids %v, pages %v", ids, pages)
	}
	pages = nil
	for _, err := range c.IterStorageZones(t.Context(), 0) {
		if err != nil {
			t.Fatal(err)
		}
		break
	}
	if !slices.Equal(pages, []string{"1/1000"}) {
		t.Errorf("stopping early fetched %v", pages)
	}
}

func TestCoreIterErrorEndsTheIteration(t *testing.T) {
	calls := 0
	c := coreServer(t, func(w http.ResponseWriter, _ *http.Request) {
		calls++
		if calls > 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_, _ = io.WriteString(w, `{"Items":[{}],"HasMoreItems":true}`)
	})
	var items, failures int
	for _, err := range c.IterVideoLibraries(t.Context(), 0) {
		if err != nil {
			failures++
		} else {
			items++
		}
	}
	if items != 1 || failures != 1 || calls != 2 {
		t.Errorf("%d items, %d errors, %d calls", items, failures, calls)
	}
}

func TestListPullZonesSearchShapes(t *testing.T) {
	for name, pages := range map[string][]string{
		"envelope": {`{"Items":[{"Id":1}],"HasMoreItems":true}`, ` {"Items":[{"Id":2}],"HasMoreItems":false}`},
		"list":     {` [{"Id":1},{"Id":2}]`},
	} {
		t.Run(name, func(t *testing.T) {
			var queries []string
			c := coreServer(t, func(w http.ResponseWriter, r *http.Request) {
				queries = append(queries, r.URL.RawQuery)
				_, _ = io.WriteString(w, pages[len(queries)-1])
			})
			zones, err := c.ListPullZones(t.Context(), "web")
			if err != nil {
				t.Fatal(err)
			}
			if len(zones) != 2 || value(zones[0].Id) != 1 || value(zones[1].Id) != 2 || len(queries) != len(pages) {
				t.Errorf("zones %v, queries %v", zones, queries)
			}
			if queries[0] != "page=1&perPage=1000&search=web" {
				t.Errorf("query %s", queries[0])
			}
		})
	}
}

func TestGetPullZonesOrderAndLimit(t *testing.T) {
	var mu sync.Mutex
	var active, peak int
	c := coreServer(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		active++
		peak = max(peak, active)
		mu.Unlock()
		time.Sleep(5 * time.Millisecond)
		mu.Lock()
		active--
		mu.Unlock()
		_, _ = io.WriteString(w, `{"Id":`+strings.TrimPrefix(r.URL.Path, "/pullzone/")+`}`) //nolint:gosec // test server
	})
	ids := make([]int64, 3*maxConcurrency)
	for i := range ids {
		ids[i] = int64(len(ids) - i)
	}
	zones, err := c.GetPullZones(t.Context(), ids)
	if err != nil {
		t.Fatal(err)
	}
	for i, zone := range zones {
		if value(zone.Id) != ids[i] {
			t.Fatalf("zone %d has ID %d, want %d", i, value(zone.Id), ids[i])
		}
	}
	if len(zones) != len(ids) || peak > maxConcurrency || peak < 2 {
		t.Errorf("%d zones, peak %d", len(zones), peak)
	}
	if zones, err := c.GetPullZones(t.Context(), nil); err != nil || len(zones) != 0 {
		t.Errorf("no ids: %v, %v", zones, err)
	}
}

func TestGetPullZonesReturnsTheFirstError(t *testing.T) {
	c := coreServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/pullzone/2" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		<-r.Context().Done() // the others only end when canceled
	})
	zones, err := c.GetPullZones(t.Context(), []int64{1, 2, 3})
	apiErr, ok := errors.AsType[*APIError](err)
	if !ok || apiErr.StatusCode != http.StatusNotFound || errors.Is(err, context.Canceled) || zones != nil {
		t.Errorf("zones %v, error %v", zones, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := c.GetPullZones(ctx, []int64{1}); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled context: %v", err)
	}
}

func TestScopedAPIKeyName(t *testing.T) {
	for _, bad := range []string{"", "-ci", "CI", "a_b", "ci\n", "é"} {
		if _, err := ScopedAPIKeyName(bad, false); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
	for _, tc := range []struct {
		appendHash bool
		limit      int
	}{{true, 91}, {false, 100}} {
		name, err := ScopedAPIKeyName(strings.Repeat("a", tc.limit), tc.appendHash)
		if err != nil || len(name) != 100 {
			t.Errorf("%d characters: %q, %v", tc.limit, name, err)
		}
		if _, err := ScopedAPIKeyName(strings.Repeat("a", tc.limit+1), tc.appendHash); err == nil {
			t.Errorf("%d characters were accepted", tc.limit+1)
		}
	}
	if name, err := ScopedAPIKeyName("0ci-key-2", false); err != nil || name != "0ci-key-2" {
		t.Errorf("%q, %v", name, err)
	}
	if name, err := ScopedAPIKeyName("ci", true); err != nil || !regexp.MustCompile(`^ci-[a-z0-9]{8}$`).MatchString(name) {
		t.Errorf("%q, %v", name, err)
	}
}

func TestScopedAPIKeyNamesAreCheckedBeforeSending(t *testing.T) {
	var bodies []string
	c := coreServer(t, func(_ http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(data))
	})
	ctx := t.Context()
	if _, err := c.CreateScopedAPIKey(ctx, core.CreateScopedApiKeyRequest{}, true); err == nil {
		t.Error("a missing name was accepted")
	}
	if _, err := c.CopyScopedAPIKey(ctx, "k1", core.CopyScopedApiKeyRequest{Name: new("Bad")}, true); err == nil {
		t.Error("a bad name was accepted")
	}
	if len(bodies) != 0 {
		t.Fatalf("sent %v", bodies)
	}
	req := core.CreateScopedApiKeyRequest{Name: new("ci")}
	if _, err := c.CreateScopedAPIKey(ctx, req, true); err != nil {
		t.Fatal(err)
	}
	if len(bodies) != 1 || !regexp.MustCompile(`"Name":"ci-[a-z0-9]{8}"`).MatchString(bodies[0]) || *req.Name != "ci" {
		t.Errorf("sent %v, caller's name %q", bodies, *req.Name)
	}
}

func TestPurgePullZoneCacheWithoutBody(t *testing.T) {
	c := coreServer(t, func(_ http.ResponseWriter, r *http.Request) {
		if data, _ := io.ReadAll(r.Body); len(data) != 0 {
			t.Errorf("sent body %s", data)
		}
	})
	if err := c.PurgePullZoneCache(t.Context(), 1, nil); err != nil {
		t.Fatal(err)
	}
}
