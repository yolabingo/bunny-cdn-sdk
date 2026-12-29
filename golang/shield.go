package bunnycdn

import (
	"cmp"
	"context"
	"fmt"
	"iter"
	"net/http"
	"net/url"
	"strconv"

	"github.com/yolabingo/bunny-cdn-sdk/golang/models/shield"
)

// ShieldClient manages Bunny Shield (WAF): shield zones, WAF rules, custom WAF rules, rate
// limits, access lists, bot detection, event logs and metrics. The {data, page, error}
// envelope of a response is not unwrapped, except by the Iter methods.
type ShieldClient struct{ client }

// NewShieldClient returns a client that uses the account API key.
func NewShieldClient(apiKey string, opts ...Option) *ShieldClient {
	return &ShieldClient{newClient(apiKey, "https://api.bunny.net/shield", opts)}
}

// shieldPageQuery selects one page of a list. 0 means page 1 and 10 items per page.
func shieldPageQuery(page, perPage int) url.Values {
	return url.Values{
		"page":    {strconv.Itoa(cmp.Or(page, 1))},
		"perPage": {strconv.Itoa(cmp.Or(perPage, 10))},
	}
}

// shieldPages iterates over the data items of every page of a list. perPage 0 means 100.
func shieldPages[T any](ctx context.Context, c *ShieldClient, path string, perPage int) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		for page := 1; ; page++ {
			var out struct {
				Data []T                        `json:"data"`
				Page *shield.PaginationResponse `json:"page"`
			}
			err := c.Do(ctx, http.MethodGet, path, shieldPageQuery(page, cmp.Or(perPage, 100)), nil, &out)
			if err != nil {
				var zero T
				yield(zero, err)
				return
			}
			for _, item := range out.Data {
				if !yield(item, nil) {
					return
				}
			}
			if len(out.Data) == 0 || value(value(out.Page).NextPage) == 0 {
				return
			}
		}
	}
}

// ListShieldZones returns one page of shield zones. page is 1-based (0 means 1) and perPage 0
// means 10.
func (c *ShieldClient) ListShieldZones(
	ctx context.Context, page, perPage int,
) (*shield.GetShieldZonesResponse, error) {
	var out shield.GetShieldZonesResponse
	err := c.Do(ctx, http.MethodGet, "/shield-zones", shieldPageQuery(page, perPage), nil, &out)
	return &out, err
}

// IterShieldZones iterates over all shield zones. perPage is the page size (0 means 100).
func (c *ShieldClient) IterShieldZones(
	ctx context.Context, perPage int,
) iter.Seq2[shield.ShieldZoneResponse, error] {
	return shieldPages[shield.ShieldZoneResponse](ctx, c, "/shield-zones", perPage)
}

// GetShieldZone returns a shield zone.
func (c *ShieldClient) GetShieldZone(
	ctx context.Context, shieldZoneID int64,
) (*shield.GetShieldZoneResponse, error) {
	var out shield.GetShieldZoneResponse
	err := c.Do(ctx, http.MethodGet, fmt.Sprintf("/shield-zone/%d", shieldZoneID), nil, nil, &out)
	return &out, err
}

// GetShieldZoneByPullZone returns the shield zone attached to a pull zone.
func (c *ShieldClient) GetShieldZoneByPullZone(
	ctx context.Context, pullZoneID int64,
) (*shield.GetShieldZoneResponse, error) {
	var out shield.GetShieldZoneResponse
	path := fmt.Sprintf("/shield-zone/get-by-pullzone/%d", pullZoneID)
	err := c.Do(ctx, http.MethodGet, path, nil, nil, &out)
	return &out, err
}

