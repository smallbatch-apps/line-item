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
//	  = 5e8 + 1e10 + 1.25e9, all planning.
//	unknown model: stored with no cost.
var want = map[string]int64{
	"development":    18_000_000_000,
	"planning":       11_750_000_000,
	"test_execution": 110_000_000_000,
}

func TestIngestPricesAndIsIdempotent(t *testing.T) {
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
	defer pool.Close()

	suffix := make([]byte, 4)
	rand.Read(suffix)
	slug := "test-" + hex.EncodeToString(suffix)
	token, err := Seed(ctx, pool, slug, "Test org", "Tester")
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(New(pool).Handler())
	defer srv.Close()

	now := time.Now().UTC()
	recs := []record.Record{
		{
			ID: "msg_main", SessionID: "s1", Agent: "claude-code", Model: "claude-opus-5-5", Speed: "standard",
			InferenceGeo: "global", Timestamp: now, OutputCategory: record.TestExecution,
			Usage: record.Usage{InputTokens: 2000, CacheReadTokens: 50000, CacheWrite1hTokens: 10000, OutputTokens: 1000, WebSearchRequests: 1},
			InputShares: []record.Share{
				{Category: record.Development, InputTokens: 2000, CacheReadTokens: 50000},
				{Category: record.TestExecution, CacheWrite1hTokens: 10000},
			},
		},
		{
			ID: "msg_sub", SessionID: "s1", Agent: "claude-code", Model: "claude-haiku-5-5", Timestamp: now,
			SubagentID: "a1", SubagentType: "Explore",
			Usage: record.Usage{InputTokens: 1000, CacheReadTokens: 200000, OutputTokens: 500},
		},
		{
			ID: "msg_unknown", SessionID: "s1", Agent: "claude-code", Model: "some-new-model", Timestamp: now,
			OutputCategory: record.Development, Usage: record.Usage{InputTokens: 5, OutputTokens: 5},
		},
	}

	for range 2 {
		if code := post(t, srv.URL, token, recs); code != http.StatusOK {
			t.Fatalf("POST = %d", code)
		}
	}
	if code := post(t, srv.URL, "li_wrong", recs); code != http.StatusUnauthorized {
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
