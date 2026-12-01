package tracking

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/smallbatch-apps/line-item/go/internal/adapters/jira"
	"github.com/smallbatch-apps/line-item/go/internal/cost"
	"github.com/smallbatch-apps/line-item/go/internal/db/dbq"
)

var ErrUnknownConnection = errors.New("unknown tracker connection")

// HandleWebhook processes one Jira delivery. A status change updates the
// ticket's record, writes its running total to the cost field (and each
// ancestor's, since their rollups include it) and posts a timeline comment.
// Deliveries are recorded first so Jira's retries can't post twice; a failed
// delivery is forgotten again so the retry can succeed.
func (s *Service) HandleWebhook(ctx context.Context, connID pgtype.UUID, identifier, authorization string, body []byte) error {
	if err := s.app.VerifyWebhook(authorization); err != nil {
		return fmt.Errorf("webhook signature: %w", err)
	}
	q := dbq.New(s.db)
	conn, err := q.ConnectionByID(ctx, connID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrUnknownConnection
	}
	if err != nil {
		return err
	}
	ev, err := jira.ParseEvent(body)
	if err != nil {
		return err
	}
	from, to, ok := ev.StatusChange()
	if !ok {
		return nil
	}
	if identifier != "" {
		n, err := q.RecordDelivery(ctx, dbq.RecordDeliveryParams{ConnectionID: conn.ID, Identifier: identifier})
		if err != nil || n == 0 {
			return err
		}
	}
	if err := s.onStatusChange(ctx, conn, ev.Ticket(), from, to); err != nil {
		s.db.Exec(context.WithoutCancel(ctx), "DELETE FROM webhook_deliveries WHERE connection_id = $1 AND identifier = $2", conn.ID, identifier)
		return err
	}
	return nil
}

func (s *Service) onStatusChange(ctx context.Context, conn dbq.TrackerConnection, issue jira.Issue, from, to string) error {
	c, err := s.client(ctx, conn)
	if err != nil {
		return err
	}
	if err := s.remember(ctx, c, conn, issue); err != nil {
		return err
	}
	report, err := cost.ForWorkItem(ctx, dbq.New(s.db), conn.OrgID, issue.Key)
	if err != nil {
		return err
	}
	slug, err := dbq.New(s.db).OrgSlug(ctx, conn.OrgID)
	if err != nil {
		return err
	}
	if err := c.AddComment(ctx, issue.Key, timelineComment(report, from, to, s.appURL+"/orgs/"+slug)); err != nil {
		return fmt.Errorf("posting the cost comment: %w", err)
	}
	// The comment is the record of the transition; the field is a running
	// total that the sync job will retry, so its failure doesn't fail the
	// delivery (a retried delivery would post the comment twice).
	if err := s.writeField(ctx, c, conn, issue.Key, report.TotalPUSD); err != nil {
		slog.Warn("jira field", "key", issue.Key, "err", err)
	}
	if err := s.updateAncestors(ctx, c, conn, issue.Key); err != nil {
		slog.Warn("jira field", "ancestors of", issue.Key, "err", err)
	}
	return nil
}

// remember stores what Jira says about an issue, and makes sure its parent
// chain is known too, so rollups find every level.
func (s *Service) remember(ctx context.Context, c *jira.Client, conn dbq.TrackerConnection, issue jira.Issue) error {
	q := dbq.New(s.db)
	for depth := 0; depth < 10; depth++ {
		if err := q.UpsertWorkItem(ctx, dbq.UpsertWorkItemParams{
			OrgID: conn.OrgID, Key: issue.Key, Title: issue.Title, Status: issue.Status,
			ParentKey: issue.ParentKey, Url: conn.SiteUrl + "/browse/" + issue.Key,
		}); err != nil {
			return err
		}
		if issue.ParentKey == "" {
			return nil
		}
		if _, err := q.WorkItemByKey(ctx, dbq.WorkItemByKeyParams{OrgID: conn.OrgID, Key: issue.ParentKey}); err == nil {
			return nil
		}
		parent, err := c.Issue(ctx, issue.ParentKey)
		if err != nil {
			return fmt.Errorf("fetching parent %s: %w", issue.ParentKey, err)
		}
		issue = parent
	}
	return nil
}

func (s *Service) updateAncestors(ctx context.Context, c *jira.Client, conn dbq.TrackerConnection, key string) error {
	q := dbq.New(s.db)
	ancestors, err := q.WorkItemAncestors(ctx, dbq.WorkItemAncestorsParams{Key: key, OrgID: conn.OrgID})
	if err != nil {
		return err
	}
	for _, a := range ancestors {
		report, err := cost.ForWorkItem(ctx, q, conn.OrgID, a)
		if err != nil {
			return err
		}
		if err := s.writeField(ctx, c, conn, a, report.TotalPUSD); err != nil {
			return err
		}
	}
	return nil
}

// writeField sets the cost field to whole cents, skipping the call when the
// value Jira holds is already current.
func (s *Service) writeField(ctx context.Context, c *jira.Client, conn dbq.TrackerConnection, key string, total int64) error {
	if conn.CostFieldID == "" {
		return nil
	}
	q := dbq.New(s.db)
	if wi, err := q.WorkItemByKey(ctx, dbq.WorkItemByKeyParams{OrgID: conn.OrgID, Key: key}); err == nil && wi.FieldValuePusd.Valid && wi.FieldValuePusd.Int64 == total {
		return nil
	}
	if err := c.SetNumber(ctx, key, conn.CostFieldID, math.Round(float64(total)/1e10)/100); err != nil {
		return fmt.Errorf("setting the cost field on %s: %w", key, err)
	}
	return q.SetFieldValue(ctx, dbq.SetFieldValueParams{OrgID: conn.OrgID, Key: key, FieldValuePusd: pgtype.Int8{Int64: total, Valid: true}})
}
