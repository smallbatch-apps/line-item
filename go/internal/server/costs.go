package server

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/smallbatch-apps/line-item/go/internal/db/dbq"
)

var periods = map[string]int{"7d": 7, "30d": 30, "90d": 90}

// getCosts is the dashboard: spend over a rolling period of whole UTC days,
// optionally for one person, project or repository, with every work item that has
// cost in it and the parents above them, so the page can roll them up.
func (s *Server) getCosts(w http.ResponseWriter, r *http.Request) {
	org, ok := s.orgFor(w, r)
	if !ok {
		return
	}
	days, ok := periods[r.URL.Query().Get("period")]
	if !ok {
		days = 30
	}
	var person pgtype.UUID
	if p := r.URL.Query().Get("person"); p != "" {
		if err := person.Scan(p); err != nil {
			httpError(w, http.StatusBadRequest, "bad person")
			return
		}
	}
	var project pgtype.Text
	if p := r.URL.Query().Get("project"); p != "" {
		project = pgtype.Text{String: p, Valid: true}
	}
	var repo pgtype.Text
	if p := r.URL.Query().Get("repo"); p != "" {
		repo = pgtype.Text{String: p, Valid: true}
	}
	today := time.Now().UTC().Truncate(24 * time.Hour)
	since := pgtype.Timestamptz{Time: today.AddDate(0, 0, 1-days), Valid: true}
	ctx, q := r.Context(), dbq.New(s.db)

	daily, err := q.CostsDaily(ctx, dbq.CostsDailyParams{OrgID: org.ID, Since: since, Person: person, Project: project, Repo: repo})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	byKey, err := q.CostsByKey(ctx, dbq.CostsByKeyParams{OrgID: org.ID, Since: since, Person: person, Project: project, Repo: repo})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	people, err := q.CostsPeople(ctx, org.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	projects, err := q.CostsProjects(ctx, org.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	repos, err := q.CostsRepos(ctx, org.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	type item struct {
		Key       string   `json:"key"`
		Title     string   `json:"title"`
		Status    string   `json:"status"`
		ParentKey string   `json:"parent_key"`
		URL       string   `json:"url"`
		OwnPUSD   int64    `json:"own_pusd"`
		People    []string `json:"people"`
	}
	items := map[string]*item{}
	keys := []string{}
	var unassigned int64
	for _, k := range byKey {
		if k.WorkItemKey == "" {
			unassigned = k.Cost
			continue
		}
		ids := []string{}
		for _, p := range k.People {
			ids = append(ids, uuidString(p))
		}
		items[k.WorkItemKey] = &item{Key: k.WorkItemKey, OwnPUSD: k.Cost, People: ids}
		keys = append(keys, k.WorkItemKey)
	}
	tracked, err := q.WorkItemsWithAncestors(ctx, dbq.WorkItemsWithAncestorsParams{OrgID: org.ID, Keys: keys})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	for _, t := range tracked {
		it, ok := items[t.Key]
		if !ok {
			it = &item{Key: t.Key, People: []string{}}
			items[t.Key] = it
		}
		it.Title, it.Status, it.ParentKey, it.URL = t.Title, t.Status, t.ParentKey, t.Url
	}
	// A parent we never fetched still groups its children, as a bare key.
	for _, it := range items {
		if it.ParentKey != "" && items[it.ParentKey] == nil {
			items[it.ParentKey] = &item{Key: it.ParentKey, People: []string{}}
		}
	}

	type day struct {
		Day      string `json:"day"`
		Category string `json:"category"`
		CostPUSD int64  `json:"cost_pusd"`
	}
	out := struct {
		Since          string      `json:"since"`
		Until          string      `json:"until"`
		TotalPUSD      int64       `json:"total_pusd"`
		UnassignedPUSD int64       `json:"unassigned_pusd"`
		Daily          []day       `json:"daily"`
		Items          []*item     `json:"items"`
		People         []personRef `json:"people"`
		Projects       []string    `json:"projects"`
		Repos          []string    `json:"repos"`
	}{
		Since: since.Time.Format("2006-01-02"), Until: today.Format("2006-01-02"),
		UnassignedPUSD: unassigned, Daily: []day{}, Items: []*item{}, People: []personRef{}, Projects: projects, Repos: repos,
	}
	for _, d := range daily {
		out.Daily = append(out.Daily, day{d.Day.Time.Format("2006-01-02"), d.Category, d.Cost})
		out.TotalPUSD += d.Cost
	}
	for _, it := range items {
		out.Items = append(out.Items, it)
	}
	for _, p := range people {
		out.People = append(out.People, personRef{ID: uuidString(p.ID), Name: p.Name})
	}
	if out.Projects == nil {
		out.Projects = []string{}
	}
	if out.Repos == nil {
		out.Repos = []string{}
	}
	writeJSON(w, out)
}

type personRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
