package server

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/smallbatch-apps/line-item/go/internal/db/dbq"
	"github.com/smallbatch-apps/line-item/go/internal/tracking"
)

const jiraStateCookie = "li_jira_state"

// getJiraStart sends an org admin to Atlassian to connect the org's Jira site.
func (s *Server) getJiraStart(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Tracking == nil {
		httpError(w, http.StatusNotFound, "Jira isn't configured on this server")
		return
	}
	org, ok := s.adminOrg(w, r, r.URL.Query().Get("org"))
	if !ok {
		return
	}
	state := randomToken()
	s.setCookie(w, jiraStateCookie, state+"|"+org.Slug, time.Now().Add(10*time.Minute))
	http.Redirect(w, r, s.cfg.Tracking.AuthCodeURL(state), http.StatusFound)
}

func (s *Server) getJiraCallback(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(jiraStateCookie)
	state, slug, _ := strings.Cut(cookieValue(c, err), "|")
	if s.cfg.Tracking == nil || state == "" || r.URL.Query().Get("state") != state {
		http.Redirect(w, r, "/orgs?jira=state", http.StatusFound)
		return
	}
	s.setCookie(w, jiraStateCookie, "", time.Unix(0, 0))
	org, ok := s.adminOrg(w, r, slug)
	if !ok {
		return
	}
	if err := s.cfg.Tracking.Connect(r.Context(), org.ID, currentUser(r).id, r.URL.Query().Get("code")); err != nil {
		slog.Error("jira connect", "org", org.Slug, "err", err)
		http.Redirect(w, r, "/orgs/"+org.Slug+"/settings?jira=failed", http.StatusFound)
		return
	}
	http.Redirect(w, r, "/orgs/"+org.Slug+"/settings?jira=connected", http.StatusFound)
}

func (s *Server) getJiraStatus(w http.ResponseWriter, r *http.Request) {
	org, ok := s.orgFor(w, r)
	if !ok {
		return
	}
	conn, err := dbq.New(s.db).ConnectionForOrg(r.Context(), org.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		writeJSON(w, map[string]any{"connected": false, "available": s.cfg.Tracking != nil})
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := map[string]any{
		"connected": true, "available": true, "site_url": conn.SiteUrl,
		"field_name": tracking.FieldName, "field_ready": conn.CostFieldID != "",
		"projects": conn.WebhookProjects, "connected_at": conn.CreatedAt.Time,
	}
	if conn.WebhookExpiresAt.Valid {
		out["webhook_expires_at"] = conn.WebhookExpiresAt.Time
	}
	writeJSON(w, out)
}

func (s *Server) deleteJira(w http.ResponseWriter, r *http.Request) {
	org, ok := s.adminOrg(w, r, r.PathValue("slug"))
	if !ok {
		return
	}
	conn, err := dbq.New(s.db).ConnectionForOrg(r.Context(), org.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err == nil {
		err = s.cfg.Tracking.Disconnect(r.Context(), conn)
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// postJiraWebhook receives Jira's status-change webhooks. The connection is
// named in the URL and the JWT proves the call came from Jira.
func (s *Server) postJiraWebhook(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Tracking == nil {
		http.NotFound(w, r)
		return
	}
	var id pgtype.UUID
	if err := id.Scan(r.PathValue("connection")); err != nil {
		http.NotFound(w, r)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4<<20))
	if err != nil {
		http.Error(w, "unreadable body", http.StatusBadRequest)
		return
	}
	err = s.cfg.Tracking.HandleWebhook(r.Context(), id, r.Header.Get("X-Atlassian-Webhook-Identifier"), r.Header.Get("Authorization"), body)
	switch {
	case errors.Is(err, tracking.ErrUnknownConnection):
		http.NotFound(w, r)
	case err != nil && strings.HasPrefix(err.Error(), "webhook signature"):
		slog.Warn("jira webhook rejected", "err", err)
		http.Error(w, "invalid signature", http.StatusUnauthorized)
	case err != nil:
		slog.Error("jira webhook", "err", err)
		http.Error(w, "processing failed", http.StatusInternalServerError)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// adminOrg loads an org the signed-in user administers.
func (s *Server) adminOrg(w http.ResponseWriter, r *http.Request, slug string) (dbq.OrgForMemberRow, bool) {
	org, err := dbq.New(s.db).OrgForMember(r.Context(), dbq.OrgForMemberParams{Slug: slug, UserID: currentUser(r).id})
	if errors.Is(err, pgx.ErrNoRows) {
		httpError(w, http.StatusNotFound, "no such org")
		return org, false
	}
	if err != nil {
		s.fail(w, r, err)
		return org, false
	}
	if org.Role != "admin" {
		httpError(w, http.StatusForbidden, "only org admins can manage the Jira connection")
		return org, false
	}
	return org, true
}