// CreateShieldZone creates a shield zone for a pull zone, with the settings in zone.
func (c *ShieldClient) CreateShieldZone(
	ctx context.Context, pullZoneID int64, zone shield.ShieldZoneRequest,
) (*shield.CreateShieldZoneResponse, error) {
	var out shield.CreateShieldZoneResponse
	body := shield.CreateShieldZoneRequest{PullZoneId: &pullZoneID, ShieldZone: &zone}
	err := c.Do(ctx, http.MethodPost, "/shield-zone", nil, body, &out)
	return &out, err
}

// UpdateShieldZone changes the settings of a shield zone that are set in zone.
func (c *ShieldClient) UpdateShieldZone(
	ctx context.Context, shieldZoneID int64, zone shield.ShieldZoneRequest,
) (*shield.UpdateShieldZoneResponse, error) {
	var out shield.UpdateShieldZoneResponse
	zone.ShieldZoneId = &shieldZoneID
	body := shield.UpdateShieldZoneRequest{ShieldZoneId: &shieldZoneID, ShieldZone: &zone}
	err := c.Do(ctx, http.MethodPatch, "/shield-zone", nil, body, &out)
	return &out, err
}

// ListWAFRules returns the managed WAF rules for a shield zone.
func (c *ShieldClient) ListWAFRules(
	ctx context.Context, shieldZoneID int64,
) ([]shield.WafRuleMainGroupModel, error) {
	var out []shield.WafRuleMainGroupModel
	err := c.Do(ctx, http.MethodGet, fmt.Sprintf("/waf/rules/%d", shieldZoneID), nil, nil, &out)
	return out, err
}

// ListCustomWAFRules returns one page of a shield zone's custom WAF rules. page is 1-based
// (0 means 1) and perPage 0 means 10.
func (c *ShieldClient) ListCustomWAFRules(
	ctx context.Context, shieldZoneID int64, page, perPage int,
) (*shield.GetCustomWafRulesResponse, error) {
	var out shield.GetCustomWafRulesResponse
	path := fmt.Sprintf("/waf/custom-rules/%d", shieldZoneID)
	err := c.Do(ctx, http.MethodGet, path, shieldPageQuery(page, perPage), nil, &out)
	return &out, err
}

// IterCustomWAFRules iterates over all custom WAF rules of a shield zone. perPage is the page
// size (0 means 100).
func (c *ShieldClient) IterCustomWAFRules(
	ctx context.Context, shieldZoneID int64, perPage int,
) iter.Seq2[shield.CustomWafRule, error] {
	return shieldPages[shield.CustomWafRule](ctx, c, fmt.Sprintf("/waf/custom-rules/%d", shieldZoneID), perPage)
}

// GetCustomWAFRule returns a custom WAF rule.
func (c *ShieldClient) GetCustomWAFRule(ctx context.Context, ruleID int64) (*shield.CustomWafRule, error) {
	var out shield.CustomWafRule
	err := c.Do(ctx, http.MethodGet, fmt.Sprintf("/waf/custom-rule/%d", ruleID), nil, nil, &out)
	return &out, err
}

// CreateCustomWAFRule creates a custom WAF rule in a shield zone. It sets rule.ShieldZoneId.
func (c *ShieldClient) CreateCustomWAFRule(
	ctx context.Context, shieldZoneID int64, rule shield.CreateCustomWafRuleRequest,
) (*shield.CustomWafRule, error) {
	var out shield.CustomWafRule
	rule.ShieldZoneId = &shieldZoneID
	err := c.Do(ctx, http.MethodPost, "/waf/custom-rule", nil, rule, &out)
	return &out, err
}

// UpdateCustomWAFRule changes the fields of a custom WAF rule that are set in rule.
func (c *ShieldClient) UpdateCustomWAFRule(
	ctx context.Context, ruleID int64, rule shield.UpdateCustomWafRuleRequest,
) (*shield.CustomWafRule, error) {
	var out shield.CustomWafRule
	err := c.Do(ctx, http.MethodPatch, fmt.Sprintf("/waf/custom-rule/%d", ruleID), nil, rule, &out)
	return &out, err
}

