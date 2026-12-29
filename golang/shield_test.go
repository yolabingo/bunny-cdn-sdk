package bunnycdn

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/yolabingo/bunny-cdn-sdk/golang/models/shield"
)

func TestShieldEndpoints(t *testing.T) {
	type C = *ShieldClient
	const (
		zones    = `{"data":[{"shieldZoneId":1,"pullZoneId":9}],"page":{"nextPage":null}}`
		zone     = `{"data":{"shieldZoneId":1,"pullZoneId":9}}`
		rules    = `{"data":[{"id":3,"ruleName":"r"}],"page":{"nextPage":null}}`
		rule     = `{"id":3,"shieldZoneId":1,"ruleName":"r"}`
		ok       = `{"message":"ok"}`
		list     = `{"data":{"id":5,"name":"n","content":"1.1.1.1"}}`
		bot      = `{"data":{"shieldZoneId":1,"executionMode":1}}`
		ruleBody = `{"shieldZoneId":1,"ruleName":"r"}`
	)
	name := "r"
	testEndpoints(t, "shield", "/shield", func(u string) C { return NewShieldClient("key", WithBaseURL(u)) },
		[]endpoint[C]{
			{
				name: "ListShieldZones", want: "GET /shield-zones?page=2&perPage=5", response: zones,
				call: func(ctx context.Context, c C) error { _, err := c.ListShieldZones(ctx, 2, 5); return err },
			},
			{
				name: "IterShieldZones", want: "GET /shield-zones?page=1&perPage=100", response: zones,
				call: func(ctx context.Context, c C) error {
					for _, err := range c.IterShieldZones(ctx, 0) {
						return err
					}
					return nil
				},
			},
			{
				name: "GetShieldZone", want: "GET /shield-zone/1", response: zone,
				call: func(ctx context.Context, c C) error { _, err := c.GetShieldZone(ctx, 1); return err },
			},
			{
				name: "GetShieldZoneByPullZone", want: "GET /shield-zone/get-by-pullzone/9", response: zone,
				call: func(ctx context.Context, c C) error { _, err := c.GetShieldZoneByPullZone(ctx, 9); return err },
			},
			{
				name: "CreateShieldZone", want: "POST /shield-zone",
				body:     `{"pullZoneId":9,"shieldZone":{"learningMode":true}}`,
				response: `{"data":{"pullZoneId":9,"shieldZone":{"learningMode":true}}}`,
				call: func(ctx context.Context, c C) error {
					_, err := c.CreateShieldZone(ctx, 9, shield.ShieldZoneRequest{LearningMode: new(true)})
					return err
				},
			},
			{
				name: "UpdateShieldZone", want: "PATCH /shield-zone",
				body:     `{"shieldZoneId":1,"shieldZone":{"shieldZoneId":1,"learningMode":false}}`,
				response: `{"data":{"shieldZoneId":1}}`,
				call: func(ctx context.Context, c C) error {
					_, err := c.UpdateShieldZone(ctx, 1, shield.ShieldZoneRequest{LearningMode: new(false)})
					return err
				},
			},
			{
				name: "ListWAFRules", want: "GET /waf/rules/1", response: `[{"name":"g"}]`,
				call: func(ctx context.Context, c C) error { _, err := c.ListWAFRules(ctx, 1); return err },
			},
			{
				name: "ListCustomWAFRules", want: "GET /waf/custom-rules/1?page=1&perPage=10", response: rules,
				call: func(ctx context.Context, c C) error { _, err := c.ListCustomWAFRules(ctx, 1, 0, 0); return err },
			},
			{
				name: "IterCustomWAFRules", want: "GET /waf/custom-rules/1?page=1&perPage=100", response: rules,
				call: func(ctx context.Context, c C) error {
					for _, err := range c.IterCustomWAFRules(ctx, 1, 0) {
						return err
					}
					return nil
				},
			},
			{
				name: "GetCustomWAFRule", want: "GET /waf/custom-rule/3", response: rule,
				call: func(ctx context.Context, c C) error { _, err := c.GetCustomWAFRule(ctx, 3); return err },
			},
			{
				name: "CreateCustomWAFRule", want: "POST /waf/custom-rule", body: ruleBody, response: rule,
				call: func(ctx context.Context, c C) error {
					_, err := c.CreateCustomWAFRule(ctx, 1, shield.CreateCustomWafRuleRequest{RuleName: &name})
					return err
				},
			},
			{
				name: "UpdateCustomWAFRule", want: "PATCH /waf/custom-rule/3", body: `{"ruleName":"r"}`, response: rule,
				call: func(ctx context.Context, c C) error {
					_, err := c.UpdateCustomWAFRule(ctx, 3, shield.UpdateCustomWafRuleRequest{RuleName: &name})
					return err
				},
			},
			{
				name: "DeleteCustomWAFRule", want: "DELETE /waf/custom-rule/3", response: ok,
				call: func(ctx context.Context, c C) error { _, err := c.DeleteCustomWAFRule(ctx, 3); return err },
			},
			{
				name: "ListWAFProfiles", want: "GET /waf/profiles", response: `{"data":[[{"id":1}]]}`,
				call: func(ctx context.Context, c C) error { _, err := c.ListWAFProfiles(ctx); return err },
			},
			{
				name: "GetWAFEnums", want: "GET /waf/enums", response: `{"data":[]}`,
				call: func(ctx context.Context, c C) error { _, err := c.GetWAFEnums(ctx); return err },
			},
			{
				name: "GetWAFEngineConfig", want: "GET /waf/engine-config", response: `{"data":[]}`,
				call: func(ctx context.Context, c C) error { _, err := c.GetWAFEngineConfig(ctx); return err },
			},
			{
				name: "ListTriggeredWAFRules", want: "GET /waf/rules/review-triggered/1",
				response: `{"totalTriggeredRules":1,"triggeredRules":[{"ruleId":"abc"}]}`,
				call:     func(ctx context.Context, c C) error { _, err := c.ListTriggeredWAFRules(ctx, 1); return err },
			},
			{
				name: "ReviewTriggeredWAFRule", want: "POST /waf/rules/review-triggered/1",
				body: `{"ruleId":"abc","action":2}`, response: `{"success":true}`,
				call: func(ctx context.Context, c C) error {
					_, err := c.ReviewTriggeredWAFRule(ctx, 1, "abc", shield.ReviewActionTypeDisableRule)
					return err
				},
			},
			{
				name: "ListRateLimits", want: "GET /rate-limits/1?page=2&perPage=5", response: rules,
				call: func(ctx context.Context, c C) error { _, err := c.ListRateLimits(ctx, 1, 2, 5); return err },
			},
			{
				name: "IterRateLimits", want: "GET /rate-limits/1?page=1&perPage=7", response: rules,
				call: func(ctx context.Context, c C) error {
					for _, err := range c.IterRateLimits(ctx, 1, 7) {
						return err
					}
					return nil
				},
			},
			{
				name: "GetRateLimit", want: "GET /rate-limit/4", response: rule,
				call: func(ctx context.Context, c C) error { _, err := c.GetRateLimit(ctx, 4); return err },
			},
			{
				name: "CreateRateLimit", want: "POST /rate-limit", body: ruleBody, response: rule,
				call: func(ctx context.Context, c C) error {
					_, err := c.CreateRateLimit(ctx, 1, shield.CreateWafRateLimitRequest{RuleName: &name})
					return err
				},
			},
			{
				name: "UpdateRateLimit", want: "PATCH /rate-limit/4", body: `{"ruleName":"r"}`, response: rule,
				call: func(ctx context.Context, c C) error {
					_, err := c.UpdateRateLimit(ctx, 4, shield.UpdateWafRateLimitRequest{RuleName: &name})
					return err
				},
			},
			{
				name: "DeleteRateLimit", want: "DELETE /rate-limit/4", response: ok,
				call: func(ctx context.Context, c C) error { _, err := c.DeleteRateLimit(ctx, 4); return err },
			},
			{
				name: "ListAccessLists", want: "GET /shield-zone/1/access-lists",
				response: `{"customListCount":1,"customLists":[{"listId":5,"name":"n"}]}`,
				call:     func(ctx context.Context, c C) error { _, err := c.ListAccessLists(ctx, 1); return err },
			},
			{
				name: "GetAccessList", want: "GET /shield-zone/1/access-lists/5", response: list,
				call: func(ctx context.Context, c C) error { _, err := c.GetAccessList(ctx, 1, 5); return err },
			},
			{
				name: "CreateAccessList", want: "POST /shield-zone/1/access-lists",
				body: `{"name":"n","content":"1.1.1.1"}`, response: list,
				call: func(ctx context.Context, c C) error {
					_, err := c.CreateAccessList(ctx, 1,
						shield.CreateCustomAccessListRequest{Name: new("n"), Content: new("1.1.1.1")})
					return err
				},
			},
			{
				name: "UpdateAccessList", want: "PATCH /shield-zone/1/access-lists/5", body: `{"name":"n"}`, response: list,
				call: func(ctx context.Context, c C) error {
					_, err := c.UpdateAccessList(ctx, 1, 5, shield.UpdateCustomAccessListRequest{Name: new("n")})
					return err
				},
			},
			{
				name: "UpdateAccessListConfiguration", want: "PATCH /shield-zone/1/access-lists/configurations/5",
				body: `{"isEnabled":true}`, response: `{"data":{"isEnabled":true}}`,
				call: func(ctx context.Context, c C) error {
					_, err := c.UpdateAccessListConfiguration(ctx, 1, 5,
						shield.UpdateAccessListConfigurationRequest{IsEnabled: new(true)})
					return err
				},
			},
			{
				name: "DeleteAccessList", want: "DELETE /shield-zone/1/access-lists/5", response: ok,
				call: func(ctx context.Context, c C) error { _, err := c.DeleteAccessList(ctx, 1, 5); return err },
			},
			{
				name: "GetBotDetection", want: "GET /shield-zone/1/bot-detection", response: bot,
				call: func(ctx context.Context, c C) error { _, err := c.GetBotDetection(ctx, 1); return err },
			},
			{
				name: "UpdateBotDetection", want: "PATCH /shield-zone/1/bot-detection",
				body: `{"shieldZoneId":1,"executionMode":1}`, response: bot,
				call: func(ctx context.Context, c C) error {
					_, err := c.UpdateBotDetection(ctx, 1,
						shield.UpdateBotDetectionRequest{ExecutionMode: new(shield.BotDetectionExecutionMode(1))})
					return err
				},
			},
			{
				name: "GetEventLogs", want: "GET /event-logs/1/01-31-2026/a%2Fb%2B",
				response: `{"hasMoreData":false,"logs":[]}`,
				call: func(ctx context.Context, c C) error {
					_, err := c.GetEventLogs(ctx, 1, "01-31-2026", "a/b+")
					return err
				},
			},
			{
				name: "SearchEventLogs", want: "POST /event-logs/1/search",
				body: `{"query":"q","pageSize":10}`, response: `{"total":0,"rows":[]}`,
				call: func(ctx context.Context, c C) error {
					_, err := c.SearchEventLogs(ctx, 1,
						shield.EventLogsSearchRequest{Query: new("q"), PageSize: new(int64(10))})
					return err
				},
			},
			{
				name: "GetMetricsOverview", want: "GET /metrics/overview/1", response: `{"data":{}}`,
				call: func(ctx context.Context, c C) error { _, err := c.GetMetricsOverview(ctx, 1); return err },
			},
		},
		"IterShieldZones", "IterCustomWAFRules", "IterRateLimits", "ListRateLimits", "GetRateLimit",
		"CreateShieldZone", "UpdateShieldZone", "ReviewTriggeredWAFRule")
}

