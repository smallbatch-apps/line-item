package classify

import (
	"testing"

	"github.com/smallbatch-apps/line-item/go/internal/record"
)

func TestCommand(t *testing.T) {
	cases := map[string]record.Category{
		"go test ./...":                     record.TestExecution,
		"cd app && npm run test:e2e":        record.TestExecution,
		"vendor/bin/behat --suite=checkout": record.TestExecution,
		"pnpm test -- --watch=false":        record.TestExecution,
		"golangci-lint run":                 record.Lint,
		"npx tsc -p . --noEmit":             record.Lint,
		"npm run lint":                      record.Lint,
		"go vet ./... && go test ./...":     record.TestExecution,
		"git status":                        record.Development,
		"ls tests/":                         record.Development,
		"cat latest.log":                    record.Development,
	}
	for cmd, want := range cases {
		if got := Command(cmd); got != want {
			t.Errorf("Command(%q) = %q, want %q", cmd, got, want)
		}
	}
}

func TestStronger(t *testing.T) {
	if got := Stronger(record.Development, record.TestExecution); got != record.TestExecution {
		t.Errorf("got %q", got)
	}
	if got := Stronger(record.TestExecution, record.Lint); got != record.TestExecution {
		t.Errorf("got %q", got)
	}
	if got := Stronger("", record.Development); got != record.Development {
		t.Errorf("got %q", got)
	}
}
