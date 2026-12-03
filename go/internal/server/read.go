package server

import (
	"encoding/json"
	"net/http"

	"github.com/smallbatch-apps/line-item/go/internal/api"
	"github.com/smallbatch-apps/line-item/go/internal/cost"
	"github.com/smallbatch-apps/line-item/go/internal/db/dbq"
)

func (s *Server) getMe(w http.ResponseWriter, r *http.Request) {
	c := r.Context().Value(callerKey{}).(caller)
	me, err := dbq.New(s.db).Whoami(r.Context(), dbq.WhoamiParams{OrgID: c.org, UserID: c.user})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	frozen, err := s.cfg.Billing.MemberFrozen(r.Context(), c.org, c.user)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, api.Me{OrgSlug: me.OrgSlug, OrgName: me.OrgName, UserName: me.UserName, Role: me.Role, Frozen: frozen})
}

func (s *Server) getWorkItemCost(w http.ResponseWriter, r *http.Request) {
	c := r.Context().Value(callerKey{}).(caller)
	report, err := cost.ForWorkItem(r.Context(), dbq.New(s.db), c.org, r.PathValue("key"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, report.WorkItemCost)
}

func writeJSON(w http.ResponseWriter, v any) {
	writeJSONStatus(w, http.StatusOK, v)
}

func writeJSONStatus(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
