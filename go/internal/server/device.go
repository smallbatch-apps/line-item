package server

import (
	"crypto/rand"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/smallbatch-apps/line-item/go/internal/apitoken"
	"github.com/smallbatch-apps/line-item/go/internal/db/dbq"
)

// CLI sign-in follows the OAuth device flow (RFC 8628) in shape: the CLI
// asks for a code, the person approves it in the browser, the CLI polls and
// then receives one API token per org the person belongs to.
const (
	deviceTTL      = 10 * time.Minute
	devicePollSecs = 3
	userCodeChars  = "BCDFGHJKLMNPQRSTVWXZ"
)

func (s *Server) postDeviceCode(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ClientName string `json:"client_name"`
	}
	if !decode(w, r, &body) {
		return
	}
	device, user := randomToken(), userCode()
	err := dbq.New(s.db).CreateDeviceCode(r.Context(), dbq.CreateDeviceCodeParams{
		DeviceCodeHash: apitoken.Hash(device), UserCode: user, ClientName: truncate(body.ClientName, 80),
		ExpiresAt: pgtype.Timestamptz{Time: time.Now().Add(deviceTTL), Valid: true},
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	page := strings.TrimSuffix(s.cfg.AppURL, "/") + "/device"
	writeJSON(w, map[string]any{
		"device_code": device, "user_code": user,
		"verification_uri": page, "verification_uri_complete": page + "?code=" + user,
		"expires_in": int(deviceTTL.Seconds()), "interval": devicePollSecs,
	})
}

func (s *Server) postDeviceApprove(w http.ResponseWriter, r *http.Request) {
	var body struct {
		UserCode string `json:"user_code"`
	}
	if !decode(w, r, &body) {
		return
	}
	n, err := dbq.New(s.db).ApproveDeviceCode(r.Context(), dbq.ApproveDeviceCodeParams{
		UserCode: strings.ToUpper(strings.TrimSpace(body.UserCode)), ApprovedBy: currentUser(r).id,
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if n == 0 {
		httpError(w, http.StatusNotFound, "that code isn't valid or has expired")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type issuedToken struct {
	OrgSlug string `json:"org_slug"`
	OrgName string `json:"org_name"`
	Token   string `json:"token"`
}

func (s *Server) postDeviceToken(w http.ResponseWriter, r *http.Request) {
	var body struct {
		DeviceCode string `json:"device_code"`
	}
	if !decode(w, r, &body) {
		return
	}
	hash := apitoken.Hash(body.DeviceCode)
	var tokens []issuedToken
	err := pgx.BeginFunc(r.Context(), s.db, func(tx pgx.Tx) error {
		q := dbq.New(tx)
		dc, err := q.DeviceCodeByHash(r.Context(), hash)
		if err != nil {
			return err
		}
		switch {
		case dc.ConsumedAt.Valid || dc.ExpiresAt.Time.Before(time.Now()):
			return errDeviceExpired
		case !dc.ApprovedBy.Valid:
			return errDevicePending
		}
		if n, err := q.ConsumeDeviceCode(r.Context(), hash); err != nil || n == 0 {
			return errors.Join(err, errDeviceExpired)
		}
		orgs, err := q.UserOrgs(r.Context(), dc.ApprovedBy)
		if err != nil {
			return err
		}
		label := "CLI"
		if dc.ClientName != "" {
			label = "CLI on " + dc.ClientName
		}
		for _, o := range orgs {
			t := apitoken.New()
			if err := q.CreateLabeledToken(r.Context(), dbq.CreateLabeledTokenParams{
				OrgID: o.ID, UserID: dc.ApprovedBy, TokenHash: apitoken.Hash(t), Label: label,
			}); err != nil {
				return err
			}
			tokens = append(tokens, issuedToken{OrgSlug: o.Slug, OrgName: o.Name, Token: t})
		}
		return nil
	})
	switch {
	case errors.Is(err, errDevicePending):
		httpError(w, http.StatusBadRequest, "authorization_pending")
	case errors.Is(err, pgx.ErrNoRows), errors.Is(err, errDeviceExpired):
		httpError(w, http.StatusBadRequest, "expired_token")
	case err != nil:
		s.fail(w, r, err)
	default:
		writeJSON(w, map[string]any{"tokens": append([]issuedToken{}, tokens...)})
	}
}

var (
	errDevicePending = errors.New("authorization_pending")
	errDeviceExpired = errors.New("expired_token")
)

// userCode is eight consonants as XXXX-XXXX: easy to read aloud and type,
// and no accidental words.
func userCode() string {
	b := make([]byte, 8)
	rand.Read(b)
	out := make([]byte, 0, 9)
	for i, c := range b {
		if i == 4 {
			out = append(out, '-')
		}
		out = append(out, userCodeChars[int(c)%len(userCodeChars)])
	}
	return string(out)
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
