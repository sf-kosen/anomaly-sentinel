package config

import "os"

type Config struct {
	DiscordToken string
	DatabasePath string
	DefaultMode  string
}

func Load() Config {
	return Config{
		DiscordToken: os.Getenv("DISCORD_TOKEN"),
		DatabasePath: envOrDefault("DATABASE_PATH", "./sentinel.db"),
		DefaultMode:  envOrDefault("DEFAULT_MODE", "shadow"),
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
