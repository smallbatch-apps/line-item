package tracking

import (
	"context"
	"log/slog"
	"time"

	"github.com/smallbatch-apps/line-item/go/internal/cost"
	"github.com/smallbatch-apps/line-item/go/internal/db/dbq"
)

// Run drives the background jobs until ctx ends: the cost field sync every
// 15 minutes, webhook and token upkeep daily.
func (s *Service) Run(ctx context.Context) {
	sync, maintain := time.NewTicker(15*time.Minute), time.NewTicker(24*time.Hour)
	defer sync.Stop()
	defer maintain.Stop()
	s.Maintain(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-sync.C:
			s.Sync(ctx)
		case <-maintain.C:
			s.Maintain(ctx)
		}
	}
}

// Sync keeps the cost field current between status changes: every ticket
// with new usage, and its ancestors, gets its total rewritten if it moved.
func (s *Service) Sync(ctx context.Context) {
	conns, err := dbq.New(s.db).AllConnections(ctx)
	if err != nil {
		slog.Error("jira sync", "err", err)
		return
	}
	for _, conn := range conns {
		if err := s.syncConnection(ctx, conn); err != nil {
			slog.Error("jira sync", "site", conn.SiteUrl, "err", err)
		}
	}
}

func (s *Service) syncConnection(ctx context.Context, conn dbq.TrackerConnection) error {
	q := dbq.New(s.db)
	started := time.Now()
	keys, err := q.KeysWithUsageSince(ctx, dbq.KeysWithUsageSinceParams{OrgID: conn.OrgID, ReceivedAt: conn.LastSyncedAt})
	if err != nil || len(keys) == 0 {
		return err
	}
	c, err := s.client(ctx, conn)
	if err != nil {
		return err
	}
	for _, key := range keys {
		if _, err := q.WorkItemByKey(ctx, dbq.WorkItemByKeyParams{OrgID: conn.OrgID, Key: key}); err != nil {
			issue, err := c.Issue(ctx, key)
			if err != nil {
				slog.Warn("jira sync: issue not found", "key", key, "err", err)
				continue
			}
			if err := s.remember(ctx, c, conn, issue); err != nil {
				return err
			}
		}
		report, err := cost.ForWorkItem(ctx, q, conn.OrgID, key)
		if err != nil {
			return err
		}
		if err := s.writeField(ctx, c, conn, key, report.TotalPUSD); err != nil {
			slog.Warn("jira sync: field", "key", key, "err", err)
			continue
		}
		if err := s.updateAncestors(ctx, c, conn, key); err != nil {
			slog.Warn("jira sync: field", "ancestors of", key, "err", err)
		}
	}
	return q.TouchSynced(ctx, dbq.TouchSyncedParams{ID: conn.ID, LastSyncedAt: ts(started)})
}

// Maintain keeps each connection alive: webhooks expire 30 days after
// registration, and an unused refresh token expires after 90 days, so the
// daily refresh call also keeps the tokens fresh. A changed project list, or
// a changed public address, means re-registering the webhook.
func (s *Service) Maintain(ctx context.Context) {
	q := dbq.New(s.db)
	conns, err := q.AllConnections(ctx)
	if err != nil {
		slog.Error("jira maintain", "err", err)
		return
	}
	s.db.Exec(ctx, "DELETE FROM webhook_deliveries WHERE received_at < now() - interval '7 days'")
	for _, conn := range conns {
		c, err := s.client(ctx, conn)
		if err != nil {
			slog.Error("jira maintain", "site", conn.SiteUrl, "err", err)
			continue
		}
		projects, err := c.ProjectKeys(ctx)
		if err != nil {
			slog.Error("jira maintain", "site", conn.SiteUrl, "err", err)
			continue
		}
		if !sameProjects(projects, conn.WebhookProjects) || len(conn.WebhookIds) == 0 || conn.WebhookUrl != s.webhookURL(conn) {
			if err := s.setup(ctx, conn); err != nil {
				slog.Error("jira maintain: re-register", "site", conn.SiteUrl, "err", err)
			}
			continue
		}
		expires, err := c.RefreshWebhooks(ctx, conn.WebhookIds)
		if err != nil {
			slog.Error("jira maintain: refresh webhook", "site", conn.SiteUrl, "err", err)
			continue
		}
		q.SetWebhookExpiry(ctx, dbq.SetWebhookExpiryParams{ID: conn.ID, WebhookExpiresAt: ts(expires)})
	}
}
