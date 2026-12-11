package server

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/smallbatch-apps/line-item/go/internal/apitoken"
	"github.com/smallbatch-apps/line-item/go/internal/db/dbq"
)

// trackedOrg is an ingested org whose ABC-1 usage sits in a Jira-style
// hierarchy, ABC-0 > ABC-1 > ABC-2, with a browser session for its admin.
func trackedOrg(t *testing.T) (fetch func(path string, out any) int, slug string) {
	t.Helper()
	pool, srv, _, slug := ingested(t)
	ctx := context.Background()
	var org, user pgtype.UUID
	pool.QueryRow(ctx, "SELECT o.id, m.user_id FROM orgs o JOIN org_members m ON m.org_id = o.id WHERE o.slug = $1", slug).Scan(&org, &user)
	for _, w := range [][3]string{{"ABC-0", "Epic", ""}, {"ABC-1", "Story", "ABC-0"}, {"ABC-2", "Sub-task", "ABC-1"}} {
		if _, err := pool.Exec(ctx, "INSERT INTO work_items (org_id, key, title, status, parent_key, url, updated_at) VALUES ($1, $2, $3, 'To Do', $4, '', now())", org, w[0], w[1], w[2]); err != nil {
			t.Fatal(err)
		}
	}
	session := "test-session-" + slug
	dbq.New(pool).CreateSession(ctx, dbq.CreateSessionParams{
		TokenHash: apitoken.Hash(session), UserID: user, ExpiresAt: pgtype.Timestamptz{Time: time.Now().Add(time.Hour), Valid: true},
	})
	return func(path string, out any) int {
		req, _ := http.NewRequest("GET", srv+"/v1/orgs/"+slug+path, nil)
		req.AddCookie(&http.Cookie{Name: sessionCookie, Value: session})
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		json.NewDecoder(resp.Body).Decode(out)
		return resp.StatusCode
	}, slug
}

func TestWorkItemDetail(t *testing.T) {
	get, _ := trackedOrg(t)
	fetch := func(key string, out any) int { return get("/work-items/"+key, out) }

	type line struct {
		Key        string `json:"key"`
		CostPUSD   int64  `json:"cost_pusd"`
		OwnPUSD    int64  `json:"own_pusd"`
		RolledPUSD int64  `json:"rolled_pusd"`
	}
	var epic struct {
		TotalPUSD int64  `json:"total_pusd"`
		Sessions  int64  `json:"sessions"`
		Ancestors []line `json:"ancestors"`
		Children  []line `json:"children"`
		People    []line `json:"people"`
		Repos     []line `json:"repos"`
		Matrix    []line `json:"matrix"`
		Daily     []line `json:"daily"`
	}
	if code := fetch("ABC-0", &epic); code != http.StatusOK {
		t.Fatalf("epic = %d", code)
	}
	sum := func(ls []line) (n int64) {
		for _, l := range ls {
			n += l.CostPUSD
		}
		return n
	}
	if epic.TotalPUSD == 0 || epic.Sessions != 1 || len(epic.People) != 1 {
		t.Errorf("epic = %+v", epic)
	}
	if sum(epic.Matrix) != epic.TotalPUSD || sum(epic.Daily) != epic.TotalPUSD || sum(epic.People) != epic.TotalPUSD || sum(epic.Repos) != epic.TotalPUSD || len(epic.Repos) != 2 {
		t.Errorf("breakdowns disagree with total %d: %+v", epic.TotalPUSD, epic)
	}
	if len(epic.Children) != 1 || epic.Children[0].Key != "ABC-1" || epic.Children[0].RolledPUSD != epic.TotalPUSD || epic.Children[0].OwnPUSD != epic.TotalPUSD {
		t.Errorf("children = %+v", epic.Children)
	}

	var sub struct{ Ancestors []line }
	fetch("ABC-2", &sub)
	if len(sub.Ancestors) != 2 || sub.Ancestors[0].Key != "ABC-0" || sub.Ancestors[1].Key != "ABC-1" {
		t.Errorf("ancestors = %+v", sub.Ancestors)
	}
	if code := fetch("NOPE-9", &struct{}{}); code != http.StatusNotFound {
		t.Errorf("unknown key = %d, want 404", code)
	}
}

func TestCostsDashboard(t *testing.T) {
	get, _ := trackedOrg(t)
	var all struct {
		TotalPUSD int64 `json:"total_pusd"`
		Daily     []struct {
			CostPUSD int64 `json:"cost_pusd"`
		} `json:"daily"`
		Items []struct {
			Key       string   `json:"key"`
			ParentKey string   `json:"parent_key"`
			OwnPUSD   int64    `json:"own_pusd"`
			People    []string `json:"people"`
		} `json:"items"`
		People   []struct{ ID string } `json:"people"`
		Projects []string              `json:"projects"`
		Repos    []string              `json:"repos"`
	}
	if code := get("/costs?period=7d", &all); code != http.StatusOK {
		t.Fatalf("costs = %d", code)
	}
	keys := map[string]int64{}
	for _, it := range all.Items {
		keys[it.Key] = it.OwnPUSD
	}
	// ABC-0 comes along as ABC-1's parent; ABC-2 has no cost and isn't above it.
	if len(keys) != 2 || keys["ABC-1"] != all.TotalPUSD || keys["ABC-0"] != 0 || all.TotalPUSD == 0 {
		t.Errorf("items = %+v, total %d", all.Items, all.TotalPUSD)
	}
	if len(all.People) != 1 || len(all.Projects) != 1 || all.Projects[0] != "ABC" || len(all.Repos) != 2 {
		t.Errorf("people %+v projects %+v repos %+v", all.People, all.Projects, all.Repos)
	}
	var api struct {
		TotalPUSD int64 `json:"total_pusd"`
	}
	get("/costs?repo=github.com/acme/api", &api)
	if api.TotalPUSD == 0 || api.TotalPUSD >= all.TotalPUSD {
		t.Errorf("one repo = %d of %d", api.TotalPUSD, all.TotalPUSD)
	}

	var none struct {
		TotalPUSD int64 `json:"total_pusd"`
		Items     []any `json:"items"`
	}
	get("/costs?project=XYZ", &none)
	if none.TotalPUSD != 0 || len(none.Items) != 0 {
		t.Errorf("other project = %+v", none)
	}
	get("/costs?person=00000000-0000-0000-0000-000000000000", &none)
	if none.TotalPUSD != 0 {
		t.Errorf("other person = %+v", none)
	}
	if code := get("/costs?person=nope", &none); code != http.StatusBadRequest {
		t.Errorf("bad person = %d", code)
	}
}
