package server

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/smallbatch-apps/line-item/go/internal/apitoken"
	"github.com/smallbatch-apps/line-item/go/internal/db/dbq"
)

const (
	sessionCookie = "li_session"
	stateCookie   = "li_oauth_state"
	sessionTTL    = 30 * 24 * time.Hour
)

type sessionUser struct {
	id                     pgtype.UUID
	name, email, avatarURL string
}

type sessionKey struct{}

// sessioned resolves the browser's session cookie to its user.
func (s *Server) sessioned(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(sessionCookie)
		if err != nil || c.Value == "" {
			httpError(w, http.StatusUnauthorized, "not signed in")
			return
		}
		u, err := dbq.New(s.db).SessionUser(r.Context(), apitoken.Hash(c.Value))
		if errors.Is(err, pgx.ErrNoRows) {
			httpError(w, http.StatusUnauthorized, "session expired")
			return
		}
		if err != nil {
			s.fail(w, r, err)
			return
		}
		ctx := context.WithValue(r.Context(), sessionKey{}, sessionUser{id: u.ID, name: u.Name, email: u.Email, avatarURL: u.AvatarUrl})
		next(w, r.WithContext(ctx))
	})
}

func currentUser(r *http.Request) sessionUser {
	return r.Context().Value(sessionKey{}).(sessionUser)
}

func (s *Server) startSession(w http.ResponseWriter, r *http.Request, user pgtype.UUID) error {
	token := randomToken()
	expires := time.Now().Add(sessionTTL)
	err := dbq.New(s.db).CreateSession(r.Context(), dbq.CreateSessionParams{
		TokenHash: apitoken.Hash(token), UserID: user, ExpiresAt: pgtype.Timestamptz{Time: expires, Valid: true},
	})
	if err != nil {
		return err
	}
	s.setCookie(w, sessionCookie, token, expires)
	return nil
}

func (s *Server) setCookie(w http.ResponseWriter, name, value string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name: name, Value: value, Path: "/", Expires: expires,
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
		Secure: strings.HasPrefix(s.cfg.AppURL, "https://"),
	})
}

func randomToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
