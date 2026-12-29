package bunnycdn

import (
	"context"
	"fmt"
	"iter"
	"net/http"
	"net/url"
	"strconv"

	"github.com/yolabingo/bunny-cdn-sdk/golang/models/partner"
)

// PartnerClient uses the Partner Portal API: customers, invitations, overviews, audit logs,
// contract, billing and invoices, pricing, and product access per customer.
type PartnerClient struct{ client }

// NewPartnerClient returns a client that uses the API key of your bunny.net partner account,
// not that of a customer's account.
func NewPartnerClient(apiKey string, opts ...Option) *PartnerClient {
	return &PartnerClient{newClient(apiKey, "https://api.bunny.net/partner", opts)}
}

// AuditLogOptions filters an audit log. Fields with a zero value are not sent.
type AuditLogOptions struct {
	Product           []string
	ResourceType      []string
	ResourceID        []string
	ActorID           []string
	Order             partner.LogOrdering
	ContinuationToken string // from a previous response, to get the next page
	Limit             int    // maximum number of entries, which is the page size
}

func (o AuditLogOptions) query() url.Values {
	query := url.Values{
		"Product":      o.Product,
		"ResourceType": o.ResourceType,
		"ResourceId":   o.ResourceID,
		"ActorId":      o.ActorID,
	}
	if o.Order != "" {
		query.Set("Order", string(o.Order))
	}
	if o.ContinuationToken != "" {
		query.Set("ContinuationToken", o.ContinuationToken)
	}
	if o.Limit != 0 {
		query.Set("Limit", strconv.Itoa(o.Limit))
	}
	return query
}

func customerPath(customerUserID string) string { return "/customer/" + segment(customerUserID) }

// ListCustomers returns the partner's customers.
func (c *PartnerClient) ListCustomers(ctx context.Context) ([]partner.PartnerCustomerListItemModel, error) {
	var out []partner.PartnerCustomerListItemModel
	err := c.Do(ctx, http.MethodGet, "/customers", nil, nil, &out)
	return out, err
}

// CreateCustomer creates a customer account. It sets customer.Email to email, the account's
// primary address; the other fields are optional.
func (c *PartnerClient) CreateCustomer(
	ctx context.Context, email string, customer partner.CreatePartnerCustomerRequest,
) (*partner.CreatePartnerCustomerResponse, error) {
	var out partner.CreatePartnerCustomerResponse
	customer.Email = &email
	err := c.Do(ctx, http.MethodPost, "/customers", nil, customer, &out)
	return &out, err
}

// InviteCustomer invites an existing or new user to become a customer.
func (c *PartnerClient) InviteCustomer(ctx context.Context, email string) error {
	body := partner.InvitePartnerCustomerRequest{Email: &email}
	return c.Do(ctx, http.MethodPost, "/customers/invite", nil, body, nil)
}

// GetCustomerOverview returns the overview of a customer.
func (c *PartnerClient) GetCustomerOverview(
	ctx context.Context, customerUserID string,
) (*partner.PartnerCustomerOverviewModel, error) {
	var out partner.PartnerCustomerOverviewModel
	err := c.Do(ctx, http.MethodGet, customerPath(customerUserID), nil, nil, &out)
	return &out, err
}

// GetPartnerOverview returns the partner's overview.
func (c *PartnerClient) GetPartnerOverview(ctx context.Context) (*partner.PartnerCustomerOverviewModel, error) {
	var out partner.PartnerCustomerOverviewModel
	err := c.Do(ctx, http.MethodGet, "/overview", nil, nil, &out)
	return &out, err
}

// GetAuditLog returns one page of a customer's audit log for a date (ISO 8601, for example
// "2026-01-31").
func (c *PartnerClient) GetAuditLog(
	ctx context.Context, customerUserID, date string, opts AuditLogOptions,
) (*partner.GetUserAuditLogResponse, error) {
	var out partner.GetUserAuditLogResponse
	path := customerPath(customerUserID) + "/audit/" + segment(date)
	err := c.Do(ctx, http.MethodGet, path, opts.query(), nil, &out)
	return &out, err
}

