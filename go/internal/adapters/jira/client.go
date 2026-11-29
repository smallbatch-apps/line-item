package jira

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"golang.org/x/oauth2"
)

// Client calls one Jira site as the admin who connected it. Atlassian rotates
// refresh tokens on every refresh and disables the old one, so each new token
// is passed to onToken to be saved before anything else happens.
type Client struct {
	base    string
	ts      oauth2.TokenSource
	onToken func(*oauth2.Token) error

	mu   sync.Mutex
	last string
}

func (a *App) Client(ctx context.Context, cloudID string, tok *oauth2.Token, onToken func(*oauth2.Token) error) *Client {
	return &Client{
		base:    a.APIBase + "/ex/jira/" + cloudID,
		ts:      a.Config.TokenSource(ctx, tok),
		onToken: onToken,
		last:    tok.AccessToken,
	}
}

func (c *Client) token() (*oauth2.Token, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	tok, err := c.ts.Token()
	if err != nil {
		return nil, err
	}
	if tok.AccessToken != c.last {
		if err := c.onToken(tok); err != nil {
			return nil, fmt.Errorf("saving refreshed Jira token: %w", err)
		}
		c.last = tok.AccessToken
	}
	return tok, nil
}

type APIError struct {
	Status int
	Body   string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("jira returned %d: %s", e.Status, e.Body)
}

func (c *Client) do(ctx context.Context, method, path string, body, out any) error {
	tok, err := c.token()
	if err != nil {
		return err
	}
	var r io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		r = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, r)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+tok.AccessToken)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return &APIError{Status: resp.StatusCode, Body: strings.TrimSpace(string(msg))}
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// ProjectKeys lists every project the connection can see.
func (c *Client) ProjectKeys(ctx context.Context) ([]string, error) {
	var keys []string
	for start := 0; ; {
		var page struct {
			Values []struct {
				Key string `json:"key"`
			} `json:"values"`
			IsLast bool `json:"isLast"`
		}
		if err := c.do(ctx, "GET", fmt.Sprintf("/rest/api/3/project/search?startAt=%d&maxResults=50", start), nil, &page); err != nil {
			return nil, err
		}
		for _, p := range page.Values {
			keys = append(keys, p.Key)
		}
		if page.IsLast || len(page.Values) == 0 {
			return keys, nil
		}
		start += len(page.Values)
	}
}

// EnsureNumberField returns the id of the custom number field with this name,
// creating it if the site doesn't have one yet.
func (c *Client) EnsureNumberField(ctx context.Context, name, description string) (string, error) {
	var fields []struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Custom bool   `json:"custom"`
	}
	if err := c.do(ctx, "GET", "/rest/api/3/field", nil, &fields); err != nil {
		return "", err
	}
	for _, f := range fields {
		if f.Custom && f.Name == name {
			return f.ID, nil
		}
	}
	var created struct {
		ID string `json:"id"`
	}
	err := c.do(ctx, "POST", "/rest/api/3/field", map[string]string{
		"name": name, "description": description,
		"type":        "com.atlassian.jira.plugin.system.customfieldtypes:float",
		"searcherKey": "com.atlassian.jira.plugin.system.customfieldtypes:numberrange",
	}, &created)
	return created.ID, err
}

// RegisterStatusWebhook asks Jira to call url whenever an issue's status
// changes in one of the projects.
func (c *Client) RegisterStatusWebhook(ctx context.Context, callback string, projects []string) ([]int64, error) {
	quoted := make([]string, len(projects))
	for i, p := range projects {
		quoted[i] = `"` + p + `"`
	}
	var out struct {
		Results []struct {
			ID     int64    `json:"createdWebhookId"`
			Errors []string `json:"errors"`
		} `json:"webhookRegistrationResult"`
	}
	err := c.do(ctx, "POST", "/rest/api/3/webhook", map[string]any{
		"url": callback,
		"webhooks": []map[string]any{{
			"events":         []string{"jira:issue_updated"},
			"fieldIdsFilter": []string{"status"},
			"jqlFilter":      "project IN (" + strings.Join(quoted, ", ") + ")",
		}},
	}, &out)
	if err != nil {
		return nil, err
	}
	var ids []int64
	for _, r := range out.Results {
		if len(r.Errors) > 0 {
			return ids, fmt.Errorf("webhook registration: %s", strings.Join(r.Errors, "; "))
		}
		ids = append(ids, r.ID)
	}
	return ids, nil
}

func (c *Client) RefreshWebhooks(ctx context.Context, ids []int64) (time.Time, error) {
	var out struct {
		Expiration string `json:"expirationDate"`
	}
	if err := c.do(ctx, "PUT", "/rest/api/3/webhook/refresh", map[string]any{"webhookIds": ids}, &out); err != nil {
		return time.Time{}, err
	}
	return time.Parse("2006-01-02T15:04:05.000-0700", out.Expiration)
}

func (c *Client) DeleteWebhooks(ctx context.Context, ids []int64) error {
	return c.do(ctx, "DELETE", "/rest/api/3/webhook", map[string]any{"webhookIds": ids}, nil)
}

// Issue is what line-item keeps about a ticket.
type Issue struct {
	Key, Title, Status, ParentKey string
}

func (c *Client) Issue(ctx context.Context, key string) (Issue, error) {
	var raw struct {
		Key    string `json:"key"`
		Fields fields `json:"fields"`
	}
	if err := c.do(ctx, "GET", "/rest/api/3/issue/"+url.PathEscape(key)+"?fields=summary,status,parent", nil, &raw); err != nil {
		return Issue{}, err
	}
	return raw.Fields.issue(raw.Key), nil
}

// SetNumber writes a number field without emailing watchers about it.
func (c *Client) SetNumber(ctx context.Context, key, field string, value float64) error {
	return c.do(ctx, "PUT", "/rest/api/3/issue/"+url.PathEscape(key)+"?notifyUsers=false",
		map[string]any{"fields": map[string]any{field: value}}, nil)
}

func (c *Client) AddComment(ctx context.Context, key string, doc ADF) error {
	return c.do(ctx, "POST", "/rest/api/3/issue/"+url.PathEscape(key)+"/comment", map[string]any{"body": doc}, nil)
}

type fields struct {
	Summary string `json:"summary"`
	Status  struct {
		Name string `json:"name"`
	} `json:"status"`
	Parent *struct {
		Key string `json:"key"`
	} `json:"parent"`
}

func (f fields) issue(key string) Issue {
	i := Issue{Key: key, Title: f.Summary, Status: f.Status.Name}
	if f.Parent != nil {
		i.ParentKey = f.Parent.Key
	}
	return i
}
