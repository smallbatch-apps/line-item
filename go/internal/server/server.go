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
	"github.com/smallbatch-apps/line-item/go/internal/db/dbq"
	"github.com/smallbatch-apps/line-item/go/internal/ingest"
	"github.com/smallbatch-apps/line-item/go/internal/record"
)

const maxRecords = 5000

type Server struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Server {
	return &Server{db: db}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.Handle("POST /v1/records", s.authed(s.postRecords))
	mux.Handle("GET /v1/me", s.authed(s.getMe))
	mux.Handle("GET /v1/work-items/{key}/cost", s.authed(s.getWorkItemCost))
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

	err := pgx.BeginFunc(r.Context(), s.db, func(tx pgx.Tx) error {
		return ingest.Store(r.Context(), dbq.New(tx), c.org, c.user, body.Records)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, map[string]int{"accepted": len(body.Records)})
}

func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("request failed", "path", r.URL.Path, "err", err)
	http.Error(w, "internal error", http.StatusInternalServerError)
}
