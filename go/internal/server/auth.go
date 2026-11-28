package server

import (
	"context"
	"errors"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/smallbatch-apps/line-item/go/internal/apitoken"
	"github.com/smallbatch-apps/line-item/go/internal/db/dbq"
	"github.com/smallbatch-apps/line-item/go/internal/oauth"
)

func (s *Server) getProviders(w http.ResponseWriter, r *http.Request) {
	names := []string{}
	for n := range s.cfg.Providers {
		names = append(names, n)
	}
	sort.Strings(names)
	writeJSON(w, map[string][]string{"providers": names})
}

// getAuthStart sends the browser to the provider. The state value, and where
// to return afterwards, ride in a short-lived cookie checked on callback.
func (s *Server) getAuthStart(w http.ResponseWriter, r *http.Request) {
	p, ok := s.cfg.Providers[r.PathValue("provider")]
	if !ok {
		httpError(w, http.StatusNotFound, "unknown sign-in provider")
		return
	}
	state := randomToken()
	s.setCookie(w, stateCookie, state+"|"+safeNext(r.URL.Query().Get("next")), time.Now().Add(10*time.Minute))
	http.Redirect(w, r, p.AuthCodeURL(state), http.StatusFound)
}

func (s *Server) getAuthCallback(w http.ResponseWriter, r *http.Request) {
	p, ok := s.cfg.Providers[r.PathValue("provider")]
	if !ok {
		httpError(w, http.StatusNotFound, "unknown sign-in provider")
		return
	}
	c, err := r.Cookie(stateCookie)
	state, next, _ := strings.Cut(cookieValue(c, err), "|")
	if state == "" || r.URL.Query().Get("state") != state {
		http.Redirect(w, r, "/login?error=state", http.StatusFound)
		return
	}
	s.setCookie(w, stateCookie, "", time.Unix(0, 0))

	profile, err := p.Exchange(r.Context(), r.URL.Query().Get("code"))
	if err != nil {
		http.Redirect(w, r, "/login?error=provider", http.StatusFound)
		return
	}
	user, err := s.signIn(r.Context(), p.Name, profile)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.startSession(w, r, user); err != nil {
		s.fail(w, r, err)
		return
	}
	http.Redirect(w, r, next, http.StatusFound)
}

// signIn finds the user behind a provider identity, creating them on first
// sign-in, and refreshes their profile.
func (s *Server) signIn(ctx context.Context, provider string, p oauth.Profile) (pgtype.UUID, error) {
	var user pgtype.UUID
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		q := dbq.New(tx)
		id, err := q.UserByIdentity(ctx, dbq.UserByIdentityParams{Provider: provider, ProviderUserID: p.ProviderUserID})
		if errors.Is(err, pgx.ErrNoRows) {
			id, err = q.CreateUserWithProfile(ctx, dbq.CreateUserWithProfileParams{Name: p.Name, Email: p.Email, AvatarUrl: p.AvatarURL})
			if err != nil {
				return err
			}
			if err := q.CreateIdentity(ctx, dbq.CreateIdentityParams{Provider: provider, ProviderUserID: p.ProviderUserID, UserID: id, Email: p.Email}); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		user = id
		return q.UpdateProfile(ctx, dbq.UpdateProfileParams{ID: id, Name: p.Name, Email: p.Email, AvatarUrl: p.AvatarURL})
	})
	return user, err
}

func (s *Server) postLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		dbq.New(s.db).DeleteSession(r.Context(), apitoken.Hash(c.Value))
	}
	s.setCookie(w, sessionCookie, "", time.Unix(0, 0))
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// safeNext keeps post-login redirects on this site.
func safeNext(next string) string {
	if !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.Contains(next, "\\") {
		return "/"
	}
	return next
}

func cookieValue(c *http.Cookie, err error) string {
	if err != nil {
		return ""
	}
	return c.Value
}
