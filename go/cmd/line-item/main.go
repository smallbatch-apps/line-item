package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

// version is set at build time from the plugin manifest.
var version = "dev"

const usage = `usage:
  line-item login [--server URL]   sign in through the browser
  line-item status                 check setup for this repo and branch
  line-item assign <KEY>|--clear   assign the current branch to a work item
  line-item version                print the version
  line-item mcp                    run the MCP server (started by Claude Code)
  line-item capture [--flush]      Stop/SessionEnd hook (reads the hook payload on stdin)
  line-item session-start          SessionStart hook`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	args := os.Args[2:]
	switch os.Args[1] {
	case "capture":
		err = runCapture(args, os.Stdin)
	case "session-start":
		err = runSessionStart(args, os.Stdin, os.Stdout)
	case "mcp":
		err = runMCP(context.Background())
	case "assign":
		err = runAssign(args, os.Stdout)
	case "login":
		err = runLogin(context.Background(), args, os.Stdout)
	case "status":
		err = runStatus(context.Background(), os.Stdout)
	case "version", "--version":
		fmt.Println(version)
	case "-h", "--help", "help":
		fmt.Println(usage)
	default:
		err = fmt.Errorf("unknown command %q\n%s", os.Args[1], usage)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "line-item:", err)
		os.Exit(1)
	}
}

// stateDir is where the outbox and capture state live: the plugin's data
// directory, which a terminal finds at its standard location.
func stateDir() (string, error) {
	if dir := os.Getenv("CLAUDE_PLUGIN_DATA"); dir != "" {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".claude", "plugins", "data", "line-item-line-item"), nil
}
