package bunnycdn

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"iter"
	"maps"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/yolabingo/bunny-cdn-sdk/golang/models/core"
)

// CoreClient manages pull zones, storage zones, DNS zones, video libraries, edge rules, load
// balancers, scoped API keys and account data (the Core API).
type CoreClient struct{ client }

// NewCoreClient returns a client that uses the account API key.
func NewCoreClient(apiKey string, opts ...Option) *CoreClient {
	return &CoreClient{newClient(apiKey, "https://api.bunny.net", opts)}
}

// PageOptions selects one page of a list. A zero field means the default.
type PageOptions struct {
	Page    int // default 1
	PerPage int // 5-1000, default 1000
}

func (p PageOptions) query() url.Values {
	if p.Page == 0 {
		p.Page = 1
	}
	if p.PerPage == 0 {
		p.PerPage = 1000
	}
	return url.Values{"page": {strconv.Itoa(p.Page)}, "perPage": {strconv.Itoa(p.PerPage)}}
}

// StorageZonePage is one page of storage zones.
type StorageZonePage struct {
	Items        []core.StorageZoneModel `json:"Items,omitzero"`
	CurrentPage  *int64                  `json:"CurrentPage,omitempty"`
	TotalItems   *int64                  `json:"TotalItems,omitempty"`
	HasMoreItems *bool                   `json:"HasMoreItems,omitempty"`
}

// coreValue makes a call whose response is a list or a map.
func coreValue[T any](
	ctx context.Context, c *CoreClient, method, path string, query url.Values, body any,
) (T, error) {
	var out T
	err := c.Do(ctx, method, path, query, body, &out)
	return out, err
}

// coreModel makes a call whose response is an object.
func coreModel[T any](
	ctx context.Context, c *CoreClient, method, path string, query url.Values, body any,
) (*T, error) {
	out, err := coreValue[T](ctx, c, method, path, query, body)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// corePages yields the items of pages 1, 2 and so on, until a page says it is the last.
func corePages[T any](fetch func(page int) (items []T, more *bool, err error)) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		for page := 1; ; page++ {
			items, more, err := fetch(page)
			if err != nil {
				var zero T
				yield(zero, err)
				return
			}
			for _, item := range items {
				if !yield(item, nil) {
					return
				}
			}
			if !value(more) {
				return
			}
		}
	}
}

// Pull zones.

// ListPullZones returns all pull zones, or those matching search when it is not empty.
func (c *CoreClient) ListPullZones(ctx context.Context, search string) ([]core.PullZoneModel, error) {
	if search == "" {
		return coreValue[[]core.PullZoneModel](ctx, c, http.MethodGet, "/pullzone", nil, nil)
	}
	// With search, the live API answered with a paginated envelope instead of the documented
	// plain array; accept either.
	all := []core.PullZoneModel{}
	for page := 1; ; page++ {
		query := PageOptions{Page: page}.query()
		query.Set("search", search)
		data, err := c.send(ctx, http.MethodGet, "/pullzone", query, nil, nil)
		if err != nil {
			return nil, err
		}
		data = bytes.TrimSpace(data)
		if len(data) == 0 {
			return all, nil
		}
		if page == 1 && data[0] == '[' {
			err := c.decode(ctx, http.MethodGet, "/pullzone", data, &all)
			return all, err
		}
		var envelope struct {
			Items        []core.PullZoneModel `json:"Items"`
			HasMoreItems *bool                `json:"HasMoreItems"`
		}
		if err := c.decode(ctx, http.MethodGet, "/pullzone", data, &envelope); err != nil {
			return nil, err
		}
		all = append(all, envelope.Items...)
		if !value(envelope.HasMoreItems) {
			return all, nil
		}
	}
}

// IterPullZones iterates over all pull zones, or those matching search when it is not empty.
// The whole list is fetched when iteration starts.
func (c *CoreClient) IterPullZones(ctx context.Context, search string) iter.Seq2[core.PullZoneModel, error] {
	return corePages(func(int) ([]core.PullZoneModel, *bool, error) {
		zones, err := c.ListPullZones(ctx, search)
		return zones, nil, err
	})
}

