package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"anomaly-sentinel/internal/config"
	sentinelDiscord "anomaly-sentinel/internal/discord"
	"anomaly-sentinel/internal/store"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: parseLogLevel(os.Getenv("LOG_LEVEL")),
	}))
	slog.SetDefault(logger)

	cfg := config.Load()

	db, err := store.Open(cfg.DatabasePath)
	if err != nil {
		logger.Error("open database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := db.Migrate(context.Background()); err != nil {
		logger.Error("run migrations", "error", err)
		os.Exit(1)
	}
	if deleted, err := db.CleanupRecentEvents(context.Background(), time.Now().Add(-24*time.Hour).Unix()); err != nil {
		logger.Warn("cleanup recent events", "error", err)
	} else if deleted > 0 {
		logger.Info("cleanup recent events", "deleted", deleted)
	}

	bot, err := sentinelDiscord.NewBot(cfg, db, logger)
	if err != nil {
		logger.Error("create bot", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := bot.Run(ctx); err != nil {
		logger.Error("run bot", "error", err)
		os.Exit(1)
	}
}

func parseLogLevel(value string) slog.Level {
	switch value {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