// DeleteCustomWAFRule deletes a custom WAF rule.
func (c *ShieldClient) DeleteCustomWAFRule(
	ctx context.Context, ruleID int64,
) (*shield.GenericRequestResponse, error) {
	var out shield.GenericRequestResponse
	err := c.Do(ctx, http.MethodDelete, fmt.Sprintf("/waf/custom-rule/%d", ruleID), nil, nil, &out)
	return &out, err
}

// ListWAFProfiles returns the WAF profiles.
func (c *ShieldClient) ListWAFProfiles(ctx context.Context) (*shield.GetWafProfilesResponse, error) {
	var out shield.GetWafProfilesResponse
	err := c.Do(ctx, http.MethodGet, "/waf/profiles", nil, nil, &out)
	return &out, err
}

// GetWAFEnums returns the WAF enum values.
func (c *ShieldClient) GetWAFEnums(ctx context.Context) (*shield.GetWafEnumsResponse, error) {
	var out shield.GetWafEnumsResponse
	err := c.Do(ctx, http.MethodGet, "/waf/enums", nil, nil, &out)
	return &out, err
}

// GetWAFEngineConfig returns the WAF engine configuration.
func (c *ShieldClient) GetWAFEngineConfig(ctx context.Context) (*shield.GetWafEngineConfigResponse, error) {
	var out shield.GetWafEngineConfigResponse
	err := c.Do(ctx, http.MethodGet, "/waf/engine-config", nil, nil, &out)
	return &out, err
}

// ListTriggeredWAFRules returns the triggered WAF rules of a shield zone that await review.
func (c *ShieldClient) ListTriggeredWAFRules(
	ctx context.Context, shieldZoneID int64,
) (*shield.GetTriggeredRulesResponse, error) {
	var out shield.GetTriggeredRulesResponse
	path := fmt.Sprintf("/waf/rules/review-triggered/%d", shieldZoneID)
	err := c.Do(ctx, http.MethodGet, path, nil, nil, &out)
	return &out, err
}

// ReviewTriggeredWAFRule ignores, logs only or disables a triggered WAF rule.
func (c *ShieldClient) ReviewTriggeredWAFRule(
	ctx context.Context, shieldZoneID int64, ruleID string, action shield.ReviewActionType,
) (*shield.UpdateReviewTriggeredRuleResponse, error) {
	var out shield.UpdateReviewTriggeredRuleResponse
	path := fmt.Sprintf("/waf/rules/review-triggered/%d", shieldZoneID)
	body := shield.UpdateReviewTriggeredRuleRequest{RuleId: &ruleID, Action: &action}
	err := c.Do(ctx, http.MethodPost, path, nil, body, &out)
	return &out, err
}

// RateLimitPage is one page of rate limits. Bunny's spec describes them as custom WAF rules,
// which lack the limit itself (RequestCount, Timeframe, BlockTime).
type RateLimitPage struct {
	Data  []shield.RateLimitRule         `json:"data,omitzero"`
	Error *shield.GenericRequestResponse `json:"error,omitempty"`
	Page  *shield.PaginationResponse     `json:"page,omitempty"`
}

// ListRateLimits returns one page of a shield zone's rate limits. page is 1-based (0 means 1)
// and perPage 0 means 10.
func (c *ShieldClient) ListRateLimits(
	ctx context.Context, shieldZoneID int64, page, perPage int,
) (*RateLimitPage, error) {
	var out RateLimitPage
	path := fmt.Sprintf("/rate-limits/%d", shieldZoneID)
	err := c.Do(ctx, http.MethodGet, path, shieldPageQuery(page, perPage), nil, &out)
	return &out, err
}

// IterRateLimits iterates over all rate limits of a shield zone. perPage is the page size
// (0 means 100).
func (c *ShieldClient) IterRateLimits(
	ctx context.Context, shieldZoneID int64, perPage int,
) iter.Seq2[shield.RateLimitRule, error] {
	return shieldPages[shield.RateLimitRule](ctx, c, fmt.Sprintf("/rate-limits/%d", shieldZoneID), perPage)
}

