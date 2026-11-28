package claudecode

import (
	"os"
	"path/filepath"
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
	recs, err := Session(path, Cursors{}, resolveFixed)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 5 {
		t.Fatalf("got %d records, want 5 (one per message.id)", len(recs))
	}
	got := byID(recs)

	cases := []struct {
		id            string
		input, output record.Category
		outputTokens  int64
	}{
		{"msg_1", record.Development, record.TestExecution, 40},
		{"msg_2", record.TestExecution, record.Development, 90},
		{"msg_3", record.Development, record.Development, 30},
		{"msg_4", record.Planning, record.Planning, 20},
	}
	for _, c := range cases {
		r := got[c.id]
		if r.InputCategory != c.input || r.OutputCategory != c.output {
			t.Errorf("%s: categories = %q/%q, want %q/%q", c.id, r.InputCategory, r.OutputCategory, c.input, c.output)
		}
		if r.OutputTokens != c.outputTokens {
			t.Errorf("%s: output tokens = %d, want %d (last row wins)", c.id, r.OutputTokens, c.outputTokens)
		}
		if r.WorkItemKey != "ABC-12" {
			t.Errorf("%s: work item = %q", c.id, r.WorkItemKey)
		}
		if r.Repo != "github.com/acme/shop" {
			t.Errorf("%s: repo = %q", c.id, r.Repo)
		}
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
	if sub.InputCategory != "" || sub.OutputCategory != "" {
		t.Errorf("subagent should leave categories to the server: %+v", sub)
	}
	if sub.OutputTokens != 300 || sub.Model != "claude-haiku-5-5" {
		t.Errorf("subagent usage wrong: %+v", sub)
	}
}

func TestSessionCursorOnlyReadsNewCompleteLines(t *testing.T) {
	path := copyFixtures(t)
	cursors := Cursors{}
	if _, err := Session(path, cursors, resolveFixed); err != nil {
		t.Fatal(err)
	}

	recs, err := Session(path, cursors, resolveFixed)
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
	f.WriteString(`{"type":"assistant","sessionId":"s1","message":{"id":"msg_5","model":"m","content":[],"usage":{"output_tokens":7}}}` + "\n")
	f.WriteString(`{"type":"assistant","sessionId":"s1","message":{"id":"msg_6"`)
	f.Close()

	recs, err = Session(path, cursors, resolveFixed)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 1 || recs[0].ID != "msg_5" {
		t.Fatalf("want only msg_5, got %+v", recs)
	}
}
