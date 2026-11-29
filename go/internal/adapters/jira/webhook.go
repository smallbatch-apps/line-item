package jira

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

// VerifyWebhook checks the bearer JWT Jira signs webhooks for OAuth apps with,
// using the app's client secret.
func (a *App) VerifyWebhook(authorization string) error {
	raw, ok := strings.CutPrefix(authorization, "Bearer ")
	if !ok || raw == "" {
		return errors.New("missing webhook token")
	}
	_, err := jwt.Parse(raw, func(*jwt.Token) (any, error) { return []byte(a.Secret), nil },
		jwt.WithValidMethods([]string{"HS256"}))
	return err
}

// Event is the part of a jira:issue_updated payload the adapter uses.
type Event struct {
	WebhookEvent string `json:"webhookEvent"`
	Issue        struct {
		Key    string `json:"key"`
		Fields fields `json:"fields"`
	} `json:"issue"`
	Changelog struct {
		Items []struct {
			Field      string `json:"field"`
			FromString string `json:"fromString"`
			ToString   string `json:"toString"`
		} `json:"items"`
	} `json:"changelog"`
}

func ParseEvent(body []byte) (Event, error) {
	var e Event
	err := json.Unmarshal(body, &e)
	return e, err
}

func (e Event) Ticket() Issue {
	return e.Issue.Fields.issue(e.Issue.Key)
}

// StatusChange returns the transition, if this event is one.
func (e Event) StatusChange() (from, to string, ok bool) {
	for _, it := range e.Changelog.Items {
		if it.Field == "status" {
			return it.FromString, it.ToString, true
		}
	}
	return "", "", false
}