// GetRateLimit returns a rate limit.
func (c *ShieldClient) GetRateLimit(ctx context.Context, rateLimitID int64) (*shield.RateLimitRule, error) {
	var out shield.RateLimitRule
	err := c.Do(ctx, http.MethodGet, fmt.Sprintf("/rate-limit/%d", rateLimitID), nil, nil, &out)
	return &out, err
}

// CreateRateLimit creates a rate limit in a shield zone. It sets rule.ShieldZoneId.
func (c *ShieldClient) CreateRateLimit(
	ctx context.Context, shieldZoneID int64, rule shield.CreateWafRateLimitRequest,
) (*shield.RateLimitRule, error) {
	var out shield.RateLimitRule
	rule.ShieldZoneId = &shieldZoneID
	err := c.Do(ctx, http.MethodPost, "/rate-limit", nil, rule, &out)
	return &out, err
}

// UpdateRateLimit changes the fields of a rate limit that are set in rule.
func (c *ShieldClient) UpdateRateLimit(
	ctx context.Context, rateLimitID int64, rule shield.UpdateWafRateLimitRequest,
) (*shield.RateLimitRule, error) {
	var out shield.RateLimitRule
	err := c.Do(ctx, http.MethodPatch, fmt.Sprintf("/rate-limit/%d", rateLimitID), nil, rule, &out)
	return &out, err
}

// DeleteRateLimit deletes a rate limit.
func (c *ShieldClient) DeleteRateLimit(
	ctx context.Context, rateLimitID int64,
) (*shield.GenericRequestResponse, error) {
	var out shield.GenericRequestResponse
	err := c.Do(ctx, http.MethodDelete, fmt.Sprintf("/rate-limit/%d", rateLimitID), nil, nil, &out)
	return &out, err
}

// ListAccessLists returns the access lists of a shield zone.
func (c *ShieldClient) ListAccessLists(
	ctx context.Context, shieldZoneID int64,
) (*shield.AccessListsDetailsResponse, error) {
	var out shield.AccessListsDetailsResponse
	path := fmt.Sprintf("/shield-zone/%d/access-lists", shieldZoneID)
	err := c.Do(ctx, http.MethodGet, path, nil, nil, &out)
	return &out, err
}

// GetAccessList returns an access list.
func (c *ShieldClient) GetAccessList(
	ctx context.Context, shieldZoneID, accessListID int64,
) (*shield.CustomAccessListResponse, error) {
	var out shield.CustomAccessListResponse
	path := fmt.Sprintf("/shield-zone/%d/access-lists/%d", shieldZoneID, accessListID)
	err := c.Do(ctx, http.MethodGet, path, nil, nil, &out)
	return &out, err
}

// CreateAccessList creates a custom access list. Name, Type and Content are required.
func (c *ShieldClient) CreateAccessList(
	ctx context.Context, shieldZoneID int64, list shield.CreateCustomAccessListRequest,
) (*shield.CustomAccessListResponse, error) {
	var out shield.CustomAccessListResponse
	path := fmt.Sprintf("/shield-zone/%d/access-lists", shieldZoneID)
	err := c.Do(ctx, http.MethodPost, path, nil, list, &out)
	return &out, err
}

// UpdateAccessList changes the fields of a custom access list that are set in list.
func (c *ShieldClient) UpdateAccessList(
	ctx context.Context, shieldZoneID, accessListID int64, list shield.UpdateCustomAccessListRequest,
) (*shield.CustomAccessListResponse, error) {
	var out shield.CustomAccessListResponse
	path := fmt.Sprintf("/shield-zone/%d/access-lists/%d", shieldZoneID, accessListID)
	err := c.Do(ctx, http.MethodPatch, path, nil, list, &out)
	return &out, err
}

