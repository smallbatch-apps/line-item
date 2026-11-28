package claudecode

import (
	"testing"

	"github.com/smallbatch-apps/line-item/go/internal/record"
)

func TestApportionSumsExactly(t *testing.T) {
	w := map[record.Category]int64{record.Development: 1, record.TestExecution: 1, record.Lint: 1}
	got := apportion(100, w)
	if got[record.Development]+got[record.TestExecution]+got[record.Lint] != 100 {
		t.Errorf("parts = %v", got)
	}
}

func TestLedgerRewriteKeepsMix(t *testing.T) {
	l := &ledger{
		Context:            map[record.Category]int64{record.Development: 1000, record.TestExecution: 1000},
		PrevOutput:         100,
		PrevOutputCategory: record.Development,
	}
	shares := l.attribute(record.Usage{CacheWrite5mTokens: 500}, record.Development, record.Development)
	for _, s := range shares {
		if s.CacheWrite5mTokens != 250 {
			t.Errorf("compaction summary should keep the old mix: %+v", shares)
		}
	}
	if l.Context[record.TestExecution] != 250 || l.Context[record.Development] != 250 {
		t.Errorf("context after rewrite = %v", l.Context)
	}
}
