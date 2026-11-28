package server

import (
	"encoding/json"
	"net/http"

	"github.com/smallbatch-apps/line-item/go/internal/api"
	"github.com/smallbatch-apps/line-item/go/internal/db/dbq"
)

func (s *Server) getMe(w http.ResponseWriter, r *http.Request) {
	c := r.Context().Value(callerKey{}).(caller)
	me, err := dbq.New(s.db).Whoami(r.Context(), dbq.WhoamiParams{OrgID: c.org, UserID: c.user})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, api.Me{OrgSlug: me.OrgSlug, OrgName: me.OrgName, UserName: me.UserName, Role: me.Role})
}

func (s *Server) getWorkItemCost(w http.ResponseWriter, r *http.Request) {
	c := r.Context().Value(callerKey{}).(caller)
	key := r.PathValue("key")
	q := dbq.New(s.db)

	totals, err := q.WorkItemTotals(r.Context(), dbq.WorkItemTotalsParams{OrgID: c.org, WorkItemKey: key})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	cats, err := q.WorkItemCostByCategory(r.Context(), dbq.WorkItemCostByCategoryParams{OrgID: c.org, WorkItemKey: key})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	models, err := q.WorkItemCostByModel(r.Context(), dbq.WorkItemCostByModelParams{OrgID: c.org, WorkItemKey: key})
	if err != nil {
		s.fail(w, r, err)
		return
	}

	out := api.WorkItemCost{
		WorkItemKey: key, Calls: totals.Calls, UnpricedCalls: totals.UnpricedCalls,
		ByCategory: []api.Line{}, ByModel: []api.Line{},
	}
	if totals.FirstSeen.Valid {
		out.FirstSeen, out.LastSeen = &totals.FirstSeen.Time, &totals.LastSeen.Time
	}
	for _, row := range cats {
		out.ByCategory = append(out.ByCategory, api.Line{Name: row.Category, CostPUSD: row.Cost})
		out.TotalPUSD += row.Cost
	}
	for _, row := range models {
		out.ByModel = append(out.ByModel, api.Line{Name: row.Model, CostPUSD: row.Cost})
	}
	writeJSON(w, out)
}

func writeJSON(w http.ResponseWriter, v any) {
	writeJSONStatus(w, http.StatusOK, v)
}

func writeJSONStatus(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
