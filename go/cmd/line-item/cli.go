package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"text/tabwriter"
	"time"

	"github.com/smallbatch-apps/line-item/go/internal/client"
	"github.com/smallbatch-apps/line-item/go/internal/config"
	"github.com/smallbatch-apps/line-item/go/internal/mcpserver"
	"github.com/smallbatch-apps/line-item/go/internal/outbox"
	"github.com/smallbatch-apps/line-item/go/internal/repo"
	"github.com/smallbatch-apps/line-item/go/internal/workitem"
)

func runMCP(ctx context.Context) error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	return mcpserver.Run(ctx, dir, version)
}

func runAssign(args []string, out io.Writer) error {
	if len(args) != 1 {
		return errors.New("usage: line-item assign <KEY> | --clear")
	}
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	branch := workitem.CurrentBranch(dir)
	if branch == "" {
		return errors.New("not on a git branch")
	}
	if args[0] == "--clear" {
		if err := workitem.Unassign(dir, branch); err != nil {
			return err
		}
		fmt.Fprintf(out, "Cleared the assignment for %s; the branch-name pattern applies again.\n", branch)
		return nil
	}
	if err := workitem.Assign(dir, branch, args[0]); err != nil {
		return err
	}
	fmt.Fprintf(out, "%s is now assigned to %s.\n", branch, args[0])
	return nil
}

// runStatus answers "is line-item working here, and where will this branch's
// cost go?"
func runStatus(ctx context.Context, out io.Writer) error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	cfg := config.Load(dir)
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	defer w.Flush()

	branch := workitem.CurrentBranch(dir)
	fmt.Fprintf(w, "repo\t%s\n", or(repo.NewNamer().Name(dir), "not a git repo"))
	fmt.Fprintf(w, "branch\t%s\n", or(branch, "none (detached HEAD or not a git repo)"))

	r, err := workitem.NewResolver(cfg.BranchPattern)
	if err != nil {
		fmt.Fprintf(w, "work item\tLINE_ITEM_BRANCH_PATTERN is invalid: %v\n", err)
	} else {
		switch key, source := r.Explain(dir, branch); source {
		case "assignment":
			fmt.Fprintf(w, "work item\t%s (assigned to this branch)\n", key)
		case "pattern":
			fmt.Fprintf(w, "work item\t%s (from the branch name)\n", key)
		default:
			fmt.Fprintf(w, "work item\tnone: usage is recorded but reaches no ticket. Run line-item assign <KEY>\n")
		}
		fmt.Fprintf(w, "pattern\t%s\n", r.Pattern())
	}

	if c, err := client.New(cfg.URL, cfg.Token); err != nil {
		fmt.Fprintf(w, "server\t%v\n", err)
	} else if me, err := c.Me(ctx); err != nil {
		fmt.Fprintf(w, "server\t%s: %v\n", cfg.URL, err)
	} else {
		fmt.Fprintf(w, "server\t%s: token from %s accepted for %s in %s (%s)\n", cfg.URL, cfg.TokenSource, me.UserName, me.OrgName, me.OrgSlug)
		if me.Frozen {
			fmt.Fprintf(w, "seat\tnone: %s is out of seats. Usage waits in the outbox until an admin frees a seat or upgrades\n", me.OrgName)
		}
	}

	state, err := stateDir()
	if err != nil {
		return err
	}
	pending, last, err := outbox.New(state).Pending()
	switch {
	case err != nil:
		fmt.Fprintf(w, "outbox\t%v\n", err)
	case last.IsZero():
		fmt.Fprintf(w, "outbox\t%d records waiting; nothing sent yet\n", pending)
	default:
		fmt.Fprintf(w, "outbox\t%d records waiting; last sent %s ago\n", pending, time.Since(last).Round(time.Second))
	}
	return nil
}

func or(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}
