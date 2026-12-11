package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/smallbatch-apps/line-item/go/internal/apitoken"
	"github.com/smallbatch-apps/line-item/go/internal/billing"
	"github.com/smallbatch-apps/line-item/go/internal/db/dbq"
	"github.com/smallbatch-apps/line-item/go/internal/ingest"
	"github.com/smallbatch-apps/line-item/go/internal/oauth"
	"github.com/smallbatch-apps/line-item/go/internal/record"
	"github.com/smallbatch-apps/line-item/go/internal/tracking"
)

const maxRecords = 5000

// Config is what the server needs beyond the database. AppURL is the web
// app's public origin: OAuth callbacks, invite links and the device page all
// live there, with the app proxying /api/* to this server.
type Config struct {
	AppURL    string
	Providers map[string]*oauth.Provider
	// Tracking is nil when no tracker app is configured.
	Tracking *tracking.Service
	// Billing defaults to no provider: unlimited seats.
	Billing *billing.Service
}

type Server struct {
	db  *pgxpool.Pool
	cfg Config
}

func New(db *pgxpool.Pool, cfg Config) *Server {
	if cfg.Billing == nil {
		cfg.Billing = billing.New(db, nil)
	}
	return &Server{db: db, cfg: cfg}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.healthz)

	// CLI and plugin: per-org API tokens.
	mux.Handle("POST /v1/records", s.authed(s.postRecords))
	mux.Handle("GET /v1/me", s.authed(s.getMe))
	mux.Handle("GET /v1/work-items/{key}/cost", s.authed(s.getWorkItemCost))
	mux.HandleFunc("POST /v1/device/code", s.postDeviceCode)
	mux.HandleFunc("POST /v1/device/token", s.postDeviceToken)

	// Browser: OAuth sign-in and session cookies.
	mux.HandleFunc("GET /auth/providers", s.getProviders)
	mux.HandleFunc("GET /auth/{provider}/start", s.getAuthStart)
	mux.HandleFunc("GET /auth/{provider}/callback", s.getAuthCallback)
	mux.HandleFunc("POST /auth/logout", s.postLogout)
	mux.Handle("GET /v1/session", s.sessioned(s.getSession))
	mux.Handle("POST /v1/orgs", s.sessioned(s.postOrg))
	mux.Handle("GET /v1/orgs/{slug}", s.sessioned(s.getOrg))
	mux.Handle("DELETE /v1/orgs/{slug}/members/{userID}", s.sessioned(s.deleteMember))
	mux.Handle("PUT /v1/orgs/{slug}/members/{userID}/role", s.sessioned(s.putMemberRole))
	mux.Handle("POST /v1/orgs/{slug}/invites", s.sessioned(s.postInvite))
	mux.Handle("GET /v1/orgs/{slug}/tokens", s.sessioned(s.getTokens))
	mux.Handle("GET /v1/orgs/{slug}/work-items", s.sessioned(s.getWorkItems))
	mux.Handle("GET /v1/orgs/{slug}/categories", s.sessioned(s.getCategories))
	mux.Handle("GET /v1/orgs/{slug}/work-items/{key}", s.sessioned(s.getWorkItem))
	mux.Handle("DELETE /v1/tokens/{id}", s.sessioned(s.deleteToken))
	mux.HandleFunc("GET /v1/invites/{token}", s.getInvite)
	mux.Handle("POST /v1/invites/{token}/accept", s.sessioned(s.postAcceptInvite))
	mux.Handle("POST /v1/device/approve", s.sessioned(s.postDeviceApprove))

	// Jira adapter.
	mux.Handle("GET /integrations/jira/start", s.sessioned(s.getJiraStart))
	mux.Handle("GET /integrations/jira/callback", s.sessioned(s.getJiraCallback))
	mux.Handle("GET /v1/orgs/{slug}/integrations/jira", s.sessioned(s.getJiraStatus))
	mux.Handle("DELETE /v1/orgs/{slug}/integrations/jira", s.sessioned(s.deleteJira))
	mux.HandleFunc("POST /webhooks/jira/{connection}", s.postJiraWebhook)

	mux.Handle("GET /v1/orgs/{slug}/billing", s.sessioned(s.getBilling))
	if name := s.cfg.Billing.ProviderName(); name != "" {
		mux.Handle("POST /v1/orgs/{slug}/billing/plan", s.sessioned(s.postBillingPlan))
		mux.Handle("POST /v1/orgs/{slug}/billing/portal", s.sessioned(s.postBillingPortal))
		mux.HandleFunc("POST /webhooks/"+name, s.postBillingWebhook)
	}
	return mux
}

func (s *Server) healthz(w http.ResponseWriter, r *http.Request) {
	if err := s.db.Ping(r.Context()); err != nil {
		http.Error(w, "database unreachable", http.StatusServiceUnavailable)
		return
	}
	w.Write([]byte("ok\n"))
}

type caller struct {
	org, user pgtype.UUID
}

type callerKey struct{}

// authed resolves the bearer token to its user and org. The tenant comes
// from the token alone, never from the request body.
func (s *Server) authed(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || token == "" {
			http.Error(w, "missing bearer token", http.StatusUnauthorized)
			return
		}
		owner, err := dbq.New(s.db).TokenOwner(r.Context(), apitoken.Hash(token))
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}
		if err != nil {
			s.fail(w, r, err)
			return
		}
		ctx := context.WithValue(r.Context(), callerKey{}, caller{org: owner.OrgID, user: owner.UserID})
		next(w, r.WithContext(ctx))
	})
}

func (s *Server) postRecords(w http.ResponseWriter, r *http.Request) {
	c := r.Context().Value(callerKey{}).(caller)
	var body struct {
		Records []record.Record `json:"records"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<20)).Decode(&body); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	if len(body.Records) > maxRecords {
		http.Error(w, "too many records in one request", http.StatusRequestEntityTooLarge)
		return
	}
	for _, rec := range body.Records {
		if rec.ID == "" || rec.Model == "" || rec.SessionID == "" {
			http.Error(w, "record missing id, model or session_id", http.StatusBadRequest)
			return
		}
	}

	frozen, err := s.cfg.Billing.MemberFrozen(r.Context(), c.org, c.user)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if frozen {
		http.Error(w, frozenMessage, http.StatusPaymentRequired)
		return
	}

	err = pgx.BeginFunc(r.Context(), s.db, func(tx pgx.Tx) error {
		return ingest.Store(r.Context(), dbq.New(tx), c.org, c.user, body.Records)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, map[string]int{"accepted": len(body.Records)})
}

func httpError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(v); err != nil {
		httpError(w, http.StatusBadRequest, "invalid JSON body")
		return false
	}
	return true
}

func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("request failed", "path", r.URL.Path, "err", err)
	http.Error(w, "internal error", http.StatusInternalServerError)
}