// GetPullZone returns a pull zone.
func (c *CoreClient) GetPullZone(ctx context.Context, id int64) (*core.PullZoneModel, error) {
	return coreModel[core.PullZoneModel](ctx, c, http.MethodGet, fmt.Sprintf("/pullzone/%d", id), nil, nil)
}

// GetPullZones fetches several pull zones in parallel and returns them in the order of ids.
// The first failure cancels the other requests. For large lists, batch in chunks of 10-20 to
// avoid connection and rate limits.
func (c *CoreClient) GetPullZones(ctx context.Context, ids []int64) ([]core.PullZoneModel, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	zones := make([]core.PullZoneModel, len(ids))
	slots := make(chan struct{}, maxConcurrency)
	var wg sync.WaitGroup
	for i, id := range ids {
		slots <- struct{}{}
		if ctx.Err() != nil {
			break
		}
		wg.Go(func() {
			defer func() { <-slots }()
			zone, err := c.GetPullZone(ctx, id)
			if err != nil {
				cancel(err) // only the first cause is kept
				return
			}
			zones[i] = *zone
		})
	}
	wg.Wait()
	if err := context.Cause(ctx); err != nil {
		return nil, err
	}
	return zones, nil
}

// CreatePullZone creates a pull zone.
func (c *CoreClient) CreatePullZone(ctx context.Context, req core.PullZoneAddModel) (*core.PullZoneModel, error) {
	return coreModel[core.PullZoneModel](ctx, c, http.MethodPost, "/pullzone", nil, req)
}

// UpdatePullZone updates a pull zone.
func (c *CoreClient) UpdatePullZone(
	ctx context.Context, id int64, req core.PullZoneSettingsModel,
) (*core.PullZoneModel, error) {
	return coreModel[core.PullZoneModel](ctx, c, http.MethodPost, fmt.Sprintf("/pullzone/%d", id), nil, req)
}

// DeletePullZone deletes a pull zone.
func (c *CoreClient) DeletePullZone(ctx context.Context, id int64) error {
	return c.Do(ctx, http.MethodDelete, fmt.Sprintf("/pullzone/%d", id), nil, nil, nil)
}

// PurgePullZoneCache purges a pull zone's cache. A nil req purges everything.
func (c *CoreClient) PurgePullZoneCache(ctx context.Context, id int64, req *core.PullZonePurgeModel) error {
	var body any
	if req != nil {
		body = req
	}
	return c.Do(ctx, http.MethodPost, fmt.Sprintf("/pullzone/%d/purgeCache", id), nil, body, nil)
}

// AddCustomHostname adds a hostname, such as cdn.example.com, to a pull zone.
func (c *CoreClient) AddCustomHostname(ctx context.Context, id int64, hostname string) error {
	return c.Do(ctx, http.MethodPost, fmt.Sprintf("/pullzone/%d/addHostname", id), nil,
		core.AddHostnameRequestModel{Hostname: &hostname}, nil)
}

// RemoveCustomHostname removes a hostname from a pull zone.
func (c *CoreClient) RemoveCustomHostname(ctx context.Context, id int64, hostname string) error {
	return c.Do(ctx, http.MethodDelete, fmt.Sprintf("/pullzone/%d/removeHostname", id), nil,
		core.RemoveHostnameRequestModel{Hostname: &hostname}, nil)
}

// AddBlockedIP blocks an IP address from a pull zone.
func (c *CoreClient) AddBlockedIP(ctx context.Context, id int64, ip string) error {
	return c.Do(ctx, http.MethodPost, fmt.Sprintf("/pullzone/%d/addBlockedIp", id), nil,
		core.AddBlockedIpRequestModel{BlockedIp: &ip}, nil)
}

// RemoveBlockedIP unblocks an IP address on a pull zone.
func (c *CoreClient) RemoveBlockedIP(ctx context.Context, id int64, ip string) error {
	return c.Do(ctx, http.MethodPost, fmt.Sprintf("/pullzone/%d/removeBlockedIp", id), nil,
		core.RemoveBlockedIpRequestModel{BlockedIp: &ip}, nil)
}

// Pull zone tags.

