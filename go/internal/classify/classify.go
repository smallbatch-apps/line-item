package classify

import (
	"regexp"
	"strings"

	"github.com/smallbatch-apps/line-item/go/internal/record"
)

var (
	testCommand = regexp.MustCompile(`\b(go test|pytest|phpunit|behat|rspec|jest|vitest|playwright test|cypress run|cargo test|mix test|dotnet test|ctest|gradlew? test|mvn( \S+)* test|(npm|pnpm|yarn|bun)( run)? test|make test)\b`)
	lintCommand = regexp.MustCompile(`\b(eslint|golangci-lint|go vet|staticcheck|ruff|flake8|pylint|mypy|phpstan|psalm|phpcs|rubocop|stylelint|shellcheck|cargo clippy|biome (check|lint)|prettier (--check|-c)|tsc( \S+)* --noEmit|(npm|pnpm|yarn|bun)( run)? lint|make lint)\b`)
	separators  = regexp.MustCompile(`&&|\|\||[;|\n]`)
)

// readCommands only read the codebase. git subcommands are listed separately.
var readCommands = map[string]bool{
	"cat": true, "head": true, "tail": true, "less": true, "more": true, "bat": true,
	"rg": true, "grep": true, "egrep": true, "ag": true, "ack": true,
	"find": true, "fd": true, "ls": true, "tree": true, "wc": true, "file": true,
}

var readGit = map[string]bool{"show": true, "diff": true, "log": true, "blame": true, "grep": true, "ls-files": true}

func Command(cmd string) record.Category {
	switch {
	case testCommand.MatchString(cmd):
		return record.TestExecution
	case lintCommand.MatchString(cmd):
		return record.Lint
	case readOnly(cmd):
		return record.Exploration
	default:
		return record.Development
	}
}

// Tool classifies a built-in tool call by name. Third-party (MCP) tools are
// deliberately not classified: line-item doesn't claim to know what they do.
func Tool(name string) record.Category {
	switch name {
	case "Read", "Grep", "Glob", "NotebookRead", "LS":
		return record.Exploration
	}
	return record.Development
}

// readOnly is true when every step of a shell command only reads the
// codebase (cd aside), e.g. `cd go && rg -n Resolve | head`. Any output
// redirect makes it a write, like `cat > file <<EOF`.
func readOnly(cmd string) bool {
	if strings.Contains(cmd, ">") {
		return false
	}
	reads := 0
	for _, step := range separators.Split(cmd, -1) {
		words := strings.Fields(step)
		for len(words) > 0 && strings.Contains(words[0], "=") {
			words = words[1:]
		}
		switch {
		case len(words) == 0:
		case words[0] == "cd":
		case readCommands[words[0]]:
			reads++
		case words[0] == "sed" && !strings.Contains(step, " -i"):
			reads++
		case words[0] == "git" && len(words) > 1 && readGit[words[1]]:
			reads++
		default:
			return false
		}
	}
	return reads > 0
}

var rank = map[record.Category]int{
	record.Development:   1,
	record.Exploration:   2,
	record.Lint:          3,
	record.TestExecution: 4,
}

// Stronger picks the more specific category, so one test run among several
// tool calls still marks the inference as test execution.
func Stronger(a, b record.Category) record.Category {
	if rank[b] > rank[a] {
		return b
	}
	return a
}