// shieldPageServer serves the given pages in turn (an empty one is a 500) and records queries.
func shieldPageServer(t *testing.T, queries *[]string, pages ...string) *ShieldClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*queries = append(*queries, r.URL.RawQuery)
		if n := len(*queries); n > len(pages) || pages[n-1] == "" {
			w.WriteHeader(http.StatusInternalServerError)
		} else {
			_, _ = w.Write([]byte(pages[n-1]))
		}
	}))
	t.Cleanup(server.Close)
	return NewShieldClient("key", WithBaseURL(server.URL))
}

func TestShieldIterPages(t *testing.T) {
	const (
		first = `{"data":[{"id":1},{"id":2}],"page":{"nextPage":2}}`
		last  = `{"data":[{"id":3}],"page":{"nextPage":null}}`
		empty = `{"data":[],"page":{"nextPage":2}}`
		both  = "page=1&perPage=2"
		next  = "page=2&perPage=2"
	)
	for _, tc := range []struct {
		name    string
		pages   []string
		stop    int // break after this many items; 0 reads all
		ids     []int64
		errors  int
		queries []string
	}{
		{name: "two pages", pages: []string{first, last}, ids: []int64{1, 2, 3}, queries: []string{both, next}},
		{name: "break", pages: []string{first, last}, stop: 1, ids: []int64{1}, queries: []string{both}},
		{name: "error", pages: []string{first, ""}, ids: []int64{1, 2}, errors: 1, queries: []string{both, next}},
		{name: "empty data", pages: []string{empty}, queries: []string{both}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var queries []string
			var ids []int64
			errs := 0
			for rule, err := range shieldPageServer(t, &queries, tc.pages...).IterRateLimits(t.Context(), 1, 2) {
				if err != nil {
					errs++
					continue
				}
				ids = append(ids, value(rule.Id))
				if len(ids) == tc.stop {
					break
				}
			}
			if !reflect.DeepEqual(ids, tc.ids) || errs != tc.errors || !reflect.DeepEqual(queries, tc.queries) {
				t.Errorf("ids %v, %d errors, queries %v", ids, errs, queries)
			}
		})
	}
}

func TestRateLimitsKeepTheLimit(t *testing.T) {
	const rule = `{"id":1,"ruleConfiguration":{"requestCount":50}}`
	var queries []string
	c := shieldPageServer(t, &queries, rule, `{"data":[`+rule+`]}`)
	one, err := c.GetRateLimit(t.Context(), 1)
	if err != nil || value(value(one.RuleConfiguration).RequestCount) != 50 {
		t.Errorf("GetRateLimit: %+v, %v", one, err)
	}
	page, err := c.ListRateLimits(t.Context(), 1, 0, 0)
	if err != nil || len(page.Data) != 1 || value(value(page.Data[0].RuleConfiguration).RequestCount) != 50 {
		t.Errorf("ListRateLimits: %+v, %v", page, err)
	}
}
