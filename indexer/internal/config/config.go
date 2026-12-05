package config

import (
	"os"
	"strconv"
	"time"
)

// Config is the indexer runtime configuration. Every field has a devnet-safe
// default so `mabed-indexer` can run with no flags.
type Config struct {
	RPC          string
	DatabaseURL  string
	Addr         string
	PublicURL    string
	StartHeight  int64
	PollInterval time.Duration
	MaxAttempts  int
}

func FromEnv() Config {
	return Config{
		RPC:          env("MABED_RPC", "http://127.0.0.1:26657"),
		DatabaseURL:  env("DATABASE_URL", "postgres://mabed:mabed@127.0.0.1:5433/mabed?sslmode=disable"),
		Addr:         env("MABED_INDEXER_ADDR", "127.0.0.1:8088"),
		PublicURL:    env("MABED_INDEXER_PUBLIC_URL", "http://127.0.0.1:8088"),
		StartHeight:  envInt("MABED_INDEXER_START_HEIGHT", 1),
		PollInterval: time.Duration(envInt("MABED_INDEXER_POLL_MS", 500)) * time.Millisecond,
		MaxAttempts:  int(envInt("MABED_WEBHOOK_MAX_ATTEMPTS", 8)),
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envInt(key string, fallback int64) int64 {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return fallback
	}
	return parsed
}
