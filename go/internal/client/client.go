// Package client calls the line-item server's read API.
package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/smallbatch-apps/line-item/go/internal/api"
)

var (
	ErrNotConfigured = errors.New("no server configured: set LINE_ITEM_URL and LINE_ITEM_TOKEN")
	ErrUnauthorized  = errors.New("the server rejected the token")
)

type Client struct {
	base, token string
	http        *http.Client
}

func New(baseURL, token string) (*Client, error) {
	if baseURL == "" || token == "" {
		return nil, ErrNotConfigured
	}
	return &Client{base: strings.TrimSuffix(baseURL, "/"), token: token, http: &http.Client{Timeout: 15 * time.Second}}, nil
}

func (c *Client) Me(ctx context.Context) (api.Me, error) {
	var me api.Me
	return me, c.get(ctx, "/v1/me", &me)
}

func (c *Client) WorkItemCost(ctx context.Context, key string) (api.WorkItemCost, error) {
	var out api.WorkItemCost
	return out, c.get(ctx, "/v1/work-items/"+url.PathEscape(key)+"/cost", &out)
}

func (c *Client) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, "GET", c.base+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		return json.NewDecoder(resp.Body).Decode(out)
	case http.StatusUnauthorized:
		return ErrUnauthorized
	default:
		return fmt.Errorf("server returned %s", resp.Status)
	}
}