// UpdateAccessListConfiguration enables or disables an access list, or changes its action.
func (c *ShieldClient) UpdateAccessListConfiguration(
	ctx context.Context, shieldZoneID, accessListID int64, config shield.UpdateAccessListConfigurationRequest,
) (*shield.UpdateAccessListConfigurationResponse, error) {
	var out shield.UpdateAccessListConfigurationResponse
	path := fmt.Sprintf("/shield-zone/%d/access-lists/configurations/%d", shieldZoneID, accessListID)
	err := c.Do(ctx, http.MethodPatch, path, nil, config, &out)
	return &out, err
}

// DeleteAccessList deletes a custom access list.
func (c *ShieldClient) DeleteAccessList(
	ctx context.Context, shieldZoneID, accessListID int64,
) (*shield.GenericRequestResponse, error) {
	var out shield.GenericRequestResponse
	path := fmt.Sprintf("/shield-zone/%d/access-lists/%d", shieldZoneID, accessListID)
	err := c.Do(ctx, http.MethodDelete, path, nil, nil, &out)
	return &out, err
}

// GetBotDetection returns the bot detection settings of a shield zone.
func (c *ShieldClient) GetBotDetection(
	ctx context.Context, shieldZoneID int64,
) (*shield.BotDetectionConfigurationResponse, error) {
	var out shield.BotDetectionConfigurationResponse
	path := fmt.Sprintf("/shield-zone/%d/bot-detection", shieldZoneID)
	err := c.Do(ctx, http.MethodGet, path, nil, nil, &out)
	return &out, err
}

// UpdateBotDetection changes the bot detection settings that are set in config. It sets
// config.ShieldZoneId.
func (c *ShieldClient) UpdateBotDetection(
	ctx context.Context, shieldZoneID int64, config shield.UpdateBotDetectionRequest,
) (*shield.UpdateBotDetectionResponse, error) {
	var out shield.UpdateBotDetectionResponse
	config.ShieldZoneId = &shieldZoneID
	path := fmt.Sprintf("/shield-zone/%d/bot-detection", shieldZoneID)
	err := c.Do(ctx, http.MethodPatch, path, nil, config, &out)
	return &out, err
}

// GetEventLogs returns event logs for one day, with date formatted MM-dd-yyyy. The spec does
// not document the continuationToken of the first page; pass the token of the previous response
// for later pages.
func (c *ShieldClient) GetEventLogs(
	ctx context.Context, shieldZoneID int64, date, continuationToken string,
) (*shield.WafLoggingResponse, error) {
	var out shield.WafLoggingResponse
	path := fmt.Sprintf("/event-logs/%d/%s/%s", shieldZoneID, segment(date), segment(continuationToken))
	err := c.Do(ctx, http.MethodGet, path, nil, nil, &out)
	return &out, err
}

// SearchEventLogs searches the event logs of a shield zone. The spec does not document the
// units of search.From and search.To (seconds or milliseconds); they are sent unchanged.
func (c *ShieldClient) SearchEventLogs(
	ctx context.Context, shieldZoneID int64, search shield.EventLogsSearchRequest,
) (*shield.EventLogsSearchResponse, error) {
	var out shield.EventLogsSearchResponse
	path := fmt.Sprintf("/event-logs/%d/search", shieldZoneID)
	err := c.Do(ctx, http.MethodPost, path, nil, search, &out)
	return &out, err
}

// GetMetricsOverview returns the metrics overview of a shield zone.
func (c *ShieldClient) GetMetricsOverview(
	ctx context.Context, shieldZoneID int64,
) (*shield.GetShieldZoneMetricsOverviewResponse, error) {
	var out shield.GetShieldZoneMetricsOverviewResponse
	err := c.Do(ctx, http.MethodGet, fmt.Sprintf("/metrics/overview/%d", shieldZoneID), nil, nil, &out)
	return &out, err
}
