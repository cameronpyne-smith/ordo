package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/cameronpyne-smith/ordo/internal/calendar"
	"github.com/cameronpyne-smith/ordo/internal/config"
	"github.com/cameronpyne-smith/ordo/internal/enrich"
	"github.com/cameronpyne-smith/ordo/internal/gcal"
	"github.com/cameronpyne-smith/ordo/internal/mcp"
	"github.com/cameronpyne-smith/ordo/internal/mnemo"
	"github.com/cameronpyne-smith/ordo/internal/ollama"
	"github.com/cameronpyne-smith/ordo/internal/publish"
	"github.com/cameronpyne-smith/ordo/internal/server"
	"github.com/cameronpyne-smith/ordo/internal/store"
	"github.com/cameronpyne-smith/ordo/internal/todo"
)

const (
	backupsKept   = 30
	shutdownGrace = 10 * time.Second
)

// serveHTTP answers on ln until ctx is cancelled, then stops taking requests
// and gives the ones in flight grace to finish. Every request's context ends
// when shutdown starts: a connected Claude session holds an MCP event stream
// open for as long as it lives, and Shutdown alone would wait out the whole
// grace period on it and then fail.
func serveHTTP(ctx context.Context, ln net.Listener, handler http.Handler, grace time.Duration, log *slog.Logger) error {
	requests, endRequests := context.WithCancel(context.Background())
	defer endRequests()
	srv := &http.Server{
		Handler:     handler,
		BaseContext: func(net.Listener) context.Context { return requests },
	}
	srv.RegisterOnShutdown(endRequests)
	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(ln) }()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		log.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), grace)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}

func newServeCmd(configPath *string) *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Run the ordo daemon: HTTP API over the tailnet",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig(*configPath)
			if err != nil {
				return err
			}
			dbPath, err := cfg.DBPath()
			if err != nil {
				return err
			}
			log := slog.New(slog.NewTextHandler(os.Stderr, nil))

			st, err := store.Open(dbPath)
			if err != nil {
				return err
			}
			defer st.Close()

			if snapshot := st.MigrationSnapshot(); snapshot != "" {
				log.Info("snapshot taken before migrating", "path", snapshot)
			}

			sum, err := st.Summary()
			if err != nil {
				return err
			}
			log.Info("store opened", "path", dbPath, "open", sum.Open, "done", sum.Done, "overdue", sum.Overdue)
			if cfg.Token == "" {
				log.Warn("no token set — the API is unauthenticated")
			}

			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			if cfg.BackupDir != "" {
				go runBackups(ctx, st, cfg.BackupDir, log)
				log.Info("nightly backups enabled", "dir", cfg.BackupDir, "keep", backupsKept)
			} else {
				log.Warn("backup_dir not set — no snapshots are being taken")
			}

			publisher := startPublisher(ctx, cfg, log)
			worker := startEnrichment(ctx, st, cfg, log, func(int64) { publisher.Nudge() })
			vault := openVault(cfg, log)

			diary := calendar.New(cfg.Calendar.ICSURL, log)
			if diary.Configured() {
				log.Info("calendar feed configured")
			}
			svc := todo.New(todo.Options{
				Store:    st,
				Enrich:   worker,
				Vault:    vault,
				Calendar: diary,
				Publish:  publisher,
				Log:      log,
			})
			go publisher.Run(ctx, svc)
			ln, err := net.Listen("tcp", cfg.Bind)
			if err != nil {
				return err
			}
			log.Info("listening", "addr", cfg.Bind, "mcp", "/mcp")
			return serveHTTP(ctx, ln, server.New(server.Options{
				Todo:  svc,
				Token: cfg.Token,
				MCP:   mcp.Handler(svc, log),
				Log:   log,
			}), shutdownGrace, log)
		},
	}
}

// startEnrichment brings up the background reader of new tasks, or reports
// why it is not running. It returns nil when there is no model configured,
// which every other part of the daemon is built to tolerate.
func startEnrichment(ctx context.Context, st *store.Store, cfg config.Config, log *slog.Logger, onEnriched func(int64)) todo.Enqueuer {
	if cfg.Enrich.Model != "" {
		local, err := enrich.NewLocal(cfg.Enrich.Model, log)
		if err == nil {
			worker := enrich.NewWith(st, local, log)
			worker.OnEnriched = onEnriched
			go worker.Run(ctx)
			log.Info("enrichment ready", "model", cfg.Enrich.Model)
			worker.Backlog()
			return worker
		}
		log.Error("the local model did not load, falling back to ollama", "model", cfg.Enrich.Model, "error", err)
	}
	if cfg.Ollama.URL == "" || cfg.Ollama.Model == "" {
		log.Warn("enrichment is off — set [ollama] url and model to have tasks read")
		return nil
	}
	model := ollama.New(cfg.Ollama.URL, cfg.Ollama.Model)
	worker := enrich.New(st, model, log)
	worker.OnEnriched = onEnriched
	go worker.Run(ctx)
	// The check is only worth a log line, but it is the difference between
	// seeing the wrong model name at startup and wondering for a week why
	// nothing is being filled in.
	go func() {
		if err := model.Check(ctx); err != nil {
			log.Warn("ollama is not ready", "error", err)
			return
		}
		log.Info("enrichment ready", "url", cfg.Ollama.URL, "model", cfg.Ollama.Model)
	}()
	worker.Backlog()
	return worker
}

// startPublisher prepares the calendar the day is written to, or reports why
// it is not. It returns nil when publishing is not configured, and every
// call on a nil publisher is a no-op, so the rest of the daemon is the same
// either way.
func startPublisher(ctx context.Context, cfg config.Config, log *slog.Logger) *publish.Publisher {
	c := cfg.Calendar
	if c.PublishTo == "" && c.ServiceAccount == "" {
		return nil
	}
	if c.PublishTo == "" || c.ServiceAccount == "" {
		log.Warn("publishing is off — set both [calendar] publish_to and service_account")
		return nil
	}
	cal, err := gcal.New(ctx, gcal.Options{ServiceAccount: c.ServiceAccount, Calendar: c.PublishTo})
	if err != nil {
		log.Error("publishing is off", "error", err)
		return nil
	}
	log.Info("publishing the day to a calendar", "calendar", c.PublishTo, "days", c.PublishDays)
	return publish.New(cal, c.PublishDays, log)
}

// openVault connects the read-only mnemo client, or reports that links are
// off. Nothing else in the daemon depends on it being there.
func openVault(cfg config.Config, log *slog.Logger) *mnemo.Client {
	if cfg.Mnemo.URL == "" {
		log.Warn("mnemo links are off — set [mnemo] url to link tasks to notes")
		return nil
	}
	log.Info("mnemo links enabled", "url", cfg.Mnemo.URL)
	return mnemo.New(cfg.Mnemo.URL, cfg.Mnemo.Token)
}

// runBackups snapshots the database at 03:00 local time each night. A failure
// is logged and retried the next night; it never stops the daemon.
func runBackups(ctx context.Context, st *store.Store, dir string, log *slog.Logger) {
	for {
		wait := time.Until(nextBackupTime(store.Now()))
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		path, err := st.Backup(dir, backupsKept)
		if err != nil {
			log.Error("backup failed", "error", err)
			continue
		}
		log.Info("backup written", "path", path)
	}
}

func nextBackupTime(now time.Time) time.Time {
	next := time.Date(now.Year(), now.Month(), now.Day(), 3, 0, 0, 0, now.Location())
	if !next.After(now) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}
