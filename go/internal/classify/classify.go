package classify

import (
	"regexp"

	"github.com/smallbatch-apps/line-item/go/internal/record"
)

var (
	testCommand = regexp.MustCompile(`\b(go test|pytest|phpunit|behat|rspec|jest|vitest|playwright test|cypress run|cargo test|mix test|dotnet test|ctest|gradlew? test|mvn( \S+)* test|(npm|pnpm|yarn|bun)( run)? test|make test)\b`)
	lintCommand = regexp.MustCompile(`\b(eslint|golangci-lint|go vet|staticcheck|ruff|flake8|pylint|mypy|phpstan|psalm|phpcs|rubocop|stylelint|shellcheck|cargo clippy|biome (check|lint)|prettier (--check|-c)|tsc( \S+)* --noEmit|(npm|pnpm|yarn|bun)( run)? lint|make lint)\b`)
)

func Command(cmd string) record.Category {
	switch {
	case testCommand.MatchString(cmd):
		return record.TestExecution
	case lintCommand.MatchString(cmd):
		return record.Lint
	default:
		return record.Development
	}
}

var rank = map[record.Category]int{
	record.Development:   1,
	record.Lint:          2,
	record.TestExecution: 3,
}

// Stronger picks the more specific category, so one test run among several
// tool calls still marks the inference as test execution.
func Stronger(a, b record.Category) record.Category {
	if rank[b] > rank[a] {
		return b
	}
	return a
}
