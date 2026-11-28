package ingest

import (
	"testing"

	"github.com/smallbatch-apps/line-item/go/internal/record"
)

func TestNormalizeSubagent(t *testing.T) {
	r := Normalize(record.Record{
		Agent: "claude-code", SubagentID: "a1", SubagentType: "general-purpose", Skill: "code-review",
		Usage: record.Usage{InputTokens: 10, CacheReadTokens: 90},
	})
	if r.OutputCategory != record.CodeReview || len(r.InputShares) != 1 || r.InputShares[0].CacheReadTokens != 90 {
		t.Errorf("got %+v", r)
	}
	if c := SubagentCategory("claude-code", "my-custom-agent", ""); c != record.Development {
		t.Errorf("unknown subagent = %q", c)
	}
}

func TestNormalizeKeepsEveryToken(t *testing.T) {
	u := record.Usage{InputTokens: 100, CacheReadTokens: 900}
	ok := Normalize(record.Record{Usage: u, OutputCategory: "test_execution", InputShares: []record.Share{
		{Category: "test_execution", InputTokens: 100}, {Category: "development", CacheReadTokens: 900},
	}})
	if len(ok.InputShares) != 2 || ok.OutputCategory != record.TestExecution {
		t.Errorf("valid shares changed: %+v", ok)
	}
	bad := Normalize(record.Record{Usage: u, InputShares: []record.Share{{Category: "development", InputTokens: 5}}})
	if len(bad.InputShares) != 1 || bad.InputShares[0].CacheReadTokens != 900 {
		t.Errorf("mismatched shares not replaced: %+v", bad)
	}
	odd := Normalize(record.Record{Usage: u, OutputCategory: "vibes", InputShares: []record.Share{
		{Category: "vibes", InputTokens: 100, CacheReadTokens: 900},
	}})
	if odd.OutputCategory != record.Development || odd.InputShares[0].Category != record.Development {
		t.Errorf("unknown category not mapped: %+v", odd)
	}
}
