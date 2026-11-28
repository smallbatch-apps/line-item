package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/smallbatch-apps/line-item/go/internal/agents/claudecode"
	"github.com/smallbatch-apps/line-item/go/internal/outbox"
	"github.com/smallbatch-apps/line-item/go/internal/record"
	"github.com/smallbatch-apps/line-item/go/internal/repo"
	"github.com/smallbatch-apps/line-item/go/internal/workitem"
)

const usage = "usage: line-item capture [--agent claude-code] < hook-payload.json"

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "capture":
		err = runCapture(os.Args[2:], os.Stdin)
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "line-item:", err)
		os.Exit(1)
	}
}

func runCapture(args []string, stdin io.Reader) error {
	fs := flag.NewFlagSet("capture", flag.ContinueOnError)
	agent := fs.String("agent", claudecode.Name, "agent whose session is being captured")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if os.Getenv("LINE_ITEM") == "off" {
		return nil
	}

	dir, err := stateDir()
	if err != nil {
		return err
	}
	store := outbox.New(dir)
	resolver, err := workitem.NewResolver(os.Getenv("LINE_ITEM_BRANCH_PATTERN"))
	if err != nil {
		return fmt.Errorf("LINE_ITEM_BRANCH_PATTERN: %w", err)
	}
	namer := repo.NewNamer()
	resolve := func(dir, branch string) (string, string) {
		return resolver.Resolve(dir, branch), namer.Name(dir)
	}

	switch *agent {
	case claudecode.Name:
		return captureClaudeCode(stdin, store, resolve)
	default:
		return fmt.Errorf("unknown agent %q", *agent)
	}
}

type claudeCodeHook struct {
	SessionID      string `json:"session_id"`
	TranscriptPath string `json:"transcript_path"`
}

func captureClaudeCode(stdin io.Reader, store *outbox.Store, resolve claudecode.Resolve) error {
	var p claudeCodeHook
	if err := json.NewDecoder(stdin).Decode(&p); err != nil {
		return fmt.Errorf("reading hook payload: %w", err)
	}
	if p.SessionID == "" || p.TranscriptPath == "" {
		return errors.New("hook payload missing session_id or transcript_path")
	}
	cursors, err := store.LoadCursors(p.SessionID)
	if err != nil {
		return err
	}
	recs, err := claudecode.Session(p.TranscriptPath, cursors, resolve)
	if err != nil {
		return err
	}
	return save(store, p.SessionID, recs, cursors)
}

// Outbox before cursors: a crash in between re-sends records, which the
// server's upsert on the record ID makes harmless.
func save(store *outbox.Store, sessionID string, recs []record.Record, cursors map[string]int64) error {
	if err := store.Append(recs); err != nil {
		return err
	}
	return store.SaveCursors(sessionID, cursors)
}

func stateDir() (string, error) {
	if dir := os.Getenv("CLAUDE_PLUGIN_DATA"); dir != "" {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".line-item"), nil
}
