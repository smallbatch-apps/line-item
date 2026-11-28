package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/smallbatch-apps/line-item/go/internal/db"
	"github.com/smallbatch-apps/line-item/go/internal/server"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: line-item-server serve|migrate|seed")
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	url := os.Getenv("DATABASE_URL")
	var err error
	switch {
	case url == "":
		err = errors.New("DATABASE_URL is not set")
	case os.Args[1] == "serve":
		err = serve(ctx, url)
	case os.Args[1] == "migrate":
		err = db.Migrate(ctx, url)
	case os.Args[1] == "seed":
		err = seed(ctx, url, os.Args[2:])
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		slog.Error("line-item-server", "err", err)
		os.Exit(1)
	}
}

func seed(ctx context.Context, url string, args []string) error {
	fs := flag.NewFlagSet("seed", flag.ContinueOnError)
	slug := fs.String("org-slug", "", "org slug, as used in LINE_ITEM_ORG")
	name := fs.String("org-name", "", "org display name")
	user := fs.String("user", "", "admin user's name")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *slug == "" || *name == "" || *user == "" {
		return errors.New("seed needs --org-slug, --org-name and --user")
	}
	pool, err := db.Open(ctx, url)
	if err != nil {
		return err
	}
	defer pool.Close()
	token, err := server.Seed(ctx, pool, *slug, *name, *user)
	if err != nil {
		return err
	}
	fmt.Println(token)
	return nil
}

func serve(ctx context.Context, url string) error {
	pool, err := db.Open(ctx, url)
	if err != nil {
		return err
	}
	defer pool.Close()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           server.New(pool).Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()
	slog.Info("listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
