package claudecode

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/smallbatch-apps/line-item/go/internal/record"
)

func resolveFixed(_, branch string) (string, string) {
	if branch == "task/ABC-12-login" {
		return "ABC-12", "github.com/acme/shop"
	}
	return "", "github.com/acme/shop"
}

func copyFixtures(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	err := os.CopyFS(dir, os.DirFS("testdata"))
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, "session.jsonl")
}

func byID(recs []record.Record) map[string]record.Record {
	m := map[string]record.Record{}
	for _, r := range recs {
		m[r.ID] = r
	}
	return m
}

func TestSession(t *testing.T) {
	path := copyFixtures(t)
	recs, err := Session(path, State{}, resolveFixed)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 5 {
		t.Fatalf("got %d records, want 5 (one per message.id)", len(recs))
	}
	got := byID(recs)

	dev, test := record.Development, record.TestExecution
	cases := []struct {
		id     string
		output record.Category
		shares []record.Share
	}{
		{"msg_1", test, []record.Share{
			{Category: dev, InputTokens: 3, CacheWrite1hTokens: 200, CacheReadTokens: 1000},
		}},
		{"msg_2", dev, []record.Share{
			{Category: dev, InputTokens: 3, CacheReadTokens: 1200},
			{Category: test, InputTokens: 4997},
		}},
		{"msg_3", dev, []record.Share{
			{Category: dev, InputTokens: 50, CacheReadTokens: 1203},
			{Category: test, CacheReadTokens: 4997},
		}},
		{"msg_4", record.Planning, []record.Share{
			{Category: dev, CacheReadTokens: 1303},
			{Category: record.Planning, InputTokens: 10},
			{Category: test, CacheReadTokens: 4997},
		}},
	}
	for _, c := range cases {
		r := got[c.id]
		if r.OutputCategory != c.output {
			t.Errorf("%s: output category = %q, want %q", c.id, r.OutputCategory, c.output)
		}
		if !reflect.DeepEqual(r.InputShares, c.shares) {
			t.Errorf("%s: shares = %+v, want %+v", c.id, r.InputShares, c.shares)
		}
		if r.WorkItemKey != "ABC-12" || r.Repo != "github.com/acme/shop" {
			t.Errorf("%s: work item/repo = %q/%q", c.id, r.WorkItemKey, r.Repo)
		}
	}
	if m1 := got["msg_1"]; m1.Effort != "high" || m1.ThinkingTokens != 12 {
		t.Errorf("msg_1 effort/thinking = %q/%d, want high/12", m1.Effort, m1.ThinkingTokens)
	}
	if got["msg_1"].OutputTokens != 40 || got["msg_2"].OutputTokens != 90 {
		t.Errorf("last row should win for output tokens")
	}

	if r := got["msg_1"]; r.CacheWrite1hTokens != 200 || r.CacheWrite5mTokens != 0 || r.CacheReadTokens != 1000 {
		t.Errorf("msg_1 cache split wrong: %+v", r.Usage)
	}
	if r := got["msg_3"]; r.WebSearchRequests != 2 {
		t.Errorf("msg_3 web searches = %d", r.WebSearchRequests)
	}

	sub := got["msg_a1"]
	if sub.Agent != Name || sub.SubagentID != "a1" || sub.SubagentType != "general-purpose" || sub.Skill != "code-review" {
		t.Errorf("subagent labels wrong: %+v", sub)
	}
	if sub.InputShares != nil || sub.OutputCategory != "" {
		t.Errorf("subagent should leave categories to the server: %+v", sub)
	}
	if sub.OutputTokens != 300 || sub.Model != "claude-haiku-5-5" {
		t.Errorf("subagent usage wrong: %+v", sub)
	}
}

func TestSessionCursorOnlyReadsNewCompleteLines(t *testing.T) {
	path := copyFixtures(t)
	state := State{}
	if _, err := Session(path, state, resolveFixed); err != nil {
		t.Fatal(err)
	}

	recs, err := Session(path, state, resolveFixed)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 0 {
		t.Fatalf("second run with no new lines returned %d records", len(recs))
	}

	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString(`{"type":"user","permissionMode":"default","sessionId":"s1","message":{"content":"next"}}` + "\n")
	f.WriteString(`{"type":"assistant","sessionId":"s1","message":{"id":"msg_5","model":"m","content":[],"usage":{"output_tokens":7,"cache_read_input_tokens":6310}}}` + "\n")
	f.WriteString(`{"type":"assistant","sessionId":"s1","message":{"id":"msg_6"`)
	f.Close()

	recs, err = Session(path, state, resolveFixed)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 1 || recs[0].ID != "msg_5" {
		t.Fatalf("want only msg_5, got %+v", recs)
	}
	want := []record.Share{
		{Category: record.Development, CacheReadTokens: 1303},
		{Category: record.Planning, CacheReadTokens: 10},
		{Category: record.TestExecution, CacheReadTokens: 4997},
	}
	if !reflect.DeepEqual(recs[0].InputShares, want) {
		t.Errorf("ledger not carried across runs: shares = %+v", recs[0].InputShares)
	}
}
