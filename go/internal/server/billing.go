package server

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/smallbatch-apps/line-item/go/internal/billing"
	"github.com/smallbatch-apps/line-item/go/internal/db/dbq"
)

const frozenMessage = "this org is out of seats, so your usage is queued on your machine; it uploads once an admin frees a seat or upgrades the plan"

type planView struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	PriceCents int32  `json:"price_cents"`
	SeatLimit  int    `json:"seat_limit"`
}

func (s *Server) getBilling(w http.ResponseWriter, r *http.Request) {
	org, ok := s.orgFor(w, r)
	if !ok {
		return
	}
	st, err := s.cfg.Billing.State(r.Context(), org.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	frozen, err := s.cfg.Billing.MemberFrozen(r.Context(), org.ID, currentUser(r).id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	rows, err := dbq.New(s.db).Plans(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	plans := []planView{}
	for _, p := range rows {
		limit := billing.Unlimited
		if p.SeatLimit.Valid {
			limit = int(p.SeatLimit.Int32)
		}
		plans = append(plans, planView{Code: p.Code, Name: p.Name, PriceCents: p.PriceCents, SeatLimit: limit})
	}
	writeJSON(w, map[string]any{"state": st, "plans": plans, "you_frozen": frozen})
}

func (s *Server) billingAdmin(w http.ResponseWriter, r *http.Request) (pgtype.UUID, string, bool) {
	org, ok := s.orgFor(w, r)
	if !ok {
		return org.ID, "", false
	}
	if org.Role != "admin" {
		httpError(w, http.StatusForbidden, "only admins can manage billing")
		return org.ID, "", false
	}
	return org.ID, s.cfg.AppURL + "/orgs/" + url.PathEscape(org.Slug) + "/settings", true
}

func (s *Server) postBillingPlan(w http.ResponseWriter, r *http.Request) {
	org, settings, ok := s.billingAdmin(w, r)
	if !ok {
		return
	}
	var body struct{ Plan string }
	if !decode(w, r, &body) {
		return
	}
	u := currentUser(r)
	dest, err := s.cfg.Billing.ChoosePlan(r.Context(), org, body.Plan, u.email, u.name, settings+"?billing=done")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, map[string]string{"url": dest})
}

func (s *Server) postBillingPortal(w http.ResponseWriter, r *http.Request) {
	org, settings, ok := s.billingAdmin(w, r)
	if !ok {
		return
	}
	dest, err := s.cfg.Billing.Portal(r.Context(), org, settings)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, map[string]string{"url": dest})
}

func (s *Server) postBillingWebhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		http.Error(w, "unreadable body", http.StatusBadRequest)
		return
	}
	err = s.cfg.Billing.HandleWebhook(r.Context(), body, r.Header)
	if errors.Is(err, billing.ErrInvalidWebhook) {
		slog.Warn("billing webhook rejected", "err", err)
		http.Error(w, "invalid webhook", http.StatusUnauthorized)
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) putMemberRole(w http.ResponseWriter, r *http.Request) {
	org, ok := s.orgFor(w, r)
	if !ok {
		return
	}
	if org.Role != "admin" {
		httpError(w, http.StatusForbidden, "only admins can change roles")
		return
	}
	var target pgtype.UUID
	if err := target.Scan(r.PathValue("userID")); err != nil {
		httpError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	if target == currentUser(r).id {
		httpError(w, http.StatusBadRequest, "admins can't change their own role")
		return
	}
	var body struct{ Role string }
	if !decode(w, r, &body) {
		return
	}
	if body.Role != "admin" && body.Role != "member" {
		httpError(w, http.StatusBadRequest, "role must be admin or member")
		return
	}
	n, err := dbq.New(s.db).SetMemberRole(r.Context(), dbq.SetMemberRoleParams{OrgID: org.ID, UserID: target, Role: body.Role})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if n == 0 {
		httpError(w, http.StatusNotFound, "no such member")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
