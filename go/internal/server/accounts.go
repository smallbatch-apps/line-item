package server

import (
	"errors"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/smallbatch-apps/line-item/go/internal/apitoken"
	"github.com/smallbatch-apps/line-item/go/internal/billing"
	"github.com/smallbatch-apps/line-item/go/internal/db/dbq"
)

const inviteTTL = 7 * 24 * time.Hour

var slugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,38}[a-z0-9]$`)

type orgSummary struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
	Role string `json:"role"`
}

type userView struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	AvatarURL string `json:"avatar_url"`
}

func (s *Server) getSession(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	rows, err := dbq.New(s.db).UserOrgs(r.Context(), u.id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	orgs := []orgSummary{}
	for _, o := range rows {
		orgs = append(orgs, orgSummary{Slug: o.Slug, Name: o.Name, Role: o.Role})
	}
	writeJSON(w, map[string]any{
		"user": userView{ID: uuidString(u.id), Name: u.name, Email: u.email, AvatarURL: u.avatarURL},
		"orgs": orgs,
	})
}

func (s *Server) postOrg(w http.ResponseWriter, r *http.Request) {
	var body struct{ Name, Slug string }
	if !decode(w, r, &body) {
		return
	}
	body.Name = strings.TrimSpace(body.Name)
	if body.Slug == "" {
		body.Slug = slugify(body.Name)
	}
	if body.Name == "" || !slugPattern.MatchString(body.Slug) {
		httpError(w, http.StatusBadRequest, "an org needs a name and a slug of 3-40 lowercase letters, digits or dashes")
		return
	}
	u := currentUser(r)
	err := pgx.BeginFunc(r.Context(), s.db, func(tx pgx.Tx) error {
		q := dbq.New(tx)
		org, err := q.CreateOrg(r.Context(), dbq.CreateOrgParams{Slug: body.Slug, Name: body.Name})
		if err != nil {
			return err
		}
		if err := q.AddMember(r.Context(), dbq.AddMemberParams{OrgID: org, UserID: u.id, Role: "admin"}); err != nil {
			return err
		}
		return billing.StartTrial(r.Context(), q, org)
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		httpError(w, http.StatusConflict, "that slug is taken")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSONStatus(w, http.StatusCreated, orgSummary{Slug: body.Slug, Name: body.Name, Role: "admin"})
}

// orgFor loads the org named in the path if the signed-in user belongs to it.
// Not-a-member reads as not found, so org slugs don't leak.
func (s *Server) orgFor(w http.ResponseWriter, r *http.Request) (dbq.OrgForMemberRow, bool) {
	org, err := dbq.New(s.db).OrgForMember(r.Context(), dbq.OrgForMemberParams{Slug: r.PathValue("slug"), UserID: currentUser(r).id})
	if errors.Is(err, pgx.ErrNoRows) {
		httpError(w, http.StatusNotFound, "no such org")
		return org, false
	}
	if err != nil {
		s.fail(w, r, err)
		return org, false
	}
	return org, true
}

func (s *Server) getOrg(w http.ResponseWriter, r *http.Request) {
	org, ok := s.orgFor(w, r)
	if !ok {
		return
	}
	rows, err := dbq.New(s.db).OrgMembers(r.Context(), org.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	st, err := s.cfg.Billing.State(r.Context(), org.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	type member struct {
		userView
		Role     string    `json:"role"`
		JoinedAt time.Time `json:"joined_at"`
		Frozen   bool      `json:"frozen"`
	}
	members := []member{}
	for i, m := range rows {
		members = append(members, member{
			userView: userView{ID: uuidString(m.ID), Name: m.Name, Email: m.Email, AvatarURL: m.AvatarUrl},
			Role:     m.Role, JoinedAt: m.CreatedAt.Time, Frozen: st.Frozen(i + 1),
		})
	}
	writeJSON(w, map[string]any{"org": orgSummary{Slug: org.Slug, Name: org.Name, Role: org.Role}, "members": members})
}

func (s *Server) deleteMember(w http.ResponseWriter, r *http.Request) {
	org, ok := s.orgFor(w, r)
	if !ok {
		return
	}
	if org.Role != "admin" {
		httpError(w, http.StatusForbidden, "only admins can remove members")
		return
	}
	var target pgtype.UUID
	if err := target.Scan(r.PathValue("userID")); err != nil {
		httpError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	if target == currentUser(r).id {
		httpError(w, http.StatusBadRequest, "admins can't remove themselves")
		return
	}
	// Removing the membership also deletes the member's tokens for this org
	// (api_tokens references org_members with ON DELETE CASCADE).
	if err := dbq.New(s.db).RemoveMember(r.Context(), dbq.RemoveMemberParams{OrgID: org.ID, UserID: target}); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) postInvite(w http.ResponseWriter, r *http.Request) {
	org, ok := s.orgFor(w, r)
	if !ok {
		return
	}
	if org.Role != "admin" {
		httpError(w, http.StatusForbidden, "only admins can invite")
		return
	}
	token := randomToken()
	expires := time.Now().Add(inviteTTL)
	err := dbq.New(s.db).CreateInvite(r.Context(), dbq.CreateInviteParams{
		TokenHash: apitoken.Hash(token), OrgID: org.ID, CreatedBy: currentUser(r).id,
		ExpiresAt: pgtype.Timestamptz{Time: expires, Valid: true},
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSONStatus(w, http.StatusCreated, map[string]any{"url": strings.TrimSuffix(s.cfg.AppURL, "/") + "/invite/" + token, "expires_at": expires})
}

func (s *Server) getInvite(w http.ResponseWriter, r *http.Request) {
	inv, err := dbq.New(s.db).InviteByToken(r.Context(), apitoken.Hash(r.PathValue("token")))
	if errors.Is(err, pgx.ErrNoRows) {
		httpError(w, http.StatusNotFound, "this invite link isn't valid")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, map[string]any{
		"org":    orgSummary{Slug: inv.Slug, Name: inv.Name},
		"usable": !inv.UsedAt.Valid && inv.ExpiresAt.Time.After(time.Now()),
	})
}

func (s *Server) postAcceptInvite(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	var slug string
	err := pgx.BeginFunc(r.Context(), s.db, func(tx pgx.Tx) error {
		q := dbq.New(tx)
		inv, err := q.InviteByToken(r.Context(), apitoken.Hash(r.PathValue("token")))
		if err != nil {
			return err
		}
		n, err := q.UseInvite(r.Context(), dbq.UseInviteParams{ID: inv.ID, UsedBy: u.id})
		if err != nil {
			return err
		}
		if n == 0 {
			return errInviteUsed
		}
		slug = inv.Slug
		return q.AddMemberIfAbsent(r.Context(), dbq.AddMemberIfAbsentParams{OrgID: inv.OrgID, UserID: u.id})
	})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		httpError(w, http.StatusNotFound, "this invite link isn't valid")
	case errors.Is(err, errInviteUsed):
		httpError(w, http.StatusGone, "this invite link has been used or has expired")
	case err != nil:
		s.fail(w, r, err)
	default:
		writeJSON(w, map[string]string{"org_slug": slug})
	}
}

var errInviteUsed = errors.New("invite used or expired")

func (s *Server) getTokens(w http.ResponseWriter, r *http.Request) {
	org, ok := s.orgFor(w, r)
	if !ok {
		return
	}
	rows, err := dbq.New(s.db).UserTokens(r.Context(), dbq.UserTokensParams{OrgID: org.ID, UserID: currentUser(r).id})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	type token struct {
		ID         string     `json:"id"`
		Label      string     `json:"label"`
		CreatedAt  time.Time  `json:"created_at"`
		LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	}
	out := []token{}
	for _, t := range rows {
		tk := token{ID: uuidString(t.ID), Label: t.Label, CreatedAt: t.CreatedAt.Time}
		if t.LastUsedAt.Valid {
			tk.LastUsedAt = &t.LastUsedAt.Time
		}
		out = append(out, tk)
	}
	writeJSON(w, map[string]any{"tokens": out})
}

func (s *Server) deleteToken(w http.ResponseWriter, r *http.Request) {
	var id pgtype.UUID
	if err := id.Scan(r.PathValue("id")); err != nil {
		httpError(w, http.StatusBadRequest, "invalid token id")
		return
	}
	n, err := dbq.New(s.db).RevokeToken(r.Context(), dbq.RevokeTokenParams{ID: id, UserID: currentUser(r).id})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if n == 0 {
		httpError(w, http.StatusNotFound, "no such token")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func slugify(name string) string {
	var b strings.Builder
	dash := false
	for _, c := range strings.ToLower(name) {
		switch {
		case c >= 'a' && c <= 'z' || c >= '0' && c <= '9':
			b.WriteRune(c)
			dash = false
		case !dash && b.Len() > 0:
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

func uuidString(u pgtype.UUID) string {
	v, _ := u.Value()
	s, _ := v.(string)
	return s
}

// getWorkItems lists the org's work items with their cost so far, most
// recently active first. Unassigned usage is the row with an empty key.
func (s *Server) getWorkItems(w http.ResponseWriter, r *http.Request) {
	org, ok := s.orgFor(w, r)
	if !ok {
		return
	}
	rows, err := dbq.New(s.db).OrgWorkItems(r.Context(), org.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	type item struct {
		Key       string    `json:"key"`
		Title     string    `json:"title"`
		Status    string    `json:"status"`
		ParentKey string    `json:"parent_key"`
		URL       string    `json:"url"`
		Calls     int64     `json:"calls"`
		CostPUSD  int64     `json:"cost_pusd"`
		LastSeen  time.Time `json:"last_seen"`
	}
	out := []item{}
	for _, row := range rows {
		out = append(out, item{
			Key: row.WorkItemKey, Title: row.Title, Status: row.Status, ParentKey: row.ParentKey, URL: row.Url,
			Calls: row.Calls, CostPUSD: row.Cost, LastSeen: row.LastSeen.Time,
		})
	}
	writeJSON(w, map[string]any{"work_items": out})
}

// getCategories is the org's all-time spend split by category, input shares
// and output alike, so cache reads count toward what the context held.
func (s *Server) getCategories(w http.ResponseWriter, r *http.Request) {
	org, ok := s.orgFor(w, r)
	if !ok {
		return
	}
	rows, err := dbq.New(s.db).CostByCategory(r.Context(), org.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	type line struct {
		Name     string `json:"name"`
		CostPUSD int64  `json:"cost_pusd"`
	}
	out := []line{}
	var total int64
	for _, row := range rows {
		out = append(out, line{Name: row.Category, CostPUSD: row.Cost})
		total += row.Cost
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CostPUSD > out[j].CostPUSD })
	writeJSON(w, map[string]any{"categories": out, "total_pusd": total})
}
