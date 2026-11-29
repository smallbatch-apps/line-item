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
		"ls tests/":                         record.Exploration,
		"cat latest.log":                    record.Exploration,
		"cd go && rg -n Resolve | head -20": record.Exploration,
		"git show HEAD~1 -- go/":            record.Exploration,
		"find . -name '*.go' | xargs wc -l": record.Development,
		"go build ./... && ls":              record.Development,
		"cd ts/app":                         record.Development,
		"cat > main.go <<'EOF'":             record.Development,
		"sed -n 20,80p scan.go":             record.Exploration,
		"sed -i '' s/a/b/ scan.go":          record.Development,
	}
	for cmd, want := range cases {
		if got := Command(cmd); got != want {
			t.Errorf("Command(%q) = %q, want %q", cmd, got, want)
		}
	}
}

func TestTool(t *testing.T) {
	if Tool("Read") != record.Exploration || Tool("Glob") != record.Exploration || Tool("Edit") != record.Development {
		t.Error("built-in read tools should be exploration, others development")
	}
	if Tool("mcp__jcodemunch__get_file_outline") != record.Development {
		t.Error("third-party tools are not classified")
	}
}

func TestStronger(t *testing.T) {
	if got := Stronger(record.Exploration, record.TestExecution); got != record.TestExecution {
		t.Errorf("got %q", got)
	}
	if got := Stronger(record.Development, record.Exploration); got != record.Exploration {
		t.Errorf("got %q", got)
	}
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
