// Package oauth signs people in with GitHub or Google and returns who they
// are. Only the profile needed to show a name and avatar is kept.
package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"golang.org/x/oauth2"
)

type Profile struct {
	ProviderUserID string
	Name           string
	Email          string
	AvatarURL      string
}

type Provider struct {
	Name        string
	Config      oauth2.Config
	UserInfoURL string
	parse       func(*http.Response) (Profile, error)
}

func GitHub(clientID, secret, redirectURL string) *Provider {
	return &Provider{
		Name: "github",
		Config: oauth2.Config{
			ClientID: clientID, ClientSecret: secret, RedirectURL: redirectURL,
			Scopes: []string{"read:user"},
			Endpoint: oauth2.Endpoint{
				AuthURL:  "https://github.com/login/oauth/authorize",
				TokenURL: "https://github.com/login/oauth/access_token",
			},
		},
		UserInfoURL: "https://api.github.com/user",
		parse: func(r *http.Response) (Profile, error) {
			var u struct {
				ID        int64  `json:"id"`
				Login     string `json:"login"`
				Name      string `json:"name"`
				Email     string `json:"email"`
				AvatarURL string `json:"avatar_url"`
			}
			if err := json.NewDecoder(r.Body).Decode(&u); err != nil || u.ID == 0 {
				return Profile{}, fmt.Errorf("unreadable GitHub profile")
			}
			name := u.Name
			if name == "" {
				name = u.Login
			}
			return Profile{ProviderUserID: strconv.FormatInt(u.ID, 10), Name: name, Email: u.Email, AvatarURL: u.AvatarURL}, nil
		},
	}
}

func Google(clientID, secret, redirectURL string) *Provider {
	return &Provider{
		Name: "google",
		Config: oauth2.Config{
			ClientID: clientID, ClientSecret: secret, RedirectURL: redirectURL,
			Scopes: []string{"openid", "email", "profile"},
			Endpoint: oauth2.Endpoint{
				AuthURL:  "https://accounts.google.com/o/oauth2/v2/auth",
				TokenURL: "https://oauth2.googleapis.com/token",
			},
		},
		UserInfoURL: "https://openidconnect.googleapis.com/v1/userinfo",
		parse: func(r *http.Response) (Profile, error) {
			var u struct {
				Sub     string `json:"sub"`
				Name    string `json:"name"`
				Email   string `json:"email"`
				Picture string `json:"picture"`
			}
			if err := json.NewDecoder(r.Body).Decode(&u); err != nil || u.Sub == "" {
				return Profile{}, fmt.Errorf("unreadable Google profile")
			}
			name := u.Name
			if name == "" {
				name = u.Email
			}
			return Profile{ProviderUserID: u.Sub, Name: name, Email: u.Email, AvatarURL: u.Picture}, nil
		},
	}
}

// AuthCodeURL is where to send the browser to start signing in.
func (p *Provider) AuthCodeURL(state string) string {
	return p.Config.AuthCodeURL(state)
}

// Exchange trades the callback's code for the signed-in person's profile.
func (p *Provider) Exchange(ctx context.Context, code string) (Profile, error) {
	tok, err := p.Config.Exchange(ctx, code)
	if err != nil {
		return Profile{}, err
	}
	req, err := http.NewRequestWithContext(ctx, "GET", p.UserInfoURL, nil)
	if err != nil {
		return Profile{}, err
	}
	resp, err := p.Config.Client(ctx, tok).Do(req)
	if err != nil {
		return Profile{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Profile{}, fmt.Errorf("%s profile request: %s", p.Name, resp.Status)
	}
	return p.parse(resp)
}