// GetPullZoneTags returns a pull zone's tags.
func (c *CoreClient) GetPullZoneTags(ctx context.Context, id int64) ([]core.PullZoneTagModel, error) {
	return coreValue[[]core.PullZoneTagModel](ctx, c, http.MethodGet, fmt.Sprintf("/pullzone/%d/tags", id), nil, nil)
}

// AddPullZoneTags adds tags to a pull zone and returns its tags.
func (c *CoreClient) AddPullZoneTags(
	ctx context.Context, id int64, tags []core.PullZoneTagModel,
) ([]core.PullZoneTagModel, error) {
	return coreValue[[]core.PullZoneTagModel](ctx, c, http.MethodPost, fmt.Sprintf("/pullzone/%d/tags", id), nil,
		core.AddPullZoneTagsModel{Tags: tags})
}

// RemovePullZoneTags removes tags by key and returns the remaining tags.
func (c *CoreClient) RemovePullZoneTags(
	ctx context.Context, id int64, keys []string,
) ([]core.PullZoneTagModel, error) {
	return coreValue[[]core.PullZoneTagModel](ctx, c, http.MethodDelete, fmt.Sprintf("/pullzone/%d/tags", id),
		url.Values{"keys": keys}, nil)
}

// ListTaggedPullZones returns one page of pull zones with their tags. The query can filter by
// key and value.
func (c *CoreClient) ListTaggedPullZones(
	ctx context.Context, page PageOptions, query url.Values,
) (*core.PaginationListModelOfPullZoneTagsModel, error) {
	q := page.query()
	maps.Copy(q, query)
	return coreModel[core.PaginationListModelOfPullZoneTagsModel](ctx, c, http.MethodGet, "/pullzone/tags", q, nil)
}

// IterTaggedPullZones iterates over all pull zones with their tags. The query can filter by
// key and value. A perPage of 0 means 1000.
func (c *CoreClient) IterTaggedPullZones(
	ctx context.Context, perPage int, query url.Values,
) iter.Seq2[core.PullZoneTagsModel, error] {
	return corePages(func(page int) ([]core.PullZoneTagsModel, *bool, error) {
		resp, err := c.ListTaggedPullZones(ctx, PageOptions{page, perPage}, query)
		if err != nil {
			return nil, nil, err
		}
		return resp.Items, resp.HasMoreItems, nil
	})
}

// Storage zones.

// ListStorageZones returns one page of storage zones.
func (c *CoreClient) ListStorageZones(ctx context.Context, page PageOptions) (*StorageZonePage, error) {
	return coreModel[StorageZonePage](ctx, c, http.MethodGet, "/storagezone", page.query(), nil)
}

// IterStorageZones iterates over all storage zones. A perPage of 0 means 1000.
func (c *CoreClient) IterStorageZones(ctx context.Context, perPage int) iter.Seq2[core.StorageZoneModel, error] {
	return corePages(func(page int) ([]core.StorageZoneModel, *bool, error) {
		resp, err := c.ListStorageZones(ctx, PageOptions{page, perPage})
		if err != nil {
			return nil, nil, err
		}
		return resp.Items, resp.HasMoreItems, nil
	})
}

// GetStorageZone returns a storage zone.
func (c *CoreClient) GetStorageZone(ctx context.Context, id int64) (*core.StorageZoneModel, error) {
	return coreModel[core.StorageZoneModel](ctx, c, http.MethodGet, fmt.Sprintf("/storagezone/%d", id), nil, nil)
}

// CreateStorageZone creates a storage zone.
func (c *CoreClient) CreateStorageZone(
	ctx context.Context, req core.StorageZoneModelAdd,
) (*core.StorageZoneModel, error) {
	return coreModel[core.StorageZoneModel](ctx, c, http.MethodPost, "/storagezone", nil, req)
}

// UpdateStorageZone updates a storage zone.
func (c *CoreClient) UpdateStorageZone(ctx context.Context, id int64, req core.StorageZoneSettingsModel) error {
	return c.Do(ctx, http.MethodPost, fmt.Sprintf("/storagezone/%d", id), nil, req, nil)
}

