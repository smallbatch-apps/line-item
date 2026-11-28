package main

import (
	"context"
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

const usage = "usage: line-item capture [--agent claude-code] [--flush] | session-start [--agent claude-code] < hook-payload.json"

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "capture":
		err = runCapture(os.Args[2:], os.Stdin)
	case "session-start":
		err = runSessionStart(os.Args[2:], os.Stdin, os.Stdout)
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "line-item:", err)
		os.Exit(1)
	}
}

func parseAgent(name string, args []string) error {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	agent := fs.String("agent", claudecode.Name, "agent whose session this hook belongs to")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *agent != claudecode.Name {
		return fmt.Errorf("unknown agent %q", *agent)
	}
	return nil
}

func newResolver() (*workitem.Resolver, error) {
	r, err := workitem.NewResolver(os.Getenv("LINE_ITEM_BRANCH_PATTERN"))
	if err != nil {
		return nil, fmt.Errorf("LINE_ITEM_BRANCH_PATTERN: %w", err)
	}
	return r, nil
}

func runCapture(args []string, stdin io.Reader) error {
	fs := flag.NewFlagSet("capture", flag.ContinueOnError)
	agent := fs.String("agent", claudecode.Name, "agent whose session is being captured")
	flush := fs.Bool("flush", false, "send unsent records to the server after capturing")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *agent != claudecode.Name {
		return fmt.Errorf("unknown agent %q", *agent)
	}
	if os.Getenv("LINE_ITEM") == "off" {
		return nil
	}

	dir, err := stateDir()
	if err != nil {
		return err
	}
	store := outbox.New(dir)
	resolver, err := newResolver()
	if err != nil {
		return err
	}
	namer := repo.NewNamer()
	resolve := func(dir, branch string) (string, string) {
		return resolver.Resolve(dir, branch), namer.Name(dir)
	}
	if err := captureClaudeCode(stdin, store, resolve); err != nil {
		return err
	}
	if !*flush {
		return nil
	}
	url, token := os.Getenv("LINE_ITEM_URL"), os.Getenv("LINE_ITEM_TOKEN")
	if url == "" || token == "" {
		return nil
	}
	_, err = store.Flush(context.Background(), url, token)
	return err
}

// runSessionStart warns the user, without reaching the model, when the
// branch has no work item.
func runSessionStart(args []string, stdin io.Reader, stdout io.Writer) error {
	if err := parseAgent("session-start", args); err != nil {
		return err
	}
	if os.Getenv("LINE_ITEM") == "off" {
		return nil
	}
	var p claudeCodeHook
	if err := json.NewDecoder(stdin).Decode(&p); err != nil {
		return fmt.Errorf("reading hook payload: %w", err)
	}
	resolver, err := newResolver()
	if err != nil {
		return err
	}
	msg := resolver.UnassignedNotice(p.Cwd, workitem.CurrentBranch(p.Cwd))
	if msg == "" {
		return nil
	}
	enc := json.NewEncoder(stdout)
	enc.SetEscapeHTML(false)
	return enc.Encode(map[string]string{"systemMessage": msg})
}

type claudeCodeHook struct {
	SessionID      string `json:"session_id"`
	TranscriptPath string `json:"transcript_path"`
	Cwd            string `json:"cwd"`
}

func captureClaudeCode(stdin io.Reader, store *outbox.Store, resolve claudecode.Resolve) error {
	var p claudeCodeHook
	if err := json.NewDecoder(stdin).Decode(&p); err != nil {
		return fmt.Errorf("reading hook payload: %w", err)
	}
	if p.SessionID == "" || p.TranscriptPath == "" {
		return errors.New("hook payload missing session_id or transcript_path")
	}
	state := claudecode.State{}
	if err := store.LoadState(p.SessionID, &state); err != nil {
		return err
	}
	recs, err := claudecode.Session(p.TranscriptPath, state, resolve)
	if err != nil {
		return err
	}
	return save(store, p.SessionID, recs, state)
}

// Outbox before state: a crash in between re-sends records, which the
// server's upsert on the record ID makes harmless.
func save(store *outbox.Store, sessionID string, recs []record.Record, state any) error {
	if err := store.Append(recs); err != nil {
		return err
	}
	return store.SaveState(sessionID, state)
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
