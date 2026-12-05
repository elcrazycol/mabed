package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mabed/mabed/indexer/internal/api"
	"github.com/mabed/mabed/indexer/internal/comet"
	"github.com/mabed/mabed/indexer/internal/config"
	"github.com/mabed/mabed/indexer/internal/hub"
	"github.com/mabed/mabed/indexer/internal/indexer"
	"github.com/mabed/mabed/indexer/internal/store"
	"github.com/mabed/mabed/indexer/internal/webhook"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	cfg := config.FromEnv()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	st, err := store.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("postgres", "err", err)
		os.Exit(1)
	}
	defer st.Close()
	if err := st.Migrate(ctx); err != nil {
		log.Error("migrate", "err", err)
		os.Exit(1)
	}

	client := comet.New(cfg.RPC)
	h := hub.New(log)
	ix := indexer.New(client, st, h, log, cfg.StartHeight, cfg.PollInterval)
	if err := ix.SeedBalances(ctx); err != nil {
		log.Warn("genesis balances not seeded; balances may start at zero", "err", err)
	}

	worker := webhook.NewWorker(st, cfg.MaxAttempts, log)
	go worker.Run(ctx)

	server := api.New(st, h, client, log, cfg.RPC)
	httpServer := &http.Server{
		Addr:              cfg.Addr,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		log.Info("indexer api", "addr", "http://"+cfg.Addr, "rpc", cfg.RPC)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("http server", "err", err)
			stop()
		}
	}()

	if err := ix.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		log.Error("indexer stopped", "err", err)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(shutdownCtx)
	log.Info("indexer stopped")
}
