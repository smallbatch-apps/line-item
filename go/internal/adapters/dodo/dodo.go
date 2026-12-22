// Package dodo is the Dodo Payments billing provider.
package dodo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"

	"github.com/smallbatch-apps/line-item/go/internal/billing"
)

type Client struct {
	base    string
	live    bool
	apiKey  string
	webhook *standardwebhooks.Webhook
	http    *http.Client
}

func New(apiKey, webhookKey string, live bool) (*Client, error) {
	wh, err := standardwebhooks.NewWebhook(webhookKey)
	if err != nil {
		return nil, fmt.Errorf("dodo webhook key: %w", err)
	}
	base := "https://test.dodopayments.com/"
	if live {
		base = "https://live.dodopayments.com/"
	}
	return &Client{base: base, live: live, apiKey: apiKey, webhook: wh, http: &http.Client{Timeout: 30 * time.Second}}, nil
}

func (c *Client) Name() string { return "dodo" }

func (c *Client) Mode() string {
	if c.live {
		return "live"
	}
	return "test"
}

func (c *Client) Checkout(ctx context.Context, req billing.CheckoutRequest) (string, error) {
	customer := map[string]string{"email": req.Email, "name": req.Name}
	if req.CustomerID != "" {
		customer = map[string]string{"customer_id": req.CustomerID}
	}
	body := map[string]any{
		"product_cart":  []map[string]any{{"product_id": req.ProductID, "quantity": 1}},
		"customer":      customer,
		"return_url":    req.ReturnURL,
		"metadata":      map[string]string{"org_id": req.OrgID},
		"feature_flags": map[string]bool{"allow_discount_code": true},
	}
	var res struct {
		CheckoutURL string `json:"checkout_url"`
	}
	if err := c.do(ctx, "POST", "checkouts", body, &res); err != nil {
		return "", err
	}
	return res.CheckoutURL, nil
}

func (c *Client) ChangePlan(ctx context.Context, subscriptionID, productID string) error {
	return c.do(ctx, "POST", "subscriptions/"+url.PathEscape(subscriptionID)+"/change-plan", map[string]any{
		"product_id": productID, "quantity": 1, "proration_billing_mode": "prorated_immediately",
	}, nil)
}

func (c *Client) Portal(ctx context.Context, customerID, returnURL string) (string, error) {
	var res struct {
		Link string `json:"link"`
	}
	path := "customers/" + url.PathEscape(customerID) + "/customer-portal/session?return_url=" + url.QueryEscape(returnURL)
	if err := c.do(ctx, "POST", path, nil, &res); err != nil {
		return "", err
	}
	return res.Link, nil
}

func (c *Client) Webhook(body []byte, header http.Header) (string, error) {
	if err := c.webhook.Verify(body, header); err != nil {
		return "", fmt.Errorf("%w: %v", billing.ErrInvalidWebhook, err)
	}
	var event struct {
		Type string `json:"type"`
		Data struct {
			SubscriptionID string `json:"subscription_id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &event); err != nil {
		return "", fmt.Errorf("%w: %v", billing.ErrInvalidWebhook, err)
	}
	if !strings.HasPrefix(event.Type, "subscription.") {
		return "", nil
	}
	return event.Data.SubscriptionID, nil
}

func (c *Client) Subscription(ctx context.Context, id string) (billing.Subscription, error) {
	var res struct {
		SubscriptionID          string            `json:"subscription_id"`
		Status                  string            `json:"status"`
		ProductID               string            `json:"product_id"`
		NextBillingDate         time.Time         `json:"next_billing_date"`
		CancelAtNextBillingDate bool              `json:"cancel_at_next_billing_date"`
		Metadata                map[string]string `json:"metadata"`
		Customer                struct {
			CustomerID string `json:"customer_id"`
		} `json:"customer"`
	}
	if err := c.do(ctx, "GET", "subscriptions/"+url.PathEscape(id), nil, &res); err != nil {
		return billing.Subscription{}, err
	}
	sub := billing.Subscription{
		ID: res.SubscriptionID, CustomerID: res.Customer.CustomerID, ProductID: res.ProductID,
		OrgID: res.Metadata["org_id"], PaidUntil: res.NextBillingDate,
	}
	switch res.Status {
	case "active":
		sub.Status = billing.Active
	case "past_due":
		sub.Status = billing.PastDue
	case "cancelled":
		sub.Status = billing.Canceled
		if !res.CancelAtNextBillingDate {
			sub.PaidUntil = time.Now()
		}
	default:
		sub.Status = billing.Ended
	}
	return sub, nil
}

func (c *Client) do(ctx context.Context, method, path string, body, out any) error {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, r)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("dodo %s %s: %s: %s", method, strings.SplitN(path, "?", 2)[0], resp.Status, bytes.TrimSpace(msg))
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
