package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/smallbatch-apps/line-item/go/internal/agents/claudecode"
	"github.com/smallbatch-apps/line-item/go/internal/config"
	"github.com/smallbatch-apps/line-item/go/internal/outbox"
	"github.com/smallbatch-apps/line-item/go/internal/record"
	"github.com/smallbatch-apps/line-item/go/internal/repo"
	"github.com/smallbatch-apps/line-item/go/internal/workitem"
)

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
	cwd, err := captureClaudeCode(stdin, store, resolve)
	if err != nil || !*flush {
		return err
	}
	cfg := config.Load(cwd)
	if cfg.Token == "" {
		return nil
	}
	_, err = store.Flush(context.Background(), cfg.URL, cfg.Token)
	return err
}

// runSessionStart tells the user, without reaching the model, about anything
// that stops their usage being attributed: no sign-in, or a branch with no
// work item.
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
	cfg := config.Load(p.Cwd)
	var notices []string
	if cfg.Token == "" {
		notices = append(notices, "line-item: not signed in, so usage is recorded on this machine but not sent. Run `line-item login` in a terminal.")
	}
	resolver, err := workitem.NewResolver(cfg.BranchPattern)
	if err != nil {
		return fmt.Errorf("LINE_ITEM_BRANCH_PATTERN: %w", err)
	}
	if msg := resolver.UnassignedNotice(p.Cwd, workitem.CurrentBranch(p.Cwd)); msg != "" {
		notices = append(notices, msg)
	}
	if len(notices) == 0 {
		return nil
	}
	enc := json.NewEncoder(stdout)
	enc.SetEscapeHTML(false)
	return enc.Encode(map[string]string{"systemMessage": strings.Join(notices, "\n")})
}

type claudeCodeHook struct {
	SessionID      string `json:"session_id"`
	TranscriptPath string `json:"transcript_path"`
	Cwd            string `json:"cwd"`
}

// captureClaudeCode records new inferences and returns the session's cwd.
func captureClaudeCode(stdin io.Reader, store *outbox.Store, resolve claudecode.Resolve) (string, error) {
	var p claudeCodeHook
	if err := json.NewDecoder(stdin).Decode(&p); err != nil {
		return "", fmt.Errorf("reading hook payload: %w", err)
	}
	if p.SessionID == "" || p.TranscriptPath == "" {
		return "", errors.New("hook payload missing session_id or transcript_path")
	}
	state := claudecode.State{}
	if err := store.LoadState(p.SessionID, &state); err != nil {
		return "", err
	}
	recs, err := claudecode.Session(p.TranscriptPath, state, resolve)
	if err != nil {
		return "", err
	}
	return p.Cwd, save(store, p.SessionID, recs, state)
}

// Outbox before state: a crash in between re-sends records, which the
// server's upsert on the record ID makes harmless.
func save(store *outbox.Store, sessionID string, recs []record.Record, state any) error {
	if err := store.Append(recs); err != nil {
		return err
	}
	return store.SaveState(sessionID, state)
}
