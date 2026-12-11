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

func TestWorkItemDetail(t *testing.T) {
	pool, srv, _, slug := ingested(t)
	ctx := context.Background()
	var org, user pgtype.UUID
	pool.QueryRow(ctx, "SELECT o.id, m.user_id FROM orgs o JOIN org_members m ON m.org_id = o.id WHERE o.slug = $1", slug).Scan(&org, &user)
	for _, w := range [][3]string{{"ABC-0", "Epic", ""}, {"ABC-1", "Story", "ABC-0"}, {"ABC-2", "Sub-task", "ABC-1"}} {
		if _, err := pool.Exec(ctx, "INSERT INTO work_items (org_id, key, title, status, parent_key, url, updated_at) VALUES ($1, $2, $3, 'To Do', $4, '', now())", org, w[0], w[1], w[2]); err != nil {
			t.Fatal(err)
		}
	}
	session := "test-session"
	dbq.New(pool).CreateSession(ctx, dbq.CreateSessionParams{
		TokenHash: apitoken.Hash(session), UserID: user, ExpiresAt: pgtype.Timestamptz{Time: time.Now().Add(time.Hour), Valid: true},
	})
	fetch := func(key string, out any) int {
		req, _ := http.NewRequest("GET", srv+"/v1/orgs/"+slug+"/work-items/"+key, nil)
		req.AddCookie(&http.Cookie{Name: sessionCookie, Value: session})
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		json.NewDecoder(resp.Body).Decode(out)
		return resp.StatusCode
	}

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
	if sum(epic.Matrix) != epic.TotalPUSD || sum(epic.Daily) != epic.TotalPUSD || sum(epic.People) != epic.TotalPUSD {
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
