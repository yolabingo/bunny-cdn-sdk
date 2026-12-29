package bunnycdn

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/yolabingo/bunny-cdn-sdk/golang/models/partner"
)

func TestPartnerEndpoints(t *testing.T) {
	type C = *PartnerClient
	const (
		overview = `{"MonthlyRequestCount":1,"Products":[{"ProductId":3,"IsEnabled":true}]}`
		pricing  = `{"CustomOverrideCount":0}`
		logs     = `{"Logs":[{"ResourceId":"1"}],"HasMoreData":false}`
	)
	testEndpoints(t, "partner", "/partner", func(u string) C { return NewPartnerClient("key", WithBaseURL(u)) },
		[]endpoint[C]{
			{
				name: "ListCustomers", want: "GET /customers", response: `[{"Id":1,"Email":"a@b.test"}]`,
				call: func(ctx context.Context, c C) error { _, err := c.ListCustomers(ctx); return err },
			},
			{
				name: "CreateCustomer", want: "POST /customers",
				body:     `{"Email":"a@b.test","FirstName":"Ann","Country":"US"}`,
				response: `{"CustomerUserId":"u1"}`,
				call: func(ctx context.Context, c C) error {
					_, err := c.CreateCustomer(ctx, "a@b.test",
						partner.CreatePartnerCustomerRequest{FirstName: new("Ann"), Country: new("US")})
					return err
				},
			},
			{
				name: "InviteCustomer", want: "POST /customers/invite", body: `{"Email":"a@b.test"}`,
				call: func(ctx context.Context, c C) error { return c.InviteCustomer(ctx, "a@b.test") },
			},
			{
				name: "GetCustomerOverview", want: "GET /customer/u%2F1", response: overview,
				call: func(ctx context.Context, c C) error { _, err := c.GetCustomerOverview(ctx, "u/1"); return err },
			},
			{
				name: "GetPartnerOverview", want: "GET /overview", response: overview,
				call: func(ctx context.Context, c C) error { _, err := c.GetPartnerOverview(ctx); return err },
			},
			{
				name: "GetAuditLog", response: logs,
				want: "GET /customer/u1/audit/2026-01-31?ActorId=x&ContinuationToken=tok&Limit=50&Order=Descending" +
					"&Product=Cdn&Product=Dns&ResourceId=1&ResourceId=2&ResourceType=PullZone",
				call: func(ctx context.Context, c C) error {
					_, err := c.GetAuditLog(ctx, "u1", "2026-01-31", AuditLogOptions{
						Product: []string{"Cdn", "Dns"}, ResourceType: []string{"PullZone"},
						ResourceID: []string{"1", "2"}, ActorID: []string{"x"},
						Order: partner.Descending, ContinuationToken: "tok", Limit: 50,
					})
					return err
				},
			},
			{
				name: "IterAuditLog", want: "GET /customer/u1/audit/2026-01-31", response: logs,
				call: func(ctx context.Context, c C) error {
					for _, err := range c.IterAuditLog(ctx, "u1", "2026-01-31", AuditLogOptions{}) {
						return err
					}
					return nil
				},
			},
			{
				name: "GetContract", want: "GET /contract", response: `{"PartnerCustomerId":1}`,
				call: func(ctx context.Context, c C) error { _, err := c.GetContract(ctx); return err },
			},
			{
				name: "GetCustomerBilling", want: "GET /customer/u1/billing", response: `{"Balance":1.5}`,
				call: func(ctx context.Context, c C) error { _, err := c.GetCustomerBilling(ctx, "u1"); return err },
			},
			{
				name: "DownloadInvoicePDF", want: "GET /customer/u1/billing/7/pdf", response: "%PDF-1.7",
				call: func(ctx context.Context, c C) error { _, err := c.DownloadInvoicePDF(ctx, "u1", 7); return err },
			},
			{
				name: "GetCustomerPricing", want: "GET /customer/u1/pricing", response: pricing,
				call: func(ctx context.Context, c C) error { _, err := c.GetCustomerPricing(ctx, "u1"); return err },
			},
			{
				name: "GetPartnerPricing", want: "GET /pricing", response: pricing,
				call: func(ctx context.Context, c C) error { _, err := c.GetPartnerPricing(ctx); return err },
			},
			{
				name: "ListCustomerProducts", want: "GET /customer/u1/products",
				response: `[{"ProductId":3,"IsEnabled":true}]`,
				call:     func(ctx context.Context, c C) error { _, err := c.ListCustomerProducts(ctx, "u1"); return err },
			},
			{
				name: "SetCustomerProduct", want: "PUT /customer/u1/products/3?enabled=false",
				call: func(ctx context.Context, c C) error { return c.SetCustomerProduct(ctx, "u1", 3, false) },
			},
		}, "IterAuditLog", "InviteCustomer")
}

func TestPartnerDownloadInvoicePDF(t *testing.T) {
	const pdf = "%PDF-1.7\x00\xff binary"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(pdf))
	}))
	defer server.Close()
	got, err := NewPartnerClient("key", WithBaseURL(server.URL)).DownloadInvoicePDF(t.Context(), "u1", 7)
	if err != nil || string(got) != pdf {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestIterAuditLog(t *testing.T) {
	const (
		first = `{"Logs":[{"ResourceId":"1"},{"ResourceId":"2"}],"HasMoreData":true,"ContinuationToken":"t1"}`
		last  = `{"Logs":[{"ResourceId":"3"}],"HasMoreData":false,"ContinuationToken":"t2"}`
		one   = "Limit=2&Product=Cdn"
		two   = "ContinuationToken=t1&Limit=2&Product=Cdn"
	)
	for _, tc := range []struct {
		name    string
		pages   []string // an empty one is a 500
		stop    int      // break after this many entries; 0 reads all
		ids     []string
		errors  int
		queries []string
	}{
		{name: "two pages", pages: []string{first, last}, ids: []string{"1", "2", "3"}, queries: []string{one, two}},
		{name: "break", pages: []string{first, last}, stop: 1, ids: []string{"1"}, queries: []string{one}},
		{name: "error", pages: []string{first, ""}, ids: []string{"1", "2"}, errors: 1, queries: []string{one, two}},
		{
			name: "empty token", pages: []string{`{"Logs":[{"ResourceId":"1"}],"HasMoreData":true,"ContinuationToken":""}`},
			ids: []string{"1"}, queries: []string{one},
		},
		{
			name: "no token", pages: []string{`{"Logs":[{"ResourceId":"1"}],"HasMoreData":true}`},
			ids: []string{"1"}, queries: []string{one},
		},
		{
			name: "empty logs", pages: []string{`{"Logs":[],"HasMoreData":true,"ContinuationToken":"again"}`},
			queries: []string{one},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var queries, ids []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				queries = append(queries, r.URL.RawQuery)
				if n := len(queries); n > len(tc.pages) || tc.pages[n-1] == "" {
					w.WriteHeader(http.StatusInternalServerError)
				} else {
					_, _ = w.Write([]byte(tc.pages[n-1]))
				}
			}))
			defer server.Close()
			c := NewPartnerClient("key", WithBaseURL(server.URL))
			errs := 0
			opts := AuditLogOptions{Product: []string{"Cdn"}, Limit: 2}
			for entry, err := range c.IterAuditLog(t.Context(), "u1", "2026-01-31", opts) {
				if err != nil {
					errs++
					continue
				}
				ids = append(ids, value(entry.ResourceId))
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