// IterAuditLog iterates over all of a customer's audit log entries for a date. It follows
// ContinuationToken while HasMoreData is true, and stops on an empty token or page. The options
// are those of GetAuditLog, where ContinuationToken is the page to start from.
func (c *PartnerClient) IterAuditLog(
	ctx context.Context, customerUserID, date string, opts AuditLogOptions,
) iter.Seq2[partner.UserAuditLog, error] {
	return func(yield func(partner.UserAuditLog, error) bool) {
		next := opts // a copy, so that the iterator can be used again
		for {
			page, err := c.GetAuditLog(ctx, customerUserID, date, next)
			if err != nil {
				yield(partner.UserAuditLog{}, err)
				return
			}
			for _, entry := range page.Logs {
				if !yield(entry, nil) {
					return
				}
			}
			next.ContinuationToken = value(page.ContinuationToken)
			if len(page.Logs) == 0 || next.ContinuationToken == "" || !value(page.HasMoreData) {
				return
			}
		}
	}
}

// GetContract returns the partner contract.
func (c *PartnerClient) GetContract(ctx context.Context) (*partner.PartnerCustomerContractModel, error) {
	var out partner.PartnerCustomerContractModel
	err := c.Do(ctx, http.MethodGet, "/contract", nil, nil, &out)
	return &out, err
}

// GetCustomerBilling returns a customer's billing records.
func (c *PartnerClient) GetCustomerBilling(
	ctx context.Context, customerUserID string,
) (*partner.BillingModel, error) {
	var out partner.BillingModel
	err := c.Do(ctx, http.MethodGet, customerPath(customerUserID)+"/billing", nil, nil, &out)
	return &out, err
}

// DownloadInvoicePDF returns a customer's invoice as a PDF.
func (c *PartnerClient) DownloadInvoicePDF(
	ctx context.Context, customerUserID string, billingRecordID int64,
) ([]byte, error) {
	path := fmt.Sprintf("%s/billing/%d/pdf", customerPath(customerUserID), billingRecordID)
	return c.send(ctx, http.MethodGet, path, nil, nil, nil)
}

// GetCustomerPricing returns a customer's pricing.
func (c *PartnerClient) GetCustomerPricing(
	ctx context.Context, customerUserID string,
) (*partner.PartnerCustomerPricingModel, error) {
	var out partner.PartnerCustomerPricingModel
	err := c.Do(ctx, http.MethodGet, customerPath(customerUserID)+"/pricing", nil, nil, &out)
	return &out, err
}

// GetPartnerPricing returns the partner's pricing.
func (c *PartnerClient) GetPartnerPricing(ctx context.Context) (*partner.PartnerCustomerPricingModel, error) {
	var out partner.PartnerCustomerPricingModel
	err := c.Do(ctx, http.MethodGet, "/pricing", nil, nil, &out)
	return &out, err
}

// ListCustomerProducts returns the products and whether each is enabled for a customer.
func (c *PartnerClient) ListCustomerProducts(
	ctx context.Context, customerUserID string,
) ([]partner.PartnerCustomerProductStateModel, error) {
	var out []partner.PartnerCustomerProductStateModel
	err := c.Do(ctx, http.MethodGet, customerPath(customerUserID)+"/products", nil, nil, &out)
	return out, err
}

// SetCustomerProduct enables or disables a product for a customer. The productID is 1 CDN,
// 2 Database, 3 DNS, 4 Magic Containers, 5 Optimizer, 6 Edge Scripting, 7 Shield, 8 Storage or
// 9 Stream.
func (c *PartnerClient) SetCustomerProduct(
	ctx context.Context, customerUserID string, productID int64, enabled bool,
) error {
	path := fmt.Sprintf("%s/products/%d", customerPath(customerUserID), productID)
	query := url.Values{"enabled": {strconv.FormatBool(enabled)}}
	return c.Do(ctx, http.MethodPut, path, query, nil, nil)
}