// DeleteStorageZone deletes a storage zone.
func (c *CoreClient) DeleteStorageZone(ctx context.Context, id int64) error {
	return c.Do(ctx, http.MethodDelete, fmt.Sprintf("/storagezone/%d", id), nil, nil, nil)
}

// DNS zones and records.

// ListDNSZones returns one page of DNS zones, filtered by search when it is not empty.
func (c *CoreClient) ListDNSZones(
	ctx context.Context, page PageOptions, search string,
) (*core.PaginationListModelOfDnsZoneModel, error) {
	query := page.query()
	if search != "" {
		query.Set("search", search)
	}
	return coreModel[core.PaginationListModelOfDnsZoneModel](ctx, c, http.MethodGet, "/dnszone", query, nil)
}

// IterDNSZones iterates over all DNS zones, filtered by search when it is not empty. A perPage
// of 0 means 1000.
func (c *CoreClient) IterDNSZones(
	ctx context.Context, perPage int, search string,
) iter.Seq2[core.DnsZoneModel, error] {
	return corePages(func(page int) ([]core.DnsZoneModel, *bool, error) {
		resp, err := c.ListDNSZones(ctx, PageOptions{page, perPage}, search)
		if err != nil {
			return nil, nil, err
		}
		return resp.Items, resp.HasMoreItems, nil
	})
}

// GetDNSZone returns a DNS zone.
func (c *CoreClient) GetDNSZone(ctx context.Context, id int64) (*core.DnsZoneModel, error) {
	return coreModel[core.DnsZoneModel](ctx, c, http.MethodGet, fmt.Sprintf("/dnszone/%d", id), nil, nil)
}

// ResolveDNSZone looks up a DNS zone's ID by its domain, such as example.com. The match is
// case-insensitive, and subdomains are not resolved to their parent zone.
func (c *CoreClient) ResolveDNSZone(ctx context.Context, domain string) (*core.ResolvedDnsZoneModel, error) {
	return coreModel[core.ResolvedDnsZoneModel](ctx, c, http.MethodGet, "/dnszone/resolve",
		url.Values{"domain": {domain}}, nil)
}

// CreateDNSZone creates a DNS zone.
func (c *CoreClient) CreateDNSZone(ctx context.Context, req core.DnsZoneAddModel) (*core.DnsZoneModel, error) {
	return coreModel[core.DnsZoneModel](ctx, c, http.MethodPost, "/dnszone", nil, req)
}

// UpdateDNSZone updates a DNS zone.
func (c *CoreClient) UpdateDNSZone(
	ctx context.Context, id int64, req core.UpdateDnsZoneModel,
) (*core.DnsZoneModel, error) {
	return coreModel[core.DnsZoneModel](ctx, c, http.MethodPost, fmt.Sprintf("/dnszone/%d", id), nil, req)
}

// DeleteDNSZone deletes a DNS zone.
func (c *CoreClient) DeleteDNSZone(ctx context.Context, id int64) error {
	return c.Do(ctx, http.MethodDelete, fmt.Sprintf("/dnszone/%d", id), nil, nil, nil)
}

// AddDNSRecord adds a record to a DNS zone.
func (c *CoreClient) AddDNSRecord(
	ctx context.Context, zoneID int64, req core.AddDnsRecordModel,
) (*core.DnsRecordModel, error) {
	return coreModel[core.DnsRecordModel](ctx, c, http.MethodPut, fmt.Sprintf("/dnszone/%d/records", zoneID), nil, req)
}

// UpdateDNSRecord updates a record in a DNS zone.
func (c *CoreClient) UpdateDNSRecord(
	ctx context.Context, zoneID, recordID int64, req core.UpdateDnsRecordModel,
) error {
	return c.Do(ctx, http.MethodPost, fmt.Sprintf("/dnszone/%d/records/%d", zoneID, recordID), nil, req, nil)
}

// DeleteDNSRecord deletes a record from a DNS zone.
func (c *CoreClient) DeleteDNSRecord(ctx context.Context, zoneID, recordID int64) error {
	return c.Do(ctx, http.MethodDelete, fmt.Sprintf("/dnszone/%d/records/%d", zoneID, recordID), nil, nil, nil)
}

