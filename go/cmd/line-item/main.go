package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/smallbatch-apps/line-item/go/internal/capture"
	"github.com/smallbatch-apps/line-item/go/internal/outbox"
	"github.com/smallbatch-apps/line-item/go/internal/repo"
	"github.com/smallbatch-apps/line-item/go/internal/workitem"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: line-item capture < hook-payload.json")
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "capture":
		err = runCapture(os.Stdin)
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "line-item:", err)
		os.Exit(1)
	}
}

type hookPayload struct {
	SessionID      string `json:"session_id"`
	TranscriptPath string `json:"transcript_path"`
}

func runCapture(stdin io.Reader) error {
	if os.Getenv("LINE_ITEM") == "off" {
		return nil
	}
	var p hookPayload
	if err := json.NewDecoder(stdin).Decode(&p); err != nil {
		return fmt.Errorf("reading hook payload: %w", err)
	}
	if p.SessionID == "" || p.TranscriptPath == "" {
		return errors.New("hook payload missing session_id or transcript_path")
	}

	dir, err := stateDir()
	if err != nil {
		return err
	}
	store := outbox.New(dir)
	namer := repo.NewNamer()
	resolver, err := workitem.NewResolver(os.Getenv("LINE_ITEM_BRANCH_PATTERN"))
	if err != nil {
		return fmt.Errorf("LINE_ITEM_BRANCH_PATTERN: %w", err)
	}

	cursors, err := store.LoadCursors(p.SessionID)
	if err != nil {
		return err
	}
	recs, err := capture.Session(p.TranscriptPath, cursors, func(dir, branch string) (string, string) {
		return resolver.Resolve(dir, branch), namer.Name(dir)
	})
	if err != nil {
		return err
	}
	// Outbox before cursors: a crash in between re-sends records, which the
	// server's upsert on message.id makes harmless.
	if err := store.Append(recs); err != nil {
		return err
	}
	return store.SaveCursors(p.SessionID, cursors)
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
