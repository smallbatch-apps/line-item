package server

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/smallbatch-apps/line-item/go/internal/api"
	"github.com/smallbatch-apps/line-item/go/internal/db"
	"github.com/smallbatch-apps/line-item/go/internal/db/dbq"
	"github.com/smallbatch-apps/line-item/go/internal/record"
)

// Hand calculation from the 2026-11 rate card, in pico-USD:
//
//	opus 5.5 main call: development share 2,000 input * $4 + 50,000 read * $0.20
//	  = 8e9 + 1e10; test share 10,000 1h writes * $8 = 8e10; output 1,000 * $20
//	  = 2e10 and one web search 1e10, both test (the call ran a test).
//	haiku 5.5 Explore subagent: 201,000-token prompt is over 100k, so the long
//	  tier: 1,000 input * $0.50 + 200,000 read * $0.05 + 500 output * $2.50
//	  = 5e8 + 1e10 + 1.25e9, all exploration.
//	unknown model: stored with no cost.
var want = map[string]int64{
	"development":    18_000_000_000,
	"exploration":    11_750_000_000,
	"test_execution": 110_000_000_000,
}

// ingested seeds a fresh org and posts testRecords once.
// testDB migrates and opens the local database, skipping when there isn't one.
func testDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set; run `make db` first")
	}
	ctx := context.Background()
	if err := db.Migrate(ctx, url); err != nil {
		t.Fatal(err)
	}
	pool, err := db.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func ingested(t *testing.T) (*pgxpool.Pool, string, string, string) {
	t.Helper()
	pool := testDB(t)
	ctx := context.Background()

	suffix := make([]byte, 4)
	rand.Read(suffix)
	slug := "test-" + hex.EncodeToString(suffix)
	token, err := Seed(ctx, pool, slug, "Test org", "Tester")
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(New(pool, Config{AppURL: "http://app.test"}).Handler())
	t.Cleanup(srv.Close)

	if code := post(t, srv.URL, token, testRecords()); code != http.StatusOK {
		t.Fatalf("POST = %d", code)
	}
	return pool, srv.URL, token, slug
}

func testRecords() []record.Record {
	now := time.Now().UTC()
	return []record.Record{
		{
			ID: "msg_main", SessionID: "s1", WorkItemKey: "ABC-1", Repo: "github.com/acme/api", Agent: "claude-code", Model: "claude-opus-5-5", Speed: "standard",
			InferenceGeo: "global", Timestamp: now, OutputCategory: record.TestExecution,
			Usage: record.Usage{InputTokens: 2000, CacheReadTokens: 50000, CacheWrite1hTokens: 10000, OutputTokens: 1000, WebSearchRequests: 1},
			InputShares: []record.Share{
				{Category: record.Development, InputTokens: 2000, CacheReadTokens: 50000},
				{Category: record.TestExecution, CacheWrite1hTokens: 10000},
			},
		},
		{
			ID: "msg_sub", SessionID: "s1", WorkItemKey: "ABC-1", Repo: "github.com/acme/web", Agent: "claude-code", Model: "claude-haiku-5-5", Timestamp: now,
			SubagentID: "a1", SubagentType: "Explore",
			Usage: record.Usage{InputTokens: 1000, CacheReadTokens: 200000, OutputTokens: 500},
		},
		{
			ID: "msg_unknown", SessionID: "s1", WorkItemKey: "ABC-1", Repo: "github.com/acme/web", Agent: "claude-code", Model: "some-new-model", Timestamp: now,
			OutputCategory: record.Development, Usage: record.Usage{InputTokens: 5, OutputTokens: 5},
		},
	}

}

func TestIngestPricesAndIsIdempotent(t *testing.T) {
	pool, srv, token, slug := ingested(t)
	ctx := context.Background()
	recs := testRecords()
	if code := post(t, srv, token, recs); code != http.StatusOK {
		t.Fatalf("second POST = %d", code)
	}
	if code := post(t, srv, "li_wrong", recs); code != http.StatusUnauthorized {
		t.Errorf("bad token = %d, want 401", code)
	}

	var org pgtype.UUID
	if err := pool.QueryRow(ctx, "SELECT id FROM orgs WHERE slug = $1", slug).Scan(&org); err != nil {
		t.Fatal(err)
	}
	var events int
	pool.QueryRow(ctx, "SELECT count(*) FROM usage_events WHERE org_id = $1", org).Scan(&events)
	if events != 3 {
		t.Errorf("events = %d after sending twice, want 3", events)
	}
	rows, err := dbq.New(pool).CostByCategory(ctx, org)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int64{}
	for _, r := range rows {
		got[r.Category] = r.Cost
	}
	for c, v := range want {
		if got[c] != v {
			t.Errorf("%s cost = %d pUSD, want %d", c, got[c], v)
		}
	}
}

func TestReadAPI(t *testing.T) {
	_, srv, token, slug := ingested(t)

	var me api.Me
	if code := get(t, srv, token, "/v1/me", &me); code != http.StatusOK || me.OrgSlug != slug || me.Role != "admin" {
		t.Errorf("/v1/me = %d %+v", code, me)
	}

	var c api.WorkItemCost
	if code := get(t, srv, token, "/v1/work-items/ABC-1/cost", &c); code != http.StatusOK {
		t.Fatalf("cost = %d", code)
	}
	var total int64
	for _, v := range want {
		total += v
	}
	if c.TotalPUSD != total || c.Calls != 3 || c.UnpricedCalls != 1 {
		t.Errorf("cost = %+v, want total %d over 3 calls, 1 unpriced", c, total)
	}
	var byModel int64
	for _, l := range c.ByModel {
		byModel += l.CostPUSD
	}
	if byModel != total || c.ByCategory[0].Name != "test_execution" {
		t.Errorf("breakdowns disagree: %+v", c)
	}

	var empty api.WorkItemCost
	if get(t, srv, token, "/v1/work-items/NOPE-9/cost", &empty); empty.Calls != 0 || empty.TotalPUSD != 0 {
		t.Errorf("unknown key = %+v", empty)
	}
	if code := get(t, srv, "li_wrong", "/v1/me", nil); code != http.StatusUnauthorized {
		t.Errorf("bad token = %d", code)
	}
}

func get(t *testing.T, base, token, path string, out any) int {
	t.Helper()
	req, _ := http.NewRequest("GET", base+path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if out != nil && resp.StatusCode == http.StatusOK {
		json.NewDecoder(resp.Body).Decode(out)
	}
	return resp.StatusCode
}

func post(t *testing.T, base, token string, recs []record.Record) int {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"records": recs})
	req, _ := http.NewRequest("POST", base+"/v1/records", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp.StatusCode
}