// Video libraries.

// ListVideoLibraries returns one page of video libraries.
func (c *CoreClient) ListVideoLibraries(
	ctx context.Context, page PageOptions,
) (*core.PaginationListModelOfVideoLibraryModel, error) {
	return coreModel[core.PaginationListModelOfVideoLibraryModel](ctx, c, http.MethodGet, "/videolibrary",
		page.query(), nil)
}

// IterVideoLibraries iterates over all video libraries. A perPage of 0 means 1000.
func (c *CoreClient) IterVideoLibraries(ctx context.Context, perPage int) iter.Seq2[core.VideoLibraryModel, error] {
	return corePages(func(page int) ([]core.VideoLibraryModel, *bool, error) {
		resp, err := c.ListVideoLibraries(ctx, PageOptions{page, perPage})
		if err != nil {
			return nil, nil, err
		}
		return resp.Items, resp.HasMoreItems, nil
	})
}

// GetVideoLibrary returns a video library.
func (c *CoreClient) GetVideoLibrary(ctx context.Context, id int64) (*core.VideoLibraryModel, error) {
	return coreModel[core.VideoLibraryModel](ctx, c, http.MethodGet, fmt.Sprintf("/videolibrary/%d", id), nil, nil)
}

// CreateVideoLibrary creates a video library.
func (c *CoreClient) CreateVideoLibrary(
	ctx context.Context, req core.VideoLibraryCreateModel,
) (*core.VideoLibraryModel, error) {
	return coreModel[core.VideoLibraryModel](ctx, c, http.MethodPost, "/videolibrary", nil, req)
}

// UpdateVideoLibrary updates a video library.
func (c *CoreClient) UpdateVideoLibrary(
	ctx context.Context, id int64, req core.VideoLibraryUpdateModel,
) (*core.VideoLibraryModel, error) {
	return coreModel[core.VideoLibraryModel](ctx, c, http.MethodPost, fmt.Sprintf("/videolibrary/%d", id), nil, req)
}

// DeleteVideoLibrary deletes a video library.
func (c *CoreClient) DeleteVideoLibrary(ctx context.Context, id int64) error {
	return c.Do(ctx, http.MethodDelete, fmt.Sprintf("/videolibrary/%d", id), nil, nil, nil)
}

// Utilities.

// PurgeURL purges a URL from the CDN cache. The optional query holds other parameters of the
// purge endpoint, such as async.
func (c *CoreClient) PurgeURL(ctx context.Context, target string, query url.Values) error {
	q := url.Values{"url": {target}}
	maps.Copy(q, query)
	return c.Do(ctx, http.MethodPost, "/purge", q, nil, nil)
}

// GetStatistics returns CDN statistics. Query parameters include dateFrom, dateTo and pullZone.
func (c *CoreClient) GetStatistics(ctx context.Context, query url.Values) (*core.StatisticsModel, error) {
	return coreModel[core.StatisticsModel](ctx, c, http.MethodGet, "/statistics", query, nil)
}

// ListCountries returns the countries, with their tax data.
func (c *CoreClient) ListCountries(ctx context.Context) ([]core.CountryModel, error) {
	return coreValue[[]core.CountryModel](ctx, c, http.MethodGet, "/country", nil, nil)
}

// ListRegions returns the CDN regions, with their prices.
func (c *CoreClient) ListRegions(ctx context.Context) ([]core.RegionModel, error) {
	return coreValue[[]core.RegionModel](ctx, c, http.MethodGet, "/region", nil, nil)
}

// GetBilling returns the account's billing information.
func (c *CoreClient) GetBilling(ctx context.Context) (*core.BillingModel, error) {
	return coreModel[core.BillingModel](ctx, c, http.MethodGet, "/billing", nil, nil)
}

// Edge rules.

// AddOrUpdateEdgeRule creates an edge rule on a pull zone, or updates it when req has a Guid.
// Edge rules have no list endpoint; read them from the EdgeRules of GetPullZone.
func (c *CoreClient) AddOrUpdateEdgeRule(ctx context.Context, pullZoneID int64, req core.EdgeRuleV2Model) error {
	return c.Do(ctx, http.MethodPost, fmt.Sprintf("/pullzone/%d/edgerules/addOrUpdate", pullZoneID), nil, req, nil)
}

