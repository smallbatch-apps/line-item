// Package tracking is the server side of tracker adapters: connecting an
// org's Jira site, reacting to status changes, and keeping the cost field
// current. The core never talks to Jira except through this package.
package tracking

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/oauth2"

	"github.com/smallbatch-apps/line-item/go/internal/adapters/jira"
	"github.com/smallbatch-apps/line-item/go/internal/db/dbq"
	"github.com/smallbatch-apps/line-item/go/internal/secretbox"
)

const (
	FieldName        = "AI cost (USD)"
	fieldDescription = "AI-assisted development cost recorded by line-item, including sub-items."
)

type Service struct {
	db     *pgxpool.Pool
	app    *jira.App
	box    *secretbox.Box
	appURL string
}

func New(db *pgxpool.Pool, app *jira.App, box *secretbox.Box, appURL string) *Service {
	return &Service{db: db, app: app, box: box, appURL: strings.TrimSuffix(appURL, "/")}
}

func (s *Service) AuthCodeURL(state string) string {
	return s.app.AuthCodeURL(state)
}

// Connect completes the OAuth exchange for an org admin, stores the
// connection and sets the site up: the cost field and the status webhook.
func (s *Service) Connect(ctx context.Context, org, user pgtype.UUID, code string) error {
	tok, err := s.app.Exchange(ctx, code)
	if err != nil {
		return fmt.Errorf("exchanging Atlassian code: %w", err)
	}
	sites, err := s.app.Sites(ctx, tok)
	if err != nil {
		return err
	}
	if len(sites) == 0 {
		return errors.New("the Atlassian grant didn't include a Jira site")
	}
	site := sites[0]
	id, err := dbq.New(s.db).UpsertConnection(ctx, dbq.UpsertConnectionParams{
		OrgID: org, SiteUrl: site.URL, CloudID: site.ID,
		AccessToken: s.box.Seal(tok.AccessToken), RefreshToken: s.box.Seal(tok.RefreshToken),
		TokenExpiresAt: ts(tok.Expiry), ConnectedBy: user,
	})
	if err != nil {
		return err
	}
	conn, err := dbq.New(s.db).ConnectionByID(ctx, id)
	if err != nil {
		return err
	}
	return s.setup(ctx, conn)
}

func (s *Service) setup(ctx context.Context, conn dbq.TrackerConnection) error {
	c, err := s.client(ctx, conn)
	if err != nil {
		return err
	}
	field, err := c.EnsureNumberField(ctx, FieldName, fieldDescription)
	if err != nil {
		return fmt.Errorf("creating the cost field: %w", err)
	}
	projects, err := c.ProjectKeys(ctx)
	if err != nil {
		return err
	}
	if len(conn.WebhookIds) > 0 {
		c.DeleteWebhooks(ctx, conn.WebhookIds)
	}
	var ids []int64
	var expires pgtype.Timestamptz
	if len(projects) > 0 {
		ids, err = c.RegisterStatusWebhook(ctx, s.webhookURL(conn), projects)
		if err != nil {
			return fmt.Errorf("registering the status webhook: %w", err)
		}
		expires = ts(time.Now().Add(30 * 24 * time.Hour))
	}
	return dbq.New(s.db).SetConnectionSetup(ctx, dbq.SetConnectionSetupParams{
		ID: conn.ID, CostFieldID: field, WebhookIds: ids, WebhookProjects: projects, WebhookExpiresAt: expires,
		WebhookUrl: s.webhookURL(conn),
	})
}

// Disconnect removes the webhook from Jira and forgets the connection. The
// field and past comments stay in Jira; they belong to the site.
func (s *Service) Disconnect(ctx context.Context, conn dbq.TrackerConnection) error {
	if c, err := s.client(ctx, conn); err == nil && len(conn.WebhookIds) > 0 {
		c.DeleteWebhooks(ctx, conn.WebhookIds)
	}
	return dbq.New(s.db).DeleteConnection(ctx, conn.ID)
}

func (s *Service) webhookURL(conn dbq.TrackerConnection) string {
	return s.appURL + "/api/webhooks/jira/" + uuidString(conn.ID)
}

// client builds a Jira client whose rotated tokens are sealed and saved the
// moment Atlassian issues them.
func (s *Service) client(ctx context.Context, conn dbq.TrackerConnection) (*jira.Client, error) {
	access, err := s.box.Open(conn.AccessToken)
	if err != nil {
		return nil, err
	}
	refresh, err := s.box.Open(conn.RefreshToken)
	if err != nil {
		return nil, err
	}
	tok := &oauth2.Token{AccessToken: access, RefreshToken: refresh, Expiry: conn.TokenExpiresAt.Time, TokenType: "Bearer"}
	return s.app.Client(ctx, conn.CloudID, tok, func(t *oauth2.Token) error {
		return dbq.New(s.db).UpdateConnectionTokens(context.WithoutCancel(ctx), dbq.UpdateConnectionTokensParams{
			ID: conn.ID, AccessToken: s.box.Seal(t.AccessToken), RefreshToken: s.box.Seal(t.RefreshToken), TokenExpiresAt: ts(t.Expiry),
		})
	}), nil
}

func ts(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: !t.IsZero()}
}

func uuidString(u pgtype.UUID) string {
	v, _ := u.Value()
	s, _ := v.(string)
	return s
}

func sameProjects(a, b []string) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}
