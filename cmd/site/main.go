// Command site serves the Steve Eubanks Press website.
//
//	site               serve HTTP (applies migrations first)
//	site serve         same as site
//	site migrate       apply database migrations and exit
//	site seed          apply migrations, then load the embedded catalog
//	site create-admin  create or update a superuser account
//
// Configuration is the environment: ADDR, DB_PATH, SITE_URL, LOG_LEVEL.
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

	"github.com/JEub/steveeubankspress/internal/config"
	"github.com/JEub/steveeubankspress/internal/store"
	"github.com/JEub/steveeubankspress/internal/web"
)

func main() {
	cfg, err := config.FromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: cfg.LogLevel})))

	cmd := "serve"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}

	switch cmd {
	case "serve":
		err = serve(cfg)
	case "migrate":
		err = migrate(cfg)
	case "seed":
		err = seed(cfg)
	case "create-admin":
		err = createAdmin(cfg, os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\nserve, migrate, seed, or create-admin\n", cmd)
		os.Exit(2)
	}
	if err != nil {
		slog.Error(cmd, "err", err)
		os.Exit(1)
	}
}

func serve(cfg config.Config) error {
	st, err := open(cfg)
	if err != nil {
		return err
	}
	defer st.Close()

	site, err := web.New(cfg, st)
	if err != nil {
		return err
	}

	httpServer := &http.Server{
		Addr:              cfg.Addr,
		Handler:           site.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Listen in the background so the main goroutine can wait for a signal.
	errCh := make(chan error, 1)
	go func() {
		slog.Info("listening", "addr", cfg.Addr, "site_url", cfg.SiteURL, "db", cfg.DBPath)
		errCh <- httpServer.ListenAndServe()
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	select {
	case <-ctx.Done():
		slog.Info("shutting down")
		shut, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return httpServer.Shutdown(shut)
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

func migrate(cfg config.Config) error {
	st, err := open(cfg)
	if err != nil {
		return err
	}
	defer st.Close()
	slog.Info("migrations applied", "db", cfg.DBPath)
	return nil
}

func seed(cfg config.Config) error {
	st, err := open(cfg)
	if err != nil {
		return err
	}
	defer st.Close()
	if err := st.Seed(context.Background()); err != nil {
		return err
	}
	slog.Info("seed applied", "db", cfg.DBPath)
	return nil
}

func createAdmin(cfg config.Config, args []string) error {
	fs := flag.NewFlagSet("create-admin", flag.ContinueOnError)
	email := fs.String("email", os.Getenv("ADMIN_EMAIL"), "admin email address")
	password := fs.String("password", os.Getenv("ADMIN_PASSWORD"), "admin password (min 8 chars)")
	name := fs.String("name", os.Getenv("ADMIN_NAME"), "admin full name")
	if err := fs.Parse(args); err != nil {
		return err
	}

	st, err := open(cfg)
	if err != nil {
		return err
	}
	defer st.Close()

	u, err := st.UpsertAdmin(context.Background(), *email, *name, *password)
	if err != nil {
		return err
	}
	slog.Info("admin user ready", "email", u.Email, "id", u.ID)
	return nil
}

// open connects and migrates. Both serve and the subcommands go through here
// so a fresh database file is always brought up to the current schema.
func open(cfg config.Config) (*store.Store, error) {
	st, err := store.Open(cfg.DBPath)
	if err != nil {
		return nil, err
	}
	if err := st.Migrate(context.Background()); err != nil {
		st.Close()
		return nil, err
	}
	return st, nil
}