// DeleteEdgeRule deletes an edge rule.
func (c *CoreClient) DeleteEdgeRule(ctx context.Context, pullZoneID int64, edgeRuleID string) error {
	return c.Do(ctx, http.MethodDelete,
		fmt.Sprintf("/pullzone/%d/edgerules/%s", pullZoneID, segment(edgeRuleID)), nil, nil, nil)
}

// SetEdgeRuleEnabled enables or disables an edge rule.
func (c *CoreClient) SetEdgeRuleEnabled(
	ctx context.Context, pullZoneID int64, edgeRuleID string, enabled bool,
) error {
	return c.Do(ctx, http.MethodPost,
		fmt.Sprintf("/pullzone/%d/edgerules/%s/setEdgeRuleEnabled", pullZoneID, segment(edgeRuleID)), nil,
		core.ToggleRequestModel{Id: &pullZoneID, Value: &enabled}, nil)
}

// Load balancers.

// ListLoadBalancers returns one page of load balancers. A zero page means 1, and a zero count
// means 50.
func (c *CoreClient) ListLoadBalancers(
	ctx context.Context, page, count int,
) ([]core.LoadBalancerProfileModel, error) {
	if page == 0 {
		page = 1
	}
	if count == 0 {
		count = 50
	}
	return coreValue[[]core.LoadBalancerProfileModel](ctx, c, http.MethodGet, "/loadbalancer",
		url.Values{"page": {strconv.Itoa(page)}, "count": {strconv.Itoa(count)}}, nil)
}

// GetLoadBalancer returns a load balancer.
func (c *CoreClient) GetLoadBalancer(ctx context.Context, id int64) (*core.LoadBalancerProfileModel, error) {
	return coreModel[core.LoadBalancerProfileModel](ctx, c, http.MethodGet,
		fmt.Sprintf("/loadbalancer/%d", id), nil, nil)
}

// CreateLoadBalancer creates a load balancer.
func (c *CoreClient) CreateLoadBalancer(
	ctx context.Context, req core.LoadBalancerSettingsModel,
) (*core.LoadBalancerProfileModel, error) {
	return coreModel[core.LoadBalancerProfileModel](ctx, c, http.MethodPost, "/loadbalancer", nil, req)
}

// UpdateLoadBalancer updates a load balancer.
func (c *CoreClient) UpdateLoadBalancer(
	ctx context.Context, id int64, req core.LoadBalancerSettingsModel,
) (*core.LoadBalancerProfileModel, error) {
	return coreModel[core.LoadBalancerProfileModel](ctx, c, http.MethodPost,
		fmt.Sprintf("/loadbalancer/%d", id), nil, req)
}

// DeleteLoadBalancer deletes a load balancer.
func (c *CoreClient) DeleteLoadBalancer(ctx context.Context, id int64) error {
	return c.Do(ctx, http.MethodDelete, fmt.Sprintf("/loadbalancer/%d", id), nil, nil, nil)
}

// AddOriginGroup adds an origin group to a load balancer.
func (c *CoreClient) AddOriginGroup(
	ctx context.Context, lbID int64, req core.OriginGroupCreateModel,
) (*core.LoadBalancerOriginGroupModel, error) {
	return coreModel[core.LoadBalancerOriginGroupModel](ctx, c, http.MethodPost,
		fmt.Sprintf("/loadbalancer/%d/origingroup", lbID), nil, req)
}

// UpdateOriginGroup updates an origin group.
func (c *CoreClient) UpdateOriginGroup(
	ctx context.Context, lbID, groupID int64, req core.OriginGroupCreateModel,
) (*core.LoadBalancerOriginGroupModel, error) {
	return coreModel[core.LoadBalancerOriginGroupModel](ctx, c, http.MethodPost,
		fmt.Sprintf("/loadbalancer/%d/origingroup/%d", lbID, groupID), nil, req)
}

