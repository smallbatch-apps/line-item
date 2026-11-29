// Package jira is the Jira Cloud adapter's API layer: the Atlassian OAuth 2.0
// (3LO) app, a REST client for one site, and webhook parsing. It knows
// nothing about line-item's database; callers persist tokens it hands back.
package jira

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"golang.org/x/oauth2"
)

// Scopes cover reading and editing issues, creating the cost field, and
// managing the status webhook; offline_access yields a refresh token.
var Scopes = []string{"read:jira-work", "write:jira-work", "manage:jira-configuration", "manage:jira-webhook", "offline_access"}

// App is the Atlassian OAuth app that every org's connection goes through.
type App struct {
	Config  oauth2.Config
	Secret  string
	APIBase string
}

func NewApp(clientID, secret, redirectURL string) *App {
	return &App{
		Config: oauth2.Config{
			ClientID: clientID, ClientSecret: secret, RedirectURL: redirectURL, Scopes: Scopes,
			Endpoint: oauth2.Endpoint{AuthURL: "https://auth.atlassian.com/authorize", TokenURL: "https://auth.atlassian.com/oauth/token"},
		},
		Secret:  secret,
		APIBase: "https://api.atlassian.com",
	}
}

func (a *App) AuthCodeURL(state string) string {
	return a.Config.AuthCodeURL(state,
		oauth2.SetAuthURLParam("audience", "api.atlassian.com"),
		oauth2.SetAuthURLParam("prompt", "consent"))
}

func (a *App) Exchange(ctx context.Context, code string) (*oauth2.Token, error) {
	return a.Config.Exchange(ctx, code)
}

// Site is a Jira site the person granted the app access to.
type Site struct {
	ID   string `json:"id"`
	URL  string `json:"url"`
	Name string `json:"name"`
}

func (a *App) Sites(ctx context.Context, tok *oauth2.Token) ([]Site, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", a.APIBase+"/oauth/token/accessible-resources", nil)
	if err != nil {
		return nil, err
	}
	resp, err := a.Config.Client(ctx, tok).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("accessible-resources: %s", resp.Status)
	}
	var sites []Site
	return sites, json.NewDecoder(resp.Body).Decode(&sites)
}
