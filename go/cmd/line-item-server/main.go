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
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/smallbatch-apps/line-item/go/internal/adapters/dodo"
	"github.com/smallbatch-apps/line-item/go/internal/adapters/jira"
	"github.com/smallbatch-apps/line-item/go/internal/billing"
	"github.com/smallbatch-apps/line-item/go/internal/db"
	"github.com/smallbatch-apps/line-item/go/internal/oauth"
	"github.com/smallbatch-apps/line-item/go/internal/secretbox"
	"github.com/smallbatch-apps/line-item/go/internal/server"
	"github.com/smallbatch-apps/line-item/go/internal/tracking"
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

// configFromEnv reads the web app's public URL and whichever OAuth providers
// have credentials. A provider without credentials is simply not offered.
func configFromEnv() server.Config {
	app := strings.TrimSuffix(os.Getenv("APP_URL"), "/")
	providers := map[string]*oauth.Provider{}
	if id, secret := os.Getenv("GITHUB_CLIENT_ID"), os.Getenv("GITHUB_CLIENT_SECRET"); id != "" && secret != "" {
		providers["github"] = oauth.GitHub(id, secret, app+"/api/auth/github/callback")
	}
	if id, secret := os.Getenv("GOOGLE_CLIENT_ID"), os.Getenv("GOOGLE_CLIENT_SECRET"); id != "" && secret != "" {
		providers["google"] = oauth.Google(id, secret, app+"/api/auth/google/callback")
	}
	return server.Config{AppURL: app, Providers: providers}
}

// trackingFromEnv builds the Jira adapter when its Atlassian app and the
// token encryption key are configured.
func trackingFromEnv(pool *pgxpool.Pool, app string) (*tracking.Service, error) {
	id, secret, key := os.Getenv("ATLASSIAN_CLIENT_ID"), os.Getenv("ATLASSIAN_CLIENT_SECRET"), os.Getenv("TOKEN_ENCRYPTION_KEY")
	if id == "" || secret == "" {
		return nil, nil
	}
	box, err := secretbox.New(key)
	if err != nil {
		return nil, err
	}
	return tracking.New(pool, jira.NewApp(id, secret, app+"/api/integrations/jira/callback"), box, app), nil
}

// billingFromEnv picks the payment provider named by PAYMENT_PROVIDER. With
// none, billing is off and every org has unlimited seats.
func billingFromEnv(pool *pgxpool.Pool) (*billing.Service, error) {
	switch p := os.Getenv("PAYMENT_PROVIDER"); p {
	case "":
		return billing.New(pool, nil), nil
	case "dodo":
		c, err := dodo.New(os.Getenv("DODO_PAYMENTS_API_KEY"), os.Getenv("DODO_PAYMENTS_WEBHOOK_KEY"),
			os.Getenv("DODO_PAYMENTS_ENVIRONMENT") == "live_mode")
		if err != nil {
			return nil, err
		}
		return billing.New(pool, c), nil
	default:
		return nil, fmt.Errorf("unknown PAYMENT_PROVIDER %q", p)
	}
}

func serve(ctx context.Context, url string) error {
	pool, err := db.Open(ctx, url)
	if err != nil {
		return err
	}
	defer pool.Close()

	cfg := configFromEnv()
	if cfg.Tracking, err = trackingFromEnv(pool, cfg.AppURL); err != nil {
		return err
	}
	if cfg.Tracking != nil {
		go cfg.Tracking.Run(ctx)
	}
	if cfg.Billing, err = billingFromEnv(pool); err != nil {
		return err
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           server.New(pool, cfg).Handler(),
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