// DeleteOriginGroup deletes an origin group.
func (c *CoreClient) DeleteOriginGroup(ctx context.Context, lbID, groupID int64) error {
	return c.Do(ctx, http.MethodDelete,
		fmt.Sprintf("/loadbalancer/%d/origingroup/%d", lbID, groupID), nil, nil, nil)
}

// AddOrigin adds an origin to an origin group.
func (c *CoreClient) AddOrigin(
	ctx context.Context, lbID, groupID int64, req core.LoadBalancerOriginCreateModel,
) (*core.LoadBalancerOriginModel, error) {
	return coreModel[core.LoadBalancerOriginModel](ctx, c, http.MethodPost,
		fmt.Sprintf("/loadbalancer/%d/origingroup/%d/origin", lbID, groupID), nil, req)
}

// UpdateOrigin updates an origin.
func (c *CoreClient) UpdateOrigin(
	ctx context.Context, lbID, groupID, originID int64, req core.LoadBalancerOriginCreateModel,
) (*core.LoadBalancerOriginModel, error) {
	return coreModel[core.LoadBalancerOriginModel](ctx, c, http.MethodPost,
		fmt.Sprintf("/loadbalancer/%d/origingroup/%d/origin/%d", lbID, groupID, originID), nil, req)
}

// DeleteOrigin deletes an origin.
func (c *CoreClient) DeleteOrigin(ctx context.Context, lbID, groupID, originID int64) error {
	return c.Do(ctx, http.MethodDelete,
		fmt.Sprintf("/loadbalancer/%d/origingroup/%d/origin/%d", lbID, groupID, originID), nil, nil, nil)
}

// GetLoadBalancerStatistics returns a load balancer's statistics. Query parameters: from, to,
// hourly and exactRange.
func (c *CoreClient) GetLoadBalancerStatistics(
	ctx context.Context, id int64, query url.Values,
) (*core.LoadBalancerStatisticsModel, error) {
	return coreModel[core.LoadBalancerStatisticsModel](ctx, c, http.MethodGet,
		fmt.Sprintf("/loadbalancer/%d/statistics", id), query, nil)
}

// GetLoadBalancerPullZones returns the pull zones that use a load balancer. Query parameters:
// from and to.
func (c *CoreClient) GetLoadBalancerPullZones(
	ctx context.Context, id int64, query url.Values,
) ([]core.LoadBalancerAttachedZoneModel, error) {
	return coreValue[[]core.LoadBalancerAttachedZoneModel](ctx, c, http.MethodGet,
		fmt.Sprintf("/loadbalancer/%d/pullzones", id), query, nil)
}

// GetLoadBalancerAccountStatistics returns account-wide load balancer statistics. Query
// parameters: from and to.
func (c *CoreClient) GetLoadBalancerAccountStatistics(
	ctx context.Context, query url.Values,
) ([]core.LoadBalancerAccountSummaryModel, error) {
	return coreValue[[]core.LoadBalancerAccountSummaryModel](ctx, c, http.MethodGet,
		"/loadbalancer/statistics", query, nil)
}

// GetLoadBalancerUsage returns a load balancer's usage. Query parameters: year and month.
func (c *CoreClient) GetLoadBalancerUsage(
	ctx context.Context, id int64, query url.Values,
) (*core.LoadBalancerUsageModel, error) {
	return coreModel[core.LoadBalancerUsageModel](ctx, c, http.MethodGet,
		fmt.Sprintf("/loadbalancer/%d/usage", id), query, nil)
}

// Scoped API keys.

var scopedKeyName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

const (
	scopedKeyNameMax  = 100 // Bunny's maxLength for Name
	scopedKeyHashSize = 9   // "-" plus 8 characters
)

