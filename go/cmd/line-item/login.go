package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"

	"github.com/smallbatch-apps/line-item/go/internal/client"
	"github.com/smallbatch-apps/line-item/go/internal/config"
)

// runLogin signs the CLI in through the browser and stores one token per org.
func runLogin(ctx context.Context, args []string, out io.Writer) error {
	dir, _ := os.Getwd()
	fs := flag.NewFlagSet("login", flag.ContinueOnError)
	server := fs.String("server", config.Load(dir).URL, "line-item server URL")
	if err := fs.Parse(args); err != nil {
		return err
	}
	host, _ := os.Hostname()
	dc, err := client.StartDeviceLogin(ctx, *server, host)
	if err != nil {
		return fmt.Errorf("couldn't reach %s: %w", *server, err)
	}
	fmt.Fprintf(out, "Opening %s\nConfirm this code in the browser: %s\n", dc.VerificationURIComplete, dc.UserCode)
	openBrowser(dc.VerificationURIComplete)

	tokens, err := client.AwaitDeviceLogin(ctx, *server, dc)
	if err != nil {
		return err
	}
	path, err := config.SaveServer(*server, tokens)
	if err != nil {
		return err
	}
	if len(tokens) == 0 {
		fmt.Fprintln(out, "Signed in, but you aren't in any org yet. Create or join one in the web app, then run line-item login again.")
		return nil
	}
	fmt.Fprintf(out, "Signed in. Tokens saved to %s for:\n", path)
	for _, t := range tokens {
		fmt.Fprintf(out, "  %s (%s)\n", t.OrgName, t.OrgSlug)
	}
	if len(tokens) > 1 {
		fmt.Fprintln(out, `You're in several orgs: set "LINE_ITEM_ORG": "<slug>" in each repo's .claude/settings.json env.`)
	}
	return nil
}

func openBrowser(url string) {
	cmd := "xdg-open"
	if runtime.GOOS == "darwin" {
		cmd = "open"
	}
	exec.Command(cmd, url).Start()
}
