package server

import (
	"net/http"
	"sort"

	"github.com/smallbatch-apps/line-item/go/internal/cost"
	"github.com/smallbatch-apps/line-item/go/internal/db/dbq"
)

type itemRef struct {
	Key    string `json:"key"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

type childView struct {
	itemRef
	OwnPUSD    int64 `json:"own_pusd"`
	RolledPUSD int64 `json:"rolled_pusd"`
}

// getWorkItem is one work item's cost, rolled up over everything beneath it,
// with the breakdowns the detail page shows.
func (s *Server) getWorkItem(w http.ResponseWriter, r *http.Request) {
	org, ok := s.orgFor(w, r)
	if !ok {
		return
	}
	ctx, q, key := r.Context(), dbq.New(s.db), r.PathValue("key")

	report, err := cost.ForWorkItem(ctx, q, org.ID, key)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	keys, err := q.WorkItemTree(ctx, dbq.WorkItemTreeParams{Key: key, OrgID: org.ID})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	ancestorKeys, err := q.WorkItemAncestors(ctx, dbq.WorkItemAncestorsParams{Key: key, OrgID: org.ID})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	items, err := q.WorkItemsByKeys(ctx, dbq.WorkItemsByKeysParams{OrgID: org.ID, Keys: append(keys, ancestorKeys...)})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	byKey := map[string]dbq.WorkItemsByKeysRow{}
	for _, it := range items {
		byKey[it.Key] = it
	}
	item, tracked := byKey[key]
	if !tracked && report.Calls == 0 {
		httpError(w, http.StatusNotFound, "no such work item")
		return
	}

	reach, err := q.WorkItemReach(ctx, dbq.WorkItemReachParams{OrgID: org.ID, Keys: keys})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	matrix, err := q.WorkItemMatrix(ctx, dbq.WorkItemMatrixParams{OrgID: org.ID, Keys: keys})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	daily, err := q.WorkItemDaily(ctx, dbq.WorkItemDailyParams{OrgID: org.ID, Keys: keys})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	people, err := q.WorkItemPeople(ctx, dbq.WorkItemPeopleParams{OrgID: org.ID, Keys: keys})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	repoCosts, err := q.WorkItemRepos(ctx, dbq.WorkItemReposParams{OrgID: org.ID, Keys: keys})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	keyCosts, err := q.WorkItemKeyCosts(ctx, dbq.WorkItemKeyCostsParams{OrgID: org.ID, Keys: keys})
	if err != nil {
		s.fail(w, r, err)
		return
	}

	ancestors := []itemRef{}
	for p := item.ParentKey; p != ""; p = byKey[p].ParentKey {
		a, ok := byKey[p]
		if !ok {
			ancestors = append([]itemRef{{Key: p}}, ancestors...)
			break
		}
		ancestors = append([]itemRef{{Key: a.Key, Title: a.Title, Status: a.Status}}, ancestors...)
	}

	type cell struct {
		Category string `json:"category"`
		Model    string `json:"model"`
		CostPUSD int64  `json:"cost_pusd"`
	}
	cells := []cell{}
	for _, m := range matrix {
		cells = append(cells, cell{m.Category, m.Model, m.Cost})
	}

	type day struct {
		Day      string `json:"day"`
		Category string `json:"category"`
		CostPUSD int64  `json:"cost_pusd"`
	}
	days := []day{}
	for _, d := range daily {
		days = append(days, day{d.Day.Time.Format("2006-01-02"), d.Category, d.Cost})
	}

	type person struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		AvatarURL string `json:"avatar_url"`
		CostPUSD  int64  `json:"cost_pusd"`
	}
	persons := []person{}
	for _, p := range people {
		persons = append(persons, person{uuidString(p.ID), p.Name, p.AvatarUrl, p.Cost})
	}

	type repoLine struct {
		Repo     string `json:"repo"`
		CostPUSD int64  `json:"cost_pusd"`
	}
	repos := []repoLine{}
	for _, rc := range repoCosts {
		repos = append(repos, repoLine{rc.Repo, rc.Cost})
	}

	type tokenLine struct {
		Name     string `json:"name"`
		Tokens   int64  `json:"tokens"`
		CostPUSD int64  `json:"cost_pusd"`
	}
	tt := report.TokenTypes
	tokens := []tokenLine{
		{"input", tt.Input.Tokens, tt.Input.CostPUSD},
		{"cache_write_5m", tt.CacheWrite5m.Tokens, tt.CacheWrite5m.CostPUSD},
		{"cache_write_1h", tt.CacheWrite1h.Tokens, tt.CacheWrite1h.CostPUSD},
		{"cache_read", tt.CacheRead.Tokens, tt.CacheRead.CostPUSD},
		{"output", tt.Output.Tokens, tt.Output.CostPUSD},
		{"thinking", tt.Thinking.Tokens, tt.Thinking.CostPUSD},
		{"web_search", tt.WebSearch.Tokens, tt.WebSearch.CostPUSD},
	}

	writeJSON(w, map[string]any{
		"key":        key,
		"title":      item.Title,
		"status":     item.Status,
		"url":        item.Url,
		"ancestors":  ancestors,
		"total_pusd": report.TotalPUSD,
		"calls":      report.Calls,
		"sessions":   reach.Sessions,
		"people":     persons,
		"repos":      repos,
		"matrix":     cells,
		"daily":      days,
		"tokens":     tokens,
		"children":   children(key, byKey, keyCosts),
		"first_seen": report.FirstSeen,
		"last_seen":  report.LastSeen,
	})
}

// children are the item's direct sub-items, each with its own cost and the
// cost of everything beneath it.
func children(key string, byKey map[string]dbq.WorkItemsByKeysRow, costs []dbq.WorkItemKeyCostsRow) []childView {
	own := map[string]int64{}
	for _, c := range costs {
		own[c.WorkItemKey] = c.Cost
	}
	childOf := func(k string) string {
		for k != "" {
			p := byKey[k].ParentKey
			if p == key {
				return k
			}
			k = p
		}
		return ""
	}
	out := map[string]*childView{}
	for k := range byKey {
		c := childOf(k)
		if c == "" {
			continue
		}
		v, ok := out[c]
		if !ok {
			ch := byKey[c]
			v = &childView{itemRef: itemRef{Key: c, Title: ch.Title, Status: ch.Status}}
			out[c] = v
		}
		v.RolledPUSD += own[k]
		if k == c {
			v.OwnPUSD = own[k]
		}
	}
	list := []childView{}
	for _, v := range out {
		list = append(list, *v)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].RolledPUSD != list[j].RolledPUSD {
			return list[i].RolledPUSD > list[j].RolledPUSD
		}
		return list[i].Key < list[j].Key
	})
	return list
}