// ScopedAPIKeyName checks a scoped API key name and, with appendHash, makes it unique with "-"
// and 8 random characters, such as ci-k35nw2za. The name may hold a-z, 0-9 and "-", starting
// with a letter or digit, and the result may be at most 100 characters (91 before the suffix).
func ScopedAPIKeyName(name string, appendHash bool) (string, error) {
	if !scopedKeyName.MatchString(name) {
		return "", fmt.Errorf(
			"bunnycdn: scoped API key name %q must start with a-z or 0-9 and contain only a-z, 0-9 and '-'", name)
	}
	limit, suffix := scopedKeyNameMax, ""
	if appendHash {
		limit -= scopedKeyHashSize
		suffix = " before the 9-character suffix"
	}
	if len(name) > limit {
		return "", fmt.Errorf("bunnycdn: scoped API key name is %d characters; the limit is %d%s",
			len(name), limit, suffix)
	}
	if !appendHash {
		return name, nil
	}
	return name + "-" + strings.ToLower(rand.Text()[:scopedKeyHashSize-1]), nil
}

// ListScopedAPIKeys returns one page of scoped API keys.
func (c *CoreClient) ListScopedAPIKeys(
	ctx context.Context, page PageOptions,
) (*core.PaginationListModelOfGetScopedApiKeyResponse, error) {
	return coreModel[core.PaginationListModelOfGetScopedApiKeyResponse](ctx, c, http.MethodGet, "/apikey/scoped",
		page.query(), nil)
}

// IterScopedAPIKeys iterates over all scoped API keys. A perPage of 0 means 1000.
func (c *CoreClient) IterScopedAPIKeys(
	ctx context.Context, perPage int,
) iter.Seq2[core.GetScopedApiKeyResponse, error] {
	return corePages(func(page int) ([]core.GetScopedApiKeyResponse, *bool, error) {
		resp, err := c.ListScopedAPIKeys(ctx, PageOptions{page, perPage})
		if err != nil {
			return nil, nil, err
		}
		return resp.Items, resp.HasMoreItems, nil
	})
}

// GetScopedAPIKeyPermissions returns the permissions available to scoped API keys, by resource
// type.
func (c *CoreClient) GetScopedAPIKeyPermissions(
	ctx context.Context,
) (map[string]core.ScopedResourceTypeInfo, error) {
	return coreValue[map[string]core.ScopedResourceTypeInfo](ctx, c, http.MethodGet,
		"/apikey/scoped/permissions", nil, nil)
}

// GetScopedAPIKey returns a scoped API key, without its secret.
func (c *CoreClient) GetScopedAPIKey(ctx context.Context, id string) (*core.GetScopedApiKeyResponse, error) {
	return coreModel[core.GetScopedApiKeyResponse](ctx, c, http.MethodGet, "/apikey/scoped/"+segment(id), nil, nil)
}

// CreateScopedAPIKey creates a scoped API key. Keys cannot be edited after creation. The Key in
// the response is the new secret, shown only once. req.Name must pass [ScopedAPIKeyName]; with
// appendNameHash it gets a random suffix, so that repeated runs get unique names. Read the
// final name with GetScopedAPIKey.
func (c *CoreClient) CreateScopedAPIKey(
	ctx context.Context, req core.CreateScopedApiKeyRequest, appendNameHash bool,
) (*core.CreateScopedApiKeyResponse, error) {
	name, err := ScopedAPIKeyName(value(req.Name), appendNameHash)
	if err != nil {
		return nil, err
	}
	req.Name = &name
	return coreModel[core.CreateScopedApiKeyResponse](ctx, c, http.MethodPost, "/apikey/scoped", nil, req)
}

// CopyScopedAPIKey copies a scoped API key into a new key. The name is handled as in
// CreateScopedAPIKey, and the Key in the response is shown only once.
func (c *CoreClient) CopyScopedAPIKey(
	ctx context.Context, id string, req core.CopyScopedApiKeyRequest, appendNameHash bool,
) (*core.CreateScopedApiKeyResponse, error) {
	name, err := ScopedAPIKeyName(value(req.Name), appendNameHash)
	if err != nil {
		return nil, err
	}
	req.Name = &name
	return coreModel[core.CreateScopedApiKeyResponse](ctx, c, http.MethodPost,
		"/apikey/scoped/"+segment(id)+"/copy", nil, req)
}

// DeleteScopedAPIKey deletes a scoped API key.
func (c *CoreClient) DeleteScopedAPIKey(ctx context.Context, id string) error {
	return c.Do(ctx, http.MethodDelete, "/apikey/scoped/"+segment(id), nil, nil, nil)
}
